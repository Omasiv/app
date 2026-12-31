package standardsite

import (
	"strings"
	"testing"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/repo"
)

func TestGraphemes(t *testing.T) {
	cases := map[string]int{
		"hello":      5,
		"café":       4, // precomposed
		"cafe\u0301": 4, // combining accent joins its base
		"👍🏽":         1, // skin tone
		"👨‍👩‍👧":      1, // ZWJ family
		"🇬🇧🇫🇷":       2, // two flags
		"":           0,
	}
	for s, want := range cases {
		if got := Graphemes(s); got != want {
			t.Errorf("Graphemes(%q) = %d, want %d", s, got, want)
		}
	}
}

func TestLinkFacetsUseByteOffsets(t *testing.T) {
	text := "héllo 👍 see https://example.com/post, thanks"
	facets := LinkFacets(text)
	if len(facets) != 1 {
		t.Fatalf("facets = %v", facets)
	}
	idx := facets[0]["index"].(map[string]any)
	start, end := idx["byteStart"].(int), idx["byteEnd"].(int)
	if text[start:end] != "https://example.com/post" {
		t.Fatalf("facet covers %q, want the URL without the comma", text[start:end])
	}
}

func TestFitGraphemesEndsWithEllipsis(t *testing.T) {
	got := FitGraphemes(strings.Repeat("ab ", 200), 20)
	if !strings.HasSuffix(got, "…") || Graphemes(got) > 20 {
		t.Fatalf("FitGraphemes = %q (%d graphemes)", got, Graphemes(got))
	}
	if FitGraphemes("short", 20) != "short" {
		t.Fatal("text that fits was changed")
	}
}

func TestPostRecordLimitsAndEmbeds(t *testing.T) {
	at := time.Date(2026, 5, 1, 9, 0, 0, 0, time.UTC)
	if _, err := PostRecord("   ", at, nil, nil); repo.CodeOf(err) != repo.CodeInvalid {
		t.Fatalf("empty text = %v", err)
	}
	if _, err := PostRecord("", at, &Card{URI: "https://example.com/p"}, nil); repo.CodeOf(err) != repo.CodeInvalid {
		t.Fatalf("a card without text = %v", err)
	}
	if r, err := PostRecord("", at, nil, []Image{{}}); err != nil || r["text"] != "" || r["embed"] == nil {
		t.Fatalf("a picture without text = %v, %v", r, err)
	}
	if _, err := PostRecord(strings.Repeat("a", 301), at, nil, nil); err == nil {
		t.Fatal("a 301-character post was accepted")
	}
	card := &Card{URI: "https://example.com/p", Title: "P", Description: "D", Thumb: &atproto.Blob{Ref: map[string]string{"$link": "b"}}}
	r, err := PostRecord("Look https://example.com/p", at, card, nil)
	if err != nil {
		t.Fatal(err)
	}
	if e := r["embed"].(map[string]any); e["$type"] != "app.bsky.embed.external" {
		t.Fatalf("embed = %v", e)
	}
	if _, ok := r["facets"]; !ok {
		t.Fatal("the link in the text has no facet")
	}
	img := Image{Alt: "a cat", Blob: atproto.Blob{Ref: map[string]string{"$link": "c"}}}
	r, err = PostRecord("Look", at, card, []Image{img})
	if err != nil {
		t.Fatal(err)
	}
	if e := r["embed"].(map[string]any); e["$type"] != "app.bsky.embed.images" {
		t.Fatalf("images must take the card's place, embed = %v", e)
	}
	if _, err := PostRecord("x", at, nil, make([]Image, 5)); err == nil {
		t.Fatal("five images were accepted")
	}
}

func TestThumbMIME(t *testing.T) {
	png := append([]byte("\x89PNG\r\n\x1a\n"), make([]byte, 64)...)
	if m, err := ThumbMIME(png); err != nil || m != "image/png" {
		t.Fatalf("png = %q, %v", m, err)
	}
	if _, err := ThumbMIME([]byte("<html>not an image</html>")); err == nil {
		t.Fatal("HTML was accepted as a thumbnail")
	}
	if _, err := ThumbMIME(make([]byte, MaxThumbBytes+1)); err == nil {
		t.Fatal("an oversized thumbnail was accepted")
	}
}
