package datafile

import (
	"strings"
	"testing"
)

type op struct {
	key string
	val any
	del bool
}

func apply(t *testing.T, f *File, ops []op) {
	t.Helper()
	for _, o := range ops {
		var err error
		if o.del {
			err = f.Delete(o.key)
		} else {
			err = f.Set(o.key, o.val)
		}
		if err != nil {
			t.Fatalf("%s: %v", o.key, err)
		}
	}
}

func TestGolden(t *testing.T) {
	for _, c := range []struct {
		name, file, section, src string
		ops                      []op
		want                     string
		fields                   string // a key=value the file must show
	}{
		{
			name: "yaml whole file", file: "_data/site.yml",
			src:  "# Site\ntitle: Old # keep\nnav:\n  - Home\n  - About\nfooter: x\n",
			ops:  []op{{key: "title", val: "New"}, {key: "extra", val: true}},
			want: "# Site\ntitle: New # keep\nnav:\n  - Home\n  - About\nfooter: x\nextra: true\n",
		},
		{
			name: "toml section", file: "hugo.toml", section: "params",
			src:  "baseURL = 'https://x/'\ntitle = 'Blog'\n\n[params]\n  # The author\n  author = 'Sid'\n  showToc = true\n\n[params.social]\n  github = 'sid'\n\n[menu]\n",
			ops:  []op{{key: "author", val: "Sam"}, {key: "showToc", del: true}},
			want: "baseURL = 'https://x/'\ntitle = 'Blog'\n\n[params]\n  # The author\n  author = 'Sam'\n\n[params.social]\n  github = 'sid'\n\n[menu]\n",
		},
		{
			name: "toml section added", file: "config.toml", section: "extra",
			src:  "title = \"Blog\"\n",
			ops:  []op{{key: "author", val: "Sid"}},
			want: "title = \"Blog\"\n\n[extra]\nauthor = \"Sid\"\n",
		},
		{
			name: "yaml section", file: "hugo.yaml", section: "params",
			src:  "title: Blog\nparams:\n    author: Sid   # me\n    links:\n      - a\n# after\nmenu: {}\n",
			ops:  []op{{key: "author", val: "Sam"}, {key: "links", val: []any{"a", "b"}}},
			want: "title: Blog\nparams:\n    author: Sam   # me\n    links:\n      - a\n      - b\n# after\nmenu: {}\n",
		},
		{
			name: "yaml section keeps lines of spaces", file: "_config.yml", section: "params",
			src:  "params:\n  a: 1\n  \n    \n  b: 2\nz: 1\n",
			ops:  []op{{key: "a", val: int64(2)}, {key: "c", val: "x"}},
			want: "params:\n  a: 2\n  \n    \n  b: 2\n  c: x\nz: 1\n",
		},
		{
			name: "yaml section crlf", file: "_config.yml", section: "author",
			src:  "title: X\r\nauthor:\r\n  name: Sid\r\n",
			ops:  []op{{key: "email", val: "s@example.com"}},
			want: "title: X\r\nauthor:\r\n  name: Sid\r\n  email: s@example.com\r\n",
		},
		{
			name: "json pretty", file: "_data/site.json",
			src:  "{\n  \"title\": \"Old\",\n  \"links\": [\n    {\n      \"url\": \"/a\",\n      \"name\": \"A\"\n    }\n  ],\n  \"n\": 3\n}\n",
			ops:  []op{{key: "title", val: "New <&>"}, {key: "links", val: []any{map[string]any{"name": "A", "url": "/b"}}}, {key: "n", val: float64(4)}},
			want: "{\n  \"title\": \"New <&>\",\n  \"links\": [\n    {\n      \"url\": \"/b\",\n      \"name\": \"A\"\n    }\n  ],\n  \"n\": 4\n}\n",
		},
		{
			name: "json tabs no final newline", file: "a.json",
			src:  "{\n\t\"a\": 1\n}",
			ops:  []op{{key: "b", val: "x"}},
			want: "{\n\t\"a\": 1,\n\t\"b\": \"x\"\n}",
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, err := Open(c.file, []byte(c.src), c.section)
			if err != nil {
				t.Fatal(err)
			}
			if f.ReadOnly() != "" {
				t.Fatalf("read-only: %s", f.ReadOnly())
			}
			if string(f.Bytes()) != c.src {
				t.Fatalf("unedited file changed:\n%q", f.Bytes())
			}
			apply(t, f, c.ops)
			if got := string(f.Bytes()); got != c.want {
				t.Fatalf("got\n%q\nwant\n%q", got, c.want)
			}
		})
	}
}

func TestSectionFieldsAndNotes(t *testing.T) {
	f, err := Open(
		"hugo.toml",
		[]byte("title = 'x'\n[params]\na = 1\n[params.social]\ngh = 'x'\n"),
		"params",
	)
	if err != nil {
		t.Fatal(err)
	}
	if got := f.Fields(); len(got) != 1 || got["a"] != int64(1) {
		t.Fatalf("fields = %v", got)
	}
	if n := f.Notes(); len(n) != 1 || !strings.Contains(n[0], "params.social") {
		t.Fatalf("notes = %v", n)
	}
	// A key named like the sub-table would clash with it.
	if err := f.Set("social", "x"); err == nil {
		t.Fatal("set a key that clashes with a sub-table")
	}
	if string(f.Bytes()) != "title = 'x'\n[params]\na = 1\n[params.social]\ngh = 'x'\n" {
		t.Fatalf("file changed after a refused edit: %q", f.Bytes())
	}
}

func TestReadOnly(t *testing.T) {
	for _, c := range []struct{ name, file, section, src, why string }{
		{"dotted keys", "hugo.toml", "params", "params.a = 1\n", "isn't written as"},
		{"inline table", "hugo.toml", "params", "params = { a = 1 }\n", "isn't written as"},
		{"flow mapping", "hugo.yaml", "params", "params: {a: 1}\n", "isn't written as"},
		{"uneven indent", "hugo.yaml", "params", "params:\n    a: 1\n  b: 2\nx: 1\n", ""},
		{"json style", "a.json", "", "{ \"a\": 1 }\n", "formatted"},
		{"yaml documents", "a.yml", "", "a: 1\n---\nb: 2\n", "line"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f, err := Open(c.file, []byte(c.src), c.section)
			if err != nil {
				if c.why == "" {
					return // not even readable is fine for malformed input
				}
				t.Fatal(err)
			}
			if f.ReadOnly() == "" || !strings.Contains(f.ReadOnly(), c.why) {
				t.Fatalf("read-only = %q", f.ReadOnly())
			}
			if err := f.Set("a", int64(2)); err == nil {
				t.Fatal("edited a read-only file")
			}
		})
	}
}
