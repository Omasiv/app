package reader

import (
	"reflect"
	"testing"
	"time"
)

func TestEnclosureInferenceEdges(t *testing.T) {
	for _, tc := range []struct{ name, url, mime, want string }{
		{"missing type", "https://show.test/a.mp3?token=x", "", "audio/mpeg"},
		{"generic type", "https://show.test/a.M4A?download=1", "application/octet-stream", "audio/mp4"},
		{"explicit type", "https://show.test/download", " Audio/OGG; codecs=opus ", "audio/ogg"},
		{"unplayable", "https://show.test/a.pdf", "application/pdf", ""},
		{"empty URL", "", "audio/mpeg", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := enclosureOf(tc.url, tc.mime, "-5", "1:30", " cover ")
			if tc.want == "" {
				if got != nil {
					t.Fatalf("got %+v", got)
				}
				return
			}
			if got == nil || got.Type != tc.want || got.Bytes != 0 || got.Seconds != 90 ||
				got.Image != "cover" {
				t.Fatalf("got %+v", got)
			}
		})
	}
}

func TestDurationEdges(t *testing.T) {
	for _, tc := range []struct {
		input string
		want  int
	}{{"90", 90}, {"1:30", 90}, {"01:02:03", 3723}, {" 12.9 ", 12}, {"junk", 0}, {"-5", 0}, {"1:x", 0}, {"", 0}} {
		t.Run(tc.input, func(t *testing.T) {
			if got := parseDuration(tc.input); got != tc.want {
				t.Fatalf("got %d, want %d", got, tc.want)
			}
		})
	}
}

func TestNewestStableAndNonMutating(t *testing.T) {
	items := []Item{
		{ID: "old", Published: time.Unix(1, 0)},
		{ID: "new-a", Published: time.Unix(3, 0)},
		{ID: "new-b", Published: time.Unix(3, 0)},
		{ID: "middle", Published: time.Unix(2, 0)},
	}
	before := append([]Item(nil), items...)
	got := Newest(items, 2)
	if len(got) != 2 || got[0].ID != "new-a" || got[1].ID != "new-b" {
		t.Fatalf("got %+v", got)
	}
	if !reflect.DeepEqual(items, before) {
		t.Fatal("input order mutated")
	}
	if len(Newest(items, 100)) != 4 {
		t.Fatal("discarded posts below limit")
	}
	many := make([]Item, FirstPosts+5)
	if len(Newest(many, 0)) != FirstPosts || len(Newest(many, -1)) != FirstPosts {
		t.Fatal("default limit not applied")
	}
}

func TestStripLinkMetadataEdges(t *testing.T) {
	for _, tc := range []struct{ name, comments, content, want string }{
		{"self text", "https://tildes.net/a", "A real self post\n\nComments URL: https://tildes.net/a", "A real self post"},
		{"no counts", "https://tildes.net/a", "Comments URL: https://tildes.net/a", ""},
		{"HN untouched", "https://news.ycombinator.com/item?id=1", "Comments URL: https://news.ycombinator.com/item?id=1", "Comments URL: https://news.ycombinator.com/item?id=1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			item := Item{Comments: tc.comments, Content: tc.content}
			stripLinkMeta(&item)
			if item.Content != tc.want {
				t.Fatalf("got %q", item.Content)
			}
		})
	}
}

func TestShortPostTitlePrefixAndStructuredAuthors(t *testing.T) {
	if repeats("A real title", "A real title introduces a longer post", "") {
		t.Fatal("a shared prefix dropped a real title")
	}
	if !repeats("A short post…", "A short post about cats", "") {
		t.Fatal("truncated title was not recognised")
	}
	for _, tc := range []struct{ name, body, wantAuthor string }{
		{"Atom", `<feed xmlns="http://www.w3.org/2005/Atom"><title>Notes</title><entry><id>one</id><title>A short update</title><author><name>Maya</name><email>maya@example.test</email></author><content type="text">A short update</content></entry></feed>`, "Maya"},
		{"JSON", `{"version":"https://jsonfeed.org/version/1.1","title":"Notes","items":[{"id":"one","title":"A short update","content_text":"A short update","authors":[{"name":"Jo"}]}]}`, "Jo"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f, err := ParseFeed([]byte(tc.body), "https://notes.test/feed")
			if err != nil || len(f.Items) != 1 {
				t.Fatalf("parse = %+v, %v", f, err)
			}
			if f.Items[0].Title != "" || f.Items[0].Author != tc.wantAuthor {
				t.Fatalf("short post = %+v", f.Items[0])
			}
		})
	}
}
