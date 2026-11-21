package api

import (
	"context"
	"errors"
	"fmt"
	"html"
	"regexp"
	"slices"
	"strings"
	"unicode"
)

// ImageFix identifies one Markdown or HTML image source in an entry body.
type ImageFix struct {
	Ref      EntryRef `json:"ref"`
	BodyLine int      `json:"bodyLine"`
	Col      int      `json:"col"`
	Old      string   `json:"old"`
	New      string   `json:"new"`
}

// FixImage replaces a single image source in a local draft.
func (s *Service) FixImage(ctx context.Context, siteID string, fix ImageFix) (SaveResult, error) {
	if fix.New == "" || strings.IndexFunc(fix.New, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || strings.ContainsRune("\"'<>\\", r)
	}) >= 0 {
		return SaveResult{}, errors.New(
			"api: image address is empty or contains invalid characters",
		)
	}
	entry, err := s.GetEntry(siteID, fix.Ref)
	if err != nil {
		return SaveResult{}, err
	}
	if entry.ReadOnly {
		return SaveResult{}, fmt.Errorf("api: entry is read-only: %w", ErrConflict)
	}
	stale := &ConflictError{
		Kind: ConflictStale,
		Path: fix.Ref.Path,
		Msg:  "The image changed since the check. Run the check again.",
	}
	if fix.BodyLine < 1 || fix.Col < 0 || fix.Old == "" {
		return SaveResult{}, stale
	}
	lines := strings.Split(entry.Body, "\n")
	if fix.BodyLine > len(lines) {
		return SaveResult{}, stale
	}
	at := len(strings.Join(lines[:fix.BodyLine-1], "\n")) + fix.Col
	if fix.BodyLine > 1 {
		at++
	}
	if at < 0 || at+len(fix.Old) > len(entry.Body) || entry.Body[at:at+len(fix.Old)] != fix.Old {
		return SaveResult{}, stale
	}
	valid := false
	for _, image := range imageLocations(entry.Body, fix.Ref) {
		if image.BodyLine == fix.BodyLine && image.Col == fix.Col && image.URL == fix.Old {
			valid = true

			break
		}
	}

	if !valid {
		return SaveResult{}, stale
	}
	replacement := html.EscapeString(strings.NewReplacer("(", "%28", ")", "%29").Replace(fix.New))
	body := entry.Body[:at] + replacement + entry.Body[at+len(fix.Old):]
	return s.SaveDraft(ctx, siteID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
}

// ImageLocation identifies an image source by byte column in its body line.
type ImageLocation struct {
	Ref      EntryRef `json:"ref"`
	BodyLine int      `json:"bodyLine"`
	Col      int      `json:"col"`
	URL      string   `json:"url"`
}

// EntryImages lists editable Markdown and HTML image references in body order.
func (s *Service) EntryImages(siteID string, ref EntryRef) ([]ImageLocation, error) {
	entry, err := s.GetEntry(siteID, ref)
	if err != nil {
		return nil, err
	}
	return imageLocations(entry.Body, ref), nil
}

var completeMarkdownImage = regexp.MustCompile(
	`!\[[^\]]*\]\(\s*(?:<([^>\n]+)>|((?:[^()\s\\]|\([^()\s\\]*\))+))(?:\s+"[^"\n]*")?\s*\)`,
)

var imageHTMLTag = regexp.MustCompile(
	`(?s)</?[A-Za-z][A-Za-z0-9:-]*(?:\s+(?:"[^"]*"|'[^']*'|[^'">])*)?\s*/?>`,
)

type imageSpan struct{ start, end int }

func imageLocations(body string, ref EntryRef) []ImageLocation {
	visible := maskIndentedCode(
		maskSpans(body, codeFence, tildeFence, htmlComment, inlineCodeDouble, inlineCode),
	)
	var matches []imageSpan
	tags := imageHTMLTag.FindAllStringIndex(visible, -1)
	for _, m := range completeMarkdownImage.FindAllStringSubmatchIndex(visible, -1) {
		escaped := 0
		for i := m[0] - 1; i >= 0 && visible[i] == '\\'; i-- {
			escaped++
		}
		if escaped%2 != 0 {
			continue
		}
		inTag := false
		for _, tag := range tags {
			if tag[0] <= m[0] && m[0] < tag[1] {
				inTag = true
				break
			}
		}
		if inTag {
			continue
		}
		group := 2
		if m[group] < 0 {
			group = 4
		}
		matches = append(matches, imageSpan{m[group], m[group+1]})
	}
	matches = append(matches, htmlImageSpans(visible)...)
	slices.SortFunc(matches, func(a, b imageSpan) int { return a.start - b.start })
	out := make([]ImageLocation, 0, len(matches))
	for _, m := range matches {
		start := strings.LastIndexByte(visible[:m.start], '\n') + 1
		out = append(
			out,
			ImageLocation{
				Ref:      ref,
				BodyLine: 1 + strings.Count(visible[:m.start], "\n"),
				Col:      m.start - start,
				URL:      body[m.start:m.end],
			},
		)
	}
	return out
}

func htmlImageSpans(body string) []imageSpan {
	var out []imageSpan
	for i := 0; i < len(body); i++ {
		if body[i] != '<' {
			continue
		}
		end := i + 1
		var quote byte
		for end < len(body) {
			c := body[end]
			if quote != 0 {
				if c == quote {
					quote = 0
				}
			} else if c == '"' || c == '\'' {
				quote = c
			} else if c == '>' {
				break
			}
			end++
		}
		if end == len(body) {
			break
		}
		tag := body[i : end+1]
		if len(tag) >= 5 && strings.EqualFold(tag[:4], "<img") &&
			(unicode.IsSpace(rune(tag[4])) || tag[4] == '>' || tag[4] == '/') {
			for pos := 4; pos < len(tag)-1; {
				for pos < len(tag)-1 && (unicode.IsSpace(rune(tag[pos])) || tag[pos] == '/') {
					pos++
				}
				start := pos
				for pos < len(tag)-1 && !unicode.IsSpace(rune(tag[pos])) && !strings.ContainsRune("=/>\"'", rune(tag[pos])) {
					pos++
				}
				if pos == start {
					pos++
					continue
				}
				name := tag[start:pos]
				for pos < len(tag)-1 && unicode.IsSpace(rune(tag[pos])) {
					pos++
				}
				if pos >= len(tag)-1 || tag[pos] != '=' {
					continue
				}
				pos++
				for pos < len(tag)-1 && unicode.IsSpace(rune(tag[pos])) {
					pos++
				}
				if pos >= len(tag)-1 {
					break
				}
				if tag[pos] != '"' && tag[pos] != '\'' {
					for pos < len(tag)-1 && !unicode.IsSpace(rune(tag[pos])) {
						pos++
					}
					continue
				}
				q := tag[pos]
				pos++
				value := pos
				for pos < len(tag)-1 && tag[pos] != q {
					pos++
				}
				if strings.EqualFold(name, "src") && pos < len(tag)-1 {
					out = append(out, imageSpan{i + value, i + pos})
					break
				}
				pos++
			}
		}
		i = end
	}
	return out
}
