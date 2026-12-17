package standardsite

import (
	"fmt"
	"time"

	"github.com/Omasiv/app/core/atproto"
	"github.com/Omasiv/app/core/frontmatter"
)

// Link is an entry's own value under the site's frontmatter key (ADR 0018). The app owns the key: it
// holds the document's record URI, an optional publish flag, and the Bluesky post's reference.
type Link struct {
	URI     string
	Publish *bool
	// raw is the whole map as the file holds it, so keys the app does not own are written back unchanged.
	raw map[string]any
}

// ReadLink reads the entry's link from its frontmatter fields.
func ReadLink(fields map[string]any, key string) Link {
	m, _ := fields[key].(map[string]any)
	l := Link{raw: map[string]any{}}
	for k, v := range m {
		l.raw[k] = v
	}
	l.URI, _ = m["uri"].(string)
	if b, ok := m["publish"].(bool); ok {
		l.Publish = &b
	}
	return l
}

// Publishes says whether an entry with this link goes to atproto. The entry's own flag wins; without
// one, a collection in "all" mode publishes and one in "explicit" mode does not.
func Publishes(c Collection, l Link) bool {
	if l.Publish != nil {
		return *l.Publish
	}
	return c.Publish == PublishAll
}

// EntryPlan is what publishing one entry does to its file. Data is the file with its link written in;
// it is set only when Changed. RKey is the document record's key, empty when the entry is not published
// (an opt-out only edits the file).
type EntryPlan struct {
	Path    string
	Data    []byte
	Changed bool
	RKey    string
}

// PlanEntry works out an entry's atproto state from its file. opt is the author's choice for this
// entry (nil: none). It returns nil when there is nothing to do: the collection is not published, the
// file is read-only or unreadable, or the entry does not publish and has no record.
//
// A new record key is minted from tids and written into the file, so the publish commit carries the URI
// and a retry uses the same key. An existing URI keeps its key when it names this site's document record.
func PlanEntry(s Settings, collection, path string, data []byte, opt *bool, now time.Time, tids *atproto.TIDClock) (*EntryPlan, error) {
	c, ok := s.Collections[collection]
	if !ok {
		return nil, nil
	}
	doc, err := frontmatter.Parse(data)
	if err != nil || doc.Format() == frontmatter.JSON {
		return nil, nil // read-only or unreadable: the editor already says so
	}
	l := ReadLink(doc.Fields(), s.Key)
	if opt != nil {
		l.Publish = opt
	}
	if !Publishes(c, l) {
		// An explicit opt-out is recorded, so the next publish keeps it.
		if opt != nil && l.raw["publish"] != *opt && (l.URI != "" || *opt != (c.Publish == PublishAll)) {
			l.raw["publish"] = *opt
			if err := doc.Set(s.Key, l.raw); err != nil {
				return nil, fmt.Errorf("frontmatter %s: %w", s.Key, err)
			}
			return &EntryPlan{Path: path, Data: doc.Bytes(), Changed: true}, nil
		}
		return nil, nil
	}
	plan := &EntryPlan{Path: path}
	if l.URI != "" {
		did, coll, rkey, err := atproto.ParseRecordURI(l.URI)
		if err == nil && did == s.DID && coll == CollectionDocument {
			plan.RKey = rkey
		}
	}
	if plan.RKey == "" {
		plan.RKey = tids.Next(now)
		l.raw["uri"] = atproto.RecordURI(s.DID, CollectionDocument, plan.RKey)
		plan.Changed = true
	}
	if opt != nil && *opt && c.Publish == PublishExplicit && l.raw["publish"] != true {
		l.raw["publish"] = true
		plan.Changed = true
	}
	if plan.Changed {
		if err := doc.Set(s.Key, l.raw); err != nil {
			return nil, fmt.Errorf("frontmatter %s: %w", s.Key, err)
		}
	}
	plan.Data = doc.Bytes()
	return plan, nil
}

// WillPut says whether the plan writes a document record.
func (p *EntryPlan) WillPut() bool { return p != nil && p.RKey != "" }
