package overview

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/internal/testgit"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/site"
	"github.com/go-git/go-git/v5/plumbing"
)

var author = repo.Signature{Name: "Test", Email: "t@example.com", When: time.Date(2026, 12, 17, 9, 0, 0, 0, time.UTC)}

var seeds struct {
	sync.Mutex
	n int
}

const siteConfig = `version: 1
media:
  - name: default
    input: static/images
    output: /images
collections:
  - name: posts
    path: content/posts
    filename: "{slug}.md"
    url: /blog/{slug}/
    fields:
      - {name: title, type: string}
      - {name: description, type: string}
`

func gitIn(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@t", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@t")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

// seed pushes files as one commit to a new bare repository, and returns its URL.
func seed(t *testing.T, files map[string][]byte) string {
	t.Helper()
	seeds.Lock()
	seeds.n++
	name := fmt.Sprintf("overview-%d", seeds.n)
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
	return url
}

// open clones url and opens its publish branch.
func open(t *testing.T, url string) *site.Site {
	t.Helper()
	r, err := repo.Clone(context.Background(), url, filepath.Join(t.TempDir(), "clone.git"), repo.Options{})
	if err != nil {
		t.Fatalf("Clone: %v", err)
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

func baseFiles() map[string][]byte {
	return map[string][]byte{
		"omasiv.yml":             []byte(siteConfig),
		"content/posts/hello.md": []byte("---\ntitle: Hello\ndescription: Hi there\n---\nRead [the other](/blog/other/) and [nope](/blog/nope/).\n"),
		"content/posts/other.md": []byte("---\ntitle: Other\ndescription: \n---\nText.\n"),
		"content/posts/clean.md": []byte("---\ntitle: Clean\ndescription: Fine\n---\nText.\n"),
	}
}

func kinds(issues []Issue) map[string]int {
	out := map[string]int{}
	for _, is := range issues {
		out[is.Check]++
	}
	return out
}

func TestOverviewCountsDraftsAndConflicts(t *testing.T) {
	ctx := context.Background()
	s := open(t, seed(t, baseFiles()))
	// Two drafts start from the current publish tip.
	if _, err := s.Save("posts/other", []repo.Change{{Path: "content/posts/other.md", Content: []byte("---\ntitle: Other draft\ndescription: x\n---\nDraft.\n")}}, author); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Save("posts/clean", []repo.Change{{Path: "content/posts/clean.md", Content: []byte("---\ntitle: Clean draft\ndescription: Fine\n---\nDraft.\n")}}, author); err != nil {
		t.Fatal(err)
	}
	// The publish branch changes other.md, the first draft's path, but not clean.md.
	before := snapOf(t, s)
	if _, err := s.CommitPublished(ctx, plumbing.NewHash(before.Rev), []repo.Change{
		{Path: "content/posts/other.md", Content: []byte("---\ntitle: Published\ndescription: y\n---\nText.\n")},
	}, "Publish other", author); err != nil {
		t.Fatal(err)
	}
	snap := snapOf(t, s)
	o, err := Build(s, snap, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if o.DraftCount != 2 {
		t.Fatalf("DraftCount = %d, want 2", o.DraftCount)
	}
	if o.ConflictCount != 1 || len(o.Conflicts) != 1 || o.Conflicts[0] != "posts/other" {
		t.Fatalf("conflicts = %v (%d), want posts/other", o.Conflicts, o.ConflictCount)
	}
}

func TestOverviewFlagsOldDrafts(t *testing.T) {
	s := open(t, seed(t, baseFiles()))
	if _, err := s.Save("posts/clean", []repo.Change{{Path: "content/posts/clean.md", Content: []byte("---\ntitle: C\ndescription: F\n---\nD.\n")}}, author); err != nil {
		t.Fatal(err)
	}
	snap := snapOf(t, s)
	fresh, err := Build(s, snap, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if kinds(fresh.Issues)[CheckDraft] != 0 {
		t.Fatalf("a draft saved now is reported as old: %+v", fresh.Issues)
	}
	later, err := Build(s, snap, time.Now().Add((OldDraftDays+5)*24*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if kinds(later.Issues)[CheckDraft] != 1 {
		t.Fatalf("an old draft is not reported: %+v", later.Issues)
	}
}

func TestOverviewFlagsEmptyDescriptionsAndBrokenLinks(t *testing.T) {
	s := open(t, seed(t, baseFiles()))
	o, err := Build(s, snapOf(t, s), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	got := kinds(o.Issues)
	if got[CheckSEO] != 1 {
		t.Fatalf("seo issues = %d, want 1 (other.md has an empty description): %+v", got[CheckSEO], o.Issues)
	}
	if got[CheckBrokenLink] != 1 {
		t.Fatalf("broken links = %d, want 1 (/blog/nope/): %+v", got[CheckBrokenLink], o.Issues)
	}
	if o.Entries != 3 || o.Skipped != 0 {
		t.Fatalf("entries=%d skipped=%d", o.Entries, o.Skipped)
	}
}

func TestOverviewFlagsLargeImagesOnly(t *testing.T) {
	files := baseFiles()
	files["static/images/big.jpg"] = make([]byte, LargeImageBytes+1024)
	files["static/images/small.jpg"] = make([]byte, 2048)
	s := open(t, seed(t, files))
	snap := snapOf(t, s)
	// A full clone has every image, so both are measured before any fetch (ADR 0106).
	before, err := Build(s, snap, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if before.Unmeasured != 0 || kinds(before.Issues)[CheckLargeImage] != 1 {
		t.Fatalf("before fetch: unmeasured=%d issues=%+v", before.Unmeasured, before.Issues)
	}
	// Fetching the images puts them on this device; now both are measured and only the big one is reported.
	if err := snap.Ensure("static/images/big.jpg", "static/images/small.jpg"); err != nil {
		t.Fatal(err)
	}
	o, err := Build(s, snap, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if o.Unmeasured != 0 {
		t.Fatalf("after fetch: unmeasured=%d", o.Unmeasured)
	}
	var big []string
	for _, is := range o.Issues {
		if is.Check == CheckLargeImage {
			big = append(big, is.File)
		}
	}
	if len(big) != 1 || big[0] != "static/images/big.jpg" {
		t.Fatalf("large images = %v, want only big.jpg", big)
	}
}

func TestOverviewWithNothingWrongIsEmptyNotNil(t *testing.T) {
	files := baseFiles()
	files["content/posts/hello.md"] = []byte("---\ntitle: Hello\ndescription: Hi\n---\nNo links.\n")
	files["content/posts/other.md"] = []byte("---\ntitle: Other\ndescription: Ok\n---\nText.\n")
	s := open(t, seed(t, files))
	o, err := Build(s, snapOf(t, s), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if o.Issues == nil || o.Conflicts == nil || len(o.Issues) != 0 || len(o.Conflicts) != 0 {
		t.Fatalf("issues=%v conflicts=%v", o.Issues, o.Conflicts)
	}
	if strings.TrimSpace(o.Rev) == "" {
		t.Fatal("no revision")
	}
}

// An old draft names the entry it changes, so it can be opened (ADR 0223).
func TestAnOldDraftNamesItsEntry(t *testing.T) {
	const path = "content/posts/new.md"
	text := []byte("---\ntitle: New\ndescription: x\n---\nText.\n")
	for name, tc := range map[string]struct {
		changes []repo.Change
		want    string
	}{
		"an edit":      {[]repo.Change{{Path: path, Content: text}}, path},
		"a rename":     {[]repo.Change{{Path: "content/posts/hello.md", Delete: true}, {Path: path, Content: text}}, path},
		"a deletion":   {[]repo.Change{{Path: "content/posts/hello.md", Delete: true}}, "content/posts/hello.md"},
		"not an entry": {[]repo.Change{{Path: "README.md", Content: []byte("Hi\n")}}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			s := open(t, seed(t, baseFiles()))
			if _, err := s.Save("posts/draft", tc.changes, author); err != nil {
				t.Fatal(err)
			}
			o, err := Build(s, snapOf(t, s), time.Now().Add((OldDraftDays+5)*24*time.Hour))
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, i := range o.Issues {
				if i.Check == CheckDraft {
					got = append(got, i.Ref.Path)
				}
			}
			if len(got) != 1 || got[0] != tc.want {
				t.Fatalf("draft issues' entries = %q, want %q", got, tc.want)
			}
		})
	}
}
