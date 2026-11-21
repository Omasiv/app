package schema

import (
	"fmt"
	"io/fs"
	"reflect"
	"strings"
	"testing"
	"testing/fstest"
)

func yamlFile(block string) *fstest.MapFile {
	return &fstest.MapFile{Data: []byte("---\n" + block + "\n---\nbody\n")}
}

func field(fields []Field, name string) Field {
	for _, f := range fields {
		if f.Name == name {
			return f
		}
	}
	return Field{}
}

func TestSampleFieldsTypes(t *testing.T) {
	long := strings.Repeat("x", 121)
	tests := []struct {
		a, b string // the two files' frontmatter
		want string // shape of key v
		warn bool
	}{
		{"v: true", "v: false", "boolean", false},
		{"v: 3", "v: 4.5", "number", false},
		{"v: 2026-01-01", "v: 2026-02-02", "date", false},
		{"v: 2026-01-01T10:00:00Z", "v: 2026-02-02", "datetime", false},
		{`v: "2026-01-01 10:00"`, "v: 2026-02-02", "datetime", false},
		{"v: 2026-01-01", "v: not a date", "string", false},
		{"v: img/a.png", "v: b.JPG", "image", false},
		{"v: img/a.png", "v: notes.txt", "string", false},
		{"v: short", "v: also short", "string", false},
		{"v: " + long, "v: x", "text", false},
		{`v: "two\nlines"`, "v: x", "text", false},
		{"v: [a, b]", "v: []", "list of string", false},
		{"v: []", "v: []", "list of string", false},
		{
			"v: [{url: x}]",
			"v: [{url: y, label: z}]",
			"list of object {url:string, label:string}",
			false,
		},
		{
			"v: {name: Sid}",
			"v: {name: Amy, age: 3}",
			"object {name:string required, age:number}",
			false,
		},
		{"v: ~", "v: ~", "string", false},
		{"v: ~", "v: 3", "number", false},
		{"v: 3", "v: three", "raw", true},
		{"v: [a, 1]", "v: [b]", "raw", true},
		{"v: [a]", "v: text", "raw", true},
		{
			"v: {a: {b: {c: {d: {e: 1}}}}}",
			"v: {a: {b: {c: {d: {e: 2}}}}}",
			"object {a:object {b:object {c:raw required} required} required} required",
			true,
		},
	}
	for _, tt := range tests {
		site := fstest.MapFS{"a.md": yamlFile(tt.a), "b.md": yamlFile(tt.b)}
		fields, _, warnings := SampleFields(site, []string{"a.md", "b.md"})
		got := shape(field(fields, "v"))
		got = strings.TrimSuffix(got, " required") // v itself is in both files
		if got != strings.TrimSuffix(tt.want, " required") {
			t.Errorf("%s / %s: v is %q, want %q", tt.a, tt.b, got, tt.want)
		}
		if hasWarning := len(warnings) > 0; hasWarning != tt.warn {
			t.Errorf("%s / %s: warnings = %q, want one: %v", tt.a, tt.b, warnings, tt.warn)
		} else if tt.warn && !strings.Contains(warnings[0], `"v"`) {
			t.Errorf("%s / %s: warning %q does not name the key", tt.a, tt.b, warnings[0])
		}
	}
	// Some keys are images by name, whatever the value looks like.
	for _, key := range []string{"cover", "heroImage", "featured_image", "og-image", "Thumbnail"} {
		site := fstest.MapFS{"a.md": yamlFile(key + ": anything"), "b.md": yamlFile(key + ": else")}
		if fields, _, _ := SampleFields(site, []string{"a.md", "b.md"}); field(
			fields,
			key,
		).Type != Image {
			t.Errorf("%s: type %q, want image", key, field(fields, key).Type)
		}
	}
}

func TestSampleFieldsShape(t *testing.T) {
	site := fstest.MapFS{
		"a.md": yamlFile("title: A\ndate: 2026-01-01\ntags: [x]"),
		"b.md": yamlFile("title: B\ndraft: true"),
		"c.md": {Data: []byte("# No frontmatter\n")},
		"d.md": {Data: []byte("---\ntitle: [broken\n---\n")},
	}
	fields, format, warnings := SampleFields(
		site,
		[]string{"a.md", "b.md", "c.md", "d.md", "missing.md"},
	)
	want := []Field{
		{Name: "title", Label: "Title", Type: String, Required: true},
		{Name: "date", Label: "Date", Type: Date},
		{Name: "tags", Label: "Tags", Type: List, Of: String},
		{Name: "draft", Label: "Draft", Type: Boolean},
		{Name: "body", Label: "Body", Type: Markdown},
	}
	if !reflect.DeepEqual(fields, want) {
		t.Errorf("fields:\ngot  %+v\nwant %+v", fields, want)
	}
	if format != YAMLFrontmatter {
		t.Errorf("format = %q", format)
	}
	if len(warnings) != 2 || !strings.Contains(warnings[0], "d.md") ||
		!strings.Contains(warnings[1], "missing.md") { // Review Focus 4
		t.Errorf("warnings = %q, want one for d.md and one for missing.md", warnings)
	}

	// One file cannot say what is required.
	fields, _, _ = SampleFields(site, []string{"a.md"})
	for _, f := range fields {
		if f.Required {
			t.Errorf("single sample: %q is required", f.Name)
		}
	}

	// A frontmatter key called body is the body field; no second one is added.
	fields, _, _ = SampleFields(
		fstest.MapFS{"a.md": yamlFile("body: text\ntitle: A")},
		[]string{"a.md"},
	)
	if got := shapes(fields); !reflect.DeepEqual(got, []string{"body: string", "title: string"}) {
		t.Errorf("with a body key: %q", got)
	}

	toml := &fstest.MapFile{Data: []byte("+++\ntitle = \"T\"\ndate = 2026-01-01\n+++\n")}
	json := &fstest.MapFile{Data: []byte("{\"title\": \"J\", \"n\": 1}\n")}
	mixed := fstest.MapFS{
		"1.md": toml,
		"2.md": toml,
		"3.md": toml,
		"4.md": yamlFile("title: Y"),
		"5.md": json,
	}
	fields, format, _ = SampleFields(mixed, []string{"1.md", "2.md", "3.md", "4.md", "5.md"})
	if format != TOMLFrontmatter || field(fields, "date").Type != Date ||
		field(fields, "n").Type != Number {
		t.Errorf("mixed formats: format %q, fields %q", format, shapes(fields))
	}
	if _, format, _ = SampleFields(mixed, []string{"1.md", "4.md"}); format != YAMLFrontmatter {
		t.Errorf("a tie goes to YAML, got %q", format)
	}

	fields, format, warnings = SampleFields(fstest.MapFS{}, nil)
	if got := shapes(fields); !reflect.DeepEqual(got, []string{"body: markdown"}) ||
		format != YAMLFrontmatter ||
		len(warnings) != 0 {
		t.Errorf("no files: %q, %q, %q", got, format, warnings)
	}
}

// countingFS counts how many files are opened.
type countingFS struct {
	fs.FS
	opens int
}

func (c *countingFS) Open(name string) (fs.File, error) {
	c.opens++
	return c.FS.Open(name)
}

func TestSampleFieldsIsBounded(t *testing.T) { // Review Focus 3
	site := fstest.MapFS{}
	var paths []string
	for i := range 500 {
		p := fmt.Sprintf("posts/%03d.md", i)
		site[p] = yamlFile(fmt.Sprintf("title: T%d\nonly%d: x", i, i))
		paths = append(paths, p)
	}
	counting := &countingFS{FS: site}
	fields, _, _ := SampleFields(counting, paths)
	if counting.opens > MaxSamples {
		t.Errorf("%d files opened, want at most %d", counting.opens, MaxSamples)
	}
	if len(fields) != MaxSamples+2 { // title, one only<N> per sample, body
		t.Errorf(
			"%d fields, want %d: only the first %d paths are read",
			len(fields),
			MaxSamples+2,
			MaxSamples,
		)
	}

	big := fstest.MapFS{
		"big.md": {
			Data: []byte("---\ntitle: Big\nhuge: " + strings.Repeat("x", 300<<10) + "\n---\n"),
		},
		"small.md": yamlFile("title: Small"),
	}
	fields, _, warnings := SampleFields(big, []string{"big.md", "small.md"})
	if field(fields, "huge").Name != "" || len(warnings) != 1 ||
		!strings.Contains(warnings[0], "big.md") {
		t.Errorf("oversized file: fields %q, warnings %q", shapes(fields), warnings)
	}
}
