package reader

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

func TestOPMLRoundTrip(t *testing.T) {
	in := []Source{
		{
			ID:      SourceID(KindFeed, "https://a.example/feed"),
			Kind:    KindFeed,
			URL:     "https://a.example/feed",
			Title:   "A",
			SiteURL: "https://a.example/",
			Folder:  "Friends",
		},
		func() Source {
			s := NewSource(KindBluesky, "at://jo.example", "jo.example")
			s.Folder = "Friends"
			return s
		}(),
		NewSource(KindStandard, "at://did:plc:x/site.standard.publication/3k", "Plain Text Pub"),
		NewSource(KindFeed, "https://b.example/feed", "B & C"),
	}
	var buf bytes.Buffer
	if err := WriteOPML(&buf, "Subscriptions", in); err != nil {
		t.Fatal(err)
	}
	out, err := ReadOPML(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != len(in) {
		t.Fatalf("read %d sources, wrote %d:\n%s", len(out), len(in), buf.String())
	}
	for _, want := range in {
		var got *Source
		for i := range out {
			if out[i].ID == want.ID {
				got = &out[i]
			}
		}
		if got == nil || *got != want {
			t.Errorf("source %s: got %+v, want %+v", want.URL, got, want)
		}
	}
}

func TestReadOPMLFromAnotherApp(t *testing.T) {
	const doc = `<?xml version="1.0"?><opml version="1.0"><head><title>x</title></head><body>
	<outline text="Tech"><outline text="Deep"><outline type="rss" text="Hugo" xmlUrl="https://gohugo.io/index.xml" htmlUrl="https://gohugo.io/"/></outline></outline>
	<outline type="rss" title="Loose" xmlUrl="https://l.example/rss"/><outline text="No address"/></body></opml>`
	got, err := ReadOPML(strings.NewReader(doc))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Folder != "Tech" || got[0].Title != "Hugo" || got[1].Folder != "" ||
		got[1].Title != "Loose" {
		t.Fatalf("sources = %+v", got)
	}
}

func TestSourceIDIsStable(t *testing.T) {
	if SourceID(
		KindFeed,
		"https://a.example/feed/",
	) != SourceID(
		KindFeed,
		" https://a.example/feed",
	) {
		t.Error("a trailing slash or space changed the id")
	}
	if SourceID(KindFeed, "x") == SourceID(KindBluesky, "x") {
		t.Error("kinds share ids")
	}
}

func TestOPMLOptionsRoundTrip(t *testing.T) {
	src := NewSource(KindFeed, "https://a.example/feed", "A")
	src.Options = Options{Paused: true, Every: 6 * time.Hour, Readable: true}
	plain := NewSource(KindFeed, "https://b.example/feed", "B")
	var buf bytes.Buffer
	if err := WriteOPML(&buf, "S", []Source{src, plain}); err != nil {
		t.Fatal(err)
	}
	if strings.Count(buf.String(), "pressroom") != 3 {
		t.Fatalf("only the options that are set are written:\n%s", buf.String())
	}
	got, err := ReadOPML(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Options != src.Options || got[1].Options != (Options{}) {
		t.Fatalf("options = %+v / %+v", got[0].Options, got[1].Options)
	}
}
