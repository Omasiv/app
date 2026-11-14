package frontmatter

import (
	"bytes"
	"encoding/json"
	"testing"
)

// checkParsed holds for every document Parse accepts.
func checkParsed(t *testing.T, d *Doc, src []byte) {
	t.Helper()
	if !bytes.Equal(d.Bytes(), src) {
		t.Fatalf("Bytes() differs from the input\n got %q\nwant %q", d.Bytes(), src)
	}
	fields := d.Fields()
	if _, err := json.Marshal(fields); err != nil {
		t.Fatalf("Fields() is not JSON: %v", err)
	}
	for _, k := range d.Keys() {
		if _, ok := fields[k]; !ok {
			t.Fatalf("Keys() has %q but Fields() does not", k)
		}
	}
}

func FuzzParse(f *testing.F) {
	for _, src := range fixtures(f) {
		f.Add(src)
	}
	f.Fuzz(func(t *testing.T, src []byte) {
		d, err := Parse(src)
		if err != nil {
			return
		}
		checkParsed(t, d, src)
	})
}

func FuzzSetTitle(f *testing.F) {
	for _, src := range fixtures(f) {
		f.Add(src, "New title")
		f.Add(src, "yes: [it's] # \"tricky\"\n")
	}
	f.Fuzz(func(t *testing.T, src []byte, title string) {
		d, err := Parse(src)
		if err != nil {
			return
		}
		before, body := d.Fields(), d.Body()
		if err := d.Set("title", title); err != nil {
			if !bytes.Equal(d.Bytes(), src) {
				t.Fatalf("Set failed (%v) but changed the document", err)
			}
			return
		}
		// What Set wrote must read back, from scratch, as the old fields plus the title.
		re, err := Parse(d.Bytes())
		if err != nil {
			t.Fatalf("Set wrote a file that does not parse: %v\n%q", err, d.Bytes())
		}
		checkParsed(t, re, d.Bytes())
		if d.Format() != None && !bytes.Equal(re.Body(), body) {
			t.Fatalf("body changed: %q -> %q", body, re.Body())
		}
		after := re.Fields()
		if !sameJSON(after["title"], title) {
			t.Fatalf("title reads back as %#v, want %q", after["title"], title)
		}
		delete(after, "title")
		delete(before, "title")
		if !sameJSON(after, before) {
			t.Fatalf("other fields changed:\n got %#v\nwant %#v", after, before)
		}
	})
}
