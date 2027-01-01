// Package outbox is the queue every cross-post goes through (ADR 0253). It holds what is to be sent, where, and how each
// post went, for all sites, in one file. It makes no request and holds no secret: the caller asks what is due, sends it,
// and says how it went. Time is passed in. The user's devices share the queue (share.go).
package outbox

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const (
	// Pace is the wait between two posts to one account.
	Pace = 30 * time.Second
	// LimitWait is how long an account waits when its service refuses a post for coming too soon and names no time.
	LimitWait = 5 * time.Minute
	// LinksEvery is how long a post made during a run can wait for its link to be saved.
	LinksEvery = 10 * time.Minute
	// othersLinks is how much longer another device's post waits before this one saves its link.
	othersLinks = 5 * time.Minute
	// StaleAfter is how long a device holds a job it is sending. Then another may take it.
	StaleAfter = 10 * time.Minute
	// KeepFor is how long a settled job stays as a mark for devices that were away.
	KeepFor = 30 * 24 * time.Hour
	// maxBackoff bounds the wait before a service that could not be reached is tried again.
	maxBackoff = 10 * time.Minute

	version = 1
)

// State is where a job stands.
type State string

const (
	Waiting   State = "waiting"
	Sending   State = "sending"
	Paused    State = "paused"    // stopped by the user or the system, until Resume
	Posted    State = "posted"    // made; its link is not saved yet
	Failed    State = "failed"    // the service refused it
	SignedOut State = "signedOut" // this device has no sign-in for the account
	Unknown   State = "unknown"   // it may have been made: only the user sends it again
	LeftOut   State = "leftOut"   // the entry can't be posted as it is now
	Done      State = "done"      // posted, and the entry has its link; kept as a mark
	Removed   State = "removed"   // taken out by the user; kept as a mark
)

// Made is a post a service made: the parts its link in the entry needs. Which are set depends on the service.
type Made struct {
	URL      string `json:"url,omitempty"`
	URI      string `json:"uri,omitempty"`
	CID      string `json:"cid,omitempty"`
	ID       string `json:"id,omitempty"`
	Instance string `json:"instance,omitempty"`
}

// Item asks for one post: an entry, a destination and the text the user reviewed.
type Item struct {
	Site       string `json:"site"`
	Collection string `json:"collection"`
	Path       string `json:"path"`
	Title      string `json:"title"`
	Dest       string `json:"dest"`
	Account    string `json:"account"` // who it is sent as; the pace is kept for each
	Text       string `json:"text"`
	// Anyway: the entry says not to post it there, and the user chose to.
	Anyway bool `json:"anyway,omitempty"`
	// Embed is what a Bluesky post has with its text: "card", "pictures", or "" for what the collection says (ADR 0287).
	Embed string `json:"embed,omitempty"`
}

// Job is an item in the queue.
type Job struct {
	ID string `json:"id"`
	Item
	State  State     `json:"state"`
	Code   string    `json:"code,omitempty"`   // why, for the app to put in words
	Reason string    `json:"reason,omitempty"` // why, as the service or the core said it
	At     time.Time `json:"at"`               // when the state last changed
	Made   Made      `json:"made"`
	// Device queued it. Holder is the device that sends it, or sent it.
	Device string `json:"device"`
	Holder string `json:"holder,omitempty"`
	// First, Queued and Seq are its place: a single publish goes before a long run.
	First  bool      `json:"first,omitempty"`
	Queued time.Time `json:"queued"`
	Seq    int       `json:"seq,omitempty"`
	// Attempt counts the times the user asked for it. A later one replaces what was known of an earlier one.
	Attempt int `json:"attempt"`
	// Maybe: an earlier try may have made the post. It is only sent again when that can be ruled out.
	Maybe bool `json:"maybe,omitempty"`
	// Hold is until when its account waits after it, for the other devices.
	Hold time.Time `json:"hold,omitzero"`
	// Rev counts this device's changes, and Dirty says the last one is not shared yet.
	Rev   int  `json:"rev"`
	Dirty bool `json:"dirty,omitempty"`
	// Tries counts the times in a row the service could not be reached.
	Tries int `json:"tries,omitempty"`
	// Stop: the queue was stopped while this was being sent, so it does not wait for another try.
	Stop bool `json:"stop,omitempty"`
	// LinkProblem says why the post's link could not be saved. It is not tried again until ReleaseLinks.
	LinkProblem string `json:"linkProblem,omitempty"`
}

// settled: nothing is left to do for it.
func (j Job) settled() bool { return j.State == Done || j.State == Removed }

// Here is the device that asks: its id, the accounts it can sign in to, as Account names them, and the sites it has a copy
// of. A job of another site is left to a device that has it.
type Here struct {
	Device   string
	Accounts []string
	Sites    []string
}

// Queue is the file's content. Jobs are in the order they go out.
type Queue struct {
	Version int   `json:"version"`
	Jobs    []Job `json:"jobs"`
	// Until is when each account can be sent to next.
	Until map[string]time.Time `json:"until,omitempty"`
}

// Due is what there is to do now.
type Due struct {
	Job *Job // marked as sending; nil when nothing is due
	// Links are the sites whose posts' links are to be saved now.
	Links []string
	// Wait is how long until something is due; negative when nothing is left to wait for.
	Wait time.Duration
}

// Result is how sending a job went.
type Result struct {
	// Posted, Done (the entry has its post already), Failed, SignedOut, Unknown or LeftOut; Waiting to try again.
	State  State
	Code   string
	Reason string
	Made   Made
	// Maybe, with Waiting: this try may have made the post.
	Maybe bool
	// Limited: the service refused it for coming too soon. Wait is what it asks for, 0 when it does not say.
	Limited bool
	Wait    time.Duration
}

// writeMu serialises every change of a queue on this process, from reading the file to writing it.
var writeMu sync.Mutex

// Store is the queue kept at Path.
type Store struct{ Path string }

// ID is the job's id: one entry goes to one destination once.
func ID(site, path, dest string) string {
	h := sha256.Sum256([]byte(site + "\x00" + path + "\x00" + dest))
	return hex.EncodeToString(h[:12])
}

// Read is the queue as it is.
func (s Store) Read() (Queue, error) {
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return Queue{Version: version, Until: map[string]time.Time{}}, nil
	}
	if err != nil {
		return Queue{}, fmt.Errorf("outbox: %w", err)
	}
	var q Queue
	if err := json.Unmarshal(b, &q); err != nil {
		return Queue{}, fmt.Errorf("outbox: the queue can't be read: %w", err)
	}
	if q.Version != version {
		return Queue{}, fmt.Errorf("outbox: the queue has version %d, and this app reads %d", q.Version, version)
	}
	if q.Until == nil {
		q.Until = map[string]time.Time{}
	}
	return q, nil
}

// change applies f and marks the jobs it changed, for the other devices.
func (s Store) change(f func(*Queue) bool) error {
	return s.write(func(q *Queue) bool {
		before := make(map[string]Job, len(q.Jobs))
		for _, j := range q.Jobs {
			before[j.ID] = j
		}
		if !f(q) {
			return false
		}
		for i := range q.Jobs {
			if j := &q.Jobs[i]; before[j.ID] != *j {
				j.Rev, j.Dirty = before[j.ID].Rev+1, true
			}
		}
		return true
	})
}

// write reads the queue, applies f, and writes it when f says it changed. A queue that can't be read is left as it is.
func (s Store) write(f func(*Queue) bool) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	q, err := s.Read()
	if err != nil {
		return err
	}
	if !f(&q) {
		return nil
	}
	q.sort()
	b, err := json.Marshal(q)
	if err != nil {
		return fmt.Errorf("outbox: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return fmt.Errorf("outbox: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.Path), ".outbox-*")
	if err != nil {
		return fmt.Errorf("outbox: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(b)
	if err == nil {
		err = tmp.Sync() // a job marked as sending must be on the disk before its request leaves
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), s.Path)
	}
	if err != nil {
		return fmt.Errorf("outbox: %w", err)
	}
	return nil
}

// Add queues items from a device and returns how many were queued. first puts them before the posts of a long run. An
// entry that is waiting, being sent, posted or not known to be posted at a destination is not queued there again; any
// other job is replaced.
func (s Store) Add(items []Item, first bool, device string, now time.Time) (int, error) {
	added := 0
	err := s.change(func(q *Queue) bool {
		for n, it := range items {
			id := ID(it.Site, it.Path, it.Dest)
			j := Job{ID: id, Item: it, State: Waiting, At: now, Device: device, First: first, Queued: now, Seq: n, Attempt: 1}
			i := q.index(id)
			if i < 0 {
				q.Jobs = append(q.Jobs, j)
				added++
				continue
			}
			switch q.Jobs[i].State {
			case Waiting, Sending, Posted, Unknown:
				continue
			}
			j.Attempt = q.Jobs[i].Attempt + 1
			q.Jobs[i] = j
			added++
		}
		return added > 0
	})
	return added, err
}

// Next takes the next job that is due here and marks it as sending, on the disk, before it returns it. When the queue is
// shared, the caller must have that change accepted before it sends (share.go). A job of an account this device has no
// sign-in for is left to the others, and is signed out when this device queued it.
func (s Store) Next(here Here, now time.Time) (Due, error) {
	var due Due
	accounts, sites := set(here.Accounts), set(here.Sites)
	mine := func(j Job) bool { return accounts[j.account()] && sites[j.Site] }
	err := s.change(func(q *Queue) bool {
		changed := q.prune(now)
		for i := range q.Jobs {
			j := &q.Jobs[i]
			switch {
			case j.State == Sending && j.Holder != here.Device && !j.At.Add(StaleAfter).After(now):
				// The device that had it is gone, and may have sent it.
				j.State, j.Maybe, j.Holder, j.At, changed = Waiting, true, "", now, true
			case j.State == Waiting && !accounts[j.account()] && j.Device == here.Device:
				j.State, j.Code, j.Reason, j.At, changed = SignedOut, "", "", now, true
			}
		}
		due = Due{Wait: -1, Links: q.linksDue(here.Device, sites, now)}
		if at, ok := q.nextLinks(here.Device, sites); ok && len(due.Links) == 0 {
			due.wait(at.Sub(now))
		}
		busy := map[string]bool{}
		for _, j := range q.Jobs {
			if j.State == Sending {
				busy[j.account()] = true
				if j.Holder != here.Device && mine(j) {
					due.wait(j.At.Add(StaleAfter).Sub(now))
				}
			}
		}
		for i := range q.Jobs {
			j := &q.Jobs[i]
			if j.State != Waiting || busy[j.account()] || !mine(*j) {
				continue
			}
			if until := q.Until[j.account()]; until.After(now) {
				due.wait(until.Sub(now))
				continue
			}
			j.State, j.At, j.Stop, j.Holder = Sending, now, false, here.Device
			out := *j
			due.Job, due.Wait = &out, 0
			return true
		}
		if len(due.Links) > 0 {
			due.Wait = 0
		}
		return changed
	})
	if err != nil {
		return Due{}, err
	}
	return due, nil
}

func (d *Due) wait(w time.Duration) {
	if d.Wait < 0 || w < d.Wait {
		d.Wait = max(w, 0)
	}
}

// Finish records how sending a job went, and holds its account for the pace, or for as long as the service asks.
func (s Store) Finish(id string, r Result, now time.Time) error {
	return s.change(func(q *Queue) bool {
		i := q.index(id)
		if i < 0 {
			return false
		}
		j := &q.Jobs[i]
		if j.State != Sending && (r.State != Posted || j.State == Posted || j.settled()) {
			return false // it was taken from this device meanwhile: only a post that was made is still news
		}
		hold := Pace
		switch {
		case r.Limited:
			r.State = Waiting
			hold = max(r.Wait, Pace)
			if r.Wait == 0 {
				hold = LimitWait
			}
		case r.State == Waiting:
			j.Tries++
			hold = min(Pace<<min(j.Tries-1, 8), maxBackoff)
		}
		if r.State != Waiting {
			j.Tries = 0
		} else if j.Stop {
			r.State = Paused
		}
		switch {
		case r.State == Waiting || r.State == Paused:
			j.Maybe = j.Maybe || r.Maybe
		case r.State != Unknown:
			j.Maybe = false
		}
		j.State, j.Code, j.Reason, j.Made, j.At, j.Stop = r.State, r.Code, r.Reason, r.Made, now, false
		// A job that never left does not make the next one wait.
		if r.State != LeftOut && r.State != SignedOut && r.State != Done {
			j.Hold = now.Add(hold)
			q.hold(j.account(), j.Hold)
		}
		return true
	})
}

// Stop pauses every post that waits. The one being sent goes on.
func (s Store) Stop(now time.Time) error {
	return s.change(func(q *Queue) bool {
		changed := false
		for i := range q.Jobs {
			switch j := &q.Jobs[i]; j.State {
			case Waiting:
				j.State, j.At, changed = Paused, now, true
			case Sending:
				j.Stop, changed = true, true
			}
		}
		return changed
	})
}

// Resume lets the paused posts go out.
func (s Store) Resume(now time.Time) error {
	return s.change(func(q *Queue) bool {
		changed := false
		for i := range q.Jobs {
			j := &q.Jobs[i]
			if j.State == Paused {
				j.State, j.At, changed = Waiting, now, true
			}
			if j.Stop {
				j.Stop, changed = false, true
			}
		}
		return changed
	})
}

// Retry sends the named jobs again, from device: those that failed, were left out or signed out, and those not known to
// be posted, which only the user can decide.
func (s Store) Retry(ids []string, device string, now time.Time) error {
	return s.change(func(q *Queue) bool {
		changed := false
		for _, id := range ids {
			i := q.index(id)
			if i < 0 {
				continue
			}
			switch j := &q.Jobs[i]; j.State {
			case Failed, LeftOut, SignedOut, Unknown:
				j.State, j.Code, j.Reason, j.Tries, j.At, j.Maybe = Waiting, "", "", 0, now, false
				j.Device, changed = device, true
				j.Attempt++
			}
		}
		return changed
	})
}

// Remove takes the named jobs out of the queue. One that is being sent stays, and so does a post whose link is not
// saved: without it the entry could be posted twice.
func (s Store) Remove(ids []string, now time.Time) error {
	gone := set(ids)
	return s.settle(Removed, now, func(j Job) bool { return gone[j.ID] && j.State != Sending && j.State != Posted })
}

// RemoveSite takes a site's jobs out of the queue, whatever their state.
func (s Store) RemoveSite(site string, now time.Time) error {
	return s.settle(Removed, now, func(j Job) bool { return j.Site == site })
}

// Recover settles the jobs a quit of device left as sending. Call it once, before the first Next. They may have been
// posted, so they are only sent again when that can be ruled out.
func (s Store) Recover(device string, now time.Time) error {
	return s.change(func(q *Queue) bool {
		changed := false
		for i := range q.Jobs {
			j := &q.Jobs[i]
			if j.State != Sending || j.Holder != device {
				continue
			}
			j.State = Waiting
			if j.Stop {
				j.State = Paused
			}
			j.At, j.Stop, j.Maybe, j.Holder, changed = now, false, true, "", true
		}
		return changed
	})
}

// Unlinked are the site's posts whose links are to be saved.
func (s Store) Unlinked(site string) ([]Job, error) {
	q, err := s.Read()
	if err != nil {
		return nil, err
	}
	var out []Job
	for _, j := range q.Jobs {
		if j.Site == site && j.State == Posted && j.LinkProblem == "" {
			out = append(out, j)
		}
	}
	return out, nil
}

// Linked settles the named posts: their links are saved.
func (s Store) Linked(ids []string, now time.Time) error {
	done := set(ids)
	return s.settle(Done, now, func(j Job) bool { return done[j.ID] && j.State == Posted })
}

// HoldLinks keeps the named posts until ReleaseLinks, with why their links could not be saved.
func (s Store) HoldLinks(ids []string, why string) error {
	held := set(ids)
	return s.change(func(q *Queue) bool {
		changed := false
		for i := range q.Jobs {
			if j := &q.Jobs[i]; held[j.ID] && j.State == Posted {
				j.LinkProblem, changed = why, true
			}
		}
		return changed
	})
}

// ReleaseLinks lets a site's held links be tried again, after a sync or a publish.
func (s Store) ReleaseLinks(site string) error {
	return s.change(func(q *Queue) bool {
		changed := false
		for i := range q.Jobs {
			if j := &q.Jobs[i]; j.Site == site && j.LinkProblem != "" {
				j.LinkProblem, changed = "", true
			}
		}
		return changed
	})
}

// settle gives the jobs that match a settled state.
func (s Store) settle(state State, now time.Time, match func(Job) bool) error {
	return s.change(func(q *Queue) bool {
		changed := false
		for i := range q.Jobs {
			if j := &q.Jobs[i]; !j.settled() && match(*j) {
				j.State, j.At, j.Code, j.Reason, j.LinkProblem, changed = state, now, "", "", "", true
			}
		}
		return changed
	})
}

// prune drops the marks of jobs settled long ago.
func (q *Queue) prune(now time.Time) bool {
	n := len(q.Jobs)
	q.Jobs = slices.DeleteFunc(q.Jobs, func(j Job) bool { return j.settled() && !j.At.Add(KeepFor).After(now) })
	return len(q.Jobs) != n
}

// sort puts the jobs in the order they go out, the same on every device.
func (q *Queue) sort() {
	slices.SortStableFunc(q.Jobs, func(a, b Job) int {
		if a.First != b.First {
			if a.First {
				return -1
			}
			return 1
		}
		return cmp.Or(a.Queued.Compare(b.Queued), cmp.Compare(a.Seq, b.Seq), cmp.Compare(a.ID, b.ID))
	})
}

// hold keeps an account from sending until at.
func (q *Queue) hold(account string, at time.Time) {
	if at.After(q.Until[account]) {
		q.Until[account] = at
	}
}

// Left is about how long the posts that wait take to go out: the slowest account's.
func (q Queue) Left(now time.Time) time.Duration {
	n := map[string]int{}
	for _, j := range q.Jobs {
		if j.State == Waiting || j.State == Sending {
			n[j.account()]++
		}
	}
	var left time.Duration
	for account, count := range n {
		left = max(left, max(q.Until[account].Sub(now), 0)+time.Duration(count-1)*Pace)
	}
	return left
}

func (j Job) account() string { return Account(j.Dest, j.Account) }

// Account names who a post is sent as at a destination. The pace is kept for each.
func Account(dest, account string) string { return dest + "|" + account }

func (q Queue) index(id string) int {
	for i, j := range q.Jobs {
		if j.ID == id {
			return i
		}
	}
	return -1
}

// linksDue are the sites whose links device saves now: all with a post, once nothing is going out, and in a run those with
// a post made LinksEvery ago. Another device's posts are left to it for a while longer.
func (q Queue) linksDue(device string, sites map[string]bool, now time.Time) []string {
	running := q.running()
	var out []string
	for _, j := range q.Jobs {
		if j.State != Posted || j.LinkProblem != "" || !sites[j.Site] || slices.Contains(out, j.Site) {
			continue
		}
		if (!running && j.Holder == device) || !j.linkBy(device).After(now) {
			out = append(out, j.Site)
		}
	}
	return out
}

// nextLinks is when the oldest post's link is to be saved by device.
func (q Queue) nextLinks(device string, sites map[string]bool) (at time.Time, ok bool) {
	for _, j := range q.Jobs {
		if j.State != Posted || j.LinkProblem != "" || !sites[j.Site] {
			continue
		}
		if t := j.linkBy(device); !ok || t.Before(at) {
			at, ok = t, true
		}
	}
	return at, ok
}

func (j Job) linkBy(device string) time.Time {
	if j.Holder == device {
		return j.At.Add(LinksEvery)
	}
	return j.At.Add(LinksEvery + othersLinks)
}

func (q Queue) running() bool {
	for _, j := range q.Jobs {
		if j.State == Waiting || j.State == Sending {
			return true
		}
	}
	return false
}

func set(ids []string) map[string]bool {
	out := make(map[string]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out
}
