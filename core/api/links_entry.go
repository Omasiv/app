package api

import (
	"fmt"
	"sort"
)

// EntryLinks is the links around one entry, for the editor's side panel.
type EntryLinks struct {
	// Outgoing: every link in the entry's body, in file order. Internal links
	// to an entry carry Target. External ones show the device's cached result,
	// or status "unchecked" if the link was never checked.
	Outgoing []Link `json:"outgoing"` // never null
	// Incoming: links in other entries that reach this one (a link with a
	// #fragment counts), by entry path then line. Ref and Title name the entry
	// the link is in. Never null.
	Incoming []Link `json:"incoming"`
}

// EntryLinks lists the links in and to an entry as of the last synced
// revision (edits in a draft are not seen until published). No network.
func (s *Service) EntryLinks(siteID string, ref EntryRef) (EntryLinks, error) {
	scan, _, _, err := s.linkInputs(siteID)
	if err != nil {
		return EntryLinks{}, err
	}
	if !scan.Paths[ref.Path] {
		return EntryLinks{}, fmt.Errorf("entry %s: %w", ref.Path, ErrNotFound)
	}
	results, ignored, err := s.linkStoreFor(siteID).Results()
	if err != nil {
		return EntryLinks{}, err
	}
	now := s.now()
	out := EntryLinks{Outgoing: []Link{}, Incoming: []Link{}}
	for _, l := range scan.Edges {
		if l.Ref.Path == ref.Path {
			out.Outgoing = append(out.Outgoing, l)
		}
		if l.Target != nil && l.Target.Path == ref.Path && l.Ref.Path != ref.Path {
			out.Incoming = append(out.Incoming, l)
		}
	}
	for _, l := range scan.Internal {
		if l.Ref.Path == ref.Path && l.Target == nil {
			out.Outgoing = append(out.Outgoing, l)
		}
	}
	for _, l := range scan.External {
		if l.Ref.Path != ref.Path {
			continue
		}
		l.Ignored = ignored[l.URL]
		if r, ok := results[l.URL]; !ok {
			l.Status = "unchecked"
		} else {
			l.Status, l.Detail, l.To = r.Status, r.Detail, r.To
			l.Stale = now.Sub(r.Checked) > linkStaleAfter
		}
		out.Outgoing = append(out.Outgoing, l)
	}
	sort.SliceStable(
		out.Outgoing,
		func(i, j int) bool { return linkLess(out.Outgoing[i], out.Outgoing[j]) },
	)
	sort.SliceStable(
		out.Incoming,
		func(i, j int) bool { return linkLess(out.Incoming[i], out.Incoming[j]) },
	)
	return out, nil
}
