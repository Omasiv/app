package api

import (
	"context"
	"io/fs"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// CrossPreview is what publishing a draft would send to one destination (ADR 0060).
type CrossPreview struct {
	Dest string `json:"dest"`
	Name string `json:"name"`
	// Mode is the collection's rule: "explicit" or "auto".
	Mode string `json:"mode"`
	Text string `json:"text"`
	// Count and Limit are the text's length and the service's limit (0 = none).
	Count int `json:"count"`
	Limit int `json:"limit"`
	// Warnings are things to look at before sending: over the limit, shortcodes.
	Warnings []string `json:"warnings,omitempty"`
	// Blocked is "signedout" when this device has no working account.
	Blocked string `json:"blocked,omitempty"`
	// Skipped: the entry opts out (`crosspost: {id: false}`); it is listed so it can be undone.
	Skipped bool `json:"skipped"`
	// Whole: the whole entry is sent (an article); Text is its title.
	Whole bool `json:"whole,omitempty"`
	// Images is how many of the body's images go with the post as attachments.
	Images int `json:"images,omitempty"`
}

// PreviewCrosspost lists what publishing the draft would cross-post: every destination
// whose rule is Always or Ask me and that has no post yet, built from the draft as it is
// saved, so a new title or date shows. It makes no network call.
func (s *Service) PreviewCrosspost(
	_ context.Context,
	siteID string,
	d DraftRef,
) ([]CrossPreview, error) {
	var out []CrossPreview
	err := s.withSiteRepo(
		siteID,
		"preview cross-posts",
		func(repo *gitsync.Repo, _ string, _ fs.FS) error {
			tree, err := repo.FS(d.Rev)
			if err != nil {
				return err
			}
			sc, _, p, err := entryContext(tree, d.Entry)
			if err != nil {
				return err
			}
			var fields map[string]any
			var doc *frontmatter.Doc
			if data, err := fs.ReadFile(tree, p); err == nil {
				if d, err := frontmatter.Parse(data); err == nil {
					doc, fields = d, d.Fields()
				}
			}
			skips := schema.CrosspostSkips(fields)
			c := crossCtx{ref: d.Entry, siteID: siteID, sc: sc, path: p, fields: fields}
			for _, dest := range crossDests {
				info, ok := dest.describe(s, c)
				// JSON frontmatter can't take the link, so the entry is never posted (as crossState says).
				if readOnly := doc != nil && doc.Set(info.key, info.probe) != nil; !ok ||
					!postsOn(info.Mode) ||
					info.Post != nil ||
					readOnly {
					continue
				}
				pv, err := dest.preview(s, repo, tree, d.Entry)
				if err != nil {
					return err
				}
				pv.Name, pv.Mode, pv.Skipped = info.Name, info.Mode, skips[info.ID]
				if !info.signedIn {
					pv.Blocked = "signedout"
				}
				out = append(out, pv)
			}
			return nil
		},
	)
	return out, err
}

// CrossCount is the length of a text against a destination's limit.
type CrossCount struct {
	Count int `json:"count"`
	// Limit is 0 when the service sets none.
	Limit int `json:"limit"`
	// Over is how many characters are over the limit (0 if none).
	Over int `json:"over"`
}

// CountCrosspostText counts text the way a destination does, so an edited text can be
// checked as it is typed. It needs no site and makes no network call.
func (s *Service) CountCrosspostText(dest, text string) (CrossCount, error) {
	d, ok := destByID(dest)
	if !ok {
		return CrossCount{}, ErrNotFound
	}
	r := d.rules()
	c := CrossCount{Count: r.count(text), Limit: r.limit}
	if r.limit > 0 && c.Count > r.limit {
		c.Over = c.Count - r.limit
	}
	return c, nil
}
