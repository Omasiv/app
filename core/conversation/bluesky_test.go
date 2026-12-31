package conversation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/reader"
)

var (
	now    = time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	scopes = atproto.ScopesFor(atproto.CapabilityBlueskyPosting, atproto.CapabilityBlueskyReactions, atproto.CapabilityBlueskyThreads)
)

const (
	bo   = "did:plc:boboboboboboboboboboboboo"
	mine = "at://" + fakepds.DID + "/app.bsky.feed.post/mine"
)

func boPost(rkey string) string { return "at://" + bo + "/app.bsky.feed.post/" + rkey }

// view is a post as Bluesky shows it. extra is more JSON fields of it, each with a comma before.
func view(uri, text, at, extra string) string {
	did := strings.Split(strings.TrimPrefix(uri, "at://"), "/")[0]
	return fmt.Sprintf(`{"uri":%q,"cid":"cid-%s","author":{"did":%q,"handle":"%s.example"},"indexedAt":%q,"record":{"text":%q,"createdAt":%q}%s}`,
		uri, uri[strings.LastIndex(uri, "/")+1:], did, did[8:10], at, text, at, extra)
}

func thread(post string, replies ...string) string {
	return fmt.Sprintf(`{"$type":"app.bsky.feed.defs#threadViewPost","post":%s,"replies":[%s]}`, post, strings.Join(replies, ","))
}

func answer(thread string) string { return `{"thread":` + thread + `}` }

// signIn is an account on the fake with the granted permissions. The public service knows the same threads.
func signIn(t *testing.T, scope string) (*Bluesky, *fakepds.Server) {
	t.Helper()
	f := fakepds.New()
	f.Scope, f.Threads = scope, map[string]string{}
	c := atproto.New(atproto.Options{HTTP: &http.Client{Transport: f.Transport()}, LookupTXT: f.LookupTXT})
	ctx := context.Background()
	id, err := c.ResolveHandle(ctx, fakepds.Handle)
	if err != nil {
		t.Fatal(err)
	}
	p, address, err := c.Begin(ctx, id, fakepds.Redirect, scope)
	if err != nil {
		t.Fatal(err)
	}
	code, state, issuer, err := f.Approve(address)
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.Finish(ctx, p, atproto.Callback{Code: code, State: state, Issuer: issuer})
	if err != nil {
		t.Fatal(err)
	}
	return &Bluesky{Client: c, Session: &s, Public: func(_ context.Context, _ string, q url.Values, out any) error {
		got, ok := f.Threads[q.Get("uri")]
		if !ok {
			return &reader.StatusError{Code: http.StatusBadRequest}
		}
		return json.Unmarshal([]byte(got), out)
	}}, f
}

func lines(posts []Post) string {
	var out []string
	for _, p := range posts {
		out = append(out, strings.Repeat("-", p.Depth)+p.Text+p.Hidden)
	}
	return strings.Join(out, "|")
}

func TestBlueskyThreadIsInReadingOrder(t *testing.T) {
	b, f := signIn(t, scopes)
	f.Threads[mine] = answer(thread(view(mine, "Post", "2026-12-20T07:00:00Z", `,"likeCount":12,"repostCount":2,"replyCount":3`),
		thread(view(boPost("late"), "late", "2026-12-20T10:00:00Z", "")),
		`{"$type":"app.bsky.feed.defs#blockedPost","uri":"at://x","blocked":true}`,
		thread(view(boPost("early"), "early", "2026-12-20T08:00:00Z", `,"likeCount":1,"viewer":{"like":"at://`+fakepds.DID+`/app.bsky.feed.like/l1"}`),
			thread(view("at://"+fakepds.DID+"/app.bsky.feed.post/r", "thanks", "2026-12-20T11:00:00Z", "")))))
	got, err := b.Read(context.Background(), mine)
	if err != nil {
		t.Fatal(err)
	}
	if lines(got.Replies) != "-early|--thanks|-late" {
		t.Fatalf("replies = %s", lines(got.Replies))
	}
	if p := got.Post; p.Likes != 12 || p.Boosts != 2 || p.Replies != 3 || !p.Mine || p.ID != mine {
		t.Fatalf("post = %+v", p)
	}
	if got.Replies[0].Like == "" || got.Replies[0].Mine || !got.Replies[1].Mine {
		t.Fatalf("replies = %+v", got.Replies)
	}
	if got.SignIn || got.AllowLikes || got.Trimmed || got.Limit != 300 {
		t.Fatalf("thread = %+v", got)
	}
}

func TestBlueskyIsReadWithoutTheNewPermissionsAndWithoutASignIn(t *testing.T) {
	b, f := signIn(t, atproto.ScopesFor(atproto.CapabilityBlueskyPosting))
	private := view(boPost("p"), "secret", "2026-12-20T08:00:00Z", "")
	private = strings.Replace(private, `"handle"`, `"labels":[{"val":"!no-unauthenticated"}],"handle"`, 1)
	f.Threads[mine] = answer(thread(view(mine, "Post", "2026-12-20T07:00:00Z", ""),
		thread(private, thread(view(boPost("q"), "answer", "2026-12-20T09:00:00Z", "")))))
	got, err := b.Read(context.Background(), mine)
	if err != nil || got.SignIn || !got.AllowLikes {
		t.Fatalf("an old sign-in: %+v, %v", got, err)
	}
	if lines(got.Replies) != "-signedIn|--answer" || got.Replies[0].Name != "" {
		t.Fatalf("replies = %+v", got.Replies)
	}
	if _, err := b.Like(context.Background(), mine, "", now); !errors.Is(err, ErrLikes) {
		t.Fatalf("like = %v", err)
	}
	b.Session = nil
	if got, err = b.Read(context.Background(), mine); err != nil || !got.SignIn || got.AllowLikes || got.Post.Mine {
		t.Fatalf("without a sign-in: %+v, %v", got, err)
	}
	if _, err := b.Reply(context.Background(), mine, Draft{Text: "Hi", Key: "k"}, now); !errors.Is(err, ErrSignedOut) {
		t.Fatalf("reply = %v", err)
	}
}

func TestBlueskyRefusedAccountStillReads(t *testing.T) {
	b, f := signIn(t, scopes)
	f.Threads[mine] = answer(thread(view(mine, "Post", "2026-12-20T07:00:00Z", "")))
	f.ExpireToken()
	f.RevokeRefresh()
	if got, err := b.Read(context.Background(), mine); err != nil || !got.SignIn {
		t.Fatalf("read = %+v, %v", got, err)
	}
}

func TestBlueskyPostThatIsGone(t *testing.T) {
	b, f := signIn(t, scopes)
	f.Threads[boPost("blocked")] = `{"thread":{"$type":"app.bsky.feed.defs#blockedPost","uri":"x","blocked":true}}`
	for _, id := range []string{mine, boPost("blocked")} {
		if _, err := b.Read(context.Background(), id); !errors.Is(err, ErrGone) {
			t.Errorf("%s: %v, want ErrGone", id, err)
		}
	}
	if _, err := b.Read(context.Background(), "42"); !errors.Is(err, ErrInvalid) {
		t.Errorf("not an address: %v", err)
	}
}

func TestBlueskyLikeIsMadeOnceAndTakenBack(t *testing.T) {
	b, f := signIn(t, scopes)
	ctx := context.Background()
	f.Threads[boPost("p")] = answer(thread(view(boPost("p"), "Post", "2026-12-20T07:00:00Z", "")))
	like, err := b.Like(ctx, boPost("p"), "", now)
	if err != nil || like == "" {
		t.Fatalf("like = %q, %v", like, err)
	}
	if r := string(f.Record(like)); !strings.Contains(r, boPost("p")) || !strings.Contains(r, "cid-p") {
		t.Fatalf("record = %s", r)
	}
	// Another app liked it, which Bluesky now says.
	f.Threads[boPost("p")] = answer(thread(view(boPost("p"), "Post", "2026-12-20T07:00:00Z", `,"viewer":{"like":"`+like+`"}`)))
	if again, err := b.Like(ctx, boPost("p"), "", now); err != nil || again != like || f.Records() != 1 {
		t.Fatalf("again = %q, %v, %d records", again, err, f.Records())
	}
	if _, err := b.Like(ctx, boPost("p"), "at://"+bo+"/app.bsky.feed.like/x", now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("another account's like = %v", err)
	}
	if left, err := b.Like(ctx, boPost("p"), like, now); err != nil || left != "" || f.Records() != 0 {
		t.Fatalf("taken back = %q, %v, %d records", left, err, f.Records())
	}
}

func TestBlueskyReplyNamesTheThreadAndIsMadeOnce(t *testing.T) {
	b, f := signIn(t, scopes)
	ctx := context.Background()
	deep := strings.Replace(view(boPost("p"), "Answer", "2026-12-20T07:00:00Z", ""), `"record":{`,
		`"record":{"reply":{"root":{"uri":"`+mine+`","cid":"cid-mine"},"parent":{"uri":"`+mine+`","cid":"cid-mine"}},`, 1)
	f.Threads[boPost("p")] = answer(thread(deep))
	before := b.Session.RefreshToken
	f.ExpireToken()
	d := Draft{Text: "Thank you! https://example.com/x", Key: "3kabcdefghijk"}
	sent, err := b.Reply(ctx, boPost("p"), d, now)
	if err != nil {
		t.Fatal(err)
	}
	if b.Session.RefreshToken == before {
		t.Error("the renewed session is not kept")
	}
	if !sent.Post.Mine || !strings.Contains(sent.Post.Text, "Thank you!") || !strings.HasSuffix(sent.Post.URL, "/post/"+d.Key) {
		t.Fatalf("sent = %+v", sent)
	}
	var r struct {
		Reply struct{ Root, Parent bskyRef }
	}
	if err := json.Unmarshal(f.Record(sent.Post.ID), &r); err != nil || r.Reply.Root != (bskyRef{mine, "cid-mine"}) || r.Reply.Parent != (bskyRef{boPost("p"), "cid-p"}) {
		t.Fatalf("record = %+v, %v", r, err)
	}
	d.Text = "Thanks!"
	if _, err := b.Reply(ctx, boPost("p"), d, now); err != nil || f.Records() != 1 {
		t.Fatalf("a second try: %v, %d records", err, f.Records())
	}
	if _, err := b.Reply(ctx, boPost("p"), Draft{Text: strings.Repeat("a", 301), Key: "k"}, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("too long = %v", err)
	}
	f.Threads[boPost("p")] = answer(thread(view(boPost("p"), "x", "2026-12-20T07:00:00Z", `,"viewer":{"replyDisabled":true}`)))
	if _, err := b.Reply(ctx, boPost("p"), d, now); !errors.Is(err, ErrClosed) {
		t.Fatalf("closed = %v", err)
	}
}

func TestALongThreadIsTrimmed(t *testing.T) {
	top := &node{}
	for range maxReplies + 1 {
		top.children = append(top.children, &node{})
	}
	if got, trimmed := flatten(top); len(got) != maxReplies || !trimmed {
		t.Fatalf("%d replies, trimmed %v", len(got), trimmed)
	}
	top.children = top.children[:maxReplies]
	if got, trimmed := flatten(top); len(got) != maxReplies || trimmed {
		t.Fatalf("%d replies, trimmed %v", len(got), trimmed)
	}
}

var png = []byte("\x89PNG\r\n\x1a\n" + strings.Repeat("x", 64))

func TestBlueskyReplyCarriesPictures(t *testing.T) {
	b, f := signIn(t, scopes)
	ctx := context.Background()
	f.Threads[boPost("p")] = answer(thread(view(boPost("p"), "Post", "2026-12-20T07:00:00Z", "")))
	sent, err := b.Reply(ctx, boPost("p"), Draft{Key: "3kabcdefghijk", Pictures: []Picture{{Data: png, About: "A cat"}}}, now)
	if err != nil {
		t.Fatalf("a picture alone: %v", err)
	}
	if r := string(f.Record(sent.Post.ID)); !strings.Contains(r, "app.bsky.embed.images") || !strings.Contains(r, "bafkblob1") || !strings.Contains(r, "A cat") {
		t.Fatalf("record = %s", r)
	}
	// It is shown at once, before Bluesky lists it.
	if !strings.Contains(sent.Post.Text, "![A cat](https://cdn.bsky.app/img/feed_fullsize/plain/"+fakepds.DID+"/bafkblob1)") {
		t.Fatalf("text = %q", sent.Post.Text)
	}
	big := Draft{Key: "3kabcdefghijk", Pictures: []Picture{{Data: append(png, make([]byte, 1_000_000)...)}}}
	if _, err := b.Reply(ctx, boPost("p"), big, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("too large = %v", err)
	}
	if _, err := b.Reply(ctx, boPost("p"), Draft{Key: "3kabcdefghijk"}, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nothing = %v", err)
	}
}
