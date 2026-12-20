package reader

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/atproto"
)

type fakeResolver struct{ pds string }

func (r fakeResolver) ResolveHandle(_ context.Context, handle string) (atproto.Identity, error) {
	if handle != "jo.example" {
		return atproto.Identity{}, errors.New("no such handle")
	}
	return atproto.Identity{Handle: handle, DID: "did:plc:jo", PDS: r.pds}, nil
}

func (r fakeResolver) ResolveDID(_ context.Context, did string) (atproto.Identity, error) {
	return atproto.Identity{DID: did, PDS: r.pds + "/"}, nil
}

const joAuthor = `"author":{"did":"did:plc:jo","handle":"jo.example","displayName":"Jo","avatar":"https://cdn.example/jo.jpg"}`

const bskyFeedFixture = `{"feed":[
 {"post":{"uri":"at://did:plc:jo/app.bsky.feed.post/3kaaa",` + joAuthor + `,"record":{"text":"Héllo *world* see example.com\n- not a list\n\nEnd","createdAt":"2026-11-19T12:00:00Z",
   "facets":[{"index":{"byteStart":19,"byteEnd":30},"features":[{"$type":"app.bsky.richtext.facet#link","uri":"https://example.com/a_(b)"}]},
             {"index":{"byteStart":20,"byteEnd":999},"features":[{"$type":"app.bsky.richtext.facet#tag","tag":"x"}]}]},
   "embed":{"$type":"app.bsky.embed.images#view","images":[{"thumb":"https://cdn.example/t.jpg","fullsize":"https://cdn.example/f.jpg","alt":"A [big]\ncat"}]}}},
 {"post":{"uri":"at://did:plc:x/app.bsky.feed.post/3kbbb","author":{"handle":"x.example"},"record":{"text":"a repost"}},"reason":{"$type":"app.bsky.feed.defs#reasonRepost"}},
 {"post":{"uri":"at://did:plc:jo/app.bsky.feed.post/3kccc",` + joAuthor + `,"record":{"text":"","createdAt":"2026-11-18T12:00:00Z"},
   "embed":{"$type":"app.bsky.embed.video#view","thumbnail":"https://video.example/t.jpg","playlist":"https://video.example/p.m3u8"}}},
 {"post":{"uri":"at://did:plc:jo/app.bsky.feed.post/3kddd",` + joAuthor + `,"record":{"text":"Look","createdAt":"2026-11-17T12:00:00Z"},
   "embed":{"$type":"app.bsky.embed.recordWithMedia#view",
     "media":{"$type":"app.bsky.embed.external#view","external":{"uri":"https://news.example/1","title":"The news","description":"Today","thumb":"https://cdn.example/n.jpg"}},
     "record":{"record":{"$type":"app.bsky.embed.record#viewRecord","uri":"at://did:plc:ann/app.bsky.feed.post/3kq","author":{"did":"did:plc:ann","handle":"handle.invalid","displayName":"Ann"},"value":{"text":"One\nTwo"}}}}}}
]}`

// atServer is the AppView and an account's own server in one.
func atServer(t *testing.T) (*httptest.Server, *Fetcher) {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/xrpc/app.bsky.actor.getProfile", func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("actor") {
		case "jo.example", "jo.bsky.social":
			_, _ = fmt.Fprint(w, `{"did":"did:plc:jo","handle":"jo.example","displayName":"Jo"}`)
		case "shy.example":
			_, _ = fmt.Fprint(w, `{"did":"did:plc:shy","handle":"shy.example","labels":[{"val":"!no-unauthenticated"}]}`)
		default:
			http.Error(w, `{"error":"InvalidRequest"}`, http.StatusBadRequest)
		}
	})
	mux.HandleFunc("/xrpc/app.bsky.feed.getAuthorFeed", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("actor") == "did:plc:shy" {
			_, _ = fmt.Fprint(w, `{"feed":[{"post":{"uri":"at://did:plc:shy/app.bsky.feed.post/1","author":{"did":"did:plc:shy","labels":[{"val":"!no-unauthenticated"}]}}}]}`)
			return
		}
		_, _ = fmt.Fprint(w, bskyFeedFixture)
	})
	mux.HandleFunc("/xrpc/com.atproto.repo.getRecord", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("rkey") != "pub1" || r.URL.Query().Get("repo") != "did:plc:jo" {
			http.Error(w, `{"error":"RecordNotFound"}`, http.StatusBadRequest)
			return
		}
		_, _ = fmt.Fprint(w, `{"value":{"name":"Jo writes","url":"https://jo.example/","icon":{"ref":{"$link":"bafyicon"}}}}`)
	})
	mux.HandleFunc("/xrpc/com.atproto.repo.listRecords", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if q.Get("collection") != docCollection || q.Has("reverse") {
			http.Error(w, "reverse gives the oldest", http.StatusBadRequest)
			return
		}
		pub := `"site":"at://did:plc:jo/site.standard.publication/pub1"`
		_, _ = fmt.Fprint(w, `{"records":[
		 {"uri":"at://did:plc:jo/site.standard.document/1","value":{`+pub+`,"title":"Older","path":"/older","publishedAt":"2026-11-10T00:00:00Z","description":"Only this"}},
		 {"uri":"at://did:plc:jo/site.standard.document/2","value":{`+pub+`,"title":"Newer","path":"newer","publishedAt":"2026-11-18T00:00:00Z","textContent":"One *line*\n1. Two","coverImage":{"ref":{"$link":"bafycover"}}}},
		 {"uri":"at://did:plc:jo/site.standard.document/3","value":{"site":"https://else.example","title":"Elsewhere","path":"/x","publishedAt":"2026-11-17T00:00:00Z"}}]}`)
	})
	mux.HandleFunc("/pub", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprint(w, `<html><head><link rel="site.standard.publication" href="at://did:plc:jo/site.standard.publication/pub1"></head></html>`)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	return srv, &Fetcher{Client: srv.Client(), AppView: srv.URL, Resolver: fakeResolver{srv.URL}}
}

func TestBlueskyPosts(t *testing.T) {
	_, f := atServer(t)
	res, err := f.Fetch(context.Background(), NewSource(KindBluesky, "at://did:plc:jo", "Jo"), Validators{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 3 || res.Title != "Jo" || res.SiteURL != "https://bsky.app/profile/jo.example" || res.Icon != "https://cdn.example/jo.jpg" {
		t.Fatalf("result = %+v", res)
	}
	text, video, quote := res.Items[0], res.Items[1], res.Items[2]
	want := "Héllo \\*world\\* see [example.com](https://example.com/a_%28b%29)  \n\\- not a list\n\nEnd\n\n![A (big) cat](https://cdn.example/f.jpg)"
	if text.Content != want {
		t.Errorf("content =\n%q, want\n%q", text.Content, want)
	}
	if text.Title != "" || text.Image != "https://cdn.example/t.jpg" || text.URL != "https://bsky.app/profile/jo.example/post/3kaaa" ||
		text.Author != "Jo" || text.Published.IsZero() || !strings.HasPrefix(text.Summary, "Héllo *world*") {
		t.Errorf("post = %+v", text)
	}
	if video.Summary != "Video" || video.Enclosure != nil || !strings.Contains(video.Content, "[Watch the video on Bluesky](https://bsky.app/profile/jo.example/post/3kccc)") {
		t.Errorf("video = %+v", video)
	}
	want = "Look\n\n[![](https://cdn.example/n.jpg)](https://news.example/1)\n\n**[The news](https://news.example/1)**\n\nToday\n\n" +
		"> **[Ann](https://bsky.app/profile/did:plc:ann/post/3kq)**\n> \n> One  \n> Two"
	if quote.Content != want {
		t.Errorf("quote =\n%q, want\n%q", quote.Content, want)
	}
}

func TestStandardSiteDocuments(t *testing.T) {
	srv, f := atServer(t)
	res, err := f.Fetch(context.Background(), NewSource(KindStandard, "at://did:plc:jo/site.standard.publication/pub1", ""), Validators{})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Items) != 2 || res.Title != "Jo writes" || res.Icon != srv.URL+"/xrpc/com.atproto.sync.getBlob?cid=bafyicon&did=did%3Aplc%3Ajo" {
		t.Fatalf("result = %+v", res)
	}
	newer, older := res.Items[0], res.Items[1]
	if newer.Title != "Newer" || newer.URL != "https://jo.example/newer" || newer.Content != "One \\*line\\*\n\n1\\. Two" || !strings.Contains(newer.Image, "cid=bafycover") {
		t.Errorf("newer = %+v", newer)
	}
	if older.URL != "https://jo.example/older" || older.Content != "Only this" {
		t.Errorf("older = %+v", older)
	}
	// The whole account, with a document that is in no publication.
	res, err = f.Fetch(context.Background(), NewSource(KindStandard, "at://jo.example", ""), Validators{})
	if err != nil || len(res.Items) != 3 || res.Items[1].URL != "https://else.example/x" || res.Title != "jo.example" {
		t.Fatalf("account = %+v, %v", res, err)
	}
	if _, err = f.Fetch(context.Background(), NewSource(KindStandard, "at://did:plc:jo/site.standard.publication/gone", ""), Validators{}); err == nil {
		t.Error("a publication that is gone must say so")
	}
}

func TestDiscoverAtproto(t *testing.T) {
	srv, f := atServer(t)
	ctx := context.Background()
	for _, in := range []string{"@jo.example", "at://jo.example", "jo.bsky.social", "https://bsky.app/profile/jo.example/post/3k", "bsky.app/profile/jo.example"} {
		got, err := f.Discover(ctx, in)
		if err != nil || len(got) != 1 || got[0] != (Candidate{Kind: KindBluesky, URL: "at://did:plc:jo", Title: "Jo"}) {
			t.Errorf("%s = %+v, %v", in, got, err)
		}
	}
	for _, in := range []string{"at://jo.example/site.standard.publication/pub1", srv.URL + "/pub"} {
		got, err := f.Discover(ctx, in)
		if err != nil || len(got) != 1 || got[0] != (Candidate{Kind: KindStandard, URL: "at://did:plc:jo/site.standard.publication/pub1", Title: "Jo writes"}) {
			t.Errorf("%s = %+v, %v", in, got, err)
		}
	}
	for _, in := range []string{"@", "@nobody.example", "at://jo.example/site.standard.publication/gone"} {
		if _, err := f.Discover(ctx, in); !errors.Is(err, ErrNoFeed) {
			t.Errorf("%s: %v, want ErrNoFeed", in, err)
		}
	}
}

func TestAnAccountForSignedInPeopleIsLeftAlone(t *testing.T) {
	_, f := atServer(t)
	if _, err := f.Discover(context.Background(), "@shy.example"); !errors.Is(err, ErrSignedInOnly) {
		t.Errorf("discover: %v", err)
	}
	if _, err := f.Fetch(context.Background(), NewSource(KindBluesky, "at://did:plc:shy", ""), Validators{}); !errors.Is(err, ErrSignedInOnly) {
		t.Errorf("fetch: %v", err)
	}
}

func TestARefreshKeepsThePictureOfAnAccount(t *testing.T) {
	_, f := atServer(t)
	f.Icons = true
	st, s := NewStore(t.TempDir()), NewSource(KindBluesky, "at://did:plc:jo", "")
	for _, added := range []int{3, 0} {
		out := Refresh(context.Background(), st, f, []Source{s}, 1, time.Now())
		if out[0].Err != nil || out[0].Added != added {
			t.Fatalf("outcome = %+v, want %d added", out[0], added)
		}
	}
	if state, _ := st.State(s.ID); state.Icon != "https://cdn.example/jo.jpg" || state.Site != "https://bsky.app/profile/jo.example" {
		t.Errorf("state = %+v", state)
	}
}
