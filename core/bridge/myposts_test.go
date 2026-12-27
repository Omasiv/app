package bridge

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

// ownPosts serves one Bluesky account and one Mastodon account that each have an entry's post, and one more on Bluesky.
func ownPosts(t *testing.T, me string) (server string, verified *int) {
	t.Helper()
	sky := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/xrpc/app.bsky.feed.getPostThread" && r.Header.Get("Authorization") == "" {
			view := func(by, id string) string {
				return fmt.Sprintf(`{"uri":"at://%s/app.bsky.feed.post/%s","author":{"did":%q,"handle":"a.example"},"record":{"text":"Hi","createdAt":"2026-12-20T11:00:00Z"}}`, by, id, by)
			}
			_, _ = fmt.Fprintf(w, `{"thread":{"$type":"app.bsky.feed.defs#threadViewPost","post":%s,"replies":[{"$type":"app.bsky.feed.defs#threadViewPost","post":%s}]}}`, view(me, "two"), view(me, "own"))
			return
		}
		if r.URL.Path != "/xrpc/app.bsky.feed.getAuthorFeed" || r.Header.Get("Authorization") != "" || r.URL.Query().Get("actor") != me {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		row := func(id, text, at string, replies int) string {
			return fmt.Sprintf(`{"post":{"uri":"at://%s/app.bsky.feed.post/%s","author":{"did":%q,"handle":"me.example"},"record":{"text":%q,"createdAt":%q},"replyCount":%d,"likeCount":10}}`,
				me, id, me, text, at, replies)
		}
		_, _ = fmt.Fprintf(w, `{"cursor":"older","feed":[%s,%s]}`, row("one", "Hello", "2026-12-20T10:00:00.500Z", 2), row("two", "Just here", "2026-12-19T10:00:00.900Z", 5))
	}))
	t.Cleanup(sky.Close)
	prev := readerAppView
	readerAppView = sky.URL
	t.Cleanup(func() { readerAppView = prev })

	verified = new(int)
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/accounts/verify_credentials", func(w http.ResponseWriter, r *http.Request) {
		*verified++
		if r.Header.Get("Authorization") != "Bearer "+fediToken {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		_, _ = fmt.Fprint(w, `{"id":"77","acct":"sid"}`)
	})
	mux.HandleFunc("/api/v1/accounts/77/statuses", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("max_id") != "" {
			_, _ = fmt.Fprint(w, `[]`)
			return
		}
		_, _ = fmt.Fprint(w, `[{"id":"41","url":"https://social.test/@sid/41","created_at":"2026-12-20T10:01:00Z","account":{"acct":"sid"},"content":"<p>Hello</p>","visibility":"public","replies_count":1,"favourites_count":2}]`)
	})
	mux.HandleFunc("/api/v1/statuses/41/context", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `{"descendants":[{"id":"42","in_reply_to_id":"41","created_at":"2026-12-20T12:00:00Z","account":{"id":"77","acct":"sid"},"content":"<p>Mine</p>"}]}`)
	})
	fedi := httptest.NewTLSServer(mux)
	t.Cleanup(fedi.Close)
	before := newFediverseHTTP
	newFediverseHTTP = fedi.Client
	t.Cleanup(func() { newFediverseHTTP = before })
	return fedi.URL, verified
}

func TestMyPostsJoinsAnEntrysPosts(t *testing.T) {
	const me = "did:plc:bobobobobobobobobobobobo"
	server, verified := ownPosts(t, me)
	files := readFiles()
	files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte(bskyFile)}
	// Posting to the fediverse is off now, and what was posted is still the entry's.
	files[".omasiv/fediverse.yml"] = &fstest.MapFile{Data: []byte("acct: sid\ninstance: " + server + "\nurl: https://example.com/\ncollections:\n  posts:\n    post: \"off\"\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    visibility: public\n")}
	files[helloPath] = &fstest.MapFile{Data: []byte("---\ntitle: Hello\nbluesky:\n  uri: at://" + me +
		"/app.bsky.feed.post/one\n  cid: c\nfediverse:\n  url: https://social.test/@sid/41\n  id: \"41\"\n---\nHi\n")}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))

	var links []wire.MyPostsLink
	mustValue(t, MyPostsLinks(dir, "main", "omasiv", "", ""), &links)
	if len(links) != 2 || links[0].Path != helloPath || links[0].Title != "Hello" || links[0].Collection != "posts" {
		t.Fatalf("links = %+v", links)
	}
	// What was read is on the device now, and is found there without the network.
	var here []wire.MyPostsLink
	mustValue(t, MyPostsLinksHere(dir, "main", "omasiv"), &here)
	if encode(here) != encode(links) {
		t.Errorf("links on this device = %+v", here)
	}

	var sky, fedi wire.MyPostsPage
	mustValue(t, MyPostsPage("bluesky", me, "", "", ""), &sky)
	mustValue(t, MyPostsPage("fediverse", "@sid@social.test", server, fediToken, ""), &fedi)
	if len(sky.Posts) != 2 || sky.Next != "older" || sky.Read == "" || len(fedi.Posts) != 1 || fedi.Posts[0].Item.Ref != "41" {
		t.Fatalf("pages = %+v\n%+v", sky, fedi)
	}
	var end wire.MyPostsPage
	mustValue(t, MyPostsPage("fediverse", "@sid@social.test", server, fediToken, fedi.Next), &end)
	if end.Next != "" || end.Posts == nil || *verified != 1 {
		t.Errorf("last page = %+v, the account was asked for %d times", end, *verified)
	}

	file := filepath.Join(t.TempDir(), "myposts.json")
	q := wire.MyPostsQuery{Pages: []wire.MyPostsPage{sky, fedi, end}, Sites: []wire.MyPostsSite{{Site: "s", Links: links}}}
	var got wire.MyPostsList
	mustValue(t, MyPostsList(file, encode(q)), &got)
	// The second is the last that was read, and its time has a fraction that the row's has not.
	if len(got.Rows) != 2 || got.Until == "" || got.New != 0 {
		t.Fatalf("list = %+v", got)
	}
	if r := got.Rows[0]; r.Site != "s" || r.Path != helloPath || r.Replies != 3 || r.Likes != 12 || len(r.Posts) != 2 || r.Posts[0] != fedi.Posts[0].Item.ID {
		t.Errorf("the entry = %+v", r)
	}
	if r := got.Rows[1]; r.Site != "" || r.Posts[0] != "at://"+me+"/app.bsky.feed.post/two" {
		t.Errorf("the other = %+v", r)
	}

	q.Pages[0].Posts[1].Replies = 6
	mustValue(t, MyPostsList(file, encode(q)), &got)
	if got.New != 1 || got.Rows[1].New != 1 {
		t.Fatalf("after a reply = %+v", got)
	}
	for name, r := range map[string]*Reply{
		"bluesky":   MyPostsOwnReplies("bluesky", me, "", "", "at://"+me+"/app.bsky.feed.post/two", 1),
		"fediverse": MyPostsOwnReplies("fediverse", "@sid@social.test", server, fediToken, "41", 1),
	} {
		if r.Code != "" || r.Value != "1" {
			t.Errorf("own replies on %s = %q %q %s", name, r.Value, r.Code, r.Message)
		}
	}
	var untold []wire.MyPostsUntold
	mustValue(t, MyPostsUntold(file, encode(q)), &untold)
	if item := q.Pages[0].Posts[1].Item; len(untold) != 1 || untold[0].Row.New != 1 || untold[0].Posts[0] != (wire.MyPostsFresh{ID: item.ID, New: 1}) {
		t.Fatalf("untold = %+v", untold)
	} else if r := MyPostsTell(file, encode([]wire.MyPostsTold{{Network: "bluesky", Account: me, ID: item.ID, Published: item.Published, Read: sky.Read, Replies: 6}})); r.Code != "" {
		t.Fatal(r.Message)
	}
	mustValue(t, MyPostsUntold(file, encode(q)), &untold)
	mustValue(t, MyPostsList(file, encode(q)), &got)
	if untold == nil || len(untold) != 0 || got.New != 1 {
		t.Fatalf("after it was told of = %+v, %d new", untold, got.New)
	}
	p := q.Pages[0].Posts[1]
	if r := MyPostsSee(file, encode([]wire.MyPostsSeen{{Network: "bluesky", Account: me, ID: p.Item.Ref, Published: p.Item.Published, Replies: 6}})); r.Code != "" {
		t.Fatal(r.Message)
	}
	mustValue(t, MyPostsList(file, encode(q)), &got)
	if got.New != 0 {
		t.Errorf("after it was seen = %+v", got)
	}
	q.Pages[1].Posts[0].Replies = 4
	if r := MyPostsSee(file, encode([]wire.MyPostsSeen{{Network: "fediverse", Account: "@sid@social.test", Server: server + "/", ID: "41", Replies: 4}})); r.Code != "" {
		t.Fatal(r.Message)
	}
	mustValue(t, MyPostsList(file, encode(q)), &got)
	if got.New != 0 {
		t.Errorf("after the fediverse's was seen = %+v", got)
	}
	if r := MyPostsForget(file, "bluesky", me); r.Code != "" {
		t.Error(r.Message)
	}
}

func TestMyPostsPageSaysWhyItCanNotBeRead(t *testing.T) {
	server, _ := ownPosts(t, "did:plc:me")
	for name, c := range map[string]struct {
		r    *Reply
		want string
	}{
		"no token":        {MyPostsPage("fediverse", "@sid@social.test", server, "", ""), wire.CodeSignedOut},
		"a refused token": {MyPostsPage("fediverse", "@sid@social.test", server, "old", ""), wire.CodeSignedOut},
		"not a DID":       {MyPostsPage("bluesky", "me.example", "", "", ""), wire.CodeInvalid},
		"dev.to":          {MyPostsPage("devto", "sid", "", "k", ""), wire.CodeInvalid},
	} {
		if c.r.Code != c.want {
			t.Errorf("%s = %q (%s), want %q", name, c.r.Code, c.r.Message, c.want)
		}
	}
	for name, c := range map[string]struct {
		r    *Reply
		want string
	}{
		"own replies without a token": {MyPostsOwnReplies("fediverse", "@sid@social.test", server, "", "41", 1), wire.CodeSignedOut},
		"own replies on dev.to":       {MyPostsOwnReplies("devto", "sid", "", "k", "1", 1), wire.CodeInvalid},
		"a broken untold query":       {MyPostsUntold("", "{"), wire.CodeInvalid},
		"broken told replies":         {MyPostsTell("", "{"), wire.CodeInvalid},
	} {
		if c.r.Code != c.want {
			t.Errorf("%s = %q (%s), want %q", name, c.r.Code, c.r.Message, c.want)
		}
	}
	if r := MyPostsList("", "{"); r.Code != wire.CodeInvalid {
		t.Errorf("a broken query = %q", r.Code)
	}
}
