package schema

import (
	"errors"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

const pagesContent = "content:\n  - name: posts\n    type: collection\n    path: content/posts\n    fields:\n      - name: title\n        type: string\n"

func TestMediaFromConfigs(t *testing.T) {
	for _, c := range []struct {
		name  string
		parse func([]byte) (Schema, error)
		in    string
		want  []Media
	}{
		{"pages string", ParsePagesCMS, "media: static/images\n" + pagesContent, []Media{{Name: "default", Input: "static/images", Output: "/static/images", Storage: StorageRepo}}},
		{"pages map", ParsePagesCMS, "media:\n  input: static/media/\n  output: /media\n" + pagesContent, []Media{{Name: "default", Input: "static/media", Output: "/media", Storage: StorageRepo}}},
		{"pages list", ParsePagesCMS, "media:\n  - name: images\n    input: public/img\n    output: img\n  - name: files\n    input: public/files\n" + pagesContent, []Media{{Name: "images", Input: "public/img", Output: "/img", Storage: StorageRepo}, {Name: "files", Input: "public/files", Output: "/public/files", Storage: StorageRepo}}},
		{"pages none", ParsePagesCMS, pagesContent, nil},
		{"decap", ParseDecap, "media_folder: static/uploads\npublic_folder: /uploads\ncollections:\n  - name: posts\n    folder: content/posts\n    fields:\n      - {name: title, widget: string}\n", []Media{{Name: "default", Input: "static/uploads", Output: "/uploads", Storage: StorageRepo}}},
		{"decap no public", ParseDecap, "media_folder: assets/img\ncollections:\n  - name: posts\n    folder: content/posts\n    fields:\n      - {name: title, widget: string}\n", []Media{{Name: "default", Input: "assets/img", Output: "/assets/img", Storage: StorageRepo}}},
		{"pressroom repo", ParsePressroom, "version: 1\nmedia:\n  input: static/images\n  output: /images\n  maxWidth: 1600\ncollections:\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n", []Media{{Name: "default", Input: "static/images", Output: "/images", Storage: StorageRepo, MaxWidth: 1600}}},
		{
			"pressroom s3", ParsePressroom, "version: 1\nmedia:\n  storage: s3\n  s3:\n    endpoint: https://acc.r2.cloudflarestorage.com/\n    bucket: site\n    region: auto\n    publicUrl: https://img.example.com/\n    prefix: /{year}/{month}/\ncollections:\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n",
			[]Media{{Name: "default", Storage: StorageS3, S3: &S3Config{Endpoint: "https://acc.r2.cloudflarestorage.com", Bucket: "site", PublicURL: "https://img.example.com", Prefix: "{year}/{month}"}}},
		},
	} {
		s, err := c.parse([]byte(c.in))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		if !reflect.DeepEqual(s.Media, c.want) {
			t.Errorf("%s: media = %+v, want %+v", c.name, s.Media, c.want)
		}
	}
}

func TestMediaInvalid(t *testing.T) {
	coll := "collections:\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n"
	for _, in := range []string{
		"version: 1\nmedia:\n  input: ../outside\n" + coll,
		"version: 1\nmedia:\n  storage: s3\n" + coll,
		"version: 1\nmedia:\n  storage: ftp\n" + coll,
		"version: 1\nmedia:\n  storage: s3\n  s3: {endpoint: ftp://x, bucket: b, publicUrl: https://p}\n" + coll,
	} {
		if _, err := ParsePressroom([]byte(in)); !errors.Is(err, ErrConfig) {
			t.Errorf("%q: err = %v, want ErrConfig", in, err)
		}
	}
}

func TestMediaGuessed(t *testing.T) {
	post := &fstest.MapFile{Data: []byte("---\ntitle: x\n---\n")}
	for _, c := range []struct {
		files map[string]*fstest.MapFile
		want  []Media
	}{
		{map[string]*fstest.MapFile{"content/posts/a.md": post, "static/images/x.png": {}}, []Media{{Name: "default", Input: "static/images", Output: "/images", Storage: StorageRepo, Inferred: true}}},
		{map[string]*fstest.MapFile{"content/posts/a.md": post, "assets/images/x.png": {}}, []Media{{Name: "default", Input: "assets/images", Output: "/assets/images", Storage: StorageRepo, Inferred: true}}},
		{map[string]*fstest.MapFile{"content/posts/a.md": post, "public/favicon.ico": {}}, []Media{{Name: "default", Input: "public/images", Output: "/images", Storage: StorageRepo, Inferred: true}}},
		{map[string]*fstest.MapFile{"content/posts/a.md": post}, nil},
		// A config with media wins over guessing.
		{map[string]*fstest.MapFile{".pages.yml": {Data: []byte("media: uploads\n" + pagesContent)}, "content/posts/a.md": post, "static/images/x.png": {}}, []Media{{Name: "default", Input: "uploads", Output: "/uploads", Storage: StorageRepo}}},
	} {
		s, err := Load(fstest.MapFS(c.files))
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(s.Media, c.want) {
			t.Errorf("%v: media = %+v, want %+v", c.files, s.Media, c.want)
		}
	}
}

func TestMediaTargets(t *testing.T) {
	cfg := "version: 1\nmedia:\n  - name: images\n    input: static/images\n  - name: covers\n    storage: s3\n    s3: {bucket: b, publicUrl: https://cdn.example.com}\ncollections:\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: cover, type: image, media: covers}\n      - {name: body, type: markdown}\n"
	s, err := ParsePressroom([]byte(cfg))
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Media) != 2 || s.Media[0].Name != "images" || s.Media[1].Name != "covers" ||
		s.Media[1].S3.Endpoint != "" {
		t.Fatalf("media = %+v", s.Media)
	}
	if s.Collections[0].Fields[0].Media != "covers" {
		t.Errorf("cover field media = %q", s.Collections[0].Fields[0].Media)
	}
	pages := "media:\n  - name: images\n    input: static/images\n  - name: files\n    input: static/files\ncontent:\n  - name: posts\n    type: collection\n    path: content/posts\n    fields:\n      - name: cover\n        type: image\n        options: {media: files}\n"
	ps, err := ParsePagesCMS([]byte(pages))
	if err != nil {
		t.Fatal(err)
	}
	if ps.Collections[0].Fields[0].Media != "files" {
		t.Errorf("pages cover media = %q", ps.Collections[0].Fields[0].Media)
	}
	for name, bad := range map[string]string{
		"unknown target": strings.Replace(cfg, "media: covers}", "media: nope}", 1),
		"duplicate":      strings.Replace(cfg, "name: covers", "name: images", 1),
		"s3 no bucket":   strings.Replace(cfg, "bucket: b, ", "", 1),
	} {
		if _, err := ParsePressroom([]byte(bad)); !errors.Is(err, ErrConfig) {
			t.Errorf("%s: err = %v, want ErrConfig", name, err)
		}
	}
}

func TestWriteMediaChangesOnlyTheMediaKey(t *testing.T) {
	src := "# my site\nversion: 1\nmedia:\n  input: static/img\ncollections:\n  - name: posts   # keep me\n    path: content/posts\n    fields: [{name: title, type: string}]\nfiles: []\n"
	old, err := ParsePressroom([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	got, err := WriteMedia(
		[]byte(src),
		old.Collections,
		[]Media{
			{Name: "images", Input: "public/images", Storage: StorageRepo},
			{
				Name:    "cdn",
				Storage: StorageS3,
				S3:      &S3Config{Bucket: "b", PublicURL: "https://x.example"},
			},
		},
	)
	if err != nil {
		t.Fatal(err)
	}
	want := "# my site\nversion: 1\n"
	if !strings.HasPrefix(string(got), want) ||
		!strings.Contains(
			string(got),
			"collections:\n  - name: posts   # keep me\n    path: content/posts\n    fields: [{name: title, type: string}]\nfiles: []\n",
		) {
		t.Fatalf("other lines changed:\n%s", got)
	}
	if strings.Contains(string(got), "static/img") ||
		!strings.Contains(string(got), "public/images") {
		t.Fatalf("media not replaced:\n%s", got)
	}
}
