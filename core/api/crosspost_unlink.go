package api

import (
	"context"
	"errors"
	"fmt"
	"io/fs"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/gitsync"
)

// UnlinkCrosspost forgets an entry's post on one destination: the link the app wrote to the
// entry is taken out (only that key's lines; ADR 0062: it waits with the other held changes),
// and what this device remembered of an unfinished post is cleared. The post itself is not
// touched; use it after deleting the post, to post the entry again or leave it unannounced.
func (s *Service) UnlinkCrosspost(
	ctx context.Context,
	siteID string,
	ref EntryRef,
	dest string,
) error {
	d, ok := destByID(dest)
	if !ok {
		return fmt.Errorf("unknown cross-post destination %q", dest)
	}
	author, ok := s.siteAuthor(siteID)
	if !ok {
		return ErrNotFound
	}
	return s.withSiteRepo(
		siteID,
		"remove the cross-post link",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			st, err := s.crossStateIn(site, siteID, ref, nil)
			if err != nil {
				return err
			}
			info, ok := st.infos[d.id()]
			if !ok || info.key == "" {
				return fmt.Errorf("%s is not set up for this site", dest)
			}
			_, _, p, err := entryContext(site, ref)
			if err != nil {
				return err
			}
			data, err := fs.ReadFile(site, p)
			if err != nil {
				return fmt.Errorf("entry %s: %w", p, ErrNotFound)
			}
			doc, err := frontmatter.Parse(data)
			if err != nil {
				return err
			}
			// Forget an unfinished post too, so the next one is new rather than a retry.
			switch dest {
			case crossBluesky:
				_ = s.setBlueskyPendingKey(siteID, p, "")
			case crossFediverse:
				_ = s.setPending(siteID, p, nil)
			}
			if _, has := doc.Fields()[info.key]; !has {
				if info.Post == nil {
					return errors.New("this entry has no link to a post there")
				}
				return nil // the link was only remembered on this device
			}
			if err := doc.Delete(info.key); err != nil {
				return err
			}
			_, err = repo.CommitToMain(ctx, gitsync.Change{
				Quiet:   true,
				Base:    mainRev,
				Files:   map[string][]byte{p: doc.Bytes()},
				Message: "Remove the " + info.Name + " link from " + p,
				Author:  author,
			})
			return authErr(err)
		},
	)
}
