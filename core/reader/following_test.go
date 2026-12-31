package reader

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"testing"
	"time"
)

// answers gives each page in turn, and records what was asked.
func answers(asked *[]url.Values, pages ...string) Ask {
	return func(_ context.Context, q url.Values, out any) error {
		*asked = append(*asked, q)
		if len(*asked) > len(pages) {
			return errors.New("no more pages")
		}
		return json.Unmarshal([]byte(pages[len(*asked)-1]), out)
	}
}

func following(t *testing.T, kind Kind, address string, pages ...string) ([]ItemView, []url.Values) {
	t.Helper()
	st, s := NewStore(t.TempDir()), NewSource(kind, address, "Me")
	var asked []url.Values
	o := RefreshFollowing(context.Background(), st, &Fetcher{}, s, answers(&asked, pages...), time.Now())
	if o.Err != nil {
		t.Fatal(o.Err)
	}
	posts, _, err := Posts(st, []Source{s}, PostQuery{SourceID: s.ID})
	if err != nil {
		t.Fatal(err)
	}
	for i := range posts {
		if posts[i], err = Post(st, s.ID, posts[i].Item.ID); err != nil {
			t.Fatal(err)
		}
	}
	return posts, asked
}

func TestBlueskyFollowing(t *testing.T) {
	const ann = `"author":{"did":"did:plc:ann","handle":"ann.example","displayName":"Ann","labels":[{"val":"!no-unauthenticated"}]}`
	posts, asked := following(t, KindBlueskyFollowing, "at://did:plc:me", `{"cursor":"c1","feed":[
		{"post":{"uri":"at://did:plc:ann/app.bsky.feed.post/1",`+ann+`,"record":{"text":"Old but good","createdAt":"2026-01-01T00:00:00Z"}},
		 "reply":{"root":{}},
		 "reason":{"$type":"app.bsky.feed.defs#reasonRepost","by":{"handle":"bo.example","displayName":"Bo"},"indexedAt":"2026-12-20T12:00:00Z"}},
		{"post":{"uri":"at://did:plc:ann/app.bsky.feed.post/2",`+ann+`,"record":{"text":"A reply","createdAt":"2026-12-20T11:00:00Z"}},"reply":{"root":{}}},
		{"post":{"uri":"at://did:plc:ann/app.bsky.feed.post/3",`+ann+`,"record":{"text":"From the future","createdAt":"2030-01-01T00:00:00Z"},"indexedAt":"2026-12-20T10:00:00Z"}}]}`,
		`{"feed":[{"post":{"uri":"at://did:plc:ann/app.bsky.feed.post/1",`+ann+`,"record":{"text":"Old but good","createdAt":"2026-01-01T00:00:00Z"}}}]}`)
	if len(asked) != 2 || asked[0].Get("cursor") != "" || asked[1].Get("cursor") != "c1" {
		t.Errorf("asked %v", asked)
	}
	if len(posts) != 2 {
		t.Fatalf("%d posts, want the repost and Ann's own, once each and without the reply", len(posts))
	}
	if p := posts[0].Item; p.BoostedBy != "Bo" || p.Author != "Ann" || p.Ref != "at://did:plc:ann/app.bsky.feed.post/1" || p.Published.Month() != time.December {
		t.Errorf("repost = %+v", p)
	}
	if p := posts[1].Item; p.BoostedBy != "" || p.Published.Year() != 2026 {
		t.Errorf("own post = %+v, want the service's time", p)
	}
}

func TestFediverseFollowing(t *testing.T) {
	posts, asked := following(t, KindFediverseFollowing, "https://social.example/@me", `[
		{"id":"9","created_at":"2026-12-20T09:00:00Z","account":{"acct":"bo","display_name":"Bo"},"content":"",
		 "reblog":{"id":"1","uri":"https://far.example/1","url":"https://far.example/@ann/1","created_at":"2025-01-01T00:00:00Z","in_reply_to_id":"0",
		  "account":{"acct":"ann@far.example","display_name":""},"content":"<p>Hello <a href=\"https://a.example/x\">link</a></p>",
		  "media_attachments":[{"type":"image","url":"https://far.example/a.jpg","preview_url":"https://far.example/a-small.jpg","description":"A cat"}]}},
		{"id":"8","uri":"u8","url":"https://social.example/@bo/8","created_at":"2026-12-20T08:00:00Z","in_reply_to_id":"7","account":{"acct":"bo"},"content":"<p>reply</p>"},
		{"id":"7","uri":"u7","url":"https://social.example/@bo/7","created_at":"2026-12-20T07:00:00Z","account":{"acct":"bo"},"spoiler_text":"The ending","sensitive":true,
		 "content":"<p>They win</p>","media_attachments":[{"type":"image","url":"https://social.example/b.jpg","preview_url":"https://social.example/b-small.jpg"}]}]`, `[]`)
	if len(asked) != 2 || asked[1].Get("max_id") != "7" {
		t.Errorf("asked %v", asked)
	}
	if len(posts) != 2 {
		t.Fatalf("%d posts, want 2", len(posts))
	}
	p := posts[0].Item
	if p.BoostedBy != "Bo" || p.Author != "ann@far.example" || p.Ref != "1" || p.URL != "https://far.example/@ann/1" || p.Image != "https://far.example/a-small.jpg" ||
		!strings.Contains(p.Content, "[link](https://a.example/x)") || !strings.Contains(p.Content, "![A cat](https://far.example/a.jpg)") {
		t.Errorf("boost = %+v", p)
	}
	p = posts[1].Item
	if strings.Contains(p.Summary, "win") || !strings.Contains(p.Summary, "The ending") || p.Image != "" || !strings.Contains(p.Content, "They win") {
		t.Errorf("post with a warning = %+v, want only the warning in the list", p)
	}
}

// The next refresh stops at what the last one read, and one that fails leaves the posts.
func TestFollowingStopsAtTheLastRefresh(t *testing.T) {
	st, s := NewStore(t.TempDir()), NewSource(KindFediverseFollowing, "https://social.example/@me", "Me")
	var first, second []url.Values
	RefreshFollowing(context.Background(), st, &Fetcher{}, s, answers(&first, `[{"id":"1","uri":"u1","created_at":"2026-12-20T07:00:00Z"}]`, `[]`), time.Date(2026, 12, 20, 8, 0, 0, 0, time.UTC))
	o := RefreshFollowing(context.Background(), st, &Fetcher{}, s, answers(&second, `[{"id":"2","uri":"u2","created_at":"2026-12-20T09:00:00Z"},{"id":"1","uri":"u1","created_at":"2026-12-20T07:00:00Z"}]`), time.Date(2026, 12, 20, 10, 0, 0, 0, time.UTC))
	if o.Err != nil || o.Added != 1 || len(second) != 1 {
		t.Fatalf("second refresh: %+v after %d pages", o, len(second))
	}
	if o := RefreshFollowing(context.Background(), st, &Fetcher{}, s, answers(new([]url.Values)), time.Now()); o.Err == nil {
		t.Fatal("a failure was not said")
	}
	if items, err := ItemsOf(st, s.ID); err != nil || len(items) != 2 {
		t.Fatalf("%d posts stay, %v", len(items), err)
	}
}

func TestFollowingIsApartFromTheFeeds(t *testing.T) {
	st := NewStore(t.TempDir())
	me, blog := NewSource(KindBlueskyFollowing, "at://did:plc:me", "Me"), NewSource(KindFeed, "https://a.example/feed", "Blog")
	all := []Source{me, blog}
	for _, s := range all {
		if _, err := st.Merge(s.ID, []Item{{ID: "1", SourceID: s.ID, Title: "T", Published: time.Now()}}); err != nil {
			t.Fatal(err)
		}
	}
	if posts, _, err := Posts(st, all, PostQuery{}); err != nil || len(posts) != 1 || posts[0].Item.SourceID != blog.ID {
		t.Errorf("every post = %v, %v", posts, err)
	}
	if n, err := UnreadCounts(st, all); err != nil || n[me.ID] != 0 || n[blog.ID] != 1 {
		t.Errorf("unread = %v, %v", n, err)
	}
	if due, err := DueSources(all, st, time.Now()); err != nil || len(due) != 1 || due[0].ID != blog.ID {
		t.Errorf("due = %v, %v", due, err)
	}
	var b strings.Builder
	if err := WriteOPML(&b, "Feeds", all); err != nil {
		t.Fatal(err)
	}
	if back, err := ReadOPML(strings.NewReader(b.String())); err != nil || len(back) != 2 || back[0].ID != me.ID || back[0].Kind != me.Kind {
		t.Errorf("read back %v, %v", back, err)
	}
	for _, bad := range []string{"http://social.example/@me", "https://social.example/me", "https://u:p@social.example/@me", "https:///@me"} {
		if _, _, err := Subscribe(nil, KindFediverseFollowing, bad, "", ""); !errors.Is(err, ErrAddress) {
			t.Errorf("%s: %v, want ErrAddress", bad, err)
		}
	}
	if !IsFollowingOf(me, "did:plc:me") || IsFollowingOf(me, "did:plc:you") || IsFollowingOf(blog, "https://a.example") {
		t.Error("the wrong account was taken")
	}
}

func TestFollowingKeepsWhatTheNetworkSays(t *testing.T) {
	posts, _ := following(t, KindBlueskyFollowing, "at://did:plc:me", `{"feed":[
		{"post":{"uri":"at://did:plc:ann/app.bsky.feed.post/1","author":{"did":"did:plc:ann","handle":"ann.example"},"likeCount":38,"replyCount":4,"repostCount":2,
		 "viewer":{"like":"at://did:plc:me/app.bsky.feed.like/1","replyDisabled":true},"record":{"text":"One","createdAt":"2026-12-20T12:00:00Z"},
		 "embed":{"$type":"app.bsky.embed.images#view","images":[{"thumb":"https://cdn.example/a.jpg","aspectRatio":{"width":300,"height":200}},{"thumb":"https://cdn.example/b.jpg"}]}}},
		{"post":{"uri":"at://did:plc:me/app.bsky.feed.post/2","author":{"did":"did:plc:me","handle":"me.example"},"record":{"text":"Two","createdAt":"2026-12-20T11:00:00Z"}}}]}`)
	want := Social{Handle: "ann.example", Like: "at://did:plc:me/app.bsky.feed.like/1", Likes: 38, Replies: 4, Boosts: 2, Closed: true}
	if p := posts[0].Item; p.Social == nil || *p.Social != want || p.Image != "https://cdn.example/a.jpg" || p.ImageShape != 1.5 {
		t.Errorf("bluesky = %+v, %+v", p, p.Social)
	}
	if p := posts[1].Item; p.Social == nil || !p.Social.Mine {
		t.Errorf("own = %+v", p.Social)
	}

	posts, _ = following(t, KindFediverseFollowing, "https://social.example/@me", `[
		{"id":"9","uri":"https://far.example/9","created_at":"2026-12-20T09:00:00Z","account":{"acct":"ann@far.example"},"content":"<p>Hi</p>","visibility":"private",
		 "spoiler_text":"Ending","favourited":true,"favourites_count":3,"replies_count":1,"reblogs_count":5,
		 "media_attachments":[{"type":"image","url":"https://far.example/a.jpg","preview_url":"https://far.example/s.jpg","meta":{"original":{"width":100,"height":200}}}]},
		{"id":"8","uri":"https://social.example/8","created_at":"2026-12-20T08:00:00Z","account":{"acct":"me"},"content":"<p>Mine</p>",
		 "media_attachments":[{"type":"image","url":"https://social.example/a.jpg","preview_url":"https://social.example/s.jpg","meta":{"original":{"width":100,"height":200}}}]}]`, `[]`)
	want = Social{Handle: "ann@far.example", Mention: "@ann@far.example", Visibility: "private", Warning: "Ending", Like: "9", Likes: 3, Replies: 1, Boosts: 5}
	if p := posts[0].Item; p.Social == nil || *p.Social != want || p.Image != "" || p.ImageShape != 0 {
		t.Errorf("fediverse = %+v, %+v", p, p.Social)
	}
	if p := posts[1].Item; p.Social == nil || !p.Social.Mine || p.Social.Mention != "" || p.ImageShape != 0.5 {
		t.Errorf("own = %+v, %+v", p, p.Social)
	}
}

func TestAGIFIsAPicture(t *testing.T) {
	embed := func(external string) bskyMedia {
		return bskyEmbed(json.RawMessage(`{"$type":"app.bsky.embed.external#view","external":`+external+`}`), "", true)
	}
	for external, want := range map[string]string{
		`{"uri":"https://media.example/a.gif?hh=1","title":"https://media.example/a.gif","description":"Alt: A cat","thumb":"https://cdn.example/t.jpg"}`: "[![A cat](https://cdn.example/t.jpg)](https://media.example/a.gif?hh=1)",
		`{"uri":"https://media.example/a.gif","title":"https://media.example/a.gif","description":""}`:                                                    "[![GIF](https://media.example/a.gif)](https://media.example/a.gif)",
	} {
		if got := embed(external); len(got.parts) != 1 || got.parts[0] != want {
			t.Errorf("parts = %q, want %q", got.parts, want)
		}
	}
	if got := embed(`{"uri":"https://example.com/gif","title":"About GIFs","description":""}`); !strings.Contains(strings.Join(got.parts, ""), "About GIFs") {
		t.Errorf("a page = %q", got.parts)
	}
}
