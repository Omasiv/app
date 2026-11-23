package api

import (
	"context"
	"fmt"
	"io/fs"
	"unicode/utf8"

	"github.com/webxsid/pressroom/core/fediverse"
	"github.com/webxsid/pressroom/core/gitsync"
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
	text string,
) CrossOutcome {
	if text == "" {
		prev, err := s.PreviewBlueskyPost(siteID, ref)
		if err != nil {
			return crossFail(crossBluesky, err)
		}
		text = prev.Text
	}
	p, err := s.PostToBluesky(
		ctx,
		siteID,
		ref,
		BlueskyPostInput{Text: text, LinkCard: info.linkCard, Images: true},
	)
	if err != nil {
		return crossFail(crossBluesky, err)
	}
	return CrossOutcome{Dest: crossBluesky, State: "posted", URL: p.URL, Detail: p.LeftOut}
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
		d.LinkUnsaved = true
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
	text string,
) CrossOutcome {
	if text == "" {
		prev, err := s.PreviewFediversePost(ctx, siteID, ref)
		if err != nil {
			return crossFail(crossFediverse, err)
		}
		text = prev.Text
	}
	p, err := s.PostEntryToFediverse(ctx, siteID, ref, FediversePostInput{Text: text})
	if err != nil {
		return crossFail(crossFediverse, err)
	}
	return CrossOutcome{Dest: crossFediverse, State: "posted", URL: p.URL, Detail: p.LeftOut}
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
		d.LinkUnsaved = true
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
	text string,
) CrossOutcome {
	if text == "" {
		prev, err := s.PreviewMicropubPost(ctx, siteID, ref)
		if err != nil {
			return crossFail(crossMicropub, err)
		}
		text = prev.Text
	}
	p, err := s.PostEntryToMicropub(ctx, siteID, ref, MicropubPostInput{Text: text})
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
		info.LinkUnsaved = true
	}
	_, _, err := s.devtoClient(d.Account)
	info.signedIn = err == nil
	return info, true
}

func (devtoDest) post(
	ctx context.Context,
	s *Service,
	siteID string,
	ref EntryRef,
	_ crossInfo,
	_ string, // an article is the whole entry; there is no text to replace
) CrossOutcome {
	p, err := s.PostEntryToDevto(ctx, siteID, ref)
	if err != nil {
		return crossFail(crossDevto, err)
	}
	return CrossOutcome{Dest: crossDevto, State: "posted", URL: p.URL}
}

// textPreview is a text destination's preview: the text, counted by its service's rules.
func textPreview(d crossDest, text string) CrossPreview {
	r := d.rules()
	p := CrossPreview{Dest: d.id(), Text: text, Count: r.count(text), Limit: r.limit}
	if r.limit > 0 && p.Count > r.limit {
		p.Warnings = []string{fmt.Sprintf("%d over the limit", p.Count-r.limit)}
	}
	return p
}

func (b blueskyDest) preview(
	s *Service,
	repo *gitsync.Repo,
	site fs.FS,
	ref EntryRef,
) (CrossPreview, error) {
	e, err := s.loadPostEntry(site, repo, ref, false)
	if err != nil {
		return CrossPreview{}, err
	}
	p := textPreview(b, e.preview.Text)
	imgs := postImages(e.data)
	p.Images = len(imgs)
	p.Warnings = append(p.Warnings, imageWarnings(site, e.path, imgs, maxBlueskyImage)...)
	return p, nil
}

func (f fediverseDest) preview(
	s *Service,
	repo *gitsync.Repo,
	site fs.FS,
	ref EntryRef,
) (CrossPreview, error) {
	e, err := s.loadFediverseEntry(site, repo, ref, false)
	if err != nil {
		return CrossPreview{}, err
	}
	r := f.rules() // the instance's own limit needs the network; the defaults stand in
	p := textPreview(f, fediverse.BuildText(e.coll.Template, e.template, r.limit, r.linkChars))
	imgs := postImages(e.data)
	p.Images = len(imgs)
	p.Warnings = append(p.Warnings, imageWarnings(site, e.path, imgs, maxFediverseImage)...)
	return p, nil
}

func (m micropubDest) preview(
	s *Service,
	repo *gitsync.Repo,
	site fs.FS,
	ref EntryRef,
) (CrossPreview, error) {
	e, err := s.loadMicropubEntry(site, repo, ref, false)
	if err != nil {
		return CrossPreview{}, err
	}
	p := textPreview(m, e.preview.Text)
	for _, im := range e.preview.Images {
		if im.Problem != "" {
			p.Warnings = append(p.Warnings, im.Problem)
		} else {
			p.Images++
		}
	}
	return p, nil
}

func (devtoDest) preview(
	s *Service,
	repo *gitsync.Repo,
	site fs.FS,
	ref EntryRef,
) (CrossPreview, error) {
	e, err := s.loadDevtoEntry(site, repo, ref, false)
	if err != nil {
		return CrossPreview{}, err
	}
	return CrossPreview{
		Dest:     crossDevto,
		Whole:    true,
		Text:     e.article.Title,
		Warnings: e.article.Warnings,
	}, nil
}
