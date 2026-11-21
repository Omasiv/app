package api

import (
	"context"
	"errors"
	"io/fs"
	"reflect"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/schema"
)

// MediaConfigEdit is the site's media targets as the user left them, in order
// (the first is the default for new images).
type MediaConfigEdit struct {
	// Seen is the targets as the editor showed them, from GetSchema: if they
	// changed since, the save is a stale conflict.
	Seen  []schema.Media `json:"seen"`
	Media []schema.Media `json:"media"`
}

// SaveMediaConfig writes the site's media targets to pressroom.yml on the
// publish branch (a site without one gets a pressroom.yml holding its
// collections too, as when saving collections) and returns the schema as it
// now loads.
func (s *Service) SaveMediaConfig(
	ctx context.Context,
	siteID string,
	e MediaConfigEdit,
) (Schema, error) {
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return Schema{}, ErrNotFound
	}
	targets := make([]schema.Media, len(e.Media))
	for i, m := range e.Media {
		m.Name = strings.TrimSpace(m.Name)
		m.Input = strings.Trim(strings.TrimSpace(m.Input), "/")
		m.Output = strings.TrimSpace(m.Output)
		if m.S3 != nil {
			c := *m.S3
			c.Bucket, c.PublicURL, c.Endpoint, c.Prefix = strings.TrimSpace(
				c.Bucket,
			), strings.TrimSpace(
				c.PublicURL,
			), strings.TrimSpace(
				c.Endpoint,
			), strings.TrimSpace(
				c.Prefix,
			)
			m.S3 = &c
		}
		if m.Storage == schema.StorageS3 {
			m.Input, m.Output = "", ""
		}
		targets[i] = m
	}
	err := s.withSiteRepo(
		siteID,
		"save media",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			cur, err := schema.Load(site)
			if err != nil {
				return err
			}
			if !sameMedia(cur.Media, e.Seen) {
				return &ConflictError{
					Kind: ConflictStale,
					Path: "pressroom.yml",
					Msg:  "the site's media settings changed since they were opened; reload them",
				}
			}
			target := "pressroom.yml"
			var existing []byte
			for _, name := range []string{"pressroom.yml", "pressroom.yaml"} {
				if b, err := fs.ReadFile(site, name); err == nil {
					target, existing = name, b
					break
				}
			}
			data, err := schema.WriteMedia(existing, cur.Collections, targets)
			if err != nil {
				return err
			}
			if existing == nil && cur.Source != schema.SourceInferred &&
				cur.Source != schema.SourcePressroom &&
				len(cur.Files) > 0 {
				fb, err := schema.FilesBlock(cur.Files)
				if err != nil {
					return err
				}
				data = append(data, fb...)
			}
			if existing != nil && string(data) == string(existing) {
				return nil
			}
			msg := "Update media settings"
			if existing == nil {
				msg = "Add pressroom.yml with this site's media settings"
			}
			if _, err := repo.CommitToMain(ctx, gitsync.Change{Base: mainRev, Files: map[string][]byte{target: data}, Message: msg, Author: author}); err != nil {
				if errors.Is(err, gitsync.ErrConflict) {
					return conflictErr(err, target)
				}
				return authErr(err)
			}
			return nil
		},
	)
	if err != nil {
		return Schema{}, err
	}
	return s.GetSchema(siteID)
}

// sameMedia compares targets as loaded with targets from JSON.
func sameMedia(a, b []schema.Media) bool {
	if len(a) == 0 && len(b) == 0 {
		return true
	}
	return reflect.DeepEqual(a, b)
}
