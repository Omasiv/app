package bridge

import (
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/clip"
)

func TestHNThreadWireFlattensInReadingOrderWithMarkdown(t *testing.T) {
	at := time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)
	th := clip.HNThread{
		ID: 9, Title: "A story", URL: "https://example.org/a", Author: "pat", Points: 3, Comments: 3, At: at,
		Text: `<p>Story <i>text</i>.</p>`,
		Replies: []clip.HNComment{
			{ID: 1, Author: "a", Text: `<p>First <a href="https://x.example">link</a></p>`, At: at, Replies: []clip.HNComment{
				{ID: 2, Author: "b", Text: "<p>Nested</p>", At: at},
			}},
			{ID: 3, Removed: true},
		},
	}
	out, err := hnThreadWire(th)
	if err != nil {
		t.Fatal(err)
	}
	if out.Link != "https://news.ycombinator.com/item?id=9" || out.At != "2026-12-17T09:00:00Z" {
		t.Fatalf("link or time: %+v", out)
	}
	if !strings.Contains(out.Text, "*text*") || strings.Contains(out.Text, "<") {
		t.Fatalf("story text = %q", out.Text)
	}
	if len(out.Replies) != 3 {
		t.Fatalf("replies = %d, want 3", len(out.Replies))
	}
	wantDepths := []int{1, 2, 1}
	for i, r := range out.Replies {
		if r.Depth != wantDepths[i] {
			t.Fatalf("reply %d depth = %d, want %d", i, r.Depth, wantDepths[i])
		}
	}
	if !strings.Contains(out.Replies[0].Text, "[link](https://x.example)") || strings.Contains(out.Replies[0].Text, "<") {
		t.Fatalf("comment text = %q", out.Replies[0].Text)
	}
	if !out.Replies[2].Removed {
		t.Fatal("a removed comment is not marked")
	}
}

func TestReaderHNThreadRefusesWhatIsNotAnItem(t *testing.T) {
	for _, in := range []string{"not an item", "0", "https://example.org/item?id=5"} {
		if r := ReaderHNThread(in); r.Code != "invalid" {
			t.Fatalf("%q: code = %q, want invalid", in, r.Code)
		}
	}
}
