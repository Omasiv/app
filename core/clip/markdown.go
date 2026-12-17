package clip

import (
	"strings"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
)

// HTMLToMarkdown converts HTML from a third party, such as a Hacker News comment, to Markdown, so that it is never rendered
// as HTML (ADR 0070). The result is trimmed and ends with a newline when it is not empty.
func HTMLToMarkdown(s string) (string, error) {
	md, err := htmltomarkdown.ConvertString(s)
	if err != nil {
		return "", err
	}
	out := strings.TrimSpace(string(md))
	if out == "" {
		return "", nil
	}
	return out + "\n", nil
}
