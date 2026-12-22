package schema

import (
	"fmt"
	"github.com/Omasiv/app/core/standardsite"
	"io/fs"
)

// MaxConfigBytes is the largest config file Load reads.
const MaxConfigBytes = 1 << 20

// configFiles lists where a schema can come from, highest precedence first (ADR 0004).
// ConfigPaths are the files Load reads: the site's config, and the settings files of every product section. A
// caller that reads a schema from a blob-free clone fetches these first: an unfetched section file is not an error
// that stops the load, it is recorded as the section's error, so it would go unseen.
func ConfigPaths() []string {
	out := make([]string, 0, len(configFiles)+5)
	for _, c := range configFiles {
		out = append(out, c.path)
	}
	return append(out, standardsite.SettingsFile, BlueskyFile, FediverseFile, MicropubFile, DevtoFile)
}

var configFiles = []struct {
	path  string
	parse func([]byte) (Schema, error)
}{
	{"omasiv.yml", ParseOmasiv},
	{"omasiv.yaml", ParseOmasiv},
	{".pages.yml", ParsePagesCMS},
	{".pages.yaml", ParsePagesCMS},
	{"static/admin/config.yml", ParseDecap},
	{"public/admin/config.yml", ParseDecap},
	{"admin/config.yml", ParseDecap},
	{"src/admin/config.yml", ParseDecap},
}

// Load returns the site's schema: from the first config file found, in precedence order, else inferred
// from the site's files. A config that is valid but defines no collections also gives an inferred schema,
// with a warning naming the file. A config file that exists but is invalid is an error naming the file;
// Load does not fall through to the next source, which would show a different schema with no explanation.
func Load(site fs.FS) (Schema, error) {
	s, err := load(site)
	if err == nil {
		if len(s.Files) == 0 && s.Source != SourceInferred {
			// A config that lists no single files: propose them, as for a site without one.
			s.Files = inferFiles(site)
		}
		if s.Files == nil {
			s.Files = []File{}
		}
		if s.Source != SourceInferred {
			s.finishFiles(site) // Infer already did
		}
		if verr := validateFiles(s.Files); verr != nil {
			return Schema{}, verr
		}
		if aerr := loadAtproto(site, &s); aerr != nil {
			s.Atproto, s.AtprotoError = nil, aerr.Error()
		}
		if ferr := loadFediverse(site, &s); ferr != nil {
			s.Fediverse, s.FediverseError = nil, ferr.Error()
		}
		if berr := loadBluesky(site, &s); berr != nil {
			s.Bluesky, s.BlueskyError = nil, berr.Error()
		}
		if merr := loadMicropub(site, &s); merr != nil {
			s.Micropub, s.MicropubError = nil, merr.Error()
		}
		if derr := loadDevto(site, &s); derr != nil {
			s.Devto, s.DevtoError = nil, derr.Error()
		}
		s.checkKeys()
		s.finishURLs()
		if s.Public == "" {
			s.Public, s.PublicInferred = GuessPublic(site), true
		}
		if len(s.Media) == 0 {
			s.Media = guessMedia(site, s.Public)
		}
	}
	return s, err
}

func load(site fs.FS) (Schema, error) {
	for _, c := range configFiles {
		if anyFile(site, c.path) == "" {
			continue
		}
		data, err := readLimited(site, c.path, MaxConfigBytes)
		if err != nil {
			return Schema{}, fmt.Errorf("%s: %w: %w", c.path, ErrConfig, err)
		}
		s, err := c.parse(data)
		if err == nil {
			err = s.Validate()
		}
		if err != nil {
			return Schema{}, fmt.Errorf("%s: %w", c.path, err)
		}
		if len(s.Collections) == 0 {
			// Nothing to edit in this config (empty, media only, single files only): propose a schema
			// instead of showing an empty app.
			inferred, err := Infer(site)
			if err != nil {
				return Schema{}, err
			}
			note := fmt.Sprintf("%s defines no collections this app can edit; the collections were inferred from the site's files", c.path)
			inferred.Warnings = append(append(s.Warnings, note), inferred.Warnings...)
			inferred.Media = s.Media // e.g. a .pages.yml with media only
			if len(s.Files) > 0 {
				inferred.Files = s.Files // the config's single files win over inferred ones
				inferred.finishFiles(site)
			}
			return inferred, nil
		}
		s.SourcePath = c.path
		return s, nil
	}
	return Infer(site)
}
