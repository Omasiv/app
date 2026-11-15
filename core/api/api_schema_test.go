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
	site, err := s.AddSite(context.Background(), url, "main")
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
	if c := got.Collections[0]; c.Filename != "{slug}.md" || c.Format != schema.YAMLFrontmatter || c.Label != "Posts" {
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
	site, err := s.AddSite(context.Background(), url, "main")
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
	if want := `pressroom.yml "pressroom.yml" "" blog@content/posts[title:string]`; err != nil || describeSchema(got) != want {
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
	s, site := siteWith(t, map[string]string{".pages.yml": pagesConfig, "static/admin/config.yml": decapConfig})
	got, err := s.GetSchema(site.ID)
	if err != nil || got.Source != schema.SourcePagesCMS || got.SourcePath != ".pages.yml" || got.Collections[0].Name != "pages" {
		t.Errorf("GetSchema = %s, %v", describeSchema(got), err)
	}
	s, site = siteWith(t, map[string]string{"static/admin/config.yml": decapConfig})
	got, err = s.GetSchema(site.ID)
	if err != nil || got.Source != schema.SourceDecap || got.SourcePath != "static/admin/config.yml" {
		t.Errorf("GetSchema = %s, %v", describeSchema(got), err)
	}
}

func TestGetSchemaBrokenConfig(t *testing.T) {
	s, site := siteWith(t, map[string]string{"pressroom.yml": "version: 1\ncollections: {a: 1}\n", ".pages.yml": pagesConfig})
	got, err := s.GetSchema(site.ID)
	if !errors.Is(err, schema.ErrConfig) || !strings.Contains(err.Error(), "pressroom.yml") || !strings.Contains(err.Error(), "line 2") {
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
	site, err := s.AddSite(context.Background(), url, "main")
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
	site, err := newService(t, dir).AddSite(context.Background(), url, "main")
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
	site, err := newService(t, dir).AddSite(context.Background(), url, "main")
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

// Review Focus 4: reads and fetches on one site do not race.
func TestGetSchemaDuringSync(t *testing.T) {
	_, url := seed(t)
	s := newService(t, t.TempDir())
	ctx := context.Background()
	site, err := s.AddSite(ctx, url, "main")
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	errs := make(chan error, 100)
	for i := range 12 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 5 {
				if i%3 == 0 {
					if _, err := s.Sync(ctx, site.ID); err != nil {
						errs <- fmt.Errorf("Sync: %w", err)
					}
					continue
				}
				got, err := s.GetSchema(site.ID)
				if err != nil {
					errs <- fmt.Errorf("GetSchema: %w", err)
				} else if len(got.Collections) != 1 {
					errs <- fmt.Errorf("GetSchema: %s", describeSchema(got))
				}
			}
		}()
	}
	for i := range 3 {
		pushPost(t, url, fmt.Sprintf("p%d.md", i))
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Error(err)
	}
}
