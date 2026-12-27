package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Omasiv/app/core/bluesky"
	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/devto"
	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/fediversepost"
	"github.com/Omasiv/app/core/frontmatter"
	"github.com/Omasiv/app/core/micropub"
	"github.com/Omasiv/app/core/outbox"
	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/publish"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
	"github.com/go-git/go-git/v5/plumbing"
)

// The Outbox (ADR 0253). file is the queue's file under the data directory. The shell asks what is due (OutboxNext), has
// its claim of the job accepted by the shared records when the queue is shared, sends it (OutboxSend), and saves the
// links when they are due (OutboxSaveLinks). device is the shell's own id for this device.

// OutboxRead is the queue as wire.Outbox. Settled jobs, kept as marks for the other devices, are left out.
func OutboxRead(file string) *Reply {
	q, err := outbox.Store{Path: file}.Read()
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.Outbox{Jobs: jobsWire(q.Jobs), Seconds: seconds(q.Left(time.Now()))})}
}

// OutboxAdd queues itemsJSON, an array of wire.OutboxItem. first puts them before a long run. Value is how many were
// queued.
func OutboxAdd(file, itemsJSON string, first bool, device string) *Reply {
	var items []outbox.Item
	if err := json.Unmarshal([]byte(itemsJSON), &items); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	n, err := outbox.Store{Path: file}.Add(items, first, device, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: strconv.Itoa(n)}
}

// OutboxNext is what is due, as wire.OutboxDue. accountsJSON is an array of the accounts this device can sign in to, each
// as "dest|account", and sitesJSON one of the sites it has a copy of. The job it returns is marked as sending.
func OutboxNext(file, device, accountsJSON, sitesJSON string) *Reply {
	here := outbox.Here{Device: device}
	if err := json.Unmarshal([]byte(accountsJSON), &here.Accounts); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	if err := json.Unmarshal([]byte(sitesJSON), &here.Sites); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	due, err := outbox.Store{Path: file}.Next(here, time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := wire.OutboxDue{Jobs: []wire.OutboxJob{}, Links: append([]string{}, due.Links...), Wait: -1}
	if due.Job != nil {
		out.Jobs = jobsWire([]outbox.Job{*due.Job})
	}
	if due.Wait >= 0 {
		out.Wait = seconds(due.Wait)
	}
	return &Reply{Value: encode(out)}
}

// OutboxSend sends the job id, which OutboxNext returned, and records how it went. For Bluesky, address and secret are
// the session's metadata and credentials; for the Fediverse and Micropub the server or endpoint and its token; for dev.to
// "" and the key. Value is a wire.OutboxSent. A post that was refused is not a failure of the call.
func OutboxSend(file, id, dir, branch, prefix, username, token, address, secret string) *Reply {
	store := outbox.Store{Path: file}
	job, err := sendingJob(store, id)
	if err != nil {
		return failureReply(err)
	}
	s := sender{address: address, secret: secret}
	r := s.send(job, dir, branch, prefix, username, token)
	if err := store.Finish(id, r, time.Now()); err != nil {
		return failureReply(err)
	}
	out := wire.OutboxSent{Found: s.found, LeftOut: s.leftOut, Metadata: s.metadata, Credentials: s.credentials}
	q, err := store.Read()
	if err != nil {
		return failureReply(err)
	}
	out.Jobs = []wire.OutboxJob{}
	for _, j := range q.Jobs {
		if j.ID == id {
			out.Jobs = jobsWire([]outbox.Job{j})
		}
	}
	return &Reply{Value: encode(out)}
}

// OutboxPutBack lets a job OutboxNext returned wait again. It was not sent: the shared records could not be reached.
func OutboxPutBack(file, id string) *Reply {
	return failureReply(outbox.Store{Path: file}.Finish(id, outbox.Result{State: outbox.Waiting}, time.Now()))
}

func sendingJob(store outbox.Store, id string) (outbox.Job, error) {
	q, err := store.Read()
	if err != nil {
		return outbox.Job{}, err
	}
	for _, j := range q.Jobs {
		if j.ID == id && j.State == outbox.Sending {
			return j, nil
		}
	}
	return outbox.Job{}, &repo.Error{Code: repo.CodeInvalid, Err: errors.New("outbox: this job is not being sent")}
}

// codeSkipped: the entry says not to post it there.
const codeSkipped = "skipped"

// sender sends one job and keeps what the reply carries besides the job.
type sender struct {
	address, secret       string
	found                 bool
	leftOut               string
	metadata, credentials string
}

func (s *sender) send(j outbox.Job, dir, branch, prefix, username, token string) outbox.Result {
	ctx, now := context.Background(), time.Now()
	// Another device may have saved the entry's link, or changed the entry, since this one last fetched.
	r, err := repo.Open(dir, options(username, token, nil))
	if err == nil {
		err = r.Fetch(ctx)
	}
	if err != nil {
		return resultOf(err)
	}
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return resultOf(err)
	}
	cp, fields, err := entryFields(st.snap, st.sch, j.Collection, j.Path)
	if err != nil {
		if repo.CodeOf(err) == repo.CodeNotFound {
			return outbox.Result{State: outbox.LeftOut, Code: wire.CodeNotFound, Reason: err.Error()}
		}
		return resultOf(err)
	}
	if schema.CrosspostSkips(fields)[j.Dest] && !j.Anyway {
		return outbox.Result{State: outbox.LeftOut, Code: codeSkipped}
	}
	made, err := s.post(ctx, st, j, cp, now)
	if errors.Is(err, errUnsettled) {
		return outbox.Result{State: outbox.Unknown}
	}
	if err != nil {
		return resultOf(err)
	}
	return outbox.Result{State: outbox.Posted, Made: made}
}

// errUnsettled: an earlier try may have made the post, and the service can't be asked.
var errUnsettled = errors.New("outbox: it is not known whether this was posted")

func (s *sender) post(ctx context.Context, st readState, j outbox.Job, cp string, now time.Time) (outbox.Made, error) {
	switch j.Dest {
	case "bluesky":
		// The post's key comes from the entry, so one that is there already is replaced.
		sess, err := restoreAccount(s.address, s.secret)
		if err != nil {
			return outbox.Made{}, err
		}
		card := st.sch.Bluesky != nil && st.sch.Bluesky.Collections[j.Collection].LinkCard
		p, err := bluesky.Send(ctx, bluesky.Target{Site: st.s, Client: newATProto(), Session: sess}, st.snap, j.Collection, cp,
			bluesky.Input{Text: j.Text, LinkCard: card, Images: !card}, now)
		s.metadata, s.credentials = accountStrings(sess)
		s.leftOut = p.LeftOut
		return outbox.Made{URI: p.URI, CID: p.CID}, err

	case "fediverse":
		t := fediversepost.Target{Site: st.s, Provider: fediverseProvider(s.address, s.secret)}
		p, err := fediversepost.Find(ctx, t, st.snap, j.Collection, cp, now)
		asked := true
		if errors.Is(err, fediverse.ErrNotFound) {
			err, asked = nil, false // a server that does not list an account's posts
		}
		if err != nil {
			return outbox.Made{}, err
		}
		if p == nil {
			if j.Maybe {
				link, err := fediversepost.Link(st.snap, j.Collection, cp, now)
				if err != nil {
					return outbox.Made{}, err
				}
				if !asked || !strings.Contains(j.Text, link) {
					return outbox.Made{}, errUnsettled
				}
			}
			sent, err := fediversepost.Send(ctx, t, st.snap, j.Collection, cp, fediversepost.Input{Text: j.Text}, now)
			if err != nil {
				return outbox.Made{}, err
			}
			p = &sent
		} else {
			s.found = true
		}
		s.leftOut = p.LeftOut
		return outbox.Made{URL: p.URL, ID: p.ID, Instance: p.Instance}, nil

	case "micropub":
		if j.Maybe {
			return outbox.Made{}, errUnsettled
		}
		t := micropub.Target{Site: st.s, Client: micropub.NewClient(s.address, s.secret, newMicropubHTTP())}
		p, err := micropub.Send(ctx, t, st.snap, j.Collection, cp, micropub.PostInput{Text: j.Text}, now)
		s.leftOut = p.LeftOut
		return outbox.Made{URL: p.URL}, err

	case "devto":
		t := devto.Target{Site: st.s, Client: devto.NewClient(s.secret, newDevtoHTTP())}
		p, err := devto.Find(ctx, t, st.snap, j.Collection, cp, now)
		if err != nil {
			return outbox.Made{}, err
		}
		if p == nil {
			sent, err := devto.Send(ctx, t, st.snap, j.Collection, cp, devto.PostInput{}, now)
			if err != nil {
				return outbox.Made{}, err
			}
			p = &sent
		} else {
			s.found = true
		}
		return outbox.Made{URL: p.URL, ID: strconv.FormatInt(p.ID, 10)}, nil
	}
	return outbox.Made{}, &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("outbox: no destination %q", j.Dest)}
}

// resultOf is what an error of a send means for its job.
func resultOf(err error) outbox.Result {
	r := outbox.Result{State: outbox.Failed, Reason: err.Error()}
	var maybe *posterr.MaybeSent
	if errors.As(err, &maybe) {
		r.State, r.Maybe = outbox.Waiting, true
		return r
	}
	if wait, ok := posterr.Limited(err); ok {
		r.Limited, r.Wait = true, wait
		return r
	}
	var status *posterr.Status
	if errors.As(err, &status) {
		if status.Code >= 500 {
			r.State = outbox.Waiting
		}
		return r
	}
	switch code := failureReply(err).Code; code {
	case wire.CodeAlreadyPosted:
		return outbox.Result{State: outbox.Done}
	case wire.CodeSignedOut, wire.CodeWrongAccount, wire.CodeWrongEndpoint:
		r.State, r.Code = outbox.SignedOut, code
	case wire.CodeDraftPending, wire.CodeCollectionOff, wire.CodeFeatureOff, wire.CodeReadOnly:
		r.State, r.Code = outbox.LeftOut, code
	case wire.CodeNetwork:
		r.State = outbox.Waiting
	default:
		if posterr.Unreached(err) {
			r.State = outbox.Waiting
		}
	}
	return r
}

// OutboxSaveLinks saves the links of a site's posts to their entries, in one commit on the publish branch, and settles
// their jobs. siteID is the site as the queue names it. metadataJSON and credentialsJSON are the Bluesky session, "" with
// none, for the Standard.site records that carry the link. Links that can't be saved now are held until
// OutboxReleaseLinks: an entry with a draft, or with no connection. Value is a wire.OutboxLinked.
func OutboxSaveLinks(file, siteID, dir, branch, prefix, username, token, metadataJSON, credentialsJSON, name, email string) *Reply {
	store := outbox.Store{Path: file}
	jobs, err := store.Unlinked(siteID)
	if err != nil {
		return failureReply(err)
	}
	out := wire.OutboxLinked{Records: []string{}, Metadata: metadataJSON, Credentials: credentialsJSON}
	if len(jobs) == 0 {
		return &Reply{Value: encode(out)}
	}
	plan, st, err := commitLinks(jobs, dir, branch, prefix, username, token, signature(name, email))
	if err != nil {
		if herr := store.HoldLinks(idsOf(jobs), err.Error()); herr != nil {
			return failureReply(herr)
		}
		out.Held = len(jobs)
		return &Reply{Value: encode(out)}
	}
	for id, why := range plan.held {
		if err := store.HoldLinks([]string{id}, why); err != nil {
			return failureReply(err)
		}
	}
	out.Held, out.Saved = len(plan.held), len(plan.saved)
	if err := store.Linked(idsOf(plan.saved), time.Now()); err != nil {
		return failureReply(err)
	}
	out.Records, out.Metadata, out.Credentials = rerecord(st, plan.saved, metadataJSON, credentialsJSON)
	return &Reply{Value: encode(out)}
}

type linkPlan struct {
	changes []repo.Change
	saved   []outbox.Job
	held    map[string]string // job id to why
}

// commitLinks writes the jobs' links on the newest publish branch. One that moved meanwhile is read again.
func commitLinks(jobs []outbox.Job, dir, branch, prefix, username, token string, author repo.Signature) (linkPlan, readState, error) {
	const attempts = 3
	for attempt := 1; ; attempt++ {
		st, err := loadState(dir, branch, prefix, username, token)
		if err != nil {
			return linkPlan{}, st, err
		}
		plan, err := planLinks(st, jobs)
		if err != nil || len(plan.changes) == 0 {
			return plan, st, err
		}
		msg := "Link entries to their cross-posts"
		if len(plan.saved) == 1 {
			msg = "Link the entry to its cross-post"
		}
		// This fetches first, so the next attempt reads what moved.
		_, err = st.s.CommitPublished(context.Background(), plumbing.NewHash(st.snap.Rev), plan.changes, msg, author)
		if errors.Is(err, site.ErrPublishMoved) && attempt < attempts {
			continue
		}
		return plan, st, err
	}
}

// planLinks sets each entry's links in its file, all of one entry in one change. Only the link keys change.
func planLinks(st readState, jobs []outbox.Job) (linkPlan, error) {
	plan := linkPlan{held: map[string]string{}}
	byPath := map[string][]outbox.Job{}
	var order []string
	for _, j := range jobs {
		if byPath[j.Path] == nil {
			order = append(order, j.Path)
		}
		byPath[j.Path] = append(byPath[j.Path], j)
	}
	for _, p := range order {
		hold := func(why string) {
			for _, j := range byPath[p] {
				plan.held[j.ID] = why
			}
		}
		cp, _, err := entryFields(st.snap, st.sch, byPath[p][0].Collection, p)
		if repo.CodeOf(err) == repo.CodeNotFound {
			plan.saved = append(plan.saved, byPath[p]...) // the entry is gone: there is nothing to link
			continue
		}
		if repo.CodeOf(err) == repo.CodeNetwork {
			return plan, err
		}
		if err != nil {
			hold(err.Error())
			continue
		}
		if st.snap.Touched(cp) {
			hold(errMarkDraft.Error())
			continue
		}
		b, err := fs.ReadFile(st.snap.Main, cp)
		if err != nil {
			return plan, err
		}
		doc, err := frontmatter.Parse(b)
		if err != nil {
			hold(err.Error())
			continue
		}
		changed := false
		for _, j := range byPath[p] {
			key, err := linkKey(st.sch, j.Dest)
			if err != nil {
				plan.held[j.ID] = err.Error()
				continue
			}
			value := linkValue(j)
			if content.LinkField(doc.Fields(), key, "url") == "" && content.LinkField(doc.Fields(), key, "uri") == "" {
				if err := doc.Set(key, value); err != nil {
					plan.held[j.ID] = err.Error()
					continue
				}
				changed = true
			}
			plan.saved = append(plan.saved, j)
		}
		if changed {
			plan.changes = append(plan.changes, repo.Change{Path: cp, Content: doc.Bytes()})
		}
	}
	return plan, nil
}

// linkValue is what an entry holds for its post, as each service's own code reads it.
func linkValue(j outbox.Job) map[string]any {
	switch j.Dest {
	case "bluesky":
		return map[string]any{"uri": j.Made.URI, "cid": j.Made.CID}
	case "fediverse":
		return map[string]any{"url": j.Made.URL, "id": j.Made.ID, "instance": j.Made.Instance}
	case "devto":
		id, _ := strconv.ParseInt(j.Made.ID, 10, 64)
		return map[string]any{"url": j.Made.URL, "id": id}
	}
	return map[string]any{"url": j.Made.URL}
}

// rerecord writes the Standard.site records of the entries that were linked to a Bluesky post, and returns those that
// could not be, with the account's tokens as they are now.
func rerecord(st readState, saved []outbox.Job, metadataJSON, credentialsJSON string) (failed []string, metadata, credentials string) {
	failed, metadata, credentials = []string{}, metadataJSON, credentialsJSON
	ctx := context.Background()
	var fresh *content.Snapshot
	t := bluesky.Target{Site: st.s, Client: newATProto()}
	if sess, err := restoreAccount(metadataJSON, credentialsJSON); err == nil {
		t.Session = sess
	}
	for _, j := range saved {
		if j.Dest != "bluesky" {
			continue
		}
		if fresh == nil {
			snap, err := content.Current(ctx, st.s)
			if err != nil {
				return append(failed, j.Path), metadata, credentials
			}
			fresh = &snap
		}
		o, applies, err := bluesky.Rerecord(ctx, t, *fresh, j.Collection, j.Path, time.Now(), &postTIDs)
		if applies && (err != nil || o.State != publish.Published) {
			failed = append(failed, j.Path)
		}
	}
	if t.Session != nil {
		metadata, credentials = accountStrings(t.Session)
	}
	return failed, metadata, credentials
}

// OutboxReleaseLinks lets a site's held links be tried again, after a sync or a publish.
func OutboxReleaseLinks(file, siteID string) *Reply {
	return failureReply(outbox.Store{Path: file}.ReleaseLinks(siteID))
}

// OutboxStop pauses every post that waits. The one being sent goes on.
func OutboxStop(file string) *Reply { return failureReply(outbox.Store{Path: file}.Stop(time.Now())) }

// OutboxResume lets the paused posts go out.
func OutboxResume(file string) *Reply {
	return failureReply(outbox.Store{Path: file}.Resume(time.Now()))
}

// OutboxRetry sends the jobs in idsJSON, an array of ids, again from this device.
func OutboxRetry(file, idsJSON, device string) *Reply {
	return withIDs(idsJSON, func(ids []string) error {
		return outbox.Store{Path: file}.Retry(ids, device, time.Now())
	})
}

// OutboxRemove takes the jobs in idsJSON out of the queue. One being sent stays, and one whose link is not saved.
func OutboxRemove(file, idsJSON string) *Reply {
	return withIDs(idsJSON, func(ids []string) error { return outbox.Store{Path: file}.Remove(ids, time.Now()) })
}

// OutboxRemoveSite takes a removed site's jobs out of the queue.
func OutboxRemoveSite(file, siteID string) *Reply {
	return failureReply(outbox.Store{Path: file}.RemoveSite(siteID, time.Now()))
}

// OutboxRecover settles what a quit of this device left as sending. Call it once, at launch, before OutboxNext.
func OutboxRecover(file, device string) *Reply {
	return failureReply(outbox.Store{Path: file}.Recover(device, time.Now()))
}

// OutboxUnsaved are the jobs this device changed and has not shared, as an array of wire.OutboxRecord.
func OutboxUnsaved(file string) *Reply {
	rs, err := outbox.Store{Path: file}.Unsaved()
	if err != nil {
		return failureReply(err)
	}
	out := []wire.OutboxRecord{}
	for _, r := range rs {
		out = append(out, wire.OutboxRecord{ID: r.ID, Rev: r.Rev, Payload: r.Payload})
	}
	return &Reply{Value: encode(out)}
}

// OutboxSaved says that the shared records accepted a job as it was at rev.
func OutboxSaved(file, id string, rev int) *Reply {
	return failureReply(outbox.Store{Path: file}.Saved(id, rev))
}

// OutboxMerge takes in payloadsJSON, an array of the payloads other devices shared.
func OutboxMerge(file, payloadsJSON string) *Reply {
	return withIDs(payloadsJSON, func(ps []string) error { return outbox.Store{Path: file}.Merge(ps, time.Now()) })
}

// OutboxYield gives up a job OutboxNext returned: its claim was refused, and payload is the record as it is.
func OutboxYield(file, payload string) *Reply {
	return failureReply(outbox.Store{Path: file}.Yield(payload, time.Now()))
}

// withIDs decodes an array of strings and passes it on.
func withIDs(listJSON string, f func([]string) error) *Reply {
	var list []string
	if err := json.Unmarshal([]byte(listJSON), &list); err != nil {
		return failureReply(repo.ErrInvalid)
	}
	return failureReply(f(list))
}

// OutboxReview is what a bulk send would do, as wire.OutboxReview. refsJSON is an array of the entries, each a collection
// and a path; "" takes every published entry, to catch up on dest. dest "" is every destination. It reads the entries and
// their pictures, fetching what this device does not have.
func OutboxReview(file, siteID, dir, branch, prefix, username, token, refsJSON, dest string) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	q, err := outbox.Store{Path: file}.Read()
	if err != nil {
		return failureReply(err)
	}
	queued := map[string]outbox.State{}
	for _, j := range q.Jobs {
		queued[j.ID] = j.State
	}
	refs, err := reviewRefs(st, refsJSON, dest)
	if err != nil {
		return failureReply(err)
	}
	out := wire.OutboxReview{Posts: []wire.OutboxReviewPost{}}
	now := time.Now()
	for _, e := range refs {
		c := e.Ref.Collection
		var dests []string
		for _, d := range destinations(st.sch, c) {
			if dest == "" || d.dest == dest {
				dests = append(dests, d.dest)
			}
		}
		if len(dests) == 0 {
			continue
		}
		if e.HasDraft {
			out.Drafts += len(dests)
			continue
		}
		cp, fields, err := entryFields(st.snap, st.sch, c, e.Ref.Path)
		if err != nil {
			return failureReply(err)
		}
		skips := schema.CrosspostSkips(fields)
		for _, d := range destinations(st.sch, c) {
			if dest != "" && d.dest != dest {
				continue
			}
			state := queued[outbox.ID(siteID, cp, d.dest)]
			switch {
			case content.LinkField(fields, d.key, "url") != "" || content.LinkField(fields, d.key, "uri") != "" || state == outbox.Posted:
				out.Posted++
				continue
			case state == outbox.Waiting || state == outbox.Sending || state == outbox.Unknown:
				out.Queued++
				continue
			case skips[d.dest]:
				out.Skipped++
				continue
			}
			ps, err := previewsOf(st.snap, st.sch, c, cp, fields, d.dest, now)
			if err != nil {
				return failureReply(err)
			}
			for _, p := range ps {
				if p.Limit > 0 && p.Count > p.Limit {
					out.TooLong++
					continue
				}
				out.Posts = append(out.Posts, wire.OutboxReviewPost{
					Collection: c, Path: cp, Title: e.Title, Dest: p.Dest, Account: d.account, Text: p.Text,
					Count: p.Count, Limit: p.Limit, Images: p.Images, Whole: p.Whole, Draft: p.Draft, Warnings: p.Warnings,
				})
			}
		}
	}
	return &Reply{Value: encode(out)}
}

// reviewRefs are the entries to review, oldest first: those named, or all the site has published in the collections that
// post to dest.
func reviewRefs(st readState, refsJSON, dest string) ([]content.Summary, error) {
	var named []content.Ref
	if refsJSON != "" {
		if err := json.Unmarshal([]byte(refsJSON), &named); err != nil {
			return nil, repo.ErrInvalid
		}
	}
	want := map[content.Ref]bool{}
	in := map[string]bool{}
	for _, r := range named {
		want[content.Ref{Collection: r.Collection, Path: r.Path}] = true
		in[r.Collection] = true
	}
	var out []content.Summary
	for _, c := range st.sch.Collections {
		if refsJSON != "" && !in[c.Name] {
			continue
		}
		if refsJSON == "" && !postsTo(st.sch, c.Name, dest) {
			continue
		}
		// Listing takes titles and dates only from files that are here: fetch what is listed, and list again.
		first, err := content.Entries(st.snap, c, 0)
		if err != nil {
			return nil, err
		}
		var paths []string
		for _, e := range first.Entries {
			if !e.DraftOnly {
				paths = append(paths, e.Ref.Path)
			}
		}
		if err := st.snap.Ensure(paths...); err != nil {
			return nil, err
		}
		list, err := content.Entries(st.snap, c, 0)
		if err != nil {
			return nil, err
		}
		for _, e := range list.Entries {
			if refsJSON != "" && !want[content.Ref{Collection: e.Ref.Collection, Path: e.Ref.Path}] {
				continue
			}
			if refsJSON == "" && e.DraftOnly {
				continue
			}
			out = append(out, e)
		}
	}
	// Each list is newest first; the posts go out oldest first, over all collections.
	slices.Reverse(out)
	slices.SortStableFunc(out, func(a, b content.Summary) int { return strings.Compare(a.Date, b.Date) })
	return out, nil
}

// destination is a service a collection posts to: the key an entry's link is under, and who it is posted as.
type destination struct{ dest, key, account string }

// destinations are the services a collection posts to, in the order the app shows them.
func destinations(sc schema.Schema, collection string) []destination {
	var out []destination
	on := func(post string) bool { return post != "" && post != schema.PostOff }
	if s := sc.Bluesky; s != nil && on(s.Collections[collection].Post) {
		out = append(out, destination{"bluesky", s.Key, s.DID})
	}
	if s := sc.Fediverse; s != nil && on(s.Collections[collection].Post) {
		out = append(out, destination{"fediverse", s.Key, fullAcct(s.Acct, s.Instance)})
	}
	if s := sc.Micropub; s != nil && on(s.Collections[collection].Post) {
		out = append(out, destination{"micropub", s.Key, s.Endpoint})
	}
	if s := sc.Devto; s != nil && on(s.Collections[collection].Post) {
		out = append(out, destination{"devto", s.Key, s.Account})
	}
	return out
}

func postsTo(sc schema.Schema, collection, dest string) bool {
	return slices.ContainsFunc(destinations(sc, collection), func(d destination) bool { return dest == "" || d.dest == dest })
}

func jobsWire(jobs []outbox.Job) []wire.OutboxJob {
	out := []wire.OutboxJob{}
	for _, j := range jobs {
		if j.State == outbox.Done || j.State == outbox.Removed {
			continue
		}
		url := j.Made.URL
		if url == "" {
			url = j.Made.URI
		}
		out = append(out, wire.OutboxJob{
			ID: j.ID, Site: j.Site, Collection: j.Collection, Path: j.Path, Title: j.Title, Dest: j.Dest, Account: j.Account,
			Text: j.Text, State: string(j.State), Code: j.Code, Reason: j.Reason, URL: url, Device: j.Device,
			Holder: j.Holder, LinkProblem: j.LinkProblem, At: j.At.UTC().Format(time.RFC3339),
		})
	}
	return out
}

func idsOf(jobs []outbox.Job) []string {
	out := make([]string, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, j.ID)
	}
	return out
}

// seconds rounds up, so that the shell does not ask a moment too early.
func seconds(d time.Duration) int { return int((d + time.Second - 1) / time.Second) }
