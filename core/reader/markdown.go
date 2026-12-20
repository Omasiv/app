package reader

import (
	"net/url"
	"regexp"
	"strings"
)

// Plain text from atproto records as Markdown that shows it unchanged.

var (
	mdEscaper = strings.NewReplacer(
		`\`, `\\`, "*", `\*`, "_", `\_`, "`", "\\`", "[", `\[`, "]", `\]`, "<", `\<`, ">", `\>`, "#", `\#`, "~", `\~`, "|", `\|`, "&", `\&`,
	)
	altEscaper = strings.NewReplacer("[", "(", "]", ")", `\`, "/", "\n", " ", "\r", " ")
	// lineStartRE is what starts a list, a rule or a heading's underline.
	lineStartRE = regexp.MustCompile(`(?m)^[ \t]*([-+=]|\d{1,9}[.)])`)
)

// escapeMD makes text safe in the middle of a line. Text with several lines also needs escapeLines.
func escapeMD(s string) string { return mdEscaper.Replace(s) }

// escapeLines keeps the line breaks of text that escapeMD has been through, and stops a line from starting a list.
func escapeLines(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	s = lineStartRE.ReplaceAllStringFunc(s, func(m string) string {
		m = strings.TrimLeft(m, " \t")
		return m[:len(m)-1] + `\` + m[len(m)-1:]
	})
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.TrimSpace(l)
	}
	// Two spaces at the end of a line break it. An empty line starts a paragraph by itself.
	var out strings.Builder
	for i, l := range lines {
		out.WriteString(l)
		if i == len(lines)-1 {
			break
		}
		if l != "" && lines[i+1] != "" {
			out.WriteString("  ")
		}
		out.WriteString("\n")
	}
	return out.String()
}

// webAddress is s as the address of a Markdown link; "" when it is not a web address.
func webAddress(s string) string {
	u, err := url.Parse(strings.TrimSpace(s))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return ""
	}
	return strings.NewReplacer("(", "%28", ")", "%29", "<", "%3C", ">", "%3E", `"`, "%22", " ", "%20").Replace(u.String())
}

// picture is a Markdown picture; "" when src is not a web address.
func picture(alt, src string) string {
	src = webAddress(src)
	if src == "" {
		return ""
	}
	return "![" + strings.TrimSpace(altEscaper.Replace(alt)) + "](" + src + ")"
}
