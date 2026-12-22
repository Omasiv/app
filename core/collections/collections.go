// Package collections checks a change to a site's collections before it is written (ADR 0090). The schema writer does
// the writing; this package decides whether the change may be made.
package collections

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/schema"
)

// Edit is one collection as the editor sends it. From is the name it had when the editor opened it; "" is a new
// collection.
type Edit struct {
	From       string            `json:"from"`
	Collection schema.Collection `json:"collection"`
}

// settingsFiles are the per-collection settings files a collection's name can appear in.
var settingsFiles = []string{schema.BlueskyFile, schema.DevtoFile, schema.FediverseFile, schema.MicropubFile}

// Users returns, for each collection name the site's settings files mention, the files that mention it. A settings file
// that can't be read is an error: the change can't be checked against it.
func Users(site fs.FS, ensure func(...string) error) (map[string][]string, error) {
	var present []string
	for _, p := range settingsFiles {
		if _, err := fs.Stat(site, p); err == nil {
			present = append(present, p)
		}
	}
	if len(present) > 0 {
		if err := ensure(present...); err != nil {
			return nil, err
		}
	}
	users := map[string][]string{}
	for _, p := range present {
		b, err := fs.ReadFile(site, p)
		if err != nil {
			return nil, err
		}
		names, err := namesIn(p, b)
		if err != nil {
			return nil, &repo.Error{Code: repo.CodeInvalid, Path: p, Err: fmt.Errorf("%s could not be read: %w", p, err)}
		}
		for _, n := range names {
			users[n] = append(users[n], p)
		}
	}
	return users, nil
}

func namesIn(file string, b []byte) ([]string, error) {
	var keys []string
	switch file {
	case schema.BlueskyFile:
		s, err := schema.ParseBluesky(b)
		if err != nil {
			return nil, err
		}
		for k := range s.Collections {
			keys = append(keys, k)
		}
	case schema.DevtoFile:
		s, err := schema.ParseDevto(b)
		if err != nil {
			return nil, err
		}
		for k := range s.Collections {
			keys = append(keys, k)
		}
	case schema.FediverseFile:
		s, err := schema.ParseFediverse(b)
		if err != nil {
			return nil, err
		}
		for k := range s.Collections {
			keys = append(keys, k)
		}
	case schema.MicropubFile:
		s, err := schema.ParseMicropub(b)
		if err != nil {
			return nil, err
		}
		for k := range s.Collections {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	return keys, nil
}

// ErrInUse is the cause when a rename or removal is refused because a settings file names the old name.
var ErrInUse = errors.New("collections: a settings file names the collection")

// Check returns the collections that result from edits, or an error when the change may not be made: the set is invalid,
// a name is used twice, or a collection that is renamed or removed is named by a settings file (users). media are the
// site's media targets, which a field's media must name.
func Check(old []schema.Collection, edits []Edit, users map[string][]string, media []schema.Media) ([]schema.Collection, error) {
	next := make([]schema.Collection, 0, len(edits))
	seen := map[string]bool{}
	kept := map[string]bool{}
	for _, e := range edits {
		// An empty list view is the default list: none is written, so none is kept.
		if v := e.Collection.View; v != nil && len(v.Fields) == 0 && len(v.Sort) == 0 && len(v.Search) == 0 && v.Default == nil {
			e.Collection.View = nil
		}
		next = append(next, e.Collection)
		if seen[e.Collection.Name] {
			return nil, &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("two collections are named %q", e.Collection.Name)}
		}
		seen[e.Collection.Name] = true
		if e.From != "" {
			kept[e.From] = true
		}
		if e.From != "" && e.From != e.Collection.Name {
			if err := inUse(e.From, users); err != nil {
				return nil, err
			}
		}
	}
	for _, c := range old {
		if !kept[c.Name] {
			if err := inUse(c.Name, users); err != nil {
				return nil, err
			}
		}
	}
	if err := (schema.Schema{Collections: next, Media: media}).Validate(); err != nil {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	return next, nil
}

func inUse(name string, users map[string][]string) error {
	files := users[name]
	if len(files) == 0 {
		return nil
	}
	return &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("%w: %s is set up in %s. Remove that setting first",
		ErrInUse, name, strings.Join(files, ", "))}
}
