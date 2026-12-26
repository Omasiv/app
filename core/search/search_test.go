package search

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
)

var author = repo.Signature{Name: "Test", Email: "t@example.com"}

var seeds struct {
	sync.Mutex
	n int
}

const config = `version: 1
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    fields:
      - {name: title, type: string}
      - {name: tags, type: list, of: string}
`

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func site2(t *testing.T, files map[string][]byte) *site.Site {
	t.Helper()
	seeds.Lock()
	seeds.n++
	name := fmt.Sprintf("search-%d", seeds.n)
	seeds.Unlock()
	url := testgit.New(t).InitBare(name)
	src := t.TempDir()
	gitIn(t, src, "init", "-q", "-b", "main")
	for p, c := range files {
		full := filepath.Join(src, filepath.FromSlash(p))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, c, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitIn(t, src, "add", "-A")
	gitIn(t, src, "commit", "-q", "-m", "seed")
	gitIn(t, src, "push", "-q", url, "main")
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatal(err)
	}
	s, err := site.New(r, site.Config{Branch: "main", Prefix: "omasiv"})
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func snapOf(t *testing.T, s *site.Site) content.Snapshot {
	t.Helper()
	snap, err := content.Current(context.Background(), s)
	if err != nil {
		t.Fatal(err)
	}
	return snap
}

func files() map[string][]byte {
	return map[string][]byte{
		"omasiv.yml":               []byte(config),
		"content/posts/gopher.md":  []byte("---\ntitle: Gopher\ntags: [go, tools]\n---\nA mascot.\n"),
		"content/posts/go-tips.md": []byte("---\ntitle: Go tips\ntags: [go]\n---\nShort.\n"),
		"content/posts/notes.md":   []byte("---\ntitle: Notes\ntags: [misc]\n---\nAbout the go toolchain.\n"),
		"content/posts/other.md":   []byte("---\ntitle: Other\ntags: [misc]\n---\nNothing here.\n"),
	}
}

func paths(hits []Hit) []string {
	var out []string
	for _, h := range hits {
		out = append(out, h.Title)
	}
	return out
}

func TestEntriesRankByTitleThenBody(t *testing.T) {
	s := site2(t, files())
	page, err := Run(context.Background(), snapOf(t, s), Query{Text: "go"})
	if err != nil {
		t.Fatal(err)
	}
	if !page.Coverage.Complete {
		t.Fatalf("coverage = %+v", page.Coverage)
	}
	// Titles starting with go score 4 (go-tips before gopher, by path); a body match scores 1. A post is there once,
	// though its tag matches too.
	want := []string{"Go tips", "Gopher", "Notes"}
	if got := paths(page.Hits); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("hits = %v, want %v", got, want)
	}
}

func TestAPostIsFoundByItsTag(t *testing.T) {
	page, err := Run(context.Background(), snapOf(t, site2(t, files())), Query{Text: "TOOL"})
	if err != nil {
		t.Fatal(err)
	}
	// The tag "tools" comes before the text "toolchain".
	if got := paths(page.Hits); fmt.Sprint(got) != "[Gopher Notes]" || fmt.Sprint(page.Hits[0].Tags) != "[tools]" || len(page.Hits[1].Tags) != 0 {
		t.Fatalf("hits = %+v", page.Hits)
	}
}

func TestACollectionIsSearchedAlone(t *testing.T) {
	snap := snapOf(t, site2(t, files()))
	for name, want := range map[string]int{"posts": 3, "nope": 0} {
		page, err := Run(context.Background(), snap, Query{Text: "go", Collection: name, Limit: 1})
		if err != nil || len(page.Hits) != want || page.More {
			t.Fatalf("%s: %+v, %v; want %d hits", name, page, err, want)
		}
		for _, h := range page.Hits {
			if h.Ref.Collection != "posts" {
				t.Fatalf("a hit without its collection: %+v", h)
			}
		}
	}
}

func TestTheSnippetIsAroundTheMatch(t *testing.T) {
	long := strings.Repeat("word ", 60)
	for _, tt := range []struct{ body, needle, want string }{
		{"Short  text\nhere.", "text", "Short text here."},
		{long + "İstanbul and Packing cubes.", "packing", "…word word word İstanbul and Packing cubes."},
		{"ab", "zz", "ab"},
	} {
		if got := snippet(tt.body, tt.needle); got != tt.want {
			t.Errorf("snippet for %q = %q, want %q", tt.needle, got, tt.want)
		}
	}
	if got := snippet(long, "zz"); !strings.HasPrefix(got, "word") || !strings.HasSuffix(got, "…") || len([]rune(got)) != snippetRunes+1 {
		t.Errorf("a long text = %q", got)
	}
}

func TestSitesAreRankedTogether(t *testing.T) {
	one := snapOf(t, site2(t, files()))
	two := files()
	two["content/posts/go.md"] = []byte("---\ntitle: Go\n---\nX.\n")
	other := snapOf(t, site2(t, two))
	open := func(s content.Snapshot, err error) func() (content.Snapshot, error) {
		return func() (content.Snapshot, error) { return s, err }
	}
	sites := []Site{{"a", open(one, nil)}, {"gone", open(content.Snapshot{}, errors.New("no clone"))}, {"b", open(other, nil)}}
	page, err := Sites(context.Background(), sites, Query{Text: "go", Limit: 4})
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, h := range page.Hits {
		got = append(got, h.SiteID+":"+h.Title)
	}
	if fmt.Sprint(got) != "[b:Go a:Go tips a:Gopher b:Go tips]" || !page.More {
		t.Fatalf("hits = %v, more %t", got, page.More)
	}
	if len(page.Partial) != 1 || page.Partial[0].SiteID != "gone" || page.Partial[0].Err == nil {
		t.Fatalf("partial = %+v", page.Partial)
	}
}

func TestDraftsAreSearched(t *testing.T) {
	ctx := context.Background()
	s := site2(t, files())
	if _, err := s.Save("posts/other", []repo.Change{{Path: "content/posts/other.md", Content: []byte("---\ntitle: Other\ntags: [misc]\n---\nNow about zebras.\n")}}, author); err != nil {
		t.Fatal(err)
	}
	page, err := Run(ctx, snapOf(t, s), Query{Text: "zebra"})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Hits) != 1 || page.Hits[0].Title != "Other" || !page.Hits[0].Draft {
		t.Fatalf("the draft's text is not found as a draft hit: %+v", page.Hits)
	}
	if page.Hits[0].Snippet == "" {
		t.Fatal("no snippet")
	}
}

func TestLimitAndEmptyQuery(t *testing.T) {
	ctx := context.Background()
	s := site2(t, files())
	page, err := Run(ctx, snapOf(t, s), Query{Text: "go", Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Hits) != 2 || !page.More {
		t.Fatalf("limit 2 returned %d hits", len(page.Hits))
	}
	empty, err := Run(ctx, snapOf(t, s), Query{Text: "   "})
	if err != nil || len(empty.Hits) != 0 || !empty.Coverage.Complete {
		t.Fatalf("empty query: %+v, %v", empty, err)
	}
}

func TestBadQueriesAreRefused(t *testing.T) {
	ctx := context.Background()
	s := site2(t, files())
	snap := snapOf(t, s)
	long := make([]rune, MaxQueryRunes+1)
	for i := range long {
		long[i] = 'a'
	}
	if _, err := Run(ctx, snap, Query{Text: string(long)}); !errors.Is(err, ErrQuery) {
		t.Fatalf("long query: err = %v, want ErrQuery", err)
	}
}

func TestCancelledSearchStops(t *testing.T) {
	s := site2(t, files())
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := Run(ctx, snapOf(t, s), Query{Text: "go"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}
