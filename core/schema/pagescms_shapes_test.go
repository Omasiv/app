package schema

import (
	"strings"
	"testing"
)

// Shapes seen in a real .pages.yml: filename as an object, a field-named
// token, components, rich-text.
func TestPagesCMSFilenameObjectAndComponents(t *testing.T) {
	src := `
components:
  seo:
    type: object
    label: SEO
    fields:
      - { name: title, type: string }
      - { name: noindex, type: boolean }
content:
  - name: writing
    type: collection
    path: src/content/writing
    format: yaml-frontmatter
    filename:
      template: "{title}.md"
      field: create
    view: { primary: title }
    fields:
      - { name: title, type: string, required: true }
      - { name: seo, component: seo }
      - { name: meta, component: seo, label: Meta }
      - { name: body, type: rich-text, options: { format: markdown } }
  - name: notes
    type: collection
    path: notes
    filename: { template: "{year}-{fields.title}.md" }
    fields:
      - { name: title, type: string }
`
	s, err := ParsePagesCMS([]byte(src))
	if err != nil {
		t.Fatalf("ParsePagesCMS: %v", err)
	}
	w := s.Collections[0]
	if w.Filename != "{slug}.md" {
		t.Errorf("filename = %q, want {slug}.md", w.Filename)
	}
	if got := s.Collections[1].Filename; got != "{year}-{slug}.md" {
		t.Errorf("notes filename = %q", got)
	}
	var seo, meta Field
	for _, f := range w.Fields {
		switch f.Name {
		case "seo":
			seo = f
		case "meta":
			meta = f
		}
	}
	if shape(seo) != "object {title:string, noindex:boolean}" || seo.Label != "SEO" {
		t.Errorf("seo = %s %q", shape(seo), seo.Label)
	}
	if meta.Label != "Meta" || meta.Type != Object {
		t.Errorf("meta overrides the component's label: %+v", meta)
	}
	for _, warn := range s.Warnings {
		if strings.Contains(warn, "filename") || strings.Contains(warn, "seo") {
			t.Errorf("unexpected warning %q", warn)
		}
	}
	// An undefined component does not fail the load: raw, with a warning.
	s, err = ParsePagesCMS([]byte(strings.Replace(src, "component: seo }", "component: nope }", 1)))
	if err != nil || shape(s.Collections[0].Fields[1]) != "raw" {
		t.Errorf("unknown component = %v, %v", err, s.Collections[0].Fields[1])
	}
}
