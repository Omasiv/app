package schema

import (
	"errors"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestLoadPrecedence(t *testing.T) {
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	const (
		pressroom = "version: 1\ncollections:\n  - name: pressroom\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n"
		pages     = "content:\n  - name: pages\n    type: collection\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n"
		decap     = "backend: {name: git-gateway}\ncollections:\n  - name: decap\n    folder: content/posts\n    fields:\n      - {name: title, widget: string}\n"
	)
	site := fstest.MapFS{
		"pressroom.yml":           file(pressroom),
		".pages.yml":              file(pages),
		"static/admin/config.yml": file(decap),
		"content/posts/a.md":      yamlFile("title: A"),
	}
	check := func(what string, source Source, path, collection string) {
		t.Helper()
		s, err := Load(site)
		if err != nil {
			t.Fatalf("%s: %v", what, err)
		}
		if s.Source != source || s.SourcePath != path || len(s.Collections) != 1 ||
			s.Collections[0].Name != collection {
			t.Errorf(
				"%s: source %q, path %q, collections %q",
				what,
				s.Source,
				s.SourcePath,
				describe(s.Collections),
			)
		}
	}
	check("all three", SourcePressroom, "pressroom.yml", "pressroom")
	site["pressroom.yaml"] = site["pressroom.yml"]
	delete(site, "pressroom.yml")
	check("pressroom.yaml", SourcePressroom, "pressroom.yaml", "pressroom")
	delete(site, "pressroom.yaml")
	check("no pressroom.yml", SourcePagesCMS, ".pages.yml", "pages")
	site[".pages.yaml"] = site[".pages.yml"]
	delete(site, ".pages.yml")
	check(".pages.yaml", SourcePagesCMS, ".pages.yaml", "pages")
	delete(site, ".pages.yaml")
	check("only decap", SourceDecap, "static/admin/config.yml", "decap")
	for _, p := range []string{"public/admin/config.yml", "admin/config.yml", "src/admin/config.yml"} {
		delete(site, "static/admin/config.yml")
		site[p] = file(decap)
		check(p, SourceDecap, p, "decap")
		delete(site, p)
	}
	check("no config", SourceInferred, "", "posts")

	// A folder with a config file's name is not a config.
	site["pressroom.yml/x"] = file("")
	check("pressroom.yml is a folder", SourceInferred, "", "posts")

	for _, tt := range []struct {
		fixture   string
		source    Source
		generator string
		n         int
	}{
		{"pages-cms", SourcePagesCMS, "", 2},
		{"decap", SourceDecap, "", 2},
		{"hugo", SourceInferred, "hugo", 1},
	} {
		s, err := Load(os.DirFS(fixtures + tt.fixture))
		if err != nil || s.Source != tt.source || s.Generator != tt.generator ||
			len(s.Collections) != tt.n {
			t.Errorf(
				"%s: source %q, generator %q, %d collections, err %v",
				tt.fixture,
				s.Source,
				s.Generator,
				len(s.Collections),
				err,
			)
		}
		if err := s.Validate(); err != nil {
			t.Errorf("%s: %v", tt.fixture, err)
		}
	}
}

func TestLoadBrokenConfigIsAnError(t *testing.T) { // Review Focus 1 and 2
	file := func(s string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(s)} }
	const (
		pages = "content:\n  - name: pages\n    type: collection\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n"
		decap = "collections:\n  - name: decap\n    folder: content/posts\n    fields:\n      - {name: title, widget: string}\n"
	)
	tests := []struct {
		name   string
		site   fstest.MapFS
		prefix string
		has    string
	}{
		{
			"pressroom.yml of the wrong shape",
			fstest.MapFS{
				"pressroom.yml": file("version: 1\ncollections: {a: 1}\n"),
				".pages.yml":    file(pages),
			},
			"pressroom.yml:", "line 2",
		},
		{
			".pages.yml of the wrong shape",
			fstest.MapFS{
				".pages.yml":              file("content: 5\n"),
				"static/admin/config.yml": file(decap),
			},
			".pages.yml:", "line 1",
		},
		{
			"decap config that is not YAML",
			fstest.MapFS{
				"admin/config.yml":   file("collections: [unclosed\n"),
				"content/posts/a.md": yamlFile("title: A"),
			},
			"admin/config.yml:", "",
		},
		{
			"a field with no name",
			fstest.MapFS{
				"pressroom.yml": file(
					"version: 1\ncollections:\n  - name: a\n    path: a\n    fields:\n      - {type: string}\n",
				),
			},
			"pressroom.yml:", "line 6",
		},
		{
			"a path that leaves the site",
			fstest.MapFS{
				"pressroom.yml": file("version: 1\ncollections:\n  - name: a\n    path: ../a\n"),
			},
			"pressroom.yml:", "",
		},
	}
	for _, tt := range tests {
		s, err := Load(tt.site)
		if !errors.Is(err, ErrConfig) {
			t.Errorf("%s: err = %v, schema %+v", tt.name, err, s)
			continue
		}
		if !strings.HasPrefix(err.Error(), tt.prefix) || !strings.Contains(err.Error(), tt.has) {
			t.Errorf("%s: error %q, want prefix %q and %q", tt.name, err, tt.prefix, tt.has)
		}
		if len(s.Collections) != 0 || s.Source != "" {
			t.Errorf("%s: a schema came back with the error: %+v", tt.name, s)
		}
	}
}

func TestLoadEmptySite(t *testing.T) {
	s, err := Load(fstest.MapFS{})
	if err != nil || s.Source != SourceInferred || s.Generator != "generic" ||
		s.Collections == nil ||
		len(s.Collections) != 0 {
		t.Errorf("empty site: %+v, %v", s, err)
	}

	// An empty config file is a broken config, not a reason to infer.
	_, err = Load(
		fstest.MapFS{"pressroom.yml": {Data: nil}, "content/posts/a.md": yamlFile("title: A")},
	)
	if !errors.Is(err, ErrConfig) || !strings.HasPrefix(err.Error(), "pressroom.yml:") {
		t.Errorf("empty pressroom.yml: %v", err)
	}

	// A config too large to be one is refused, not read.
	huge := &fstest.MapFile{
		Data: []byte("version: 1\n# " + strings.Repeat("x", MaxConfigBytes) + "\n"),
	}
	if _, err = Load(fstest.MapFS{"pressroom.yml": huge}); !errors.Is(err, ErrConfig) ||
		!strings.Contains(err.Error(), "pressroom.yml") {
		t.Errorf("huge pressroom.yml: %v", err)
	}
}

func TestDataFilesSkipLists(t *testing.T) {
	s, err := Load(fstest.MapFS{
		"_config.yml":            {Data: []byte("title: X\n")},
		"_data/navigation.yml":   {Data: []byte("- title: Home\n  url: /\n")},
		"_data/site.yml":         {Data: []byte("tagline: hi\n")},
		"_posts/2026-01-01-a.md": {Data: []byte("---\ntitle: A\n---\n")},
	})
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range s.Files {
		names = append(names, f.Name)
	}
	if strings.Join(names, ",") != "site,data/site" {
		t.Fatalf("files = %v", names)
	}
}
