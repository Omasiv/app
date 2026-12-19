package reader

import (
	"bytes"
	"encoding/xml"
	"fmt"

	"golang.org/x/net/html/charset"
)

// Feed is what a feed document says about itself and its items. Item ids and SourceID are set by the caller.
type Feed struct {
	Title   string
	SiteURL string
	Items   []Item
}

// ParseFeed reads RSS 2.0, Atom 1.0 or JSON Feed. base resolves relative links.
func ParseFeed(body []byte, base string) (Feed, error) {
	f, err := parseAny(body, base)
	if err != nil {
		return f, err
	}
	for i := range f.Items {
		tidy(&f.Items[i])
	}
	return f, nil
}

func parseAny(body []byte, base string) (Feed, error) {
	trim := bytes.TrimSpace(body)
	if len(trim) == 0 {
		return Feed{}, ErrNotAFeed
	}
	if trim[0] == '{' {
		return parseJSONFeed(trim, base)
	}
	dec := xml.NewDecoder(bytes.NewReader(trim))
	dec.CharsetReader = charset.NewReaderLabel
	dec.Strict = false
	for {
		tok, err := dec.Token()
		if err != nil {
			return Feed{}, fmt.Errorf("%w: %v", ErrNotAFeed, err)
		}
		start, ok := tok.(xml.StartElement)
		if !ok {
			continue
		}
		switch start.Name.Local {
		case "rss", "RDF":
			return parseRSS(trim, base)
		case "feed":
			return parseAtom(trim, base)
		default:
			return Feed{}, ErrNotAFeed
		}
	}
}

// --- RSS 2.0 (and RSS 1.0 items, which share the field names)

// --- Atom 1.0

// --- JSON Feed

// --- shared helpers
