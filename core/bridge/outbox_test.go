package bridge

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/outbox"
	"github.com/Omasiv/app/core/site"
	"github.com/Omasiv/app/core/wire"
)

const otherPath = "content/posts/other.md"

// masto is a Mastodon-style server that keeps the posts it makes and lists them, as a real one does.
type masto struct {
	*httptest.Server
	mu    sync.Mutex
	posts []string
	// keys are the posts by their retry key: the same key again is answered with the same post.
	keys map[string]int
	// next is how posts are answered: "" as they should be, "drop" makes one and closes the connection, "limit"
	// refuses it as too soon, "refuse" refuses it.
	next string
}

func (m *masto) count() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.posts)
}

func newMasto(t *testing.T) *masto {
	t.Helper()
	m := &masto{keys: map[string]int{}}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v2/instance", func(w http.ResponseWriter, _ *http.Request) { _, _ = fmt.Fprint(w, `{}`) })
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer "+fediToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprint(w, `{"id":"1","acct":"sid"}`)
	})
	post := func(i int) map[string]string {
		return map[string]string{"id": fmt.Sprint(i + 1), "url": fmt.Sprintf("https://mastodon.test/@sid/%d", i+1), "content": m.posts[i]}
	}
	mux.HandleFunc("/api/v1/accounts/1/statuses", func(w http.ResponseWriter, _ *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		out := []map[string]string{}
		for i := range m.posts {
			out = append(out, post(i))
		}
		_ = json.NewEncoder(w).Encode(out)
	})
	mux.HandleFunc("/api/v1/statuses", func(w http.ResponseWriter, r *http.Request) {
		m.mu.Lock()
		defer m.mu.Unlock()
		switch m.next {
		case "limit":
			w.Header().Set("Retry-After", "120")
			w.WriteHeader(http.StatusTooManyRequests)
			return
		case "refuse":
			w.WriteHeader(http.StatusUnprocessableEntity)
			return
		}
		b, _ := io.ReadAll(r.Body)
		var in struct {
			Status string `json:"status"`
		}
		_ = json.Unmarshal(b, &in)
		html := in.Status
		for _, word := range strings.Fields(in.Status) {
			if strings.HasPrefix(word, "https://") {
				html = strings.ReplaceAll(html, word, `<a href="`+word+`" rel="nofollow">link</a>`)
			}
		}
		key := r.Header.Get("Idempotency-Key")
		i, made := m.keys[key]
		if !made {
			i = len(m.posts)
			m.keys[key] = i
			m.posts = append(m.posts, "<p>"+html+"</p>")
		}
		if m.next == "drop" {
			c, _, err := w.(http.Hijacker).Hijack()
			if err == nil {
				_ = c.Close()
			}
			return
		}
		_ = json.NewEncoder(w).Encode(post(i))
	})
	m.Server = httptest.NewTLSServer(mux)
	t.Cleanup(m.Close)
	prev := newFediverseHTTP
	newFediverseHTTP = func() *http.Client { return m.Client() }
	t.Cleanup(func() { newFediverseHTTP = prev })
	return m
}

// queue is a device's queue over one site.
type queue struct {
	t         *testing.T
	file, dir string
	secrets   map[string][2]string // by destination: the address and the secret
	device    string
}

func (q *queue) store() outbox.Store { return outbox.Store{Path: q.file} }

func (q *queue) add(path, dest, text string) string {
	q.t.Helper()
	return q.addEmbed(path, dest, text, "")
}

func (q *queue) addEmbed(path, dest, text, embed string) string {
	q.t.Helper()
	items := encode([]wire.OutboxItem{{Site: "s", Collection: "posts", Path: path, Title: path, Dest: dest, Account: "me", Text: text, Embed: embed}})
	if r := OutboxAdd(q.file, items, false, q.device); r.Code != "" || r.Value != "1" {
		q.t.Fatalf("add: %+v", r)
	}
	return outbox.ID("s", path, dest)
}

// send takes what is due after an hour, so that no pace holds it, and sends it.
func (q *queue) send() (wire.OutboxSent, wire.OutboxJob) {
	q.t.Helper()
	here := outbox.Here{Device: q.device, Sites: []string{"s"}}
	for d := range q.secrets {
		here.Accounts = append(here.Accounts, outbox.Account(d, "me"))
	}
	due, err := q.store().Next(here, time.Now().Add(time.Hour))
	if err != nil || due.Job == nil {
		q.t.Fatalf("next = %+v, %v", due, err)
	}
	s := q.secrets[due.Job.Dest]
	var out wire.OutboxSent
	mustValue(q.t, OutboxSend(q.file, due.Job.ID, q.dir, "main", "omasiv", "", "", s[0], s[1]), &out)
	if len(out.Jobs) == 0 {
		return out, wire.OutboxJob{}
	}
	return out, out.Jobs[0]
}

func (q *queue) links() wire.OutboxLinked {
	q.t.Helper()
	s := q.secrets["bluesky"]
	var out wire.OutboxLinked
	mustValue(q.t, OutboxSaveLinks(q.file, "s", q.dir, "main", "omasiv", "", "", s[0], s[1], writeName, writeEmail), &out)
	return out
}

func (q *queue) jobs() []wire.OutboxJob {
	q.t.Helper()
	var o wire.Outbox
	mustValue(q.t, OutboxRead(q.file), &o)
	return o.Jobs
}

func newQueue(t *testing.T, dir string, secrets map[string][2]string) *queue {
	t.Helper()
	return &queue{t: t, file: filepath.Join(t.TempDir(), "outbox.json"), dir: dir, secrets: secrets, device: "mac"}
}

// mastoSite is the test blog that posts to m, and to dev.to too, and a queue for it. url is its repository.
func mastoSite(t *testing.T, m *masto) (q *queue, url string) {
	t.Helper()
	files := readFiles()
	files[".omasiv/fediverse.yml"] = &fstest.MapFile{Data: []byte(
		"acct: sid\ninstance: " + m.URL + "\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    visibility: public\n")}
	files[".omasiv/devto.yml"] = &fstest.MapFile{Data: []byte(
		"account: sid\nurl: https://example.com\nkey: devto\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    publish: true\n")}
	url = readSite(t, testgit.New(t), files)
	return newQueue(t, cloneFor(t, url), map[string][2]string{"fediverse": {m.URL, fediToken}, "devto": {"", devtoKey}}), url
}

const helloText = "Hello https://example.com/blog/hello/"

func TestOutboxSavesTheLinksOfAnEntryTogetherAndLeavesTheRest(t *testing.T) {
	m := newMasto(t)
	_, articles := devtoServer(t)
	q, _ := mastoSite(t, m)
	before := string(publishedBytes(t, q.dir, helloPath))
	q.add(helloPath, "fediverse", helloText)
	q.add(helloPath, "devto", "Hello")
	q.send()
	if string(publishedBytes(t, q.dir, helloPath)) != before {
		t.Fatal("a link was saved with its post")
	}
	if _, j := q.send(); j.State != "posted" || j.URL != "https://dev.to/sid/hello-1" {
		t.Fatalf("job = %+v", j)
	}
	rev, _, err := mustSite(t, q.dir).Published()
	if err != nil {
		t.Fatal(err)
	}
	if l := q.links(); l.Saved != 2 || l.Held != 0 {
		t.Fatalf("links = %+v", l)
	}
	h, _, err := mustSite(t, q.dir).History(helloPath, 10)
	if err != nil || len(h) != 2 {
		t.Fatalf("the entry has %d commits after %s, want one more: %v", len(h), rev, err)
	}
	after := string(publishedBytes(t, q.dir, helloPath))
	head, body, _ := strings.Cut(strings.TrimPrefix(before, "---\n"), "---\n")
	if !strings.HasPrefix(after, "---\n"+head) || !strings.HasSuffix(after, "---\n"+body) ||
		!strings.Contains(after, "https://mastodon.test/@sid/1") || !strings.Contains(after, "id: 1") {
		t.Fatalf("after = %s", after)
	}
	if len(q.jobs()) != 0 || m.count() != 1 || articles.Load() != 1 {
		t.Fatalf("jobs %v, posts %d, articles %d", q.jobs(), m.count(), articles.Load())
	}
	// The services' own code finds the links: nothing is offered again.
	var r wire.OutboxReview
	mustValue(t, OutboxReview(q.file, "s", q.dir, "main", "omasiv", "", "", "", ""), &r)
	if r.Posted != 2 || len(r.Posts) != 2 {
		t.Fatalf("review = %+v", r)
	}
}

func TestOutboxFindsAPostThatWasMadeWithNoAnswer(t *testing.T) {
	m := newMasto(t)
	q, _ := mastoSite(t, m)
	q.add(helloPath, "fediverse", helloText)
	m.next = "drop"
	if _, j := q.send(); j.State != "waiting" || m.count() != 1 {
		t.Fatalf("job = %+v, posts %d", j, m.count())
	}
	m.next, m.keys = "", map[string]int{} // a server keeps the keys only for a while
	out, j := q.send()
	if !out.Found || j.State != "posted" || j.URL != "https://mastodon.test/@sid/1" || m.count() != 1 {
		t.Fatalf("job = %+v, posts %d", j, m.count())
	}
}

func TestOutboxAsksWhenAPostWithNoAddressMayBeOut(t *testing.T) {
	m := newMasto(t)
	q, _ := mastoSite(t, m)
	id := q.add(helloPath, "fediverse", "Hello, no link")
	m.next = "drop"
	q.send()
	m.next, m.keys = "", map[string]int{}
	if _, j := q.send(); j.State != "unknown" || m.count() != 1 {
		t.Fatalf("job = %+v, posts %d", j, m.count())
	}
	if r := OutboxRetry(q.file, encode([]string{id}), "mac"); r.Code != "" {
		t.Fatal(r.Message)
	}
	if _, j := q.send(); j.State != "posted" || m.count() != 2 {
		t.Fatalf("after the user's yes = %+v, posts %d", j, m.count())
	}
}

func TestOutboxDoesNotSendAMicropubPostAgainAfterAQuit(t *testing.T) {
	ts, posts := mpEndpoint(t)
	q := newQueue(t, mpSite(t, ts.URL), map[string][2]string{"micropub": {ts.URL, mpToken}})
	q.add(helloPath, "micropub", "Hello")
	mustValue(t, OutboxNext(q.file, "mac", `["micropub|me"]`, `["s"]`), &wire.OutboxDue{})
	if r := OutboxRecover(q.file, "mac"); r.Code != "" {
		t.Fatal(r.Message)
	}
	if _, j := q.send(); j.State != "unknown" || posts.Load() != 0 {
		t.Fatalf("job = %+v, posts %d", j, posts.Load())
	}
}

func TestOutboxSeesALinkAnotherDeviceSaved(t *testing.T) {
	m := newMasto(t)
	q, url := mastoSite(t, m)
	other := newQueue(t, cloneFor(t, url), q.secrets)
	q.add(helloPath, "fediverse", "no address in it")
	other.add(helloPath, "fediverse", "no address in it")
	other.send()
	other.links()
	// This device has not synced since, and shares no queue.
	if _, j := q.send(); j.ID != "" || m.count() != 1 || len(q.jobs()) != 0 {
		t.Fatalf("job = %+v, posts %d", j, m.count())
	}
}

func TestOutboxSavesLinksOnABranchThatMoved(t *testing.T) {
	m := newMasto(t)
	q, url := mastoSite(t, m)
	q.add(helloPath, "fediverse", helloText)
	q.send()
	other := cloneFor(t, url)
	if r := CrossPostMark(other, "main", "omasiv", "", "", "posts", otherPath, "fediverse", "skip", writeName, writeEmail); r.Code != "" {
		t.Fatalf("mark: %+v", r)
	}
	if l := q.links(); l.Saved != 1 || m.count() != 1 {
		t.Fatalf("links = %+v", l)
	}
	if !strings.Contains(string(publishedBytes(t, q.dir, helloPath)), "mastodon.test") ||
		!strings.Contains(string(publishedBytes(t, q.dir, otherPath)), "crosspost") {
		t.Fatal("a change was lost")
	}
}

func TestOutboxHoldsALinkWhileTheEntryHasADraft(t *testing.T) {
	m := newMasto(t)
	q, _ := mastoSite(t, m)
	q.add(helloPath, "fediverse", helloText)
	q.send()
	draftOf(t, q.dir, helloPath)
	if l := q.links(); l.Saved != 0 || l.Held != 1 {
		t.Fatalf("links = %+v", l)
	}
	if js := q.jobs(); len(js) != 1 || js[0].State != "posted" || js[0].LinkProblem == "" {
		t.Fatalf("jobs = %+v", js)
	}
	if l := q.links(); l.Held != 0 {
		t.Fatal("tried again by itself")
	}
	if r := OutboxReleaseLinks(q.file, "s"); r.Code != "" {
		t.Fatal(r.Message)
	}
	if l := q.links(); l.Held != 1 {
		t.Fatal("not tried again after a release")
	}
}

func TestOutboxSaysWhyAPostDidNotGoOut(t *testing.T) {
	for _, c := range []struct {
		name        string
		set         func(t *testing.T, m *masto, q *queue)
		state, code string
	}{
		{"refused", func(_ *testing.T, m *masto, _ *queue) { m.next = "refuse" }, "failed", ""},
		{"too soon", func(_ *testing.T, m *masto, _ *queue) { m.next = "limit" }, "waiting", ""},
		{"no connection", func(_ *testing.T, m *masto, _ *queue) { m.Close() }, "waiting", ""},
		{"a refused token", func(_ *testing.T, m *masto, q *queue) { q.secrets["fediverse"] = [2]string{m.URL, "old"} }, "signedOut", "signedOut"},
		{"a draft", func(t *testing.T, _ *masto, q *queue) { draftOf(t, q.dir, helloPath) }, "leftOut", "draftPending"},
		{"skipped", func(t *testing.T, _ *masto, q *queue) {
			if r := CrossPostMark(q.dir, "main", "omasiv", "", "", "posts", helloPath, "fediverse", "skip", writeName, writeEmail); r.Code != "" {
				t.Fatal(r.Message)
			}
		}, "leftOut", "skipped"},
	} {
		t.Run(c.name, func(t *testing.T) {
			m := newMasto(t)
			q, _ := mastoSite(t, m)
			q.add(helloPath, "fediverse", helloText)
			c.set(t, m, q)
			if _, j := q.send(); j.State != c.state || j.Code != c.code || m.count() != 0 {
				t.Fatalf("job = %+v, posts %d", j, m.count())
			}
		})
	}
}

func TestOutboxPostsToBlueskyAndRecordsTheReference(t *testing.T) {
	dir, f, meta, creds := bskySite(t)
	f.ExpireToken() // the post refreshes it, and the shell must get the new one
	q := newQueue(t, dir, map[string][2]string{"bluesky": {meta, creds}})
	q.add(helloPath, "bluesky", helloText)
	out, j := q.send()
	if j.State != "posted" || !strings.HasPrefix(j.URL, "at://") || out.Credentials == "" || out.Credentials == creds || f.Records() != 1 {
		t.Fatalf("sent = %+v", out)
	}
	if l := q.links(); l.Saved != 1 || len(l.Records) != 0 {
		t.Fatalf("links = %+v", l)
	}
	if !strings.Contains(string(publishedBytes(t, dir, helloPath)), j.URL) {
		t.Fatal("not linked")
	}
}

func TestOutboxReviewLeavesOutWhatIsNotToBeSent(t *testing.T) {
	m := newMasto(t)
	q, _ := mastoSite(t, m)
	review := func(refs, dest string) wire.OutboxReview {
		t.Helper()
		var r wire.OutboxReview
		mustValue(t, OutboxReview(q.file, "s", q.dir, "main", "omasiv", "", "", refs, dest), &r)
		return r
	}
	r := review("", "fediverse")
	if len(r.Posts) != 2 || r.Posts[0].Path != otherPath || r.Posts[1].Title != "Hello" || r.Posts[1].Text != helloText || r.Posts[1].Account != "sid@"+strings.TrimPrefix(m.URL, "https://") {
		t.Fatalf("all, oldest first = %+v", r)
	}
	if r := review(`[{"collection":"posts","path":"`+helloPath+`"}]`, ""); len(r.Posts) != 2 || r.Posts[0].Dest != "fediverse" || r.Posts[1].Dest != "devto" {
		t.Fatalf("one entry = %+v", r)
	}
	q.add(helloPath, "fediverse", helloText)
	if r := review("", "fediverse"); len(r.Posts) != 1 || r.Queued != 1 {
		t.Fatalf("one queued = %+v", r)
	}
	draftOf(t, q.dir, otherPath)
	if r := review("", "fediverse"); len(r.Posts) != 0 || r.Drafts != 1 {
		t.Fatalf("one draft = %+v", r)
	}
}

func mustSite(t *testing.T, dir string) *site.Site {
	t.Helper()
	s, err := openRead(dir, "main", "omasiv", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// draftOf gives an entry unpublished changes.
func draftOf(t *testing.T, dir, path string) {
	t.Helper()
	var e wire.Entry
	mustValue(t, Entry(dir, "main", "omasiv", "", "", "posts", path), &e)
	if r := SaveEntry(dir, "main", "omasiv", "", "", "posts", path, e.Base, "{}", "", "Changed.\n", true, writeName, writeEmail); r.Code != "" {
		t.Fatalf("save: %s (%s)", r.Code, r.Message)
	}
}

func TestOutboxPutBackWaitsAgainWithoutADoubt(t *testing.T) {
	m := newMasto(t)
	q, _ := mastoSite(t, m)
	id := q.add(helloPath, "fediverse", "Hello, no link")
	mustValue(t, OutboxNext(q.file, "mac", `["fediverse|me"]`, `["s"]`), &wire.OutboxDue{})
	if r := OutboxPutBack(q.file, id); r.Code != "" {
		t.Fatal(r.Message)
	}
	// A job in doubt with no address in its text would be unknown now.
	if _, j := q.send(); j.State != "posted" || m.count() != 1 {
		t.Fatalf("job = %+v, posts %d", j, m.count())
	}
}

// Without a choice a post takes what the collection says, a card, and one without text its pictures, with the link in the
// text (ADR 0030). The user can choose the other for a post (ADR 0287).
func TestOutboxTakesACardOrPictures(t *testing.T) {
	const images, external = "app.bsky.embed.images", "app.bsky.embed.external"
	link := "https://example.com/blog/hello/"
	for name, c := range map[string]struct{ text, embed, want, sent string }{
		"no text":  {"", "", images, link},
		"text":     {"Hi", "", external, "Hi"},
		"pictures": {"Hi", "pictures", images, `Hi\n\n` + link},
		"card":     {"Hi", "card", external, "Hi"},
	} {
		t.Run(name, func(t *testing.T) {
			meta, creds, f := signInFake(t)
			useFakePDS(t, f)
			files := readFiles()
			files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte(bskyFile)}
			files[helloPath] = &fstest.MapFile{Data: []byte("---\ntitle: Hello\n---\n![A view](/view.png)\n")}
			files["public/view.png"] = &fstest.MapFile{Data: []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 64))}
			q := newQueue(t, cloneFor(t, readSite(t, testgit.New(t), files)), map[string][2]string{"bluesky": {meta, creds}})
			q.addEmbed(helloPath, "bluesky", c.text, c.embed)
			_, j := q.send()
			if j.State != "posted" {
				t.Fatalf("job = %+v", j)
			}
			sess, err := restoreAccount(meta, creds)
			if err != nil {
				t.Fatal(err)
			}
			_, _, rkey, err := atproto.ParseRecordURI(j.URL)
			if err != nil {
				t.Fatal(err)
			}
			rec, _, err := newATProto().GetRecord(context.Background(), *sess, fakepds.DID, "app.bsky.feed.post", rkey)
			if err != nil {
				t.Fatal(err)
			}
			if v := string(rec.Value); !strings.Contains(v, c.want) || !strings.Contains(v, `"text":"`+c.sent+`"`) {
				t.Fatalf("post = %s", v)
			}
		})
	}
}
