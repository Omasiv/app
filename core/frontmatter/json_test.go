package frontmatter

import (
	"bytes"
	"errors"
	"reflect"
	"testing"
)

func TestJSONReadOnly(t *testing.T) {
	src := fixtures(t)["hugo/content/posts/json-post.md"]
	d, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"title": "JSON Front Matter", "date": "2026-03-01", "draft": false,
		"tags": []any{"hugo", "json"}, "weight": int64(3),
		"params": map[string]any{"note": "braces } inside strings are fine"},
	}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	if got, want := d.Keys(), []string{"title", "date", "draft", "tags", "weight", "params"}; !reflect.DeepEqual(
		got,
		want,
	) {
		t.Errorf("Keys = %v, want %v", got, want)
	}
	if err := d.Set("title", "x"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Set: err = %v, want ErrReadOnly", err)
	}
	if err := d.Set("brand-new", "x"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Set of a new key: err = %v, want ErrReadOnly", err)
	}
	if err := d.Delete("title"); !errors.Is(err, ErrReadOnly) {
		t.Errorf("Delete: err = %v, want ErrReadOnly", err)
	}
	if err := d.Delete("missing"); err != nil {
		t.Errorf("Delete(missing): %v", err)
	}
	if !bytes.Equal(d.Bytes(), src) {
		t.Fatal("document changed by refused edits")
	}
	d.SetBody([]byte("\nnew body\n"))
	i := bytes.Index(src, []byte("}\n\n")) + 2
	if want := append(bytes.Clone(src[:i]), "\nnew body\n"...); !bytes.Equal(d.Bytes(), want) {
		t.Errorf("after SetBody:\n%s\nwant:\n%s", d.Bytes(), want)
	}
}

func TestJSONValues(t *testing.T) {
	d := mustParse(
		t,
		`{"i": 12, "big": 12345678901234567890, "f": 1.5, "e": 1e2, "n": null, "s": "x", "l": [1, {"k": 2}], "s": "last wins"}`+"\nbody\n",
	)
	want := map[string]any{
		"i": int64(
			12,
		), "big": 12345678901234567890.0, "f": 1.5, "e": 100.0, "n": nil, "s": "last wins",
		"l": []any{int64(1), map[string]any{"k": int64(2)}},
	}
	if got := d.Fields(); !reflect.DeepEqual(got, want) {
		t.Errorf("Fields = %#v\nwant     %#v", got, want)
	}
	if got, want := d.Keys(), []string{"i", "big", "f", "e", "n", "s", "l"}; !reflect.DeepEqual(
		got,
		want,
	) {
		t.Errorf("Keys = %v, want %v", got, want)
	}
	for name, src := range map[string]string{
		"trailing comma": "{\"a\": 1,}\n", "bare word": "{\"a\": nope}\n", "missing colon": "{\"a\" 1}\n",
	} {
		if _, err := Parse([]byte(src)); !errors.Is(err, ErrSyntax) {
			t.Errorf("%s: err = %v, want ErrSyntax", name, err)
		}
	}
	if _, err := New(JSON); !errors.Is(err, ErrUnsupported) {
		t.Errorf("New(JSON): err = %v, want ErrUnsupported", err)
	}
}
