package bridge

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/links"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// SiteLinks lists the links on the published site that need a look (ADR 0231). resultsJSON is the JSON array of
// wire.LinkResult the shell keeps, and ignoredJSON the array of addresses the person ignores; "" is none. It asks no other
// site. Value is a wire.SiteLinks.
func SiteLinks(dir, branch, prefix, username, token, resultsJSON, ignoredJSON string) *Reply {
	var kept []wire.LinkResult
	var skip []string
	if err := decodeList(resultsJSON, &kept); err != nil {
		return failureReply(err)
	}
	if err := decodeList(ignoredJSON, &skip); err != nil {
		return failureReply(err)
	}
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	idx, err := links.Scan(st.snap)
	if err != nil {
		return failureReply(err)
	}
	results, ignored := map[string]links.Result{}, map[string]bool{}
	for _, r := range kept {
		results[r.URL] = links.Result{URL: r.URL, Status: r.Status, Detail: r.Detail, To: r.To, Checked: links.ParseChecked(r.Checked)}
	}
	for _, u := range skip {
		ignored[u] = true
	}
	now := time.Now()
	out := wire.SiteLinks{Problems: []wire.LinkProblem{}, ToCheck: append([]string{}, idx.ToCheck(results, ignored, now)...)}
	for _, u := range idx.ExternalURLs(ignored) {
		out.External++
		if results[u].Status == "unknown" {
			out.Unknown++
		}
	}
	for _, p := range idx.Problems(st.snap, st.sch, results, ignored, now) {
		out.Problems = append(out.Problems, wire.LinkProblem{
			Ref: entryRef(p.Ref), Title: p.Title, Line: p.Line, BodyLine: p.BodyLine, Col: p.Col, Text: p.Text, URL: p.URL,
			Kind: p.Kind, Status: p.Status, Detail: p.Detail, Ignored: p.Ignored, Fix: p.Fix, FixTitle: p.FixTitle, Fixed: p.Fixed,
		})
	}
	return &Reply{Value: encode(out)}
}

// CheckLinks asks each address in urlsJSON, a JSON array, whether it is alive. Nothing about the site or the person is
// sent. A long list is given in parts, so that the shell can show how far it is and stop. Value is an array of
// wire.LinkResult.
func CheckLinks(urlsJSON string) *Reply {
	var urls []string
	if err := decodeList(urlsJSON, &urls); err != nil {
		return failureReply(err)
	}
	var mu sync.Mutex
	out := []wire.LinkResult{}
	links.Check(context.Background(), urls, links.CheckOptions{}, func(r links.Result) {
		mu.Lock()
		defer mu.Unlock()
		out = append(out, wire.LinkResult{URL: r.URL, Status: r.Status, Detail: r.Detail, To: r.To, Checked: r.Checked.UTC().Format(time.RFC3339)})
	})
	return &Reply{Value: encode(out)}
}

// FixLink replaces the address oldURL of one link in an entry's text with newURL, in the entry's draft. bodyLine and col
// are the link's, from SiteLinks. It is stale when the link is no longer there. Value is a wire.Saved.
func FixLink(dir, branch, prefix, username, token, collection, path string, bodyLine, col int, oldURL, newURL, name, email string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	saved, err := links.Fix(st.s, st.snap, c, links.Edit{
		Ref: content.Ref{Collection: collection, Path: path}, BodyLine: bodyLine, Col: col, Old: oldURL, New: newURL,
	}, signature(name, email))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.Saved{Draft: saved.Draft, Rev: saved.Rev, Changed: saved.Changed, Path: saved.Path})}
}

// PostAddress is the address a link to an entry has on its own site. Value is a JSON string.
func PostAddress(dir, branch, prefix, username, token, collection, path string) *Reply {
	st, c, err := writeTarget(dir, branch, prefix, username, token, collection)
	if err != nil {
		return failureReply(err)
	}
	a, err := links.PostAddress(st.snap, c, path)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(a)}
}

// ArchivedCopy asks the Internet Archive for its latest copy of a page, and sends it the page's address. notFound when it
// has none. Value is a JSON string.
func ArchivedCopy(page string) *Reply {
	a, err := links.ArchivedCopy(context.Background(), nil, "", page)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(a)}
}

// decodeList reads a JSON array; "" is an empty one.
func decodeList(s string, into any) error {
	if s == "" {
		return nil
	}
	if err := json.Unmarshal([]byte(s), into); err != nil {
		return &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	return nil
}
