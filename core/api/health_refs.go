package api

import (
	"io/fs"
	"net/url"
	"regexp"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/schema"
)

var (
	mdImageRef   = regexp.MustCompile(`!\[[^\]]*\]\(\s*(?:<([^>]+)>|([^)\s>]+))`)
	htmlImageRef = regexp.MustCompile(`(?i)<img\b[^>]*?\bsrc\s*=\s*["']([^"']+)["']`)
	// Text that shows an image's syntax without being an image.
	codeFence   = regexp.MustCompile("(?s)```.*?(?:```|$)")
	tildeFence  = regexp.MustCompile("(?s)~~~.*?(?:~~~|$)")
	htmlComment = regexp.MustCompile(`(?s)<!--.*?(?:-->|$)`)
	inlineCode  = regexp.MustCompile("`[^`\n]*`")
)

// visibleBody is body without code blocks, inline code and HTML comments.
func visibleBody(body string) string {
	for _, re := range []*regexp.Regexp{codeFence, tildeFence, htmlComment, inlineCodeDouble, inlineCode} {
		body = re.ReplaceAllString(body, " ")
	}
	return body
}

// imageRefs lists the images an entry refers to, in order of appearance,
// without duplicates: body images (markdown and <img>), then image fields.
// References holding a template placeholder are left out.
func imageRefs(c schema.Collection, fields map[string]any, body string) []string {
	var out []string
	seen := map[string]bool{}
	add := func(r string) {
		r = strings.TrimSpace(r)
		if r == "" || seen[r] || strings.HasPrefix(r, "~/") || strings.HasPrefix(r, "@") ||
			strings.ContainsAny(r, "$") ||
			strings.Contains(r, "{{") ||
			strings.Contains(r, "{%") {
			return
		}
		seen[r] = true
		out = append(out, r)
	}
	type hit struct {
		at  int
		ref string
	}
	var hits []hit
	body = visibleBody(body)
	for _, re := range []*regexp.Regexp{mdImageRef, htmlImageRef} {
		for _, m := range re.FindAllStringSubmatchIndex(body, -1) {
			for g := 2; g < len(m); g += 2 {
				if m[g] >= 0 {
					hits = append(hits, hit{m[0], body[m[g]:m[g+1]]})
					break
				}
			}
		}
	}
	for i := 1; i < len(hits); i++ { // insertion sort by position
		for j := i; j > 0 && hits[j].at < hits[j-1].at; j-- {
			hits[j], hits[j-1] = hits[j-1], hits[j]
		}
	}
	for _, h := range hits {
		add(h.ref)
	}
	for _, f := range c.Fields {
		switch {
		case f.Type == schema.Image:
			if s, ok := fields[f.Name].(string); ok {
				add(s)
			}
		case f.Type == schema.List && f.Of == schema.Image:
			if l, ok := fields[f.Name].([]any); ok {
				for _, v := range l {
					if s, ok := v.(string); ok {
						add(s)
					}
				}
			}
		}
	}
	return out
}

// refScan is what scanImageRefs found.
type refScan struct {
	Missing []HealthIssue
	UsedBy  map[string][]EntryRef // repo path of an existing image -> entries using it
	Skipped int                   // entries that could not be read or parsed
}

// scanImageRefs resolves every entry's image references against the site.
// lists holds each collection's listing, in the order of sch.Collections.
// External, data: and object-storage references are not checked.
func scanImageRefs(site fs.FS, sch schema.Schema, lists []EntryList) refScan {
	out := refScan{Missing: []HealthIssue{}, UsedBy: map[string][]EntryRef{}}
	for i, c := range sch.Collections {
		for _, e := range lists[i].Entries {
			data, err := fs.ReadFile(site, e.Ref.Path)
			if err != nil {
				out.Skipped++
				continue
			}
			doc, err := frontmatter.Parse(data)
			if err != nil {
				out.Skipped++
				continue
			}
			ref := EntryRef{Collection: c.Name, Path: e.Ref.Path}
			for _, raw := range imageRefs(c, doc.Fields(), string(doc.Body())) {
				src := raw
				if dec, err := url.PathUnescape(raw); err == nil {
					src = dec
				}
				if onObjectStorage(sch.Media, src) {
					continue
				}
				cands := mediaPaths(sch.Media, e.Ref.Path, src)
				if len(cands) == 0 {
					continue // external or data:
				}
				found := ""
				for _, p := range cands {
					if _, err := fs.Stat(site, p); err == nil {
						found = p
						break
					}
				}
				if found == "" {
					at := ref
					out.Missing = append(
						out.Missing,
						HealthIssue{Check: "missingImage", Ref: &at, Title: e.Title, Detail: raw},
					)
					continue
				}
				if used := out.UsedBy[found]; len(used) == 0 || used[len(used)-1] != ref {
					out.UsedBy[found] = append(used, ref)
				}
			}
		}
	}
	return out
}

// onObjectStorage says whether src sits under an S3 target's public prefix.
func onObjectStorage(ms []schema.Media, src string) bool {
	for _, m := range ms {
		if m.Storage == schema.StorageS3 && m.Output != "" &&
			strings.HasPrefix(src, strings.TrimSuffix(m.Output, "/")+"/") {
			return true
		}
	}
	return false
}
