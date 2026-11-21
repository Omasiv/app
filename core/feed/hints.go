package feed

import (
	"io/fs"
	"path"
	"regexp"
	"strconv"
	"strings"
)

// Reading a feed the site made its own way, best effort, so it can be shown
// read-only: what the code plainly says, never guessed from elsewhere.

// quoted matches one string literal, its closing quote the same as its opening one.
const quoted = `(?:"([^"\n]{1,500})"|'([^'\n]{1,500})'|` + "`([^`\n]{1,500})`)"

var (
	hintTitle       = regexp.MustCompile(`\btitle\s*:\s*` + quoted)
	hintDescription = regexp.MustCompile(`\b(?:description|subtitle)\s*:\s*` + quoted)
	hintLimit       = regexp.MustCompile(
		`(?:\.slice\(\s*0\s*,\s*(\d+)\s*\)|\blimit\s*[:=]\s*(\d+)|\blimit:\s*(\d+)\s*%\})`,
	)
	hintCollection = regexp.MustCompile(
		`(?:getCollection\(\s*["'` + "`" + `]([\w-]+)["'` + "`" + `]|collections\.([A-Za-z_][\w]*)|collection\s*:\s*\{[^}]*\bname\s*:\s*["']([\w-]+)["'])`,
	)
	hintSite = regexp.MustCompile(
		`\b(?:site|base|siteUrl|baseUrl)\s*:\s*["'](https?://[^"'\s]+)["']`,
	)
	hintOutput = regexp.MustCompile(
		`(?m)(?:\boutputPath\s*:\s*["']([^"']+)["']|^permalink\s*:\s*["']?([^"'\s]+))`,
	)
	hintFull = regexp.MustCompile(
		`\b(?:rendered\?*\.html|templateContent|sanitizeHtml|\.compiledContent\(|\| *htmlToAbsoluteUrls|post\.content|item\.content)`,
	)
)

// maxPreview bounds the file text shown in the read-only view.
const maxPreview = 8 << 10

// readOwn fills st from the feed file at name: what its code says, which
// settings that is (st.Read), the feed's address when it can tell, and the
// start of the file.
func readOwn(site fs.FS, st *Status, name string) {
	b, err := fs.ReadFile(site, name)
	if err != nil {
		return
	}
	src := string(b)
	st.Preview, st.PreviewFile = src, name
	if len(src) > maxPreview {
		st.Preview = src[:maxPreview]
	}
	s := &st.Settings
	if v := literal(hintTitle, src); v != "" {
		s.Title, st.Read.Title = v, true
	}
	if v := literal(hintDescription, src); v != "" {
		s.Description, st.Read.Description = v, true
	}
	if m := hintLimit.FindStringSubmatch(src); m != nil {
		for _, g := range m[1:] {
			if n, err := strconv.Atoi(g); err == nil {
				s.Limit, st.Read.Limit = n, true
				break
			}
		}
	}
	seen := map[string]bool{}
	for _, m := range hintCollection.FindAllStringSubmatch(src, -1) {
		for _, g := range m[1:] {
			if g != "" && g != "all" && !seen[g] {
				seen[g] = true
				s.Collections = append(s.Collections, Source{Name: g})
				st.Read.Collections = true
			}
		}
	}
	if m := hintSite.FindStringSubmatch(src); m != nil {
		s.SiteURL, st.Read.SiteURL = m[1], true
	}
	if hintFull.MatchString(src) {
		s.FullContent, st.Read.FullContent = true, true
	}
	if st.FeedPath == "" {
		if m := hintOutput.FindStringSubmatch(src); m != nil {
			p := m[1] + m[2]
			if !strings.Contains(p, "{") {
				st.FeedPath = "/" + strings.TrimPrefix(p, "/")
			}
		}
	}
}

// literal is the string re's first match quotes, or "" if it is a template.
func literal(re *regexp.Regexp, src string) string {
	m := re.FindStringSubmatch(src)
	if m == nil {
		return ""
	}
	v := m[1] + m[2] + m[3]
	if strings.Contains(v, "{{") || strings.Contains(v, "${") {
		return ""
	}
	return v
}

// astroRoute is the address an Astro page file serves: src/pages/rss.xml.ts -> /rss.xml.
func astroRoute(file string) string {
	p := strings.TrimPrefix(file, "src/pages")
	ext := path.Ext(p)
	if ext == ".js" || ext == ".ts" || ext == ".mjs" || ext == ".mts" {
		p = strings.TrimSuffix(p, ext)
	}
	if strings.Contains(p, "[") {
		return ""
	}
	return p
}
