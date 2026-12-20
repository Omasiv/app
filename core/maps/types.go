package maps

import (
	"context"
	"errors"
	"io/fs"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// The errors a caller can test for. The bridge maps each to a reply code.
var (
	ErrNotFound = errors.New("maps: not found")
	ErrReadOnly = errors.New("maps: unsupported map version; read-only")
	ErrStale    = errors.New("maps: changed elsewhere since it was opened")
	ErrExists   = errors.New("maps: a map with this id already exists")
	ErrInvalid  = errors.New("maps: invalid value")
)

// Store is the Library that maps are kept in and drawn from (ADR 0141). The library package implements it. A caller that
// changes a map holds the Library's write lock for the whole call.
type Store interface {
	// Root is the Library as it is now.
	Root() (fs.FS, error)
	// Read returns a file's bytes, or nil when there is no such file.
	Read(ctx context.Context, path string) ([]byte, error)
	// Library is every note and saved item that can be read.
	Library(ctx context.Context) (Inputs, error)
	// Sites is what was read from the sites of the map that is written.
	Sites() SiteEntries
	// Commit applies changes in one local commit.
	Commit(changes []repo.Change, message string) error
}

// Summary is a map in the list: its title, its drawn node count and when it was last updated.
type Summary struct {
	ID      string
	Title   string
	Nodes   int
	Updated time.Time
}

// Diagnostic is a map folder the list could not read.
type Diagnostic struct {
	Path    string
	Message string
}

// Listing is the maps that can be read, newest first, and the folders that could not be.
type Listing struct {
	Maps        []Summary
	Diagnostics []Diagnostic
}

// View is one map as drawn. Revision identifies the bytes it was read from, and is the base an edit names. Diagnostics
// name damaged layers that were ignored.
type View struct {
	ID          string
	Title       string
	Purpose     string
	Revision    string
	Created     time.Time
	Updated     time.Time
	Scope       Scope
	Exclusions  []string
	Dismissed   []string
	Annotations map[string]string
	Graph       Graph
	Diagnostics []string
}

// NewMap is the editable part of a new map.
type NewMap struct {
	Title   string
	Purpose string
	Scope   Scope
}

// CanvasLayout is the canvas state a caller saves: the positions to set (keys it does not send keep theirs) and the view.
type CanvasLayout struct {
	Positions map[string]Position
	View      CanvasView
}
