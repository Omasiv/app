package maps

import (
	"bytes"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

var (
	testCreated = time.Date(2026, 11, 27, 10, 30, 0, 0, time.UTC)
	testAt      = time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
)

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	src, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return src
}

func sampleMap() MapFile {
	return MapFile{
		Version: SupportedVersion,
		ID:      "0123456789abcdef0123456789abcdef",
		Title:   "Spring series",
		Purpose: "How the posts connect",
		Created: testCreated,
		Updated: testCreated,
		Scope: Scope{
			Sites:   []SiteScope{{SiteID: "blog", Collections: []string{}}},
			Library: LibraryScope{Notes: true},
			Tags:    []string{"go"},
			Seeds:   []string{},
		},
		Nodes: []Node{{Key: EntryKey("blog", "posts/a.md"), Type: Entry, Title: "First post"}},
		Edges: []Edge{
			{
				From:  EntryKey("blog", "posts/a.md"),
				To:    TagKey("go"),
				Kind:  KindManual,
				Label: "about",
			},
		},
		Exclusions: []string{},
		Dismissed:  []string{},
		Annotations: map[string]string{
			EntryKey("blog", "posts/a.md") + "|" + TagKey("go") + "|manual": "a note",
		},
	}
}

func TestParseMapRoundTrip(t *testing.T) {
	src, err := EncodeMap(sampleMap())
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseMap(src)
	if err != nil {
		t.Fatalf("ParseMap(EncodeMap) = %v\n%s", err, src)
	}
	want := sampleMap()
	if got.Version != want.Version || got.ID != want.ID || got.Title != want.Title ||
		got.Purpose != want.Purpose {
		t.Fatalf("header mismatch: %#v", got)
	}
	if !got.Created.Equal(want.Created) || !got.Updated.Equal(want.Updated) {
		t.Fatalf("times mismatch: %v %v", got.Created, got.Updated)
	}
	if !reflect.DeepEqual(got.Scope, want.Scope) {
		t.Fatalf("scope = %#v, want %#v", got.Scope, want.Scope)
	}
	if !reflect.DeepEqual(got.Nodes, want.Nodes) || !reflect.DeepEqual(got.Edges, want.Edges) {
		t.Fatalf("nodes or edges mismatch: %#v %#v", got.Nodes, got.Edges)
	}
	if !reflect.DeepEqual(got.Annotations, want.Annotations) {
		t.Fatalf("annotations = %#v", got.Annotations)
	}
}

func TestParseMapFixture(t *testing.T) {
	got, err := ParseMap(readFixture(t, "map_commented.yml"))
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "Spring series" || len(got.Nodes) != 1 || len(got.Edges) != 1 {
		t.Fatalf("fixture parsed as %#v", got)
	}
	if !got.Scope.Library.Notes || got.Scope.Library.Saved {
		t.Fatalf("library scope = %#v", got.Scope.Library)
	}
	if got.Annotations["entry:blog:posts/a.md|tag:go|manual"] != "a note" {
		t.Fatalf("annotations = %#v", got.Annotations)
	}
}

func TestParseMapRejectsVersion2(t *testing.T) {
	src := []byte(
		"version: 2\nid: 0123456789abcdef0123456789abcdef\ntitle: x\ncreated: 2026-11-27T10:30:00Z\nupdated: 2026-11-27T10:30:00Z\n",
	)
	_, err := ParseMap(src)
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("ParseMap error = %v, want ErrUnsupportedVersion", err)
	}
	var verr *UnsupportedVersionError
	if !errors.As(err, &verr) || verr.Version != 2 {
		t.Fatalf("error = %#v, want UnsupportedVersionError{2}", err)
	}
}

func TestParseMapMalformed(t *testing.T) {
	cases := map[string]string{
		"empty":            "",
		"not yaml":         "version: [\n",
		"missing version":  "id: x\n",
		"nodes not a list": "version: 1\nid: x\ncreated: 2026-11-27T10:30:00Z\nnodes: notalist\n",
		"node not a map":   "version: 1\nid: x\ncreated: 2026-11-27T10:30:00Z\nnodes:\n  - just-a-string\n",
		"bad created":      "version: 1\nid: x\ncreated: yesterday\nupdated: 2026-11-27T10:30:00Z\n",
		"non-UTC updated":  "version: 1\nid: x\ncreated: 2026-11-27T10:30:00Z\nupdated: 2026-11-27T10:30:00+01:00\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseMap([]byte(src)); err == nil {
				t.Fatalf("ParseMap(%q) succeeded, want error", src)
			}
		})
	}
}

func TestPatchMapKeepsCommentsAndUnrelatedKeys(t *testing.T) {
	src := readFixture(t, "map_commented.yml")
	current, err := ParseMap(src)
	if err != nil {
		t.Fatal(err)
	}
	nodes := append(
		append([]Node{}, current.Nodes...),
		Node{Key: EntryKey("blog", "posts/b.md"), Type: Entry, Title: "Second post"},
	)
	got, err := PatchMap(src, MapEdit{Nodes: &nodes}, testAt)
	if err != nil {
		t.Fatal(err)
	}
	want := readFixture(t, "map_commented_added_node.golden.yml")
	if !bytes.Equal(got, want) {
		t.Fatalf("patched map differs from golden:\n%s", got)
	}
}

func TestPatchMapGoldens(t *testing.T) {
	title := "Quiet map revised"
	scope := Scope{
		Sites:   []SiteScope{{SiteID: "blog", Collections: []string{"posts"}}},
		Library: LibraryScope{Notes: true, Saved: true},
		Tags:    []string{"go", "hugo"},
		Seeds:   []string{EntryKey("blog", "posts/a.md")},
	}
	exclusions := []string{EntryKey("blog", "posts/a.md") + "|" + TagKey("go") + "|link"}
	annotations := map[string]string{
		EntryKey("blog", "posts/a.md") + "|" + TagKey("go") + "|manual": "a revised note",
		TagKey("go") + "|" + TagKey("hugo") + "|link":                   "same topic",
	}
	cases := []struct {
		name, fixture, golden string
		edit                  MapEdit
	}{
		{"scope", "map_commented.yml", "map_commented_scope.golden.yml", MapEdit{Scope: &scope}},
		{
			"exclusions",
			"map_commented.yml",
			"map_commented_exclusions.golden.yml",
			MapEdit{Exclusions: &exclusions},
		},
		{
			"annotations",
			"map_commented.yml",
			"map_commented_annotations.golden.yml",
			MapEdit{Annotations: &annotations},
		},
		{
			"title adds missing updated",
			"map_no_updated.yml",
			"map_no_updated_title.golden.yml",
			MapEdit{Title: &title},
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := PatchMap(readFixture(t, c.fixture), c.edit, testAt)
			if err != nil {
				t.Fatal(err)
			}
			if want := readFixture(t, c.golden); !bytes.Equal(got, want) {
				t.Fatalf("patched map differs from %s:\n%s", c.golden, got)
			}
		})
	}
}

func TestPatchMapNoChangeIsByteIdentical(t *testing.T) {
	src := readFixture(t, "map_commented.yml")
	current, err := ParseMap(src)
	if err != nil {
		t.Fatal(err)
	}
	title := current.Title
	nodes := current.Nodes
	cases := map[string]MapEdit{
		"empty edit":       {},
		"same title":       {Title: &title},
		"same nodes value": {Nodes: &nodes},
	}
	for name, e := range cases {
		t.Run(name, func(t *testing.T) {
			got, err := PatchMap(src, e, testAt)
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(got, src) {
				t.Fatalf("no-op patch changed bytes:\n%s", got)
			}
		})
	}
}

func TestPatchMapUnknownKeysPreserved(t *testing.T) {
	src := readFixture(t, "map_commented.yml")
	title := "Spring series, revised"
	got, err := PatchMap(src, MapEdit{Title: &title}, testAt)
	if err != nil {
		t.Fatal(err)
	}
	for _, fragment := range []string{
		"# Mind map for the spring series.\n",
		"# Hand-edit freely; the app keeps these comments.\n",
		"x-layout: grid\n",
		"# A key from a newer hand edit; the app must leave it alone.\n",
		`"entry:blog:posts/a.md|tag:go|manual": "a note"`,
	} {
		if !strings.Contains(string(got), fragment) {
			t.Fatalf("patch lost %q in:\n%s", fragment, got)
		}
	}
	parsed, err := ParseMap(got)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Title != title || !parsed.Updated.Equal(testAt) {
		t.Fatalf("patched map = %#v", parsed)
	}
}
