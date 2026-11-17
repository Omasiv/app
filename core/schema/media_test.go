package schema

import (
	"errors"
	"reflect"
	"testing"
	"testing/fstest"
)

const pagesContent = "content:\n  - name: posts\n    type: collection\n    path: content/posts\n    fields:\n      - name: title\n        type: string\n"

func TestMediaFromConfigs(t *testing.T) {
	for _, c := range []struct {
		name  string
		parse func([]byte) (Schema, error)
		in    string
		want  *Media
	}{
		{"pages string", ParsePagesCMS, "media: static/images\n" + pagesContent, &Media{Input: "static/images", Output: "/static/images", Storage: StorageRepo}},
		{"pages map", ParsePagesCMS, "media:\n  input: static/media/\n  output: /media\n" + pagesContent, &Media{Input: "static/media", Output: "/media", Storage: StorageRepo}},
		{"pages list", ParsePagesCMS, "media:\n  - name: images\n    input: public/img\n    output: img\n  - name: files\n    input: public/files\n" + pagesContent, &Media{Input: "public/img", Output: "/img", Storage: StorageRepo}},
		{"pages none", ParsePagesCMS, pagesContent, nil},
		{"decap", ParseDecap, "media_folder: static/uploads\npublic_folder: /uploads\ncollections:\n  - name: posts\n    folder: content/posts\n    fields:\n      - {name: title, widget: string}\n", &Media{Input: "static/uploads", Output: "/uploads", Storage: StorageRepo}},
		{"decap no public", ParseDecap, "media_folder: assets/img\ncollections:\n  - name: posts\n    folder: content/posts\n    fields:\n      - {name: title, widget: string}\n", &Media{Input: "assets/img", Output: "/assets/img", Storage: StorageRepo}},
		{"pressroom repo", ParsePressroom, "version: 1\nmedia:\n  input: static/images\n  output: /images\n  maxWidth: 1600\ncollections:\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n", &Media{Input: "static/images", Output: "/images", Storage: StorageRepo, MaxWidth: 1600}},
		{"pressroom s3", ParsePressroom, "version: 1\nmedia:\n  storage: s3\n  s3:\n    endpoint: https://acc.r2.cloudflarestorage.com/\n    bucket: site\n    region: auto\n    publicUrl: https://img.example.com/\n    prefix: /{year}/{month}/\ncollections:\n  - name: posts\n    path: content/posts\n    fields:\n      - {name: title, type: string}\n",
			&Media{Storage: StorageS3, S3: &S3Config{Endpoint: "https://acc.r2.cloudflarestorage.com", Bucket: "site", Region: "auto", PublicURL: "https://img.example.com", Prefix: "{year}/{month}"}}},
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
		want  *Media
	}{
		{map[string]*fstest.MapFile{"content/posts/a.md": post, "static/images/x.png": {}}, &Media{Input: "static/images", Output: "/images", Storage: StorageRepo, Inferred: true}},
		{map[string]*fstest.MapFile{"content/posts/a.md": post, "assets/images/x.png": {}}, &Media{Input: "assets/images", Output: "/assets/images", Storage: StorageRepo, Inferred: true}},
		{map[string]*fstest.MapFile{"content/posts/a.md": post, "public/favicon.ico": {}}, &Media{Input: "public/images", Output: "/images", Storage: StorageRepo, Inferred: true}},
		{map[string]*fstest.MapFile{"content/posts/a.md": post}, nil},
		// A config with media wins over guessing.
		{map[string]*fstest.MapFile{".pages.yml": {Data: []byte("media: uploads\n" + pagesContent)}, "content/posts/a.md": post, "static/images/x.png": {}}, &Media{Input: "uploads", Output: "/uploads", Storage: StorageRepo}},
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
