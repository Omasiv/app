package bridge

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/Omasiv/app/core/internal/fakepds"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/wire"
)

func TestConversationIsReadLikedAndAnswered(t *testing.T) {
	f := fakepds.New()
	f.Scope = blueskyScopes
	const post = "at://did:plc:bobobobobobobobobobobobo/app.bsky.feed.post/p"
	f.Threads = map[string]string{post: `{"thread":{"$type":"app.bsky.feed.defs#threadViewPost","post":{"uri":"` + post +
		`","cid":"c","author":{"did":"did:plc:bobobobobobobobobobobobo","handle":"bo.example"},"record":{"text":"Hi","createdAt":"2026-12-20T07:00:00Z"}}}}`}
	useFakePDS(t, f)
	_, in := signInBluesky(t, f)

	f.ExpireToken()
	var got wire.Conversation
	mustValue(t, ConversationRead("bluesky", in.Metadata, in.Credentials, post), &got)
	if got.Post.Text != "Hi" || got.Post.At != "2026-12-20T07:00:00Z" || got.Replies == nil || got.AllowLikes || got.SignIn {
		t.Fatalf("read = %+v", got)
	}
	if got.Secret == "" || got.Secret == in.Credentials {
		t.Fatal("the renewed session did not come back")
	}
	var liked wire.ConversationLiked
	mustValue(t, ConversationLike("bluesky", got.Account, got.Secret, post, ""), &liked)
	mustValue(t, ConversationLike("bluesky", liked.Account, liked.Secret, post, liked.Like), &liked)
	if liked.Like != "" || f.Records() != 0 {
		t.Fatalf("liked = %+v", liked)
	}
	key := ConversationKey().Value
	var sent wire.ConversationSent
	for range 2 {
		mustValue(t, ConversationReply("bluesky", liked.Account, liked.Secret, post, "Hello", key, "", "", ""), &sent)
	}
	if key == "" || !sent.Post.Mine || f.Records() != 1 {
		t.Fatalf("sent = %+v, %d records", sent, f.Records())
	}

	root := t.TempDir()
	file := filepath.Join(root, "a.png")
	if err := os.WriteFile(file, pngBytes(t), 0o600); err != nil {
		t.Fatal(err)
	}
	pictures := encode([]wire.ConversationPicture{{File: file, About: "A cat"}})
	mustValue(t, ConversationReply("bluesky", sent.Account, sent.Secret, post, "", ConversationKey().Value, "", root, pictures), &sent)
	if !strings.Contains(sent.Post.Text, "![A cat]") {
		t.Fatalf("a picture alone = %+v", sent.Post)
	}
	if r := ConversationReply("bluesky", sent.Account, sent.Secret, post, "", key, "", t.TempDir(), pictures); r.Code != wire.CodeInvalid {
		t.Fatalf("a file from elsewhere = %q", r.Code)
	}

	// A session that was renewed comes back with a code too.
	f.ExpireToken()
	r := ConversationRead("bluesky", sent.Account, sent.Secret, "at://"+fakepds.DID+"/app.bsky.feed.post/gone")
	if r.Code != wire.CodeNotFound || json.Unmarshal([]byte(r.Value), &got) != nil || got.Secret == sent.Secret || got.Secret == "" {
		t.Fatalf("gone = %q, %s", r.Code, r.Message)
	}
	for network, want := range map[string]string{"fediverse": wire.CodeSignedOut, "devto": wire.CodeInvalid} {
		if r := ConversationRead(network, "", "", "1"); r.Code != want {
			t.Errorf("%s = %q, want %q", network, r.Code, want)
		}
	}
}

func TestPreviewsNameThePostsAnEntryHas(t *testing.T) {
	files := readFiles()
	files[".omasiv/bluesky.yml"] = &fstest.MapFile{Data: []byte(bskyFile)}
	files[".omasiv/fediverse.yml"] = &fstest.MapFile{Data: []byte("acct: sid\ninstance: https://new.test\nurl: https://example.com/\ncollections:\n  posts:\n    post: explicit\n    url: /blog/{slug}/\n    template: \"{title} {url}\"\n    visibility: public\n")}
	files[helloPath] = &fstest.MapFile{Data: []byte("---\ntitle: Hello\nbluesky:\n  uri: at://" + fakepds.DID +
		"/app.bsky.feed.post/omasiv-1\n  cid: c\nfediverse:\n  url: https://old.test/@sid/41\n  id: \"41\"\n  instance: https://old.test\n---\nHi\n")}
	dir := cloneFor(t, readSite(t, testgit.New(t), files))
	var got []wire.CrossPostPreview
	mustValue(t, CrossPostPreviews(dir, "main", "omasiv", "", "", "", "posts", helloPath), &got)
	if len(got) != 2 {
		t.Fatalf("previews = %+v", got)
	}
	if b := got[0]; b.Posted != "https://bsky.app/profile/"+fakepds.DID+"/post/omasiv-1" || b.PostID != "at://"+fakepds.DID+"/app.bsky.feed.post/omasiv-1" {
		t.Errorf("bluesky = %+v", b)
	}
	if m := got[1]; m.PostID != "41" || m.PostElsewhere != "https://old.test" {
		t.Errorf("fediverse = %+v", m)
	}
}
