package clip

import (
	"bytes"
	"fmt"
	"net/url"
	"strings"

	"codeberg.org/readeck/go-readability/v2"
	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/JohannesKaufmann/html-to-markdown/v2/converter"
	"golang.org/x/net/html"
	"golang.org/x/net/html/charset"
)

// Article is a page's readable content.
type Article struct {
	Title, Byline, Site string
	Markdown            string
}

// Extract finds the main content of p and converts it to Markdown.
func Extract(p Page) (Article, error) {
	u, err := url.Parse(p.URL)
	if err != nil {
		return Article{}, fmt.Errorf("clip: extract: %w", err)
	}
	r, err := charset.NewReader(bytes.NewReader(p.HTML), p.ContentType)
	if err != nil {
		return Article{}, fmt.Errorf("clip: extract: %w", err)
	}
	doc, err := html.Parse(r)
	if err != nil {
		return Article{}, fmt.Errorf("clip: extract: %w", err)
	}
	a, err := readability.FromDocument(doc, u)
	if err != nil || a.Node == nil {
		return Article{}, ErrNoContent
	}
	md, err := htmltomarkdown.ConvertNode(a.Node, converterOpts(u)...)
	if err != nil {
		return Article{}, fmt.Errorf("clip: extract: %w", err)
	}
	text := strings.TrimSpace(string(md))
	if text == "" {
		return Article{}, ErrNoContent
	}
	return Article{
		Title:    strings.TrimSpace(a.Title()),
		Byline:   strings.TrimSpace(a.Byline()),
		Site:     strings.TrimPrefix(strings.ToLower(u.Hostname()), "www."),
		Markdown: text + "\n",
	}, nil
}

func converterOpts(u *url.URL) []converter.ConvertOptionFunc {
	return []converter.ConvertOptionFunc{converter.WithDomain(u.Scheme + "://" + u.Host)}
}
