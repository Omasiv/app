package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"net/url"
	"strings"
	"unicode"

	"github.com/webxsid/pressroom/core/schema"
)

// LinkFix replaces one link in an entry's body. BodyLine and Col say where the
// link was when it was checked; Old is what was there.
type LinkFix struct {
	Ref      EntryRef `json:"ref"`
	BodyLine int      `json:"bodyLine"`
	Col      int      `json:"col"`
	Old      string   `json:"old"`
	New      string   `json:"new,omitempty"` // the replacement address, or
	// To is an entry to point at: its first address is written, keeping the
	// "#fragment" of Old.
	To *EntryRef `json:"to,omitempty"`
}

// FixLink replaces that one link in the entry's draft body (starting a draft
// when the entry has none). Only the replaced text changes. If the line no
// longer holds Old at Col, it is ErrConflict (ConflictStale) and nothing is
// written: run the check again.
func (s *Service) FixLink(ctx context.Context, siteID string, fix LinkFix) (SaveResult, error) {
	repl := fix.New
	if fix.To != nil {
		a, err := s.pointAddress(siteID, *fix.To)
		if err != nil {
			return SaveResult{}, err
		}
		repl = a
		if i := strings.IndexByte(fix.Old, '#'); i >= 0 {
			repl += fix.Old[i:]
		}
	}
	if repl == "" ||
		strings.IndexFunc(
			repl,
			func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || r == ')' },
		) >= 0 {
		return SaveResult{}, errors.New("api: the new address is empty or holds spaces or ')'")
	}
	entry, err := s.GetEntry(siteID, fix.Ref)
	if err != nil {
		return SaveResult{}, err
	}
	if entry.ReadOnly {
		return SaveResult{}, fmt.Errorf(
			"api: %s is being %sd in a draft: %w",
			fix.Ref.Path,
			entry.Pending,
			ErrConflict,
		)
	}
	stale := &ConflictError{
		Kind: ConflictStale,
		Path: fix.Ref.Path,
		Msg:  "The entry changed since the check. Run the check again.",
	}
	lines := strings.Split(entry.Body, "\n") // a "\r" stays at the end of its line
	at := -1                                 // byte offset of Old in entry.Body
	if fix.BodyLine >= 1 && fix.BodyLine <= len(lines) && fix.Old != "" && fix.Col >= 0 {
		if line := lines[fix.BodyLine-1]; fix.Col+len(fix.Old) <= len(line) &&
			line[fix.Col:fix.Col+len(fix.Old)] == fix.Old {
			at = len(strings.Join(lines[:fix.BodyLine-1], "\n")) + fix.Col
			if fix.BodyLine > 1 {
				at++ // the newline before the line
			}
		}
	}
	if at < 0 && entry.Source == "draft" && fix.Old != "" {
		// The draft moved the link since the check, which read the published
		// body. Take the one place the old text still is.
		if strings.Count(entry.Body, fix.Old) != 1 {
			return SaveResult{}, &ConflictError{
				Kind: ConflictStale,
				Path: fix.Ref.Path,
				Msg:  "The link moved in the draft. Edit it in the entry.",
			}
		}
		at = strings.Index(entry.Body, fix.Old)
	}
	if at < 0 {
		return SaveResult{}, stale
	}
	body := entry.Body[:at] + repl + entry.Body[at+len(fix.Old):]
	return s.SaveDraft(ctx, siteID, EntryEdit{Ref: entry.Ref, Base: entry.Base, Body: &body})
}

// pointAddress is the address a link to entry ref would use.
func (s *Service) pointAddress(siteID string, ref EntryRef) (string, error) {
	var sch schema.Schema
	if err := s.withSiteFS(siteID, "read schema", func(site fs.FS) (err error) {
		sch, err = schema.Load(site)
		return err
	}); err != nil {
		return "", err
	}
	entry, err := s.GetEntry(siteID, ref)
	if err != nil {
		return "", err
	}
	for _, c := range sch.Collections {
		if c.Name != ref.Collection {
			continue
		}
		if addrs := entryAddresses(c, ref.Path, entry.Fields); len(addrs) > 0 {
			return addrs[0], nil
		}
		return "", fmt.Errorf(
			"api: collection %q has no page address, so a link to it cannot be written; set one in Settings > Collections",
			c.Name,
		)
	}
	return "", fmt.Errorf("api: collection %q: %w", ref.Collection, ErrNotFound)
}

// WaybackCopy asks the Internet Archive for the closest snapshot of rawURL.
// It is a third-party request, made only when the editor asks for a copy.
// ErrNotFound when there is none.
func (s *Service) WaybackCopy(ctx context.Context, rawURL string) (string, error) {
	if !isExternal(rawURL) {
		return "", errors.New("api: only an external address has a Wayback copy")
	}
	if strings.HasPrefix(rawURL, "//") {
		rawURL = "https:" + rawURL
	}
	base := strings.TrimSuffix(s.waybackBase, "/")
	if base == "" {
		base = "https://archive.org"
	}
	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		base+"/wayback/available?url="+url.QueryEscape(rawURL),
		nil,
	)
	if err != nil {
		return "", err
	}
	cc := *s.linkClient
	cc.Jar = nil
	resp, err := cc.Do(req)
	if err != nil {
		return "", fmt.Errorf("api: ask the Internet Archive: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("api: the Internet Archive answered %d", resp.StatusCode)
	}
	var out struct {
		Archived struct {
			Closest struct {
				Available bool   `json:"available"`
				URL       string `json:"url"`
			} `json:"closest"`
		} `json:"archived_snapshots"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&out); err != nil {
		return "", fmt.Errorf("api: read the Internet Archive's answer: %w", err)
	}
	c := out.Archived.Closest
	if !c.Available || c.URL == "" {
		return "", fmt.Errorf("no archived copy of %s: %w", rawURL, ErrNotFound)
	}
	return strings.Replace(c.URL, "http://", "https://", 1), nil
}
