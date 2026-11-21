package api

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"

	"github.com/webxsid/pressroom/core/frontmatter"
	"github.com/webxsid/pressroom/core/schema"
)

// MediaUsage records an entry that references an asset in one revision.
type MediaUsage struct {
	Entry   EntryRef     `json:"entry"`
	Version MediaVersion `json:"version"`
}

func scanMediaUsage(
	ctx context.Context,
	config schema.Schema,
	site fs.FS,
	rev string,
	drafts []draftView,
	items map[string]*MediaItem,
	add func(fs.FS, MediaVersion, string, string),
) (bool, error) {
	incomplete := false
	scan := func(view fs.FS, use MediaUsage, collection schema.Collection) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		data, err := fs.ReadFile(view, use.Entry.Path)
		if err != nil {
			incomplete = true
			return nil
		}
		doc, err := frontmatter.Parse(data)
		if err != nil {
			incomplete = true
			return nil
		}
		references := imageRefs(collection, doc.Fields(), string(doc.Body()))
		references = appendMediaFields(references, collection.Fields, doc.Fields())
		for _, link := range extractLinks(string(doc.Body())) {
			references = append(references, link.URL)
		}
		for _, ref := range references {
			for _, target := range config.Media {
				if target.Storage != schema.StorageS3 {
					continue
				}
				key, ok := referencedS3Key(target.S3.PublicURL, ref)
				if !ok || !matchesS3Prefix(target.S3.Prefix, key) {
					continue
				}
				item := s3MediaItem(items, target, key)
				if !slices.Contains(item.Usage, use) {
					item.Usage = append(item.Usage, use)
				}
			}
			for _, candidate := range mediaPaths(config.Media, use.Entry.Path, ref) {
				info, err := fs.Stat(view, candidate)
				if err != nil || !info.Mode().IsRegular() {
					continue
				}
				item := items["git:"+candidate]
				dir := path.Dir(use.Entry.Path)
				if dir != "." && strings.HasPrefix(candidate, dir+"/") &&
					(path.Base(use.Entry.Path) == "index.md" || path.Base(use.Entry.Path) == "_index.md") &&
					!isEntryName(path.Base(candidate)) {
					if info, err := fs.Stat(site, candidate); err == nil &&
						info.Mode().IsRegular() {
						add(site, MediaVersion{Rev: rev}, "", candidate)
					}
					for _, draft := range drafts {
						if !slices.Contains(draft.info.Touched, candidate) {
							continue
						}
						if info, err := fs.Stat(draft.fs, candidate); err == nil &&
							info.Mode().IsRegular() {
							add(
								draft.fs,
								MediaVersion{Rev: draft.info.Rev, Draft: draft.info.Name},
								"",
								candidate,
							)
						}
					}
					item = items["git:"+candidate]
				}
				if item != nil && !slices.Contains(item.Usage, use) {
					item.Usage = append(item.Usage, use)
				}
				break
			}
		}
		return nil
	}
	for _, collection := range config.Collections {
		list, err := listEntries(site, collection, nil, maxEntries)
		if err != nil {
			return true, err
		}
		incomplete = incomplete || list.Truncated
		for _, entry := range list.Entries {
			if err := scan(site, MediaUsage{Entry: entry.Ref, Version: MediaVersion{Rev: rev}}, collection); err != nil {
				return true, err
			}
		}
		for _, draft := range drafts {
			for _, name := range draft.info.Touched {
				if _, err := checkEntryPath(collection, name); err != nil {
					continue
				}
				if _, err := fs.Stat(draft.fs, name); errors.Is(err, fs.ErrNotExist) {
					continue
				}
				use := MediaUsage{
					Entry:   EntryRef{Collection: collection.Name, Path: name},
					Version: MediaVersion{Rev: draft.info.Rev, Draft: draft.info.Name},
				}
				if err := scan(draft.fs, use, collection); err != nil {
					return true, err
				}
			}
		}
	}
	return incomplete, nil
}

func appendMediaFields(out []string, fields []schema.Field, values map[string]any) []string {
	for _, field := range fields {
		value := values[field.Name]
		switch field.Type {
		case schema.Image:
			if ref, ok := value.(string); ok {
				out = append(out, ref)
			}
		case schema.Object:
			if object, ok := value.(map[string]any); ok {
				out = appendMediaFields(out, field.Fields, object)
			}
		case schema.List:
			list, _ := value.([]any)
			for _, item := range list {
				switch field.Of {
				case schema.Image:
					if ref, ok := item.(string); ok {
						out = append(out, ref)
					}
				case schema.Object:
					if object, ok := item.(map[string]any); ok {
						out = appendMediaFields(out, field.Fields, object)
					}
				}
			}
		}
	}
	return out
}
