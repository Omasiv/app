package links

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Edit replaces the address of one link in an entry's text. BodyLine and Col say where it was when it was found, and Old
// what it was.
type Edit struct {
	Ref      content.Ref
	BodyLine int
	Col      int
	Old      string
	New      string
}

// Fix makes the edit in the entry's draft, starting one when the entry has none (ADR 0231). Only the address changes. A
// link the draft has moved is found when the draft has one of that address; else the edit is stale and nothing is written.
func Fix(store content.Store, snap content.Snapshot, c schema.Collection, ed Edit, author repo.Signature) (content.Saved, error) {
	to, err := cleanAddress(ed.New)
	if err != nil {
		return content.Saved{}, err
	}
	e, err := content.Open(snap, c, ed.Ref.Path)
	if err != nil {
		return content.Saved{}, err
	}
	at, found := -1, 0
	for _, l := range extractLinks(e.Body) {
		if l.URL != ed.Old {
			continue
		}
		offset := lineStart(e.Body, l.Line) + l.Col
		if l.Line == ed.BodyLine && l.Col == ed.Col {
			at, found = offset, 1
			break
		}
		at = offset
		found++
	}
	if found != 1 {
		return content.Saved{}, &content.ConflictError{Kind: content.ConflictStale, Path: ed.Ref.Path,
			Msg: "the link has moved since the check; edit it in the post"}
	}
	body := e.Body[:at] + to + e.Body[at+len(ed.Old):]
	return content.Save(store, snap, c, content.Edit{Ref: e.Ref, Base: e.Base, Body: &body}, author)
}

// lineStart is the offset of the 1-based line in s.
func lineStart(s string, line int) int {
	at := 0
	for ; line > 1; line-- {
		at += strings.IndexByte(s[at:], '\n') + 1
	}
	return at
}

// cleanAddress is an address that can stand in a Markdown link and in an HTML attribute.
func cleanAddress(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" || strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) >= 0 {
		return "", fmt.Errorf("links: %w: the new address is empty or has a space in it", repo.ErrInvalid)
	}
	return strings.NewReplacer("(", "%28", ")", "%29", "<", "%3C", ">", "%3E", `"`, "%22", "'", "%27").Replace(s), nil
}

// PostAddress is the address a link to an entry has. It is invalid when the entry's page address is not known.
func PostAddress(snap content.Snapshot, c schema.Collection, p string) (string, error) {
	e, err := content.Open(snap, c, p)
	if err != nil {
		return "", err
	}
	if a := EntryAddress(c, p, e.Fields); a != "" {
		return a, nil
	}
	return "", fmt.Errorf("links: %w: the page address of posts in %s is not known; set it in the collection's settings", repo.ErrInvalid, c.Name)
}

// archiveBase is the Internet Archive's service that finds a copy of a page.
const archiveBase = "https://archive.org"

// ArchivedCopy asks the Internet Archive for its latest copy of a page. It is notFound when there is none. The address is
// sent to the archive, so ask only when the person wants a copy. c and base are for tests: nil and "" are the archive's.
func ArchivedCopy(ctx context.Context, c *http.Client, base, page string) (string, error) {
	if !isExternal(page) {
		return "", fmt.Errorf("links: %w: only an address on another site has an archived copy", repo.ErrInvalid)
	}
	if strings.HasPrefix(page, "//") {
		page = "https:" + page
	}
	if c == nil {
		c = newLinkClient(false)
	}
	if base == "" {
		base = archiveBase
	}
	ctx, stop := context.WithTimeout(ctx, 2*checkTimeout)
	defer stop()
	resp, err := doCheckRequest(ctx, c, http.MethodGet, base+"/wayback/available?url="+url.QueryEscape(page))
	if err != nil {
		return "", fmt.Errorf("links: ask the Internet Archive: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("links: the Internet Archive answered %d", resp.StatusCode)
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
		return "", fmt.Errorf("links: read the Internet Archive's answer: %w", err)
	}
	copyURL := out.Archived.Closest.URL
	if !out.Archived.Closest.Available || !isExternal(copyURL) {
		return "", fmt.Errorf("links: no archived copy: %w", repo.ErrNotFound)
	}
	return strings.Replace(copyURL, "http://", "https://", 1), nil
}

// ParseChecked reads a result's time as the shell kept it; one that cannot be read is old.
func ParseChecked(s string) time.Time {
	t, _ := time.Parse(time.RFC3339, s)
	return t
}
