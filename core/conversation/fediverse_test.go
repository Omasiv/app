package conversation

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Omasiv/app/core/fediverse"
	"github.com/Omasiv/app/core/posterr"
)

func status(id, to, acct, at, html, extra string) string {
	return fmt.Sprintf(`{"id":%q,"in_reply_to_id":%s,"uri":"https://m.test/%s","url":"https://m.test/%s","created_at":%q,"visibility":"public",
		"content":%q,"account":{"id":%q,"acct":%q}%s}`, id, map[bool]string{true: "null", false: `"` + to + `"`}[to == ""], id, id, at, html, "id-"+acct, acct, extra)
}

// masto is a server with the post "1", signed in as "sid". down answers a new reply with an error after it was made.
type masto struct {
	post, replies string
	down          bool
	noLikes       bool
	liked         string
	sent          map[string]any
	keys          []string
	uploads       int
}

func (m *masto) sign(t *testing.T) *Fediverse {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer tok" {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		switch r.Method + " " + r.URL.Path {
		case "GET /api/v2/instance":
			_, _ = fmt.Fprint(w, `{"configuration":{"statuses":{"max_characters":1000}}}`)
		case "GET /api/v1/accounts/verify_credentials":
			_, _ = fmt.Fprint(w, `{"id":"id-sid","acct":"sid"}`)
		case "GET /api/v1/statuses/1":
			_, _ = fmt.Fprint(w, m.post)
		case "GET /api/v1/statuses/1/context":
			_, _ = fmt.Fprintf(w, `{"ancestors":[],"descendants":[%s]}`, m.replies)
		case "POST /api/v1/statuses/1/favourite", "POST /api/v1/statuses/1/unfavourite":
			if m.noLikes {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			m.liked = r.URL.Path[strings.LastIndex(r.URL.Path, "/")+1:]
		case "POST /api/v2/media":
			m.uploads++
			_, _ = fmt.Fprintf(w, `{"id":"m%d","url":"https://m.test/m.png"}`, m.uploads)
		case "POST /api/v1/statuses":
			m.sent = map[string]any{}
			_ = json.NewDecoder(r.Body).Decode(&m.sent)
			m.keys = append(m.keys, r.Header.Get("Idempotency-Key"))
			text, _ := m.sent["status"].(string)
			made := status("9", "1", "sid", "2026-12-20T12:00:00Z", "<p>"+strings.ReplaceAll(text, "@ana@x.test", `<a href="https://x.test/@ana">@<span>ana</span></a>`)+"</p>", "")
			if m.down {
				m.replies = made
				w.WriteHeader(http.StatusBadGateway)
				return
			}
			_, _ = fmt.Fprint(w, made)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return &Fediverse{Provider: fediverse.NewMastodon(srv.URL, "tok", srv.Client())}
}

func TestFediverseThreadIsInReadingOrder(t *testing.T) {
	m := &masto{
		post: status("1", "", "sid", "2026-12-20T07:00:00Z", "<p>Post</p>", `,"favourites_count":4,"reblogs_count":1,"replies_count":2,"favourited":true`),
		replies: strings.Join([]string{
			status("2", "1", "ana@x.test", "2026-12-20T09:00:00Z", `<p>late<script>alert(1)</script></p>`, ""),
			status("3", "1", "bo@y.test", "2026-12-20T08:00:00Z", "<p>early</p>", `,"spoiler_text":"Ending"`),
			status("4", "2", "sid", "2026-12-20T10:00:00Z", "<p>thanks</p>", ""),
			status("5", "77", "ana@x.test", "2026-12-20T11:00:00Z", "<p>orphan</p>", ""),
		}, ","),
	}
	got, err := m.sign(t).Read(context.Background(), "1")
	if err != nil {
		t.Fatal(err)
	}
	if lines(got.Replies) != "-early|-late|--thanks|-unavailable|--orphan" {
		t.Fatalf("replies = %s", lines(got.Replies))
	}
	if p := got.Post; p.Likes != 4 || p.Boosts != 1 || p.Replies != 2 || p.Like == "" || !p.Mine || p.Mention != "" {
		t.Fatalf("post = %+v", p)
	}
	if r := got.Replies; r[0].Warning != "Ending" || r[1].Mention != "@ana@x.test" || r[1].Mine || !r[2].Mine || got.Limit != 1000 {
		t.Fatalf("thread = %+v", got)
	}
}

func TestFediverseReplyIsNeverMorePublicThanWhatItAnswers(t *testing.T) {
	for _, visibility := range []string{"public", "unlisted", "private", "direct"} {
		m := &masto{post: strings.Replace(status("1", "", "ana@x.test", "2026-12-20T07:00:00Z", "<p>Post</p>", `,"spoiler_text":"Ending"`),
			`"visibility":"public"`, `"visibility":"`+visibility+`"`, 1)}
		sent, err := m.sign(t).Reply(context.Background(), "1", Draft{Text: "@ana@x.test Yes", Key: "k"}, now)
		if err != nil || sent.Post.ID != "9" || !sent.Post.Mine {
			t.Fatalf("sent = %+v, %v", sent, err)
		}
		if m.sent["visibility"] != visibility || m.sent["in_reply_to_id"] != "1" || m.sent["spoiler_text"] != "Ending" {
			t.Errorf("%s: asked for %v", visibility, m.sent)
		}
	}
	m := &masto{post: strings.Replace(status("1", "", "ana", "2026-12-20T07:00:00Z", "x", ""), `"visibility":"public",`, "", 1)}
	if _, err := m.sign(t).Reply(context.Background(), "1", Draft{Text: "Yes", Key: "k"}, now); !errors.Is(err, ErrInvalid) || len(m.keys) != 0 {
		t.Errorf("not known who sees it: %v", err)
	}
}

func TestFediverseReplyWithNoAnswerIsFoundBeforeAnother(t *testing.T) {
	m := &masto{post: status("1", "", "ana@x.test", "2026-12-20T07:00:00Z", "<p>Post</p>", ""), down: true}
	f := m.sign(t)
	d := Draft{Text: "@ana@x.test Yes, I\nagree", Key: "k"}
	_, err := f.Reply(context.Background(), "1", d, now)
	var maybe *posterr.MaybeSent
	if !errors.As(err, &maybe) {
		t.Fatalf("no answer = %v, want MaybeSent", err)
	}
	m.down, d.Unanswered, d.Text = false, d.Text, "No"
	sent, err := f.Reply(context.Background(), "1", d, now)
	if err != nil || !sent.Earlier || !strings.Contains(sent.Post.Text, "agree") || len(m.keys) != 1 {
		t.Fatalf("sent = %+v, %v, keys %v", sent, err, m.keys)
	}
	// It was not made after all.
	m.replies = ""
	if sent, err = f.Reply(context.Background(), "1", d, now); err != nil || sent.Earlier || len(m.keys) != 2 || m.keys[0] == m.keys[1] {
		t.Fatalf("sent = %+v, %v, keys %v", sent, err, m.keys)
	}
	if _, err = f.Reply(context.Background(), "1", d, now); err != nil || m.keys[1] != m.keys[2] {
		t.Fatalf("the same text: %v, keys %v", err, m.keys)
	}
}

func TestFediverseLikes(t *testing.T) {
	m := &masto{post: status("1", "", "ana", "2026-12-20T07:00:00Z", "x", "")}
	f := m.sign(t)
	like, err := f.Like(context.Background(), "1", "", now)
	if err != nil || like == "" || m.liked != "favourite" {
		t.Fatalf("like = %q, %v, %s", like, err, m.liked)
	}
	if like, err = f.Like(context.Background(), "1", like, now); err != nil || like != "" || m.liked != "unfavourite" {
		t.Fatalf("taken back = %q, %v, %s", like, err, m.liked)
	}
	m.noLikes = true
	if _, err = f.Like(context.Background(), "1", "", now); !errors.Is(err, ErrLikes) {
		t.Fatalf("without the permission = %v", err)
	}
}

func TestFediverseSaysWhatIsMissing(t *testing.T) {
	ctx := context.Background()
	if _, err := (&Fediverse{}).Read(ctx, "1"); !errors.Is(err, ErrSignedOut) {
		t.Errorf("no account = %v", err)
	}
	f := (&masto{post: "{}"}).sign(t)
	if _, err := f.Read(ctx, "gone"); !errors.Is(err, ErrGone) {
		t.Errorf("deleted = %v", err)
	}
	if _, err := f.Read(ctx, ""); !errors.Is(err, ErrInvalid) {
		t.Errorf("no post = %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusUnauthorized) }))
	t.Cleanup(srv.Close)
	if _, err := (&Fediverse{Provider: fediverse.NewMastodon(srv.URL, "old", nil)}).Read(ctx, "1"); !errors.Is(err, ErrSignedOut) {
		t.Errorf("refused = %v", err)
	}
}

func TestFediverseReplyCarriesPictures(t *testing.T) {
	m := &masto{post: status("1", "", "ana@x.test", "2026-12-20T07:00:00Z", "<p>Post</p>", "")}
	f := m.sign(t)
	ctx := context.Background()
	d := Draft{Key: "k", Pictures: []Picture{{Data: png, About: " A cat "}, {Data: png}}}
	if _, err := f.Reply(ctx, "1", d, now); err != nil {
		t.Fatalf("pictures alone: %v", err)
	}
	if got := fmt.Sprint(m.sent["media_ids"]); got != "[m1 m2]" {
		t.Fatalf("media = %s", got)
	}
	if _, err := f.Reply(ctx, "1", d, now); err != nil || m.keys[0] != m.keys[1] {
		t.Fatalf("the same reply again: %v, keys %v", err, m.keys)
	}
	d.Pictures = d.Pictures[:1]
	if _, err := f.Reply(ctx, "1", d, now); err != nil || m.keys[2] == m.keys[1] {
		t.Fatalf("with other pictures: %v, keys %v", err, m.keys)
	}
	d.Pictures = []Picture{{Data: []byte("words")}}
	if _, err := f.Reply(ctx, "1", d, now); !errors.Is(err, ErrInvalid) || len(m.keys) != 3 {
		t.Fatalf("not a picture = %v", err)
	}
	if _, err := f.Reply(ctx, "1", Draft{Key: "k"}, now); !errors.Is(err, ErrInvalid) {
		t.Fatalf("nothing = %v", err)
	}
}
