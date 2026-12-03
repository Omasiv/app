package api

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// The Outbox (ADR 0061) is a durable, paced queue of cross-posts. Every send that is not
// "right after a publish" goes through it: bulk sends, catch-up and retries. It holds jobs on
// disk and one scheduler per site sends them, one post per destination every `outboxPace`.

// Outbox job states.
const (
	JobWaiting     = "waiting"
	JobSending     = "sending"
	JobPosted      = "posted"
	JobFailed      = "failed"
	JobSignedOut   = "signedout"
	JobRateLimited = "ratelimited"
	JobStopped     = "stopped"
	JobLeftOut     = "leftout"
)

// OutboxJob is one post to one destination for one entry.
type OutboxJob struct {
	ID         string    `json:"id"`
	Collection string    `json:"collection"`
	Path       string    `json:"path"`
	Dest       string    `json:"dest"`
	Title      string    `json:"title"`
	State      string    `json:"state"`
	Reason     string    `json:"reason,omitempty"`
	URL        string    `json:"url,omitempty"`
	At         time.Time `json:"at"`
	// Until: a rate-limited job waits until then.
	Until time.Time `json:"until,omitempty"`
}

// OutboxItem asks for one post.
type OutboxItem struct {
	Ref   EntryRef `json:"ref"`
	Dest  string   `json:"dest"`
	Title string   `json:"title"`
}

// OutboxState is the queue as the interface shows it.
type OutboxState struct {
	Jobs    []OutboxJob `json:"jobs"` // in send order; never null
	Running bool        `json:"running"`
	Stopped bool        `json:"stopped"`
	Offline bool        `json:"offline"`
	// Done counts the jobs that have finished one way or another; Total is all of them.
	Done  int `json:"done"`
	Total int `json:"total"`
	// PaceSeconds is the wait between two posts to the same destination.
	PaceSeconds int `json:"paceSeconds"`
}

// outboxRun is a site's scheduler state in memory.
type outboxRun struct {
	running   bool
	stop      bool
	offline   bool
	recovered bool
	nextAt    map[string]time.Time // per destination: no post before this
	wake      chan struct{}
	// posted and failed count this run's results; finished is the summary to report once the run
	// drains. All three are guarded by outboxMu.
	posted, failed int
	finished       *OutboxRunSummary
}

// OutboxRunSummary is what a cross-post run sent: the posts that went up and the ones that failed.
type OutboxRunSummary struct {
	SiteID string `json:"siteID"`
	Posted int    `json:"posted"`
	Failed int    `json:"failed"`
}

// closeCounts ends the run's counts, keeping a summary when anything was sent. Caller holds outboxMu.
func (r *outboxRun) closeCounts(siteID string) {
	if r.posted+r.failed > 0 {
		r.finished = &OutboxRunSummary{SiteID: siteID, Posted: r.posted, Failed: r.failed}
	}
	r.posted, r.failed = 0, 0
}

type outboxFile struct {
	Jobs []OutboxJob `json:"jobs"`
}

func (s *Service) outboxPath(siteID string) (dir, name string) {
	return filepath.Join(s.dataDir, "outbox"), siteID + ".json"
}

// outboxRunFor returns the site's scheduler state; call with outboxMu held.
func (s *Service) outboxRunFor(siteID string) *outboxRun {
	if s.outboxRuns == nil {
		s.outboxRuns = map[string]*outboxRun{}
	}
	r := s.outboxRuns[siteID]
	if r == nil {
		r = &outboxRun{nextAt: map[string]time.Time{}, wake: make(chan struct{}, 1)}
		s.outboxRuns[siteID] = r
	}
	return r
}

func (s *Service) readOutbox(siteID string) []OutboxJob {
	dir, name := s.outboxPath(siteID)
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return nil
	}
	var f outboxFile
	if json.Unmarshal(b, &f) != nil {
		return nil // a damaged file reads as empty; the posts themselves are on the services
	}
	return f.Jobs
}

func (s *Service) writeOutbox(siteID string, jobs []OutboxJob) error {
	if err := s.persistOutbox(siteID, jobs); err != nil {
		return err
	}
	s.notifyOutbox(siteID)
	return nil
}

// persistOutbox is writeOutbox's file work; writeOutbox tells the app after it.
func (s *Service) persistOutbox(siteID string, jobs []OutboxJob) error {
	dir, name := s.outboxPath(siteID)
	if len(jobs) == 0 {
		if err := os.Remove(filepath.Join(dir, name)); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	b, err := json.Marshal(outboxFile{Jobs: jobs})
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return writeFileAtomic(dir, name, b, "the outbox")
}

// loadOutbox reads the jobs under outboxMu. The first read after launch settles any job that
// was mid-send when the app quit: it is not retried, because it is not known whether it went.
func (s *Service) loadOutbox(siteID string) ([]OutboxJob, *outboxRun) {
	r := s.outboxRunFor(siteID)
	jobs := s.readOutbox(siteID)
	if !r.recovered {
		r.recovered = true
		changed := false
		for i := range jobs {
			if jobs[i].State == JobSending {
				jobs[i].State = JobFailed
				jobs[i].Reason = "It is not known whether this was sent. Check the post, then retry."
				changed = true
			}
		}
		if changed {
			_ = s.writeOutbox(siteID, jobs)
		}
		// what was waiting when the app quit goes on by itself
		for _, j := range jobs {
			if j.State == JobWaiting || j.State == JobRateLimited {
				s.startOutboxLocked(siteID, r)
				break
			}
		}
	}
	return jobs, r
}

func (s *Service) outboxState(siteID string, jobs []OutboxJob, r *outboxRun) OutboxState {
	st := OutboxState{
		Jobs: append([]OutboxJob{}, jobs...), Running: r.running, Offline: r.offline,
		Total: len(jobs), PaceSeconds: int(s.outboxPace / time.Second),
	}
	for _, j := range jobs {
		switch j.State {
		case JobPosted, JobFailed, JobSignedOut, JobLeftOut:
			st.Done++
		case JobStopped:
			st.Stopped = true
		}
	}
	return st
}

// outboxKey names one post: an entry's path and a destination.
func outboxKey(collection, path, dest string) string {
	return collection + "\x00" + path + "\x00" + dest
}

// outboxJobsByKey is the Outbox's jobs that are not done, by outboxKey, for the lists to show.
func (s *Service) outboxJobsByKey(siteID string) map[string]OutboxJob {
	s.outboxMu.Lock()
	jobs, _ := s.loadOutbox(siteID)
	s.outboxMu.Unlock()
	out := map[string]OutboxJob{}
	for _, j := range jobs {
		if j.State != JobPosted && j.State != JobLeftOut {
			out[outboxKey(j.Collection, j.Path, j.Dest)] = j
		}
	}
	return out
}

// claimPost takes the right to send one entry to one destination; two senders (the Outbox and a
// publish) can never post the same one at once. release gives it back.
func (s *Service) claimPost(siteID string, ref EntryRef, dest string) (release func(), ok bool) {
	key := siteID + "\x00" + outboxKey(ref.Collection, ref.Path, dest)
	s.postingMu.Lock()
	defer s.postingMu.Unlock()
	if s.posting == nil {
		s.posting = map[string]bool{}
	}
	if s.posting[key] {
		return nil, false
	}
	s.posting[key] = true
	return func() {
		s.postingMu.Lock()
		delete(s.posting, key)
		s.postingMu.Unlock()
	}, true
}

type claimedKey struct{}

// withClaim marks a context whose caller already holds the post's claim (the Outbox, a publish).
func withClaim(ctx context.Context) context.Context {
	return context.WithValue(ctx, claimedKey{}, true)
}

// ErrPostBusy: another send (the Outbox or a publish) is posting this entry there right now.
var ErrPostBusy = errors.New(
	"api: this entry is being posted there right now; try again in a moment",
)

// claimFor takes the claim for a hand-made post unless the caller holds it already.
func (s *Service) claimFor(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	dest string,
) (func(), error) {
	if ctx.Value(claimedKey{}) != nil {
		return func() {}, nil
	}
	rel, ok := s.claimPost(siteID, ref, dest)
	if !ok {
		return nil, ErrPostBusy
	}
	return rel, nil
}

func newJobID() string {
	b := make([]byte, 8)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func jobActive(state string) bool {
	switch state {
	case JobWaiting, JobSending, JobRateLimited, JobStopped:
		return true
	}
	return false
}

// EnqueueCrosspost adds a post for each item, skipping any already waiting or in flight, and
// starts sending. It returns at once; the scheduler does the work.
func (s *Service) EnqueueCrosspost(
	_ context.Context,
	siteID string,
	items []OutboxItem,
) (OutboxState, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs, r := s.loadOutbox(siteID)
	for _, it := range items {
		if _, ok := destByID(it.Dest); !ok {
			return OutboxState{}, ErrNotFound
		}
		dup := false
		kept := jobs[:0:0]
		for _, j := range jobs {
			same := j.Collection == it.Ref.Collection && j.Path == it.Ref.Path && j.Dest == it.Dest
			switch {
			case same && jobActive(j.State):
				dup = true
				kept = append(kept, j)
			case same: // an old result for the same post is replaced
			default:
				kept = append(kept, j)
			}
		}
		jobs = kept
		if dup {
			continue
		}
		jobs = append(jobs, OutboxJob{
			ID: newJobID(), Collection: it.Ref.Collection, Path: it.Ref.Path,
			Dest: it.Dest, Title: it.Title, State: JobWaiting, At: s.now(),
		})
	}
	if err := s.writeOutbox(siteID, jobs); err != nil {
		return OutboxState{}, err
	}
	r.stop = false
	s.startOutboxLocked(siteID, r)
	return s.outboxState(siteID, jobs, r), nil
}

// GetOutbox reports the queue.
func (s *Service) GetOutbox(siteID string) (OutboxState, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs, r := s.loadOutbox(siteID)
	return s.outboxState(siteID, jobs, r), nil
}

// StopOutbox stops after the post in flight: nothing new starts, and what was waiting is marked
// stopped so ResumeOutbox can pick it up again.
func (s *Service) StopOutbox(siteID string) (OutboxState, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs, r := s.loadOutbox(siteID)
	r.stop = true
	for i := range jobs {
		if jobs[i].State == JobWaiting || jobs[i].State == JobRateLimited {
			jobs[i].State = JobStopped
		}
	}
	if err := s.writeOutbox(siteID, jobs); err != nil {
		return OutboxState{}, err
	}
	return s.outboxState(siteID, jobs, r), nil
}

// ResumeOutbox sends what a stop held back.
func (s *Service) ResumeOutbox(siteID string) (OutboxState, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs, r := s.loadOutbox(siteID)
	r.stop = false
	for i := range jobs {
		if jobs[i].State == JobStopped {
			jobs[i].State = JobWaiting
		}
	}
	if err := s.writeOutbox(siteID, jobs); err != nil {
		return OutboxState{}, err
	}
	s.startOutboxLocked(siteID, r)
	return s.outboxState(siteID, jobs, r), nil
}

// RetryOutbox sends failed or signed-out jobs again: the given IDs, or with none, every failed
// one. Signed-out jobs are retried by ID, once the user has signed in.
func (s *Service) RetryOutbox(
	_ context.Context,
	siteID string,
	ids []string,
) (OutboxState, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs, r := s.loadOutbox(siteID)
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	for i := range jobs {
		j := &jobs[i]
		pick := (len(ids) == 0 && j.State == JobFailed) ||
			(want[j.ID] && (j.State == JobFailed || j.State == JobSignedOut))
		if pick {
			j.State, j.Reason = JobWaiting, ""
		}
	}
	if err := s.writeOutbox(siteID, jobs); err != nil {
		return OutboxState{}, err
	}
	r.stop = false
	s.startOutboxLocked(siteID, r)
	return s.outboxState(siteID, jobs, r), nil
}

// ClearOutbox drops the finished jobs (posted, left out), keeping what still needs attention.
func (s *Service) ClearOutbox(siteID string) (OutboxState, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs, r := s.loadOutbox(siteID)
	kept := jobs[:0:0]
	for _, j := range jobs {
		if j.State != JobPosted && j.State != JobLeftOut {
			kept = append(kept, j)
		}
	}
	if err := s.writeOutbox(siteID, kept); err != nil {
		return OutboxState{}, err
	}
	return s.outboxState(siteID, kept, r), nil
}

// DiscardOutboxJob removes one job that is not being sent.
func (s *Service) DiscardOutboxJob(siteID, id string) (OutboxState, error) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs, r := s.loadOutbox(siteID)
	kept := jobs[:0:0]
	for _, j := range jobs {
		if j.ID != id || j.State == JobSending {
			kept = append(kept, j)
		}
	}
	if err := s.writeOutbox(siteID, kept); err != nil {
		return OutboxState{}, err
	}
	return s.outboxState(siteID, kept, r), nil
}

// startOutboxLocked starts the site's scheduler unless it is running; call with outboxMu held.
func (s *Service) startOutboxLocked(siteID string, r *outboxRun) {
	if r.running {
		select {
		case r.wake <- struct{}{}:
		default:
		}
		return
	}
	r.running = true
	s.notifyOutbox(siteID)
	go s.runOutbox(siteID, r)
}

// isRateLimited tells a "slow down" failure from any other.
func isRateLimited(detail string) bool {
	d := strings.ToLower(detail)
	return strings.Contains(d, "429") || strings.Contains(d, "rate limit") ||
		strings.Contains(d, "too many requests")
}

func (s *Service) runOutbox(siteID string, r *outboxRun) {
	for {
		job, wait := s.nextOutboxJob(siteID, r)
		if job == nil && wait == 0 {
			s.outboxMu.Lock()
			fin := r.finished
			r.finished = nil
			s.outboxMu.Unlock()
			if fin != nil && s.onOutboxFinished != nil {
				s.onOutboxFinished(*fin)
			}
			return
		}
		if job == nil {
			t := time.NewTimer(wait)
			select {
			case <-t.C:
			case <-r.wake:
				t.Stop()
			}
			continue
		}
		s.sendOutboxJob(siteID, r, *job)
	}
}

// nextOutboxJob picks the next due job and marks it sending. With nothing due it returns how
// long to wait; with nothing left (or a stop) it clears running and returns (nil, 0).
func (s *Service) nextOutboxJob(siteID string, r *outboxRun) (*OutboxJob, time.Duration) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs := s.readOutbox(siteID)
	now := time.Now()
	if r.stop {
		r.running = false
		r.posted, r.failed = 0, 0
		s.notifyOutbox(siteID)
		return nil, 0
	}
	var soonest time.Time
	for i := range jobs {
		j := &jobs[i]
		var due time.Time
		switch j.State {
		case JobWaiting:
			due = r.nextAt[j.Dest]
		case JobRateLimited:
			due = j.Until
			if n := r.nextAt[j.Dest]; n.After(due) {
				due = n
			}
		default:
			continue
		}
		if r.offline && now.Before(r.nextAt["*offline"]) {
			due = r.nextAt["*offline"]
		}
		if !due.After(now) {
			was := *j
			j.State, j.Reason, j.Until = JobSending, "", time.Time{}
			if err := s.writeOutbox(siteID, jobs); err != nil {
				*j = was // not recorded, so not sent: after a crash it could be sent twice
				return nil, time.Second
			}
			c := *j
			return &c, 0
		}
		if soonest.IsZero() || due.Before(soonest) {
			soonest = due
		}
	}
	if soonest.IsZero() {
		r.running = false
		r.closeCounts(siteID)
		s.notifyOutbox(siteID)
		return nil, 0
	}
	return nil, time.Until(soonest) + time.Millisecond
}

func (s *Service) updateJob(siteID, id string, f func(*OutboxJob)) {
	s.outboxMu.Lock()
	defer s.outboxMu.Unlock()
	jobs := s.readOutbox(siteID)
	for i := range jobs {
		if jobs[i].ID == id {
			f(&jobs[i])
		}
	}
	_ = s.writeOutbox(siteID, jobs)
}

// sendOutboxJob sends one job. It checks the entry again first: whatever the review showed,
// a post is sent only if the entry still needs it.
func (s *Service) sendOutboxJob(siteID string, r *outboxRun, j OutboxJob) {
	set := func(state, reason, url string) {
		s.updateJob(siteID, j.ID, func(x *OutboxJob) {
			if r.stop && (state == JobWaiting || state == JobRateLimited) {
				state = JobStopped // Stop came while this was in flight
			}
			x.State, x.Reason, x.URL, x.At = state, reason, url, s.now()
		})
	}
	ref := EntryRef{Collection: j.Collection, Path: j.Path}
	release, ok := s.claimPost(siteID, ref, j.Dest)
	if !ok { // another send holds it: try again a moment later
		s.outboxMu.Lock()
		r.nextAt[j.Dest] = time.Now().Add(s.outboxPace)
		s.outboxMu.Unlock()
		set(JobWaiting, "", "")
		return
	}
	defer release()
	st, err := s.crossState(siteID, ref)
	if err != nil || !st.exists {
		set(JobLeftOut, "The entry is gone, so nothing was sent.", "")
		return
	}
	var d *CrossDest
	for i := range st.Destinations {
		if st.Destinations[i].ID == j.Dest {
			d = &st.Destinations[i]
		}
	}
	switch {
	case d == nil || !postsOn(d.Mode):
		set(JobLeftOut, "This entry is not cross-posted there any more.", "")
		return
	case d.Post != nil:
		set(JobLeftOut, "Already posted, left out.", d.Post.URL)
		return
	case d.Skipped:
		set(JobLeftOut, "Skipped for this entry, left out.", "")
		return
	case d.State == "signedout":
		set(JobSignedOut, "Sign in to "+d.Name+" to continue.", "")
		return
	}
	dest, _ := destByID(j.Dest)
	out := dest.post(withClaim(context.Background()), s, siteID, ref, st.infos[j.Dest], "")
	s.outboxMu.Lock()
	r.nextAt[j.Dest] = time.Now().Add(s.outboxPace)
	s.outboxMu.Unlock()
	s.outboxMu.Lock()
	r.offline = out.State == "failed" && out.offline
	if r.offline {
		r.nextAt["*offline"] = time.Now().Add(s.outboxPace)
	}
	s.outboxMu.Unlock()
	if out.State == "failed" && out.offline { // no connection: wait, don't fail the job
		set(JobWaiting, "", "")
		return
	}
	countResult := func(posted bool) {
		s.outboxMu.Lock()
		defer s.outboxMu.Unlock()
		if posted {
			r.posted++
		} else {
			r.failed++
		}
	}
	switch out.State {
	case "posted":
		set(JobPosted, "", out.URL)
		countResult(true)
	case "signedout":
		set(JobSignedOut, "Sign in to "+d.Name+" to continue.", "")
	default:
		switch {
		case strings.Contains(out.Detail, "has a draft"):
			set(JobLeftOut, "The entry has unpublished changes, left out.", "")
		case isRateLimited(out.Detail):
			until := time.Now().Add(s.outboxRateWait)
			s.outboxMu.Lock()
			r.nextAt[j.Dest] = until
			s.outboxMu.Unlock()
			s.updateJob(siteID, j.ID, func(x *OutboxJob) {
				x.State, x.Reason, x.Until = JobRateLimited, d.Name+" asked us to slow down.", until
				if r.stop {
					x.State = JobStopped
				}
			})
		default:
			set(JobFailed, out.Detail, "")
			countResult(false)
		}
	}
}
