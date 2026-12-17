package schema

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Post modes, shared by every destination that posts entries (ADR 0055, 0056).
const (
	PostExplicit = "explicit" // only entries the user posts from the editor
	PostAuto     = "auto"     // every published entry that is not skipped
	PostOff      = "off"
)

var (
	// didPattern is a did:plc or did:web identifier, the only kinds an account can have.
	didPattern = regexp.MustCompile(`^did:(plc:[a-z2-7]{24}|web:[a-zA-Z0-9.%-]+)$`)
	// keyPattern is a usable frontmatter key: a name that YAML and the editor both accept.
	keyPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]{0,63}$`)
	urlToken   = regexp.MustCompile(`\{([a-z]+)\}`)
	// fieldToken is a {name} in a post template.
	fieldToken = regexp.MustCompile(`\{([A-Za-z_][A-Za-z0-9_]*)\}`)
)

// checkURLPattern checks a collection's address rule for a post's link: a path on the site with {slug} and
// only the date tokens.
func checkURLPattern(p string, c Collection) error {
	if !strings.HasPrefix(p, "/") || strings.ContainsAny(p, "?#\\ ") || strings.Contains(p, "..") {
		return fmt.Errorf("url must be a path on the site starting with /, got %q", p)
	}
	if !strings.Contains(p, "{slug}") {
		return errors.New("url must contain {slug}")
	}
	for _, m := range urlToken.FindAllStringSubmatch(p, -1) {
		switch m[1] {
		case "slug", "year", "month", "day":
		default:
			return fmt.Errorf("url token {%s} is not one of {slug} {year} {month} {day}", m[1])
		}
	}
	return nil
}

// CheckTemplateTokens checks a post template: it may use {title} {url} {summary} {body} {tags} {date},
// or the name of one of the collection's fields.
func CheckTemplateTokens(template string, col Collection) error {
	for _, m := range fieldToken.FindAllStringSubmatch(template, -1) {
		switch m[1] {
		case "title", "url", "summary", "body", "tags", "date":
			continue
		}
		known := false
		for _, f := range col.Fields {
			known = known || f.Name == m[1]
		}
		if !known {
			return fmt.Errorf(
				"template token {%s} is not {title} {url} {summary} {body} {tags} {date} or a field of the collection",
				m[1],
			)
		}
	}
	return nil
}
