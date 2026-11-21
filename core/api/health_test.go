package api

import (
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

func TestOldDrafts(t *testing.T) {
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	ago := func(d int) time.Time { return now.Add(-time.Duration(d) * 24 * time.Hour) }
	mk := func(name string, at time.Time, coll string) DraftSummary {
		return DraftSummary{
			Draft: DraftRef{
				Name:  name,
				Rev:   "r",
				Entry: EntryRef{Collection: coll, Path: name + ".md"},
			},
			Title:      "T " + name,
			Collection: coll,
			UpdatedAt:  at,
		}
	}
	ds := []DraftSummary{
		mk("d29", ago(29), "posts"), mk("d30", ago(30), "posts"), mk("d31", ago(31), "posts"),
		mk("d90", ago(90), "posts"), mk("zero", time.Time{}, "posts"), mk("loose", ago(40), ""),
	}
	got := oldDrafts(ds, now)
	if len(got) != 3 {
		t.Fatalf("got %d issues: %+v", len(got), got)
	}
	// oldest first: d90, loose (40), d31
	order := []string{"d90", "loose", "d31"}
	details := []string{
		"Last saved 90 days ago",
		"Last saved 40 days ago",
		"Last saved 31 days ago",
	}
	for i, g := range got {
		if g.Check != "draft" || g.Draft == nil || g.Draft.Name != order[i] ||
			g.Detail != details[i] ||
			g.Title != "T "+order[i] {
			t.Errorf("issue %d = %+v", i, g)
		}
	}
	if got[0].Ref == nil || got[0].Ref.Collection != "posts" {
		t.Errorf("collection draft ref = %+v", got[0].Ref)
	}
	if got[1].Ref != nil {
		t.Errorf("loose draft ref = %+v, want nil", got[1].Ref)
	}
	if e := oldDrafts(nil, now); e == nil || len(e) != 0 {
		t.Errorf("empty = %#v, want non-nil empty", e)
	}
}

func postsCollection(fields ...schema.Field) schema.Collection {
	return schema.Collection{Name: "posts", Path: "content/posts", Format: "yaml", Fields: fields}
}

func TestDescriptionField(t *testing.T) {
	f := func(names ...string) schema.Collection {
		var fs []schema.Field
		for _, n := range names {
			fs = append(fs, schema.Field{Name: n, Type: schema.String})
		}
		return postsCollection(fs...)
	}
	for _, c := range []struct {
		c    schema.Collection
		want string
	}{
		{f("title", "summary", "description"), "description"},
		{f("summary", "excerpt"), "summary"},
		{f("excerpt"), "excerpt"},
		{f("title"), ""},
	} {
		if got := descriptionField(c.c); got != c.want {
			t.Errorf("descriptionField = %q, want %q", got, c.want)
		}
	}
}

func TestMissingDescriptions(t *testing.T) {
	site := fstest.MapFS{
		"content/posts/a.md": {Data: []byte("---\ntitle: A\ndescription: fine\n---\nbody\n")},
		"content/posts/b.md": {Data: []byte("---\ntitle: B\ndescription: \"   \"\n---\nbody\n")},
		"content/posts/c.md": {Data: []byte("---\ntitle: C\n---\nbody\n")},
	}
	c := postsCollection(
		schema.Field{Name: "title", Type: schema.String},
		schema.Field{Name: "description", Type: schema.Text},
	)
	list, err := listEntries(site, c, nil, maxEntries)
	if err != nil {
		t.Fatal(err)
	}
	got, entries := missingDescriptions(c, list)
	if entries != 3 || len(got) != 2 {
		t.Fatalf("got %+v entries=%d", got, entries)
	}
	paths := map[string]HealthIssue{}
	for _, g := range got {
		paths[g.Ref.Path] = g
	}
	for _, p := range []string{"content/posts/b.md", "content/posts/c.md"} {
		g, ok := paths[p]
		if !ok || g.Check != "seo" || g.Detail != "No description" || g.Ref.Collection != "posts" {
			t.Errorf("%s = %+v", p, g)
		}
	}
	if paths["content/posts/c.md"].Title != "C" {
		t.Errorf("title = %q", paths["content/posts/c.md"].Title)
	}
}

func TestMissingDescriptionsSkipsCollectionWithoutField(t *testing.T) {
	site := fstest.MapFS{"content/posts/a.md": {Data: []byte("no front matter\n")}}
	c := postsCollection(schema.Field{Name: "title", Type: schema.String})
	list, err := listEntries(site, c, nil, maxEntries)
	if err != nil {
		t.Fatal(err)
	}
	got, entries := missingDescriptions(c, list)
	if len(got) != 0 || entries != 1 {
		t.Fatalf("got %+v entries=%d", got, entries)
	}
}

// omittingFS lists omitted files with size 0 and fails to open them, as a partial clone does.
type omittingFS struct {
	fstest.MapFS
	omitted map[string]bool
}

func (o omittingFS) Open(name string) (fs.File, error) {
	if o.omitted[name] {
		return nil, &fs.PathError{Op: "open", Path: name, Err: gitsync.ErrBlobNotLocal}
	}
	return o.MapFS.Open(name)
}

func (o omittingFS) ReadFile(name string) ([]byte, error) {
	if o.omitted[name] {
		return nil, &fs.PathError{Op: "open", Path: name, Err: gitsync.ErrBlobNotLocal}
	}
	return o.MapFS.ReadFile(name)
}

func TestLargeImages(t *testing.T) {
	kb := func(n int) []byte { return []byte(strings.Repeat("x", n<<10)) }
	site := omittingFS{
		MapFS: fstest.MapFS{
			"static/images/small.jpg": {Data: kb(400)},
			"static/images/edge.jpg":  {Data: kb(500)},
			"static/images/mid.jpg":   {Data: kb(700)},
			"static/images/lfs.jpg": {
				Data: []byte(
					"version https://git-lfs.github.com/spec/v1\noid sha256:abc\nsize 3000000\n",
				),
			},
			"static/images/huge.jpg":  {},
			"static/images/notes.txt": {Data: kb(900)},
			"cdn/ignored.jpg":         {Data: kb(900)},
		},
		omitted: map[string]bool{"static/images/huge.jpg": true},
	}
	used := map[string][]EntryRef{
		"static/images/mid.jpg": {{Collection: "posts", Path: "content/posts/a.md"}},
	}
	targets := []schema.Media{
		{Name: "m", Input: "static/images", Output: "/images", Storage: schema.StorageRepo},
		{Name: "s3", Output: "/cdn", Storage: schema.StorageS3},
	}
	got := largeImages(site, targets, used)
	if len(got) != 3 {
		t.Fatalf("got %+v", got)
	}
	huge, lfs, mid := got[0], got[1], got[2]
	if huge.File != "static/images/huge.jpg" || !huge.OverLimit || huge.Size != 0 ||
		huge.Detail != "over 1 MB" ||
		huge.Check != "largeImage" ||
		huge.Ref != nil {
		t.Errorf("huge = %+v", huge)
	}
	if lfs.File != "static/images/lfs.jpg" || lfs.Size != 3000000 || lfs.OverLimit ||
		lfs.Detail != "2.9 MB" {
		t.Errorf("lfs = %+v", lfs)
	}
	if mid.File != "static/images/mid.jpg" || mid.Size != 700<<10 || mid.OverLimit ||
		mid.Detail != "700 KB" ||
		len(mid.UsedBy) != 1 ||
		mid.Title != "mid.jpg" {
		t.Errorf("mid = %+v", mid)
	}
}

func TestLargeImagesNoTargets(t *testing.T) {
	if got := largeImages(fstest.MapFS{}, nil, nil); got == nil || len(got) != 0 {
		t.Errorf("got %#v, want non-nil empty", got)
	}
	// A target whose folder does not exist is not an error.
	got := largeImages(
		fstest.MapFS{},
		[]schema.Media{{Input: "nope", Storage: schema.StorageRepo}},
		nil,
	)
	if len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

func healthSite(n int) (fstest.MapFS, schema.Schema) {
	site := fstest.MapFS{}
	for i := 0; i < n; i++ {
		site["content/posts/p"+strings.Repeat("x", i%7)+string(rune('a'+i%26))+string(rune('a'+i/26%26))+string(rune('a'+i/676))+".md"] = &fstest.MapFile{
			Data: []byte("---\ntitle: T\n---\nbody\n"),
		}
	}
	sch := schema.Schema{
		Collections: []schema.Collection{
			postsCollection(
				schema.Field{Name: "title", Type: schema.String},
				schema.Field{Name: "description", Type: schema.String},
			),
		},
		Media: []schema.Media{
			{Name: "m", Input: "static/images", Output: "/images", Storage: schema.StorageRepo},
		},
	}
	return site, sch
}

func TestCheckHealthIn(t *testing.T) {
	now := time.Date(2026, 11, 18, 12, 0, 0, 0, time.UTC)
	site, sch := healthSite(0)
	site["content/posts/nodesc.md"] = &fstest.MapFile{
		Data: []byte("---\ntitle: N\n---\n![](/images/gone.png)\n"),
	}
	site["content/posts/ok.md"] = &fstest.MapFile{
		Data: []byte("---\ntitle: O\ndescription: d\n---\nbody\n"),
	}
	site["static/images/big.jpg"] = &fstest.MapFile{Data: []byte(strings.Repeat("x", 600<<10))}
	drafts := []DraftSummary{
		{
			Draft:     DraftRef{Name: "posts/old"},
			Title:     "Old",
			UpdatedAt: now.Add(-40 * 24 * time.Hour),
		},
		{Draft: DraftRef{Name: "posts/new"}, Title: "New", UpdatedAt: now.Add(-time.Hour)},
	}
	got, err := checkHealthIn(site, sch, "rev1", drafts, now)
	if err != nil {
		t.Fatal(err)
	}
	var checks []string
	for _, i := range got.Issues {
		checks = append(checks, i.Check)
	}
	if strings.Join(checks, ",") != "draft,seo,largeImage,missingImage" {
		t.Errorf("checks = %v", checks)
	}
	if got.Entries != 2 || got.Rev != "rev1" || !got.CheckedAt.Equal(now) || got.Truncated {
		t.Errorf("report = %+v", got)
	}
}

func TestCheckHealthInCaps(t *testing.T) {
	site, sch := healthSite(520)
	got, err := checkHealthIn(site, sch, "r", nil, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Issues) != maxIssuesPerCheck || !got.Truncated || got.Entries != 520 {
		t.Errorf("issues=%d truncated=%v entries=%d", len(got.Issues), got.Truncated, got.Entries)
	}
}

func TestCheckHealthEmptySite(t *testing.T) {
	got, err := checkHealthIn(fstest.MapFS{}, schema.Schema{}, "r", nil, time.Now())
	if err != nil || got.Issues == nil || len(got.Issues) != 0 || got.Entries != 0 {
		t.Errorf("got %#v, err %v", got, err)
	}
}

func TestCheckHealthService(t *testing.T) {
	_, _, s, site := contentSite(t)
	editHello(t, s, site.ID, "Fresh")
	got, err := s.CheckHealth(site.ID)
	if err != nil {
		t.Fatalf("CheckHealth: %v", err)
	}
	if got.Rev == "" || got.Issues == nil || got.Entries == 0 {
		t.Errorf("report = %+v", got)
	}
	for _, i := range got.Issues {
		if i.Check == "draft" {
			t.Errorf("fresh draft reported old: %+v", i)
		}
	}
}

func TestLargeImagesOverlappingTargetsAndCount(t *testing.T) {
	site := fstest.MapFS{"static/images/sub/a.jpg": {Data: []byte(strings.Repeat("x", 600<<10))}}
	targets := []schema.Media{
		{Name: "a", Input: "static/images", Storage: schema.StorageRepo},
		{Name: "b", Input: "static/images/sub", Storage: schema.StorageRepo},
	}
	used := map[string][]EntryRef{
		"static/images/sub/a.jpg": {
			{Path: "1"},
			{Path: "2"},
			{Path: "3"},
			{Path: "4"},
			{Path: "5"},
		},
	}
	got := largeImages(site, targets, used)
	if len(got) != 1 || len(got[0].UsedBy) != 3 || got[0].UsedByCount != 5 {
		t.Errorf("got %+v", got)
	}
}
