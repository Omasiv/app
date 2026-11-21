package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

// pushFiles commits the files to the remote's main from a separate CLI clone
// and returns the new revision.
func pushFiles(t *testing.T, url string, files map[string]string) string {
	t.Helper()
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	for name, content := range files {
		p := filepath.Join(w, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	cli(t, w, "add", "-A")
	cli(t, w, "commit", "-m", "push files")
	cli(t, w, "push", "origin", "HEAD:main")
	return cli(t, w, "rev-parse", "HEAD")
}

// siteWith adds the seeded site, pushes the files to it and syncs.
func siteWith(t *testing.T, files map[string]string) (*Service, SiteSummary) {
	t.Helper()
	_, url := seed(t)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatalf("AddSite: %v", err)
	}
	if len(files) > 0 {
		pushFiles(t, url, files)
		if _, err := s.Sync(context.Background(), site.ID); err != nil {
			t.Fatalf("Sync: %v", err)
		}
	}
	return s, site
}

func describeSchema(s Schema) string {
	var cs []string
	for _, c := range s.Collections {
		var fs []string
		for _, f := range c.Fields {
			fs = append(fs, f.Name+":"+string(f.Type))
		}
		cs = append(cs, fmt.Sprintf("%s@%s[%s]", c.Name, c.Path, strings.Join(fs, " ")))
	}
	return fmt.Sprintf("%s %q %q %s", s.Source, s.SourcePath, s.Generator, strings.Join(cs, ", "))
}

const (
	inferredPosts   = `inferred "" "generic" posts@content/posts[title:string body:markdown]`
	pressroomConfig = "version: 1\ncollections:\n  - name: blog\n    path: content/posts\n    fields:\n      - {name: title, type: string, required: true}\n"
	pagesConfig     = "content:\n  - name: pages\n    type: collection\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n"
	decapConfig     = "collections:\n  - name: decap\n    folder: content/posts\n    fields:\n      - {name: title, widget: string}\n"
)

func TestGetSchemaInfersWithoutConfig(t *testing.T) {
	s, site := siteWith(t, nil)
	got, err := s.GetSchema(site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d := describeSchema(got); d != inferredPosts {
		t.Errorf("GetSchema = %s", d)
	}
	if c := got.Collections[0]; c.Filename != "{slug}.md" || c.Format != schema.YAMLFrontmatter ||
		c.Label != "Posts" {
		t.Errorf("collection = %+v", c)
	}
	proposed, err := s.ProposeSchema(site.ID)
	if err != nil || !reflect.DeepEqual(proposed, got) {
		t.Errorf("ProposeSchema = %+v, %v", proposed, err)
	}
	// The JSON the shells see.
	b, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{`"source":"inferred"`, `"generator":"generic"`, `"collections":[{"name":"posts"`, `"filename":"{slug}.md"`, `"type":"markdown"`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("JSON %s lacks %s", b, want)
		}
	}
}

func TestGetSchemaReadsConfigAfterSync(t *testing.T) {
	_, url := seed(t)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	pushFiles(t, url, map[string]string{"pressroom.yml": pressroomConfig})

	// GetSchema does not use the network: it still sees the revision it has.
	got, err := s.GetSchema(site.ID)
	if err != nil || describeSchema(got) != inferredPosts {
		t.Errorf("before Sync: %s, %v", describeSchema(got), err)
	}
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	got, err = s.GetSchema(site.ID)
	if want := `pressroom.yml "pressroom.yml" "" blog@content/posts[title:string]`; err != nil ||
		describeSchema(got) != want {
		t.Fatalf("after Sync: %s, %v", describeSchema(got), err)
	}
	if !got.Collections[0].Fields[0].Required {
		t.Error("title should be required")
	}
	// A proposal ignores the config.
	proposed, err := s.ProposeSchema(site.ID)
	if err != nil || describeSchema(proposed) != inferredPosts {
		t.Errorf("ProposeSchema: %s, %v", describeSchema(proposed), err)
	}
}

func TestGetSchemaPrecedenceOverGit(t *testing.T) {
	s, site := siteWith(
		t,
		map[string]string{".pages.yml": pagesConfig, "static/admin/config.yml": decapConfig},
	)
	got, err := s.GetSchema(site.ID)
	if err != nil || got.Source != schema.SourcePagesCMS || got.SourcePath != ".pages.yml" ||
		got.Collections[0].Name != "pages" {
		t.Errorf("GetSchema = %s, %v", describeSchema(got), err)
	}
	s, site = siteWith(t, map[string]string{"static/admin/config.yml": decapConfig})
	got, err = s.GetSchema(site.ID)
	if err != nil || got.Source != schema.SourceDecap ||
		got.SourcePath != "static/admin/config.yml" {
		t.Errorf("GetSchema = %s, %v", describeSchema(got), err)
	}
}

func TestGetSchemaBrokenConfig(t *testing.T) {
	s, site := siteWith(
		t,
		map[string]string{
			"pressroom.yml": "version: 1\ncollections: {a: 1}\n",
			".pages.yml":    pagesConfig,
		},
	)
	got, err := s.GetSchema(site.ID)
	if !errors.Is(err, schema.ErrConfig) || !strings.Contains(err.Error(), "pressroom.yml") ||
		!strings.Contains(err.Error(), "line 2") {
		t.Errorf("GetSchema err = %v", err)
	}
	if len(got.Collections) != 0 || got.Source != "" {
		t.Errorf("a schema came back with the error: %+v", got)
	}
	proposed, err := s.ProposeSchema(site.ID)
	if err != nil || describeSchema(proposed) != inferredPosts {
		t.Errorf("ProposeSchema: %s, %v", describeSchema(proposed), err)
	}
}

// Review Focus 1: a config of 1 MiB or more is left out of the partial clone.
// That must be reported, not papered over with an inferred schema.
func TestGetSchemaConfigNotInClone(t *testing.T) {
	const head = "version: 1\ncollections: []\n# "
	for _, size := range []int{1 << 20, 1<<20 + 1} { // the clone's limit leaves out blobs of exactly 1 MiB too
		huge := head + strings.Repeat("x", size-len(head)-1) + "\n"
		s, site := siteWith(t, map[string]string{"pressroom.yml": huge})
		got, err := s.GetSchema(site.ID)
		if !errors.Is(err, schema.ErrConfig) || !strings.Contains(err.Error(), "pressroom.yml") {
			t.Errorf("%d bytes: GetSchema = %s, %v", len(huge), describeSchema(got), err)
		}
		// The message says why in plain words, not only in git's.
		if err == nil || !strings.Contains(err.Error(), "too large") ||
			!strings.Contains(err.Error(), "1024 KiB") {
			t.Errorf("%d bytes: error does not say the file is too large: %v", len(huge), err)
		}
	}
	// One byte under the limit is local and loads.
	ok := "version: 1\ncollections:\n  - {name: blog, path: content/posts, fields: []}\n# "
	ok += strings.Repeat("x", 1<<20-1-len(ok)-1) + "\n"
	s, site := siteWith(t, map[string]string{"pressroom.yml": ok})
	if got, err := s.GetSchema(site.ID); err != nil || got.Source != schema.SourcePressroom {
		t.Errorf("%d bytes: GetSchema = %s, %v", len(ok), describeSchema(got), err)
	}
}

// Review Focus 3: a config that is a symlink is not read.
func TestGetSchemaSymlinkedConfigIsNotRead(t *testing.T) {
	_, url := seed(t)
	s := newService(t, t.TempDir())
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	w := t.TempDir()
	cli(t, w, "clone", url, ".")
	os.WriteFile(filepath.Join(w, "real.yml"), []byte(pressroomConfig), 0o644)
	if err := os.Symlink("real.yml", filepath.Join(w, "pressroom.yml")); err != nil {
		t.Fatal(err)
	}
	cli(t, w, "add", "-A")
	cli(t, w, "commit", "-m", "symlinked config")
	cli(t, w, "push", "origin", "HEAD:main")
	if _, err := s.Sync(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSchema(site.ID)
	if err != nil || describeSchema(got) != inferredPosts {
		t.Errorf("GetSchema = %s, %v", describeSchema(got), err)
	}
}

func TestSchemaUnknownSite(t *testing.T) {
	s := newService(t, t.TempDir())
	if _, err := s.GetSchema("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("GetSchema(missing) err = %v", err)
	}
	if _, err := s.ProposeSchema("missing"); !errors.Is(err, ErrNotFound) {
		t.Errorf("ProposeSchema(missing) err = %v", err)
	}
}

func TestGetSchemaAfterRestart(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	site, err := newService(t, dir).AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	got, err := newService(t, dir).GetSchema(site.ID)
	if err != nil || describeSchema(got) != inferredPosts {
		t.Errorf("after restart: %s, %v", describeSchema(got), err)
	}
}

// Review Focus 2: no clone, no panic.
func TestGetSchemaMissingClone(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	site, err := newService(t, dir).AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	os.RemoveAll(filepath.Join(dir, "sites", site.ID))
	s := newService(t, dir)
	if _, err := s.GetSchema(site.ID); err == nil || errors.Is(err, ErrNotFound) {
		t.Errorf("GetSchema with clone gone err = %v, want a non-ErrNotFound error", err)
	}
	if _, err := s.ProposeSchema(site.ID); err == nil {
		t.Error("ProposeSchema with clone gone: want an error")
	}
}

// Review Focus 4: reads and fetches on one site do not race, and every read
// sees one whole revision. Each push rewrites both posts to carry the same
// new key, so a schema mixing two revisions would show two such keys, or one
// that is not in every file.
func TestGetSchemaDuringSync(t *testing.T) {
	_, url := seed(t)
	s := newService(t, t.TempDir())
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	check := func(got Schema) error {
		if len(got.Collections) != 1 {
			return fmt.Errorf("collections: %s", describeSchema(got))
		}
		var gens []Field
		for _, f := range got.Collections[0].Fields {
			if strings.HasPrefix(f.Name, "gen") {
				gens = append(gens, f)
			}
		}
		if len(gens) > 1 || (len(gens) == 1 && !gens[0].Required) {
			return fmt.Errorf("a schema read across two revisions: %s", describeSchema(got))
		}
		return nil
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})
	errs := make(chan error, 1000)
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for round := 0; ; round++ {
				select {
				case <-stop:
					if round >= 5 {
						return
					}
				default:
				}
				if i%3 == 0 {
					if _, err := s.Sync(ctx, site.ID); err != nil {
						errs <- fmt.Errorf("Sync: %w", err)
						return
					}
					continue
				}
				got, err := s.GetSchema(site.ID)
				if err == nil {
					err = check(got)
				}
				if err != nil {
					errs <- fmt.Errorf("GetSchema: %w", err)
					return
				}
			}
		}()
	}
	for i := range 4 {
		post := fmt.Sprintf("---\ngen%d: true\n---\n", i)
		pushFiles(
			t,
			url,
			map[string]string{"content/posts/hello.md": post, "content/posts/second.md": post},
		)
	}
	close(stop)
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
	// The last revision is what a final sync shows.
	if _, err := s.Sync(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	got, err := s.GetSchema(site.ID)
	if want := `inferred "" "generic" posts@content/posts[gen3:boolean body:markdown]`; err != nil ||
		describeSchema(got) != want {
		t.Errorf("after the last push: %s, %v", describeSchema(got), err)
	}
}

// A clone whose publish branch was never fetched says so.
func TestGetSchemaBranchNotFetched(t *testing.T) {
	_, url := seed(t)
	dir := t.TempDir()
	s := newService(t, dir)
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	cli(t, filepath.Join(dir, "sites", site.ID), "update-ref", "-d", "refs/remotes/origin/main")
	for name, call := range map[string]func(string) (Schema, error){"GetSchema": s.GetSchema, "ProposeSchema": s.ProposeSchema} {
		_, err := call(site.ID)
		if err == nil || errors.Is(err, ErrNotFound) || !strings.Contains(err.Error(), `"main"`) ||
			!strings.Contains(err.Error(), "not been fetched") {
			t.Errorf(
				"%s err = %v; want one that names the branch and is not ErrNotFound",
				name,
				err,
			)
		}
	}
}
