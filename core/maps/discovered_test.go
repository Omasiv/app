package maps

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func sampleDiscovered() Discovered {
	return Discovered{
		Version:     SupportedVersion,
		InputDigest: "sha256:abc123",
		Nodes: []Node{
			{Key: TagKey("go"), Type: Tag, Title: "go"},
			{
				Key:   EntryKey("blog", "posts/b.md"),
				Type:  Entry,
				Title: "Second",
				URL:   "https://example.com/b",
			},
			{
				Key:   EntryKey("blog", "posts/a.md"),
				Type:  Entry,
				Title: "First",
				Note:  "draft",
				Color: "#fff",
			},
		},
		Edges: []Edge{
			{
				From:   EntryKey("blog", "posts/b.md"),
				To:     TagKey("go"),
				Kind:   KindTag,
				Reason: "tagged go",
			},
			{
				From:   EntryKey("blog", "posts/a.md"),
				To:     EntryKey("blog", "posts/b.md"),
				Kind:   KindLink,
				Reason: "links to b",
			},
		},
		Truncated: true,
	}
}

func shuffledDiscovered() Discovered {
	return Discovered{
		Version:     SupportedVersion,
		InputDigest: "sha256:abc123",
		Nodes: []Node{
			{
				Key:   EntryKey("blog", "posts/a.md"),
				Type:  Entry,
				Title: "First",
				Note:  "draft",
				Color: "#fff",
			},
			{Key: TagKey("go"), Type: Tag, Title: "go"},
			{
				Key:   EntryKey("blog", "posts/b.md"),
				Type:  Entry,
				Title: "Second",
				URL:   "https://example.com/b",
			},
		},
		Edges: []Edge{
			{
				From:   EntryKey("blog", "posts/a.md"),
				To:     EntryKey("blog", "posts/b.md"),
				Kind:   KindLink,
				Reason: "links to b",
			},
			{
				From:   EntryKey("blog", "posts/b.md"),
				To:     TagKey("go"),
				Kind:   KindTag,
				Reason: "tagged go",
			},
		},
		Truncated: true,
	}
}

func TestEncodeDiscoveredDeterministic(t *testing.T) {
	a, err := EncodeDiscovered(sampleDiscovered())
	if err != nil {
		t.Fatal(err)
	}
	b, err := EncodeDiscovered(shuffledDiscovered())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, b) {
		t.Fatalf("shuffled input encoded differently:\n%s\n---\n%s", a, b)
	}
	again, err := EncodeDiscovered(sampleDiscovered())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(a, again) {
		t.Fatalf("repeat encode differs:\n%s\n---\n%s", a, again)
	}
}

func TestEncodeDiscoveredDoesNotMutateInput(t *testing.T) {
	in := shuffledDiscovered()
	if _, err := EncodeDiscovered(in); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(in, shuffledDiscovered()) {
		t.Fatalf("EncodeDiscovered reordered its input: %#v", in)
	}
}

func TestDiscoveredRoundTrip(t *testing.T) {
	src, err := EncodeDiscovered(sampleDiscovered())
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseDiscovered(src)
	if err != nil {
		t.Fatalf("ParseDiscovered(EncodeDiscovered) = %v\n%s", err, src)
	}
	want := sampleDiscovered()
	if got.Version != want.Version || got.InputDigest != want.InputDigest ||
		got.Truncated != want.Truncated {
		t.Fatalf("header mismatch: %#v", got)
	}
	// Encoding sorts, so compare against the sorted form of the sample.
	wantSorted := shuffledDiscovered()
	if !reflect.DeepEqual(got.Nodes, sortedNodes(wantSorted.Nodes)) {
		t.Fatalf("nodes = %#v", got.Nodes)
	}
	if !reflect.DeepEqual(got.Edges, sortedEdges(wantSorted.Edges)) {
		t.Fatalf("edges = %#v", got.Edges)
	}
}

func TestParseDiscoveredUnsupportedVersion(t *testing.T) {
	_, err := ParseDiscovered([]byte("version: 2\ninputDigest: x\nnodes: []\nedges: []\n"))
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("err = %v, want ErrUnsupportedVersion", err)
	}
	var verr *UnsupportedVersionError
	if !errors.As(err, &verr) || verr.Version != 2 {
		t.Fatalf("err = %#v, want UnsupportedVersionError{2}", err)
	}
}

func TestParseDiscoveredMissingVersion(t *testing.T) {
	_, err := ParseDiscovered([]byte("inputDigest: x\n"))
	if !errors.Is(err, ErrInvalidMap) {
		t.Fatalf("err = %v, want ErrInvalidMap", err)
	}
}

func TestEncodeDiscoveredRejectsUnsupportedVersion(t *testing.T) {
	in := sampleDiscovered()
	in.Version = 2
	_, err := EncodeDiscovered(in)
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("err = %v, want ErrUnsupportedVersion", err)
	}
}
