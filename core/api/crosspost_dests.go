package api

import (
	"context"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/fediverse"
)

type blueskyDest struct{}

func (blueskyDest) id() string { return crossBluesky }

func (blueskyDest) rules() textRules {
	return textRules{limit: maxPostGraphemes, count: Graphemes}
}

func (blueskyDest) describe(s *Service, c crossCtx) (crossInfo, bool) {
	b := c.sc.Bluesky
	if b == nil {
		return crossInfo{}, false
	}
	coll := b.Collections[c.ref.Collection]
	d := crossInfo{
		CrossDest: CrossDest{ID: crossBluesky, Name: "Bluesky", Mode: modeOf(coll.Post)},
		key:       b.Key,
		probe:     map[string]any{"uri": "", "cid": ""},
		linkCard:  coll.LinkCard,
	}
	if m, _ := c.fields[b.Key].(map[string]any); m != nil {
		if uri, _ := m["uri"].(string); uri != "" {
			d.Post = &CrossPost{URL: blueskyURL(uri)}
		}
	}
	_, d.signedIn = s.atprotoIdentityForDID(b.DID)
	return d, true
}

func (blueskyDest) post(
	ctx context.Context,
	s *Service,
	siteID string,
	ref EntryRef,
	info crossInfo,
) CrossOutcome {
	prev, err := s.PreviewBlueskyPost(siteID, ref)
	if err != nil {
		return crossFail(crossBluesky, err)
	}
	p, err := s.PostToBluesky(
		ctx,
		siteID,
		ref,
		BlueskyPostInput{Text: prev.Text, LinkCard: info.linkCard},
	)
	if err != nil {
		return crossFail(crossBluesky, err)
	}
	return CrossOutcome{Dest: crossBluesky, State: "posted", URL: p.URL}
}

type fediverseDest struct{}

func (fediverseDest) id() string { return crossFediverse }

func (fediverseDest) rules() textRules {
	return textRules{
		limit:     500,
		linkChars: 23,
		count:     func(t string) int { return fediverse.CountChars(t, 23) },
	}
}

func (fediverseDest) describe(s *Service, c crossCtx) (crossInfo, bool) {
	f := c.sc.Fediverse
	if f == nil {
		return crossInfo{}, false
	}
	d := crossInfo{
		CrossDest: CrossDest{
			ID:   crossFediverse,
			Name: "Fediverse",
			Mode: modeOf(f.Collections[c.ref.Collection].Post),
		},
		key:   f.Key,
		probe: map[string]any{"url": "", "id": "", "instance": ""},
	}
	if l := readFediverseLink(c.fields, f.Key); l.URL != "" {
		d.Post = &CrossPost{URL: l.URL}
	} else if pend, _ := s.pendingFor(c.siteID, c.path, false); pend.Post != nil {
		d.Post = &CrossPost{URL: pend.Post.URL}
	}
	x, _, err := s.fediverseProvider(f.Acct)
	d.signedIn = err == nil && !x.SignedOut
	return d, true
}

func (fediverseDest) post(
	ctx context.Context,
	s *Service,
	siteID string,
	ref EntryRef,
	_ crossInfo,
) CrossOutcome {
	prev, err := s.PreviewFediversePost(ctx, siteID, ref)
	if err != nil {
		return crossFail(crossFediverse, err)
	}
	p, err := s.PostEntryToFediverse(ctx, siteID, ref, FediversePostInput{Text: prev.Text})
	if err != nil {
		return crossFail(crossFediverse, err)
	}
	return CrossOutcome{Dest: crossFediverse, State: "posted", URL: p.URL}
}

const crossMicropub = "micropub"

type micropubDest struct{}

func (micropubDest) id() string { return crossMicropub }

// A Micropub server sets no limit: the text is counted, never cut.
func (micropubDest) rules() textRules {
	return textRules{count: utf8.RuneCountInString}
}

func (micropubDest) describe(s *Service, c crossCtx) (crossInfo, bool) {
	m := c.sc.Micropub
	if m == nil {
		return crossInfo{}, false
	}
	d := crossInfo{
		CrossDest: CrossDest{
			ID:   crossMicropub,
			Name: "Micropub",
			Mode: modeOf(m.Collections[c.ref.Collection].Post),
		},
		key:   m.Key,
		probe: map[string]any{"url": ""},
	}
	if u := readMicropubLink(c.fields, m.Key); u != "" {
		d.Post = &CrossPost{URL: u}
	} else if u := s.micropubPendingURL(c.siteID, c.path); u != "" {
		d.Post = &CrossPost{URL: u}
	}
	_, _, err := s.micropubClient(m.Endpoint)
	d.signedIn = err == nil
	return d, true
}

func (micropubDest) post(
	ctx context.Context,
	s *Service,
	siteID string,
	ref EntryRef,
	_ crossInfo,
) CrossOutcome {
	prev, err := s.PreviewMicropubPost(ctx, siteID, ref)
	if err != nil {
		return crossFail(crossMicropub, err)
	}
	p, err := s.PostEntryToMicropub(ctx, siteID, ref, MicropubPostInput{Text: prev.Text})
	if err != nil {
		return crossFail(crossMicropub, err)
	}
	return CrossOutcome{Dest: crossMicropub, State: "posted", URL: p.URL}
}

const crossDevto = "devto"

type devtoDest struct{}

func (devtoDest) id() string { return crossDevto }

// An article has no text limit and no post template; the preview does not use these rules.
func (devtoDest) rules() textRules { return textRules{count: utf8.RuneCountInString} }

func (devtoDest) describe(s *Service, c crossCtx) (crossInfo, bool) {
	d := c.sc.Devto
	if d == nil {
		return crossInfo{}, false
	}
	info := crossInfo{
		CrossDest: CrossDest{
			ID:   crossDevto,
			Name: "dev.to",
			Mode: modeOf(d.Collections[c.ref.Collection].Post),
		},
		key:   d.Key,
		probe: map[string]any{"url": ""},
	}
	if u := readMicropubLink(c.fields, d.Key); u != "" {
		info.Post = &CrossPost{URL: u}
	} else if u, _ := s.devtoPending(c.siteID, c.path); u != "" {
		info.Post = &CrossPost{URL: u}
	}
	_, err := s.devtoClient()
	info.signedIn = err == nil
	return info, true
}

func (devtoDest) post(
	ctx context.Context,
	s *Service,
	siteID string,
	ref EntryRef,
	_ crossInfo,
) CrossOutcome {
	p, err := s.PostEntryToDevto(ctx, siteID, ref)
	if err != nil {
		return crossFail(crossDevto, err)
	}
	return CrossOutcome{Dest: crossDevto, State: "posted", URL: p.URL}
}
