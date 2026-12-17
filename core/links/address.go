package links

import (
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
)

// normalizeAddress turns a link target into the form addresses are compared in: a leading and trailing slash, no
// query or fragment, %xx decoded, "index.html" and ".html" dropped. It also returns the fragment.
func normalizeAddress(u string) (addr, frag string) {
	if i := strings.IndexByte(u, '#'); i >= 0 {
		u, frag = u[:i], u[i+1:]
	}
	if i := strings.IndexByte(u, '?'); i >= 0 {
		u = u[:i]
	}
	if d, err := url.PathUnescape(u); err == nil {
		u = d
	}
	if f, err := url.PathUnescape(frag); err == nil {
		frag = f
	}
	u = strings.TrimSuffix(u, "index.html")
	u = strings.TrimSuffix(u, ".html")
	if !strings.HasPrefix(u, "/") {
		u = "/" + u
	}
	if !strings.HasSuffix(u, "/") {
		u += "/"
	}
	return u, frag
}

// entryAddresses lists every address an entry answers to: its collection's rule with {slug}, {year}, {month} and {day}
// filled, already normalized. A front matter url or slug overrides the rule, and aliases add addresses. nil when the
// collection has no rule and the entry has no url or aliases.
func entryAddresses(c schema.Collection, entryPath string, fields map[string]any) []string {
	var out []string
	add := func(a string) {
		a, _ = normalizeAddress(a)
		for _, have := range out {
			if have == a {
				return
			}
		}
		out = append(out, a)
	}
	if u, _ := fields["url"].(string); strings.TrimSpace(u) != "" {
		add(u)
	} else if rule := c.PageURL(); rule != "" {
		slug, _ := fields["slug"].(string)
		explicit := strings.TrimSpace(slug) != ""
		if slug = strings.Trim(strings.TrimSpace(slug), "/"); slug == "" {
			slug = content.Slug(entryPath)
		}
		fill := func(slug string) (string, bool) {
			addr := strings.ReplaceAll(rule, "{slug}", slug)
			if !strings.ContainsAny(addr, "{}") {
				return addr, true
			}
			t, found := entryDate(fields)
			if !found {
				return "", false
			}
			addr = strings.NewReplacer("{year}", t.Format("2006"), "{month}", t.Format("01"), "{day}", t.Format("02")).Replace(addr)
			return addr, !strings.ContainsAny(addr, "{}")
		}
		if addr, ok := fill(slug); ok {
			add(addr)
		}
		// Some generators use the whole file name as the slug, date and all; others drop a leading date. Either
		// address reaches the entry, so a link written one way is not reported as missing.
		if stem := content.Stem(entryPath); !explicit && stem != slug {
			if addr, ok := fill(stem); ok {
				add(addr)
			}
		}
	}
	switch v := fields["aliases"].(type) {
	case string:
		if v != "" {
			add(v)
		}
	case []any:
		for _, a := range v {
			if s, _ := a.(string); s != "" {
				add(s)
			}
		}
	}
	return out
}

// entryDate reads the entry's date from the usual front matter fields.
func entryDate(fields map[string]any) (time.Time, bool) {
	s := firstText(fields, "date", "pubDate", "published", "publishDate")
	if len(s) < 10 {
		return time.Time{}, false
	}
	t, err := time.Parse("2006-01-02", s[:10])
	return t, err == nil
}

func firstText(f map[string]any, keys ...string) string {
	for _, k := range keys {
		if s, ok := f[k].(string); ok && strings.TrimSpace(s) != "" {
			return strings.TrimSpace(s)
		}
	}
	return ""
}

// sectionAddress is the collection's own page ("/posts/"), "" without a rule or when tokens come before the slug.
func sectionAddress(c schema.Collection) string {
	rule := c.PageURL()
	i := strings.Index(rule, "{slug}")
	if rule == "" || i < 0 {
		return ""
	}
	prefix := rule[:i]
	if strings.ContainsAny(prefix, "{}") {
		return ""
	}
	if a, _ := normalizeAddress(prefix); a != "/" {
		return a
	}
	return ""
}
