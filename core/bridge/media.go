package bridge

import (
	"context"
	"encoding/json"

	"github.com/Omasiv/app/core/media"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// Media library (ADR 0054). The shell passes the device's S3 identities (endpoint, region, keys) for the targets it has
// storage for, as a JSON array of wire.MediaS3Identity; the core keeps none of them.

// MediaLibrary returns one page of the site's media, with the entries that use each asset. identitiesJSON is a JSON
// array of wire.MediaS3Identity, or "". target and kind filter the page; cursor is the last ID of the previous page.
func MediaLibrary(dir, branch, prefix, username, token, identitiesJSON, target, kind, cursor string, limit int) *Reply {
	st, err := loadState(dir, branch, prefix, username, token)
	if err != nil {
		return failureReply(err)
	}
	var rows []wire.MediaS3Identity
	if identitiesJSON != "" {
		if err := json.Unmarshal([]byte(identitiesJSON), &rows); err != nil {
			return failureReply(repo.ErrInvalid)
		}
	}
	ids := make([]media.S3Identity, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, media.S3Identity{Target: r.Target, Endpoint: r.Endpoint, Region: r.Region, AccessKey: r.AccessKey, Secret: r.Secret})
	}
	page, err := media.Library(context.Background(), st.snap, ids, media.Query{Target: target, Kind: kind, Cursor: cursor, Limit: limit})
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(mediaPageWire(page))}
}

// mediaPageWire is the wire shape of a library page.
func mediaPageWire(p media.Page) wire.MediaLibraryPage {
	out := wire.MediaLibraryPage{
		Assets: []wire.MediaAsset{}, Statuses: []wire.MediaTargetStatus{},
		Incomplete: p.Incomplete, NextCursor: p.NextCursor,
	}
	for _, s := range p.Statuses {
		out.Statuses = append(out.Statuses, wire.MediaTargetStatus{Target: s.Target, Complete: s.Complete, Reason: s.Reason})
	}
	for _, a := range p.Assets {
		row := wire.MediaAsset{
			ID: a.ID, Source: a.Source, Target: a.Target, Path: a.Path, Key: a.Key, URL: a.URL, Kind: a.Kind,
			Size: a.Size, SizeKnown: a.SizeKnown, OnBranch: a.OnBranch,
			Drafts: []wire.MediaDraftState{}, Usage: []wire.MediaUsage{},
		}
		for _, d := range a.Drafts {
			row.Drafts = append(row.Drafts, wire.MediaDraftState{Name: d.Name, Deleted: d.Deleted})
		}
		for _, u := range a.Usage {
			row.Usage = append(row.Usage, wire.MediaUsage{Collection: u.Collection, Path: u.Path, Draft: u.Draft})
		}
		row.AltSet, row.FocalSet = a.Metadata.Alt != nil, a.Metadata.Focal != nil
		if a.Metadata.Alt != nil {
			row.Alt = *a.Metadata.Alt
		}
		if a.Metadata.Focal != nil {
			row.FocalX, row.FocalY = a.Metadata.Focal.X, a.Metadata.Focal.Y
		}
		row.MetaBase, row.MetaOwner = a.MetaBase, a.MetaOwner
		out.Assets = append(out.Assets, row)
	}
	return out
}
