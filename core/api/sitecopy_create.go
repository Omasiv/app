package api

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"mime"
	"net/url"
	"path"
	"strings"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/media"
	"github.com/webxsid/pressroom/core/schema"
	"github.com/webxsid/pressroom/core/sitecopy"
)

const (
	siteCopyAssetLimit     int64 = 20 << 20
	siteCopyOperationLimit int64 = 100 << 20
)

type siteCopyPreparedMedia struct {
	bytes       []byte
	target      *MediaTarget
	replacement string
	reused      bool
}

func (s *Service) CreateSiteCopy(
	ctx context.Context,
	req SiteCopyCreateRequest,
) (SiteCopyResult, error) {
	if !siteCopyUUID.MatchString(req.OperationID) {
		return SiteCopyResult{}, fmt.Errorf("invalid site copy operation ID")
	}
	lock := s.siteCopyOperationLock(req.OperationID)
	lock.Lock()
	defer lock.Unlock()
	prior, priorErr := s.loadSiteCopyReceipt(req.OperationID)
	if priorErr == nil && prior.Phase == "complete" {
		bound := digestJSON(struct {
			Plan    string
			Choices SiteCopyChoices
			Review  string
		}{req.Plan.Token, req.Choices, req.ReviewToken})
		if prior.Payload != bound {
			return SiteCopyResult{}, fmt.Errorf(
				"operation ID is already bound to a different reviewed copy",
			)
		}
		return s.getSiteCopyOperationLocked(ctx, req.OperationID)
	}
	if priorErr != nil && !errors.Is(priorErr, fs.ErrNotExist) {
		return SiteCopyResult{}, priorErr
	}
	plan, err := s.PrepareSiteCopy(
		ctx,
		SiteCopyPrepareRequest{Source: req.Plan.Source, Destination: req.Plan.Destination},
	)
	if err != nil {
		return SiteCopyResult{}, err
	}
	if req.Plan.Token != plan.Token {
		return SiteCopyResult{}, siteCopyStaleConflict(
			plan.Source.Entry.Path,
			"the copy plan changed; prepare and review it again",
		)
	}
	payload := digestJSON(struct {
		Plan    string
		Choices SiteCopyChoices
		Review  string
	}{plan.Token, req.Choices, req.ReviewToken})
	receipt, err := s.loadSiteCopyReceipt(req.OperationID)
	receiptMissing := errors.Is(err, fs.ErrNotExist)
	if err == nil {
		if receipt.Payload != payload {
			return SiteCopyResult{}, fmt.Errorf(
				"operation ID is already bound to a different reviewed copy",
			)
		}
		if receipt.Phase == "complete" {
			return s.getSiteCopyOperationLocked(ctx, req.OperationID)
		}
		if receipt.Name != "" {
			if result, ok := s.recoverSiteCopyDraft(receipt); ok {
				receipt.Result = result
				receipt.Phase = "complete"
				_ = s.saveSiteCopyReceipt(receipt)
				return result, nil
			}
			if receipt.Phase == "prepared" {
				result, e := s.resumeSiteCopyDraft(ctx, receipt)
				if e != nil {
					return SiteCopyResult{}, e
				}
				receipt.Result = result
				receipt.Phase = "complete"
				if e = s.saveSiteCopyReceipt(receipt); e != nil {
					return SiteCopyResult{}, e
				}
				return result, nil
			}
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return SiteCopyResult{}, err
	}
	if err == nil && receipt.Name != "" {
		return SiteCopyResult{}, fmt.Errorf(
			"the prior site copy is incomplete and cannot be safely recreated; inspect its operation status",
		)
	}
	review, err := s.ReviewSiteCopy(ctx, SiteCopyReviewRequest{Plan: plan, Choices: req.Choices})
	if err != nil {
		return SiteCopyResult{}, err
	}
	if !review.CanCreate {
		return SiteCopyResult{}, fmt.Errorf("site copy review has unresolved blockers")
	}
	if req.ReviewToken == "" || req.ReviewToken != review.Token {
		return SiteCopyResult{}, siteCopyStaleConflict(
			plan.Source.Entry.Path,
			"the reviewed copy changed; review it again",
		)
	}
	if receiptMissing {
		receipt = siteCopyReceipt{
			Version:         1,
			OperationID:     req.OperationID,
			Payload:         payload,
			SourceRev:       plan.SourceRev,
			DestinationRev:  plan.DestinationRev,
			DestinationSite: plan.Destination.SiteID,
			Phase:           "intent",
		}
		if err = s.saveSiteCopyReceipt(receipt); err != nil {
			return SiteCopyResult{}, err
		}
	}
	source, err := s.GetEntry(plan.Source.SiteID, plan.Source.Entry)
	if err != nil {
		return SiteCopyResult{}, err
	}
	if source.Base != plan.Source.Base {
		return SiteCopyResult{}, siteCopyStaleConflict(
			plan.Source.Entry.Path,
			"the source entry changed; prepare the copy again",
		)
	}
	assetBytes := map[string]siteCopyPreparedMedia{}
	var mediaTotal int64
	sourceSnapshot, err := s.snapshotSiteCopySource(plan.Source)
	if err != nil {
		return SiteCopyResult{}, err
	}
	destinationSnapshot, err := s.snapshotSiteCopyDestination(plan.Destination)
	if err != nil {
		return SiteCopyResult{}, err
	}
	for _, asset := range plan.Assets {
		choice, ok := copyMediaChoice(req.Choices.Media, asset.ID)
		if !ok || choice.Action != "copy" {
			continue
		}
		target := copyTarget(plan.MediaGroups, asset.ID, choice.Target)
		if target == nil || target.Inferred {
			return SiteCopyResult{}, fmt.Errorf(
				"asset %s requires a configured destination target",
				asset.ID,
			)
		}
		if target.Storage == "s3" && asset.Kind == "s3" {
			srcCfg, ok := mediaConfig(sourceSnapshot.schema, asset.SourceTarget)
			if !ok {
				return SiteCopyResult{}, fmt.Errorf("source media target is unavailable")
			}
			dstCfg, ok := mediaConfig(destinationSnapshot.schema, target.Name)
			if !ok {
				return SiteCopyResult{}, fmt.Errorf("destination media target is unavailable")
			}
			srcClient, e := s.siteCopyS3(plan.Source.SiteID, srcCfg)
			if e != nil {
				return SiteCopyResult{}, e
			}
			dstClient, e := s.siteCopyS3(plan.Destination.SiteID, dstCfg)
			if e != nil {
				return SiteCopyResult{}, e
			}
			if sitecopy.SameStorage(
				sitecopy.StorageLocation{Endpoint: srcClient.Endpoint, Bucket: srcClient.Bucket},
				sitecopy.StorageLocation{Endpoint: dstClient.Endpoint, Bucket: dstClient.Bucket},
			) {
				assetBytes[asset.ID] = siteCopyPreparedMedia{
					target:      target,
					replacement: asset.PublicURL,
					reused:      true,
				}
				continue
			}
		}
		data, readErr := s.siteCopyAssetBytes(
			ctx,
			plan.Source.SiteID,
			plan.Source.Entry,
			plan.Source.Base,
			asset,
			sourceSnapshot.schema,
		)
		if readErr != nil {
			return SiteCopyResult{}, readErr
		}
		if int64(len(data)) > siteCopyAssetLimit {
			return SiteCopyResult{}, fmt.Errorf("asset %s exceeds the 20 MiB copy limit", asset.ID)
		}
		mediaTotal += int64(len(data))
		if mediaTotal > siteCopyOperationLimit {
			return SiteCopyResult{}, fmt.Errorf("copied media exceeds the 100 MiB operation limit")
		}
		prepared := siteCopyPreparedMedia{bytes: data, target: target}
		if target.Storage != "repo" && target.Storage != "s3" {
			return SiteCopyResult{}, fmt.Errorf("unsupported destination storage")
		}
		assetBytes[asset.ID] = prepared
	}
	// All managed source bytes and the operation total are validated before the first object write.
	for _, asset := range plan.Assets {
		prepared, ok := assetBytes[asset.ID]
		if !ok || prepared.reused || prepared.target.Storage != "s3" {
			continue
		}
		public, e := s.uploadSiteCopyObject(
			ctx,
			req.OperationID,
			asset,
			*prepared.target,
			prepared.bytes,
			destinationSnapshot.schema,
			&receipt,
		)
		if e != nil {
			return SiteCopyResult{}, e
		}
		prepared.replacement = public
		assetBytes[asset.ID] = prepared
	}
	// Recheck the pinned source after reading all assets and before taking the destination lock.
	currentSource, err := s.GetEntry(plan.Source.SiteID, plan.Source.Entry)
	if err != nil {
		return SiteCopyResult{}, err
	}
	if currentSource.Base != plan.Source.Base {
		return SiteCopyResult{}, siteCopyStaleConflict(
			plan.Source.Entry.Path,
			"the source entry changed during copying; prepare it again",
		)
	}
	files := map[string][]byte{}
	err = s.withSiteRepo(
		plan.Destination.SiteID,
		"create site copy",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			if rev != plan.DestinationRev {
				return siteCopyStaleConflict(
					plan.Destination.Collection,
					"the destination changed during copying; review it again",
				)
			}
			c, e := findCollection(site, plan.Destination.Collection)
			if e != nil {
				return e
			}
			drafts, e := draftViews(repo)
			if e != nil {
				return e
			}
			p, name, e := s.newEntryPath(c, req.Choices.Slug, review.Fields, site, drafts)
			if e != nil {
				return e
			}
			data, e := applyEdit(
				c,
				nil,
				EntryEdit{
					New:    true,
					Slug:   req.Choices.Slug,
					Fields: review.Fields,
					Body:   &review.Body,
				},
			)
			if e != nil {
				return e
			}
			files[p] = data
			replacements := map[string]string{}
			inventory := sitecopy.Inventory{}
			for _, asset := range plan.Assets {
				if asset.PublicURL != "" && asset.Kind == "contentLink" {
					replacements[asset.ID] = asset.PublicURL
				}
				mapped := sitecopy.Asset{ID: asset.ID}
				for _, occ := range asset.Occurrences {
					if len(occ.FieldPath) == 0 {
						mapped.Occurrences = append(mapped.Occurrences, occ)
						inventory.Occurrences = append(inventory.Occurrences, occ)
						continue
					}
					if dest, ok := mappedFieldPathForChoices(occ.FieldPath, req.Choices); ok {
						occ.FieldPath = dest
						mapped.Occurrences = append(mapped.Occurrences, occ)
						inventory.Occurrences = append(inventory.Occurrences, occ)
					}
				}
				inventory.Assets = append(inventory.Assets, mapped)
				prepared, ok := assetBytes[asset.ID]
				if !ok {
					choice, _ := copyMediaChoice(req.Choices.Media, asset.ID)
					if choice.Action == "keep" && asset.PublicURL != "" {
						replacements[asset.ID] = asset.PublicURL
					}
					continue
				}
				choice, _ := copyMediaChoice(req.Choices.Media, asset.ID)
				target := copyTarget(plan.MediaGroups, asset.ID, choice.Target)
				if target == nil {
					return fmt.Errorf("asset %s has no configured target", asset.ID)
				}
				if prepared.reused {
					replacements[asset.ID] = prepared.replacement
					continue
				}
				if target.Storage == "s3" {
					replacements[asset.ID] = prepared.replacement
					continue
				}
				dest := path.Join(target.Input, siteCopyMediaFilename(asset))
				if path.Base(dest) == "." || path.Base(dest) == "/" {
					return fmt.Errorf("asset %s has no safe filename", asset.ID)
				}
				for n := 2; ; n++ {
					if _, exists := files[dest]; exists {
						dest = path.Join(
							target.Input,
							fmt.Sprintf(
								"%s-%d%s",
								strings.TrimSuffix(
									path.Base(asset.SourcePath),
									path.Ext(asset.SourcePath),
								),
								n,
								path.Ext(asset.SourcePath),
							),
						)
						continue
					}
					if _, e := fs.Stat(site, dest); errors.Is(e, fs.ErrNotExist) {
						break
					} else if e == nil {
						dest = path.Join(target.Input, fmt.Sprintf("%s-%d%s", strings.TrimSuffix(path.Base(asset.SourcePath), path.Ext(asset.SourcePath)), n, path.Ext(asset.SourcePath)))
						continue
					} else {
						return e
					}
				}
				files[dest] = prepared.bytes
				replacements[asset.ID] = strings.TrimSuffix(
					target.Output,
					"/",
				) + "/" + path.Base(
					dest,
				)
			}
			body, fields, e := sitecopy.Rewrite(
				[]byte(review.Body),
				review.Fields,
				inventory,
				replacements,
			)
			if e != nil {
				return e
			}
			review.Body = string(body)
			review.Fields = fields
			// Rebuild the frontmatter after reference rewriting so entry and media share one draft commit.
			data, e = applyEdit(
				c,
				nil,
				EntryEdit{
					New:    true,
					Slug:   req.Choices.Slug,
					Fields: review.Fields,
					Body:   &review.Body,
				},
			)
			if e != nil {
				return e
			}
			files[p] = data
			receipt.Name = name
			receipt.Path = p
			receipt.Collection = c.Name
			receipt.Files = files
			copied, reused := 0, 0
			for _, m := range assetBytes {
				if m.reused {
					reused++
				} else {
					copied++
				}
			}
			receipt.Result = SiteCopyResult{
				OperationID: req.OperationID,
				State:       "incomplete",
				Draft:       &DraftRef{Name: name, Entry: EntryRef{Collection: c.Name, Path: p}},
				Copied:      copied,
				Reused:      reused,
				Diagnostics: review.Diagnostics,
			}
			receipt.Phase = "prepared"
			if e = s.saveSiteCopyReceipt(receipt); e != nil {
				return e
			}
			s.mu.Lock()
			siteInfo := s.sites[plan.Destination.SiteID]
			account, ok := s.accounts[siteInfo.AccountID]
			var author *Account
			if ok {
				author = &account
			} else {
				author = localAuthorAccount(siteInfo)
			}
			s.mu.Unlock()
			rev2, e := repo.SaveDraft(
				ctx,
				name,
				gitsync.Change{
					Files:   files,
					Message: "Create site copy [Site-Copy-Operation: " + req.OperationID + "] " + p,
					Author:  commitAuthor(author, s.now()),
				},
			)
			if e != nil {
				return e
			}
			if s.siteCopyTransitionHook != nil {
				if e = s.siteCopyTransitionHook("after-save-draft"); e != nil {
					return e
				}
			}
			receipt.Result = SiteCopyResult{
				OperationID: req.OperationID,
				State:       "draft",
				Draft: &DraftRef{
					Name:  name,
					Rev:   rev2,
					Entry: EntryRef{Collection: c.Name, Path: p},
				},
				Copied:      copied,
				Reused:      reused,
				Diagnostics: review.Diagnostics,
			}
			receipt.Phase = "complete"
			return s.saveSiteCopyReceipt(receipt)
		},
	)
	if err != nil {
		return SiteCopyResult{}, err
	}
	return receipt.Result, nil
}

func copyMediaChoice(choices []SiteCopyMediaChoice, id string) (SiteCopyMediaChoice, bool) {
	for _, c := range choices {
		if c.GroupID == id {
			return c, true
		}
	}
	return SiteCopyMediaChoice{}, false
}

func copyTarget(groups []SiteCopyMediaGroup, id, name string) *MediaTarget {
	for _, g := range groups {
		if g.ID == id {
			for i := range g.EligibleTargets {
				if g.EligibleTargets[i].Name == name {
					return &g.EligibleTargets[i]
				}
			}
		}
	}
	return nil
}

func (s *Service) siteCopyAssetBytes(
	ctx context.Context,
	siteID string,
	entryRef EntryRef,
	expectedBase string,
	a SiteCopyAsset,
	sourceSchema schema.Schema,
) ([]byte, error) {
	if a.Kind == "s3" {
		cfg, ok := mediaConfig(sourceSchema, a.SourceTarget)
		if !ok {
			return nil, fmt.Errorf("source storage target is not configured")
		}
		client, e := s.siteCopyS3(siteID, cfg)
		if e != nil {
			return nil, e
		}
		data, _, e := client.ReadObject(ctx, a.ObjectKey, siteCopyAssetLimit)
		return data, e
	}
	var out []byte
	err := s.withSiteRepo(
		siteID,
		"read site copy asset",
		func(repo *gitsync.Repo, rev string, site fs.FS) error {
			c, e := findCollection(site, entryRef.Collection)
			if e != nil {
				return e
			}
			entryPath, e := checkEntryPath(c, entryRef.Path)
			if e != nil {
				return e
			}
			drafts, e := draftViews(repo)
			if e != nil {
				return e
			}
			source := site
			sourceBase := rev
			if d, ok := draftFor(drafts, entryPath); ok {
				source = d.fs
				sourceBase = d.info.Rev
			}
			if expectedBase != sourceBase {
				return siteCopyStaleConflict(
					a.SourcePath,
					"the source asset changed; prepare the copy again",
				)
			}
			assetPath := a.SourcePath
			if a.SourceTarget != "" {
				// Configured media targets name repository-root paths.
			} else if !strings.HasPrefix(assetPath, "/") {
				assetPath = path.Join(path.Dir(entryPath), assetPath)
			} else {
				assetPath = strings.TrimPrefix(assetPath, "/")
			}
			if !fs.ValidPath(assetPath) || strings.Contains(assetPath, "..") {
				return fmt.Errorf("asset path is outside the source site")
			}
			out, e = fs.ReadFile(source, assetPath)
			return e
		},
	)
	return out, err
}

func digestBytes(data []byte) string { h := sha256.Sum256(data); return hex.EncodeToString(h[:]) }

func (s *Service) uploadSiteCopyObject(
	ctx context.Context,
	operationID string,
	asset SiteCopyAsset,
	target MediaTarget,
	data []byte,
	destination schema.Schema,
	receipt *siteCopyReceipt,
) (string, error) {
	cfg, ok := mediaConfig(destination, target.Name)
	if !ok || cfg.S3 == nil {
		return "", fmt.Errorf("destination media target is unavailable")
	}
	client, err := s.siteCopyS3(receipt.DestinationSite, cfg)
	if err != nil {
		return "", err
	}
	digest := digestBytes(data)
	idx := -1
	for i, obj := range receipt.Objects {
		if obj.Target == target.Name && obj.AssetID == asset.ID {
			if obj.Digest != digest {
				return "", fmt.Errorf("operation-owned storage object payload changed")
			}
			idx = i
			break
		}
	}
	key := ""
	if idx < 0 {
		key = media.Key(
			cfg.S3.Prefix,
			operationID+"/"+asset.ID+"-"+siteCopyMediaFilename(asset),
			s.now(),
		)
		receipt.Objects = append(
			receipt.Objects,
			siteCopyObjectReceipt{AssetID: asset.ID, Target: target.Name, Key: key, Digest: digest},
		)
		idx = len(receipt.Objects) - 1
		if err = s.saveSiteCopyReceipt(*receipt); err != nil {
			return "", err
		}
	} else {
		key = receipt.Objects[idx].Key
	}
	public, err := client.PutIfAbsent(
		ctx,
		key,
		data,
		mime.TypeByExtension(path.Ext(siteCopyMediaFilename(asset))),
	)
	if err == nil && s.siteCopyTransitionHook != nil {
		if hookErr := s.siteCopyTransitionHook("after-put"); hookErr != nil {
			return "", hookErr
		}
	}
	if errors.Is(err, media.ErrObjectExists) {
		existing, _, readErr := client.ReadObject(ctx, key, siteCopyAssetLimit)
		if readErr != nil || digestBytes(existing) != digest {
			return "", fmt.Errorf("operation-owned storage object could not be verified")
		}
		public = strings.TrimSuffix(client.PublicURL, "/") + "/" + escapedObjectKey(key)
		err = nil
	}
	if err != nil {
		return "", err
	}
	receipt.Objects[idx].PublicURL = public
	receipt.Objects[idx].Uploaded = true
	if err = s.saveSiteCopyReceipt(*receipt); err != nil {
		return "", err
	}
	return public, nil
}

func escapedObjectKey(key string) string {
	parts := strings.Split(key, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

func (s *Service) recoverSiteCopyDraft(r siteCopyReceipt) (SiteCopyResult, bool) {
	var result SiteCopyResult
	err := s.withSiteRepo(
		r.DestinationSite,
		"recover site copy",
		func(repo *gitsync.Repo, _ string, site fs.FS) error {
			drafts, e := draftViews(repo)
			if e != nil {
				return e
			}
			for _, d := range drafts {
				if d.info.Name != r.Name {
					continue
				}
				owned, e := repo.DraftHasMessage(d.info.Name, "Site-Copy-Operation: "+r.OperationID)
				if e != nil {
					return e
				}
				match := owned && containsString(d.info.Touched, r.Path)
				if match {
					result = r.Result
					result.OperationID = r.OperationID
					result.State = "draft"
					result.Draft = &DraftRef{
						Name:  r.Name,
						Rev:   d.info.Rev,
						Entry: EntryRef{Collection: r.Collection, Path: r.Path},
					}
					return nil
				}
			}
			return nil
		},
	)
	return result, result.Draft != nil && err == nil
}

func (s *Service) resumeSiteCopyDraft(
	ctx context.Context,
	r siteCopyReceipt,
) (SiteCopyResult, error) {
	var result SiteCopyResult
	err := s.withSiteRepo(
		r.DestinationSite,
		"resume site copy",
		func(repo *gitsync.Repo, mainRev string, site fs.FS) error {
			if mainRev != r.DestinationRev {
				return siteCopyStaleConflict(
					r.Path,
					"the destination changed before the copy could be saved; review it again",
				)
			}
			drafts, e := repo.ListDrafts()
			if e != nil {
				return e
			}
			for _, d := range drafts {
				if d.Name == r.Name {
					if strings.Contains(d.Message, "Site-Copy-Operation: "+r.OperationID) {
						return nil
					}
					return fmt.Errorf("destination draft name is occupied by another operation")
				}
			}
			for p := range r.Files {
				if _, e = fs.Stat(site, p); e == nil {
					return ErrExists
				} else if !errors.Is(e, fs.ErrNotExist) {
					return e
				}
			}
			s.mu.Lock()
			siteInfo := s.sites[r.DestinationSite]
			account, ok := s.accounts[siteInfo.AccountID]
			var author *Account
			if ok {
				author = &account
			} else {
				author = localAuthorAccount(siteInfo)
			}
			s.mu.Unlock()
			rev, e := repo.SaveDraft(
				ctx,
				r.Name,
				gitsync.Change{
					From:    r.DestinationRev,
					Files:   r.Files,
					Message: "Create site copy [Site-Copy-Operation: " + r.OperationID + "] " + r.Path,
					Author:  commitAuthor(author, s.now()),
				},
			)
			if e != nil {
				return e
			}
			result = SiteCopyResult{
				OperationID: r.OperationID,
				State:       "draft",
				Draft: &DraftRef{
					Name:  r.Name,
					Rev:   rev,
					Entry: EntryRef{Collection: r.Collection, Path: r.Path},
				},
				Copied: len(r.Files) - 1,
			}
			return nil
		},
	)
	if err != nil {
		return SiteCopyResult{}, err
	}
	if result.Draft == nil {
		recovered, ok := s.recoverSiteCopyDraft(r)
		if !ok {
			return SiteCopyResult{}, fmt.Errorf("site copy draft could not be recovered")
		}
		return recovered, nil
	}
	return result, nil
}
