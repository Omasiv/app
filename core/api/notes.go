package api

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/notes"
)

var (
	ErrNoteStale    = errors.New("note changed elsewhere since it was opened")
	ErrNoteNotFound = errors.New("note not found")
	ErrNoteReadOnly = errors.New("note format is unsupported and read-only")
)

// NoteSummary is the searchable metadata for one note.
type NoteSummary struct {
	ID       string    `json:"id"`
	Title    string    `json:"title"`
	Revision string    `json:"revision"`
	Tags     []string  `json:"tags"`
	Created  time.Time `json:"created"`
	Updated  time.Time `json:"updated"`
}

// LibraryNote is a note and its Markdown body.
type LibraryNote struct {
	NoteSummary
	Body string `json:"body"`
}

// NoteDiagnostic describes one invalid note without hiding other notes.
type NoteDiagnostic struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// NoteList contains valid note summaries and per-file diagnostics.
type NoteList struct {
	Notes       []NoteSummary    `json:"notes"`
	Diagnostics []NoteDiagnostic `json:"diagnostics"`
}

// NoteCreate contains the editable fields for a new note.
type NoteCreate struct {
	Title string   `json:"title"`
	Body  string   `json:"body"`
	Tags  []string `json:"tags"`
}

// NoteEdit contains fields to update; nil fields remain unchanged.
type NoteEdit struct {
	Title *string   `json:"title,omitempty"`
	Body  *string   `json:"body,omitempty"`
	Tags  *[]string `json:"tags,omitempty"`
}

func notePath(id string) (string, error) {
	if len(id) != 32 {
		return "", ErrNoteNotFound
	}
	if _, err := hex.DecodeString(id); err != nil || strings.ToLower(id) != id {
		return "", ErrNoteNotFound
	}
	return path.Join("notes", id+".md"), nil
}

func noteRevision(src []byte) string { h := sha256.Sum256(src); return hex.EncodeToString(h[:]) }

func noteSummary(doc notes.Document, revision string) NoteSummary {
	return NoteSummary{
		ID:       doc.ID,
		Title:    doc.Title,
		Revision: revision,
		Tags:     append([]string{}, doc.Tags...),
		Created:  doc.Created,
		Updated:  doc.Updated,
	}
}

func noteFromBytes(src []byte) (LibraryNote, error) {
	doc, err := notes.Parse(src)
	if err != nil {
		if errors.Is(err, notes.ErrUnsupportedVersion) {
			return LibraryNote{}, fmt.Errorf("%w: %v", ErrNoteReadOnly, err)
		}
		return LibraryNote{}, err
	}
	return LibraryNote{NoteSummary: noteSummary(doc, noteRevision(src)), Body: doc.Body}, nil
}

func (s *Service) readNote(lib *library, id string) ([]byte, string, error) {
	p, err := notePath(id)
	if err != nil {
		return nil, "", err
	}
	rev, err := lib.repo.MainRev()
	if err != nil {
		return nil, "", err
	}
	data, err := lib.repo.ReadFile(rev, p)
	if errors.Is(err, gitsync.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return nil, "", ErrNoteNotFound
	}
	if err != nil {
		return nil, "", err
	}
	return data, rev, nil
}

// ListNotes returns valid notes ordered by updated time descending, then ID.
// Malformed and unsupported files are listed as diagnostics.
func (s *Service) ListNotes() (NoteList, error) {
	out := NoteList{Notes: []NoteSummary{}, Diagnostics: []NoteDiagnostic{}}
	err := s.withLibrary(func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		root, err := lib.repo.FS(rev)
		if err != nil {
			return err
		}
		entries, err := fs.ReadDir(root, "notes")
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		for _, entry := range entries {
			if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
				continue
			}
			p := path.Join("notes", entry.Name())
			data, err := lib.repo.ReadFile(rev, p)
			if err != nil {
				out.Diagnostics = append(
					out.Diagnostics,
					NoteDiagnostic{Path: p, Message: err.Error()},
				)
				continue
			}
			doc, err := notes.Parse(data)
			if err != nil {
				out.Diagnostics = append(
					out.Diagnostics,
					NoteDiagnostic{Path: p, Message: err.Error()},
				)
				continue
			}
			if doc.ID == notes.ScratchpadID || entry.Name() != doc.ID+".md" {
				out.Diagnostics = append(
					out.Diagnostics,
					NoteDiagnostic{Path: p, Message: "note id does not match its stable filename"},
				)
				continue
			}
			out.Notes = append(out.Notes, noteSummary(doc, noteRevision(data)))
		}
		sort.Slice(out.Notes, func(i, j int) bool {
			if out.Notes[i].Updated.Equal(out.Notes[j].Updated) {
				return out.Notes[i].ID < out.Notes[j].ID
			}
			return out.Notes[i].Updated.After(out.Notes[j].Updated)
		})
		return nil
	})
	return out, err
}

// GetNote loads one note by its generated stable ID.
func (s *Service) GetNote(id string) (LibraryNote, error) {
	var out LibraryNote
	err := s.withLibrary(func(lib *library) error {
		data, _, err := s.readNote(lib, id)
		if err != nil {
			return err
		}
		out, err = noteFromBytes(data)
		return err
	})
	return out, err
}

// CreateNote commits a new version 1 note locally.
func (s *Service) CreateNote(input NoteCreate) (LibraryNote, error) {
	if strings.TrimSpace(input.Title) == "" {
		input.Title = "Untitled note"
	}
	if input.Tags == nil {
		input.Tags = []string{}
	}
	var out LibraryNote
	for attempts := 0; attempts < 5; attempts++ {
		var idBytes [16]byte
		if _, err := rand.Read(idBytes[:]); err != nil {
			return out, fmt.Errorf("api: note id: %w", err)
		}
		id := hex.EncodeToString(idBytes[:])
		at := s.now().UTC()
		doc := notes.Document{
			ID:      id,
			Title:   input.Title,
			Tags:    notes.NormalizeTags(input.Tags),
			Created: at,
			Updated: at,
			Body:    input.Body,
		}
		data, err := notes.Encode(doc)
		if err != nil {
			return out, err
		}
		p, _ := notePath(id)
		err = s.libraryWrite(
			context.Background(),
			func(site fs.FS, _ func(string) string) (map[string][]byte, string, error) {
				if _, err := fs.Stat(site, p); err == nil {
					return nil, "", ErrConflict
				} else if !errors.Is(err, fs.ErrNotExist) {
					return nil, "", err
				}
				return map[string][]byte{p: data}, "Create note", nil
			},
		)
		if errors.Is(err, ErrConflict) {
			continue
		}
		if err != nil {
			return out, err
		}
		return noteFromBytes(data)
	}
	return out, errors.New("api: could not allocate a unique note id")
}

// UpdateNote patches known frontmatter fields and body with a document-scoped revision.
func (s *Service) UpdateNote(id, expectedRevision string, edit NoteEdit) (LibraryNote, error) {
	var out LibraryNote
	err := s.withLibrary(func(lib *library) error {
		data, rev, err := s.readNote(lib, id)
		if err != nil {
			return err
		}
		if _, err := notes.Parse(data); errors.Is(err, notes.ErrUnsupportedVersion) {
			return ErrNoteReadOnly
		} else if err != nil {
			return err
		}
		if expectedRevision != noteRevision(data) {
			return ErrNoteStale
		}
		next, err := notes.Patch(
			data,
			notes.Edit{Title: edit.Title, Body: edit.Body, Tags: edit.Tags},
			s.now(),
		)
		if err != nil {
			return err
		}
		if string(next) != string(data) {
			p, _ := notePath(id)
			_, err = lib.repo.CommitToMain(
				context.Background(),
				gitsync.Change{
					Base:    rev,
					Files:   map[string][]byte{p: next},
					Message: "Edit note",
					Author:  s.libraryAuthor(lib),
				},
			)
			if err != nil {
				return fmt.Errorf("api: edit note: %w", err)
			}
		}
		out, err = noteFromBytes(next)
		return err
	})
	return out, err
}

// DeleteNote deletes one note only when its document revision still matches.
func (s *Service) DeleteNote(id, expectedRevision string) error {
	return s.withLibrary(func(lib *library) error {
		data, rev, err := s.readNote(lib, id)
		if err != nil {
			return err
		}
		if _, err := notes.Parse(data); errors.Is(err, notes.ErrUnsupportedVersion) {
			return ErrNoteReadOnly
		} else if err != nil {
			return err
		}
		if expectedRevision != noteRevision(data) {
			return ErrNoteStale
		}
		p, _ := notePath(id)
		_, err = lib.repo.CommitToMain(
			context.Background(),
			gitsync.Change{
				Base:    rev,
				Files:   map[string][]byte{p: nil},
				Message: "Delete note",
				Author:  s.libraryAuthor(lib),
			},
		)
		return err
	})
}
