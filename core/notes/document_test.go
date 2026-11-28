package notes

import (
	"bytes"
	"errors"
	"os"
	"testing"
	"time"
)

func TestDocumentRoundTrip(t *testing.T) {
	doc := Document{
		ID:      "0123456789abcdef0123456789abcdef",
		Title:   `A "quoted" title`,
		Tags:    []string{"Go", "Notes"},
		Created: time.Date(2026, 11, 27, 10, 30, 0, 0, time.UTC),
		Updated: time.Date(2026, 11, 27, 11, 45, 0, 0, time.UTC),
		Body:    "# Body\n\nText.\n",
	}
	got, err := Encode(doc)
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := Parse(got)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.ID != doc.ID || parsed.Title != doc.Title || parsed.Body != doc.Body ||
		!parsed.Created.Equal(doc.Created) ||
		!parsed.Updated.Equal(doc.Updated) ||
		!equalStrings(parsed.Tags, doc.Tags) {
		t.Fatalf("round trip mismatch: %#v", parsed)
	}
	unchanged, err := Patch(got, Edit{}, doc.Updated.Add(time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(unchanged, got) {
		t.Fatal("no-op patch changed bytes")
	}
}

func TestPatchPreservesUnknownFields(t *testing.T) {
	input := []byte(
		"---\r\nversion: 1\r\nid: 0123456789abcdef0123456789abcdef\r\ntitle: 'Old title' # keep\r\ntags:\r\n  - Go # keep this comment\r\ncreated: 2026-11-27T10:30:00Z\r\nupdated: 2026-11-27T10:30:00Z\r\ncustom: {nested: [one, two]} # custom comment\r\n---\r\nold\r\n",
	)
	body := "new\r\n"
	got, err := Patch(input, Edit{Body: &body}, time.Date(2026, 11, 27, 11, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range [][]byte{[]byte("title: 'Old title' # keep\r\n"), []byte("  - Go # keep this comment\r\n"), []byte("custom: {nested: [one, two]} # custom comment\r\n")} {
		if !bytes.Contains(got, fragment) {
			t.Fatalf("patch lost %q in %q", fragment, got)
		}
	}
	if !bytes.HasSuffix(got, []byte("---\r\nnew\r\n")) {
		t.Fatalf("body not patched: %q", got)
	}
}

func TestUnsupportedVersion(t *testing.T) {
	src := []byte(
		"---\nversion: 2\nid: 0123456789abcdef0123456789abcdef\ntitle: x\ntags: []\ncreated: 2026-11-27T10:30:00Z\nupdated: 2026-11-27T10:30:00Z\n---\nx\n",
	)
	_, err := Parse(src)
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("Parse error = %v, want ErrUnsupportedVersion", err)
	}
}

func TestGoldenPreservation(t *testing.T) {
	src, err := os.ReadFile("testdata/preservation.md")
	if err != nil {
		t.Fatal(err)
	}
	body := "new body\r\n"
	got, err := Patch(src, Edit{Body: &body}, time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range [][]byte{[]byte("title: 'Old: title' # keep title comment\r\n"), []byte("  - Go # keep tag comment\r\n"), []byte("summary: >-\r\n  First line\r\n  second line\r\n"), []byte("custom: {nested: [one, two]} # preserve custom\r\n")} {
		if !bytes.Contains(got, fragment) {
			t.Fatalf("golden patch lost %q", fragment)
		}
	}
	if !bytes.HasSuffix(got, []byte("---\r\nnew body\r\n")) {
		t.Fatalf("golden body = %q", got)
	}
}

func TestDuplicateMetadataKeysRejected(t *testing.T) {
	src := []byte(
		"---\nversion: 1\nversion: 1\nid: 0123456789abcdef0123456789abcdef\ntitle: note\ntags: []\ncreated: 2026-11-27T10:30:00Z\nupdated: 2026-11-27T10:30:00Z\n---\nbody\n",
	)
	if _, err := Parse(src); err == nil {
		t.Fatal("duplicate metadata keys were accepted")
	}
}
