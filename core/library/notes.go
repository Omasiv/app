package library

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

	"github.com/Omasiv/app/core/notes"
	"github.com/Omasiv/app/core/repo"
)

// NoteSummary is a note's metadata. Revision identifies the note's bytes: an edit or delete must name the revision it
// was made against, or it is refused as stale.
type NoteSummary struct {
	ID       string
	Title    string
	Revision string
	Tags     []string
	Created  time.Time
	Updated  time.Time
}

// Note is a note with its Markdown body.
type Note struct {
	NoteSummary
	Body string
}

// NoteDiagnostic says why a file under notes/ is not a note. It is listed, not hidden.
type NoteDiagnostic struct {
	Path    string
	Message string
}

// NoteList is the valid notes, newest first, and the files that are not notes.
type NoteList struct {
	Notes       []NoteSummary
	Diagnostics []NoteDiagnostic
}

// NoteCreate is the editable fields of a new note.
type NoteCreate struct {
	Title string
	Body  string
	Tags  []string
}

// untitled is the title a note gets when none is given.
const untitled = "Untitled note"

// notePath is a note's file. The id is its stable name, so it must be a 32-character lowercase hex string.
func notePath(id string) (string, error) {
	if len(id) != 32 || strings.ToLower(id) != id {
		return "", ErrNoteInvalid
	}
	if _, err := hex.DecodeString(id); err != nil {
		return "", ErrNoteInvalid
	}
	return path.Join("notes", id+".md"), nil
}

func revisionOf(src []byte) string {
	h := sha256.Sum256(src)
	return hex.EncodeToString(h[:])
}

func summaryOf(doc notes.Document, revision string) NoteSummary {
	return NoteSummary{
		ID: doc.ID, Title: doc.Title, Revision: revision,
		Tags: append([]string{}, doc.Tags...), Created: doc.Created, Updated: doc.Updated,
	}
}

// parseNote reads a note's bytes. An unsupported version is ErrNoteReadOnly: it is shown, not edited.
func parseNote(src []byte) (Note, error) {
	doc, err := notes.Parse(src)
	if err != nil {
		if errors.Is(err, notes.ErrUnsupportedVersion) {
			return Note{}, fmt.Errorf("%w: %v", ErrNoteReadOnly, err)
		}
		return Note{}, err
	}
	return Note{NoteSummary: summaryOf(doc, revisionOf(src)), Body: doc.Body}, nil
}

// read returns a note's bytes at the library's tip, fetching them if the clone left them out.
func read(ctx context.Context, r *repo.Repo, id string) ([]byte, error) {
	p, err := notePath(id)
	if err != nil {
		return nil, err
	}
	data, err := r.FetchFile(ctx, ref, p)
	if repo.CodeOf(err) == repo.CodeNotFound {
		return nil, ErrNoteNotFound
	}
	if err != nil {
		return nil, err
	}
	return data, nil
}

// ListNotes returns the valid notes, newest first, with a diagnostic for each file that is not one.
func ListNotes(ctx context.Context, r *repo.Repo) (NoteList, error) {
	return scanNotes(ctx, r, nil)
}

// scanNotes lists the notes as ListNotes does, and gives each valid note's bytes to visit, so a caller that needs the
// text reads each note once.
func scanNotes(ctx context.Context, r *repo.Repo, visit func(NoteSummary, []byte)) (NoteList, error) {
	out := NoteList{Notes: []NoteSummary{}, Diagnostics: []NoteDiagnostic{}}
	root, err := r.FS(ref)
	if err != nil {
		return out, err
	}
	entries, err := fs.ReadDir(root, "notes")
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return out, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		p := path.Join("notes", e.Name())
		data, err := r.FetchFile(ctx, ref, p)
		if err != nil {
			out.Diagnostics = append(out.Diagnostics, NoteDiagnostic{Path: p, Message: err.Error()})
			continue
		}
		doc, err := notes.Parse(data)
		if err != nil {
			out.Diagnostics = append(out.Diagnostics, NoteDiagnostic{Path: p, Message: err.Error()})
			continue
		}
		if doc.ID == notes.ScratchpadID || e.Name() != doc.ID+".md" {
			out.Diagnostics = append(out.Diagnostics, NoteDiagnostic{Path: p, Message: "note id does not match its stable filename"})
			continue
		}
		summary := summaryOf(doc, revisionOf(data))
		out.Notes = append(out.Notes, summary)
		if visit != nil {
			visit(summary, data)
		}
	}
	sort.Slice(out.Notes, func(i, j int) bool {
		if out.Notes[i].Updated.Equal(out.Notes[j].Updated) {
			return out.Notes[i].ID < out.Notes[j].ID
		}
		return out.Notes[i].Updated.After(out.Notes[j].Updated)
	})
	return out, nil
}

// GetNote returns one note.
func GetNote(ctx context.Context, r *repo.Repo, id string) (Note, error) {
	data, err := read(ctx, r, id)
	if err != nil {
		return Note{}, err
	}
	return parseNote(data)
}

// CreateNote commits a new note with a fresh id. The id is random, so a clash is retried.
func CreateNote(r *repo.Repo, in NoteCreate, now time.Time) (Note, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	if strings.TrimSpace(in.Title) == "" {
		in.Title = untitled
	}
	if in.Tags == nil {
		in.Tags = []string{}
	}
	root, err := r.FS(ref)
	if err != nil {
		return Note{}, err
	}
	for attempt := 0; attempt < 5; attempt++ {
		var raw [16]byte
		if _, err := rand.Read(raw[:]); err != nil {
			return Note{}, fmt.Errorf("library: note id: %w", err)
		}
		id := hex.EncodeToString(raw[:])
		p, err := notePath(id)
		if err != nil {
			return Note{}, err
		}
		if _, err := fs.Stat(root, p); err == nil {
			continue
		}
		data, err := notes.Encode(notes.Document{
			ID: id, Title: in.Title, Tags: notes.NormalizeTags(in.Tags),
			Created: now.UTC(), Updated: now.UTC(), Body: in.Body,
		})
		if err != nil {
			return Note{}, err
		}
		if err := commit(r, []repo.Change{{Path: p, Content: data}}, "Create note", now); err != nil {
			return Note{}, err
		}
		return parseNote(data)
	}
	return Note{}, errors.New("library: could not allocate a unique note id")
}

// UpdateNote changes the fields that edit sets. A nil field is left as it is, and nothing is committed when nothing changes.
func UpdateNote(ctx context.Context, r *repo.Repo, id, revision string, edit notes.Edit, now time.Time) (Note, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	data, err := read(ctx, r, id)
	if err != nil {
		return Note{}, err
	}
	if _, err := notes.Parse(data); errors.Is(err, notes.ErrUnsupportedVersion) {
		return Note{}, ErrNoteReadOnly
	} else if err != nil {
		return Note{}, err
	}
	if revision != revisionOf(data) {
		return Note{}, ErrNoteStale
	}
	next, err := notes.Patch(data, edit, now)
	if err != nil {
		return Note{}, err
	}
	if string(next) != string(data) {
		p, _ := notePath(id)
		if err := commit(r, []repo.Change{{Path: p, Content: next}}, "Edit note", now); err != nil {
			return Note{}, err
		}
	}
	return parseNote(next)
}

// DeleteNote removes a note, when its revision still matches.
func DeleteNote(ctx context.Context, r *repo.Repo, id, revision string, now time.Time) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	data, err := read(ctx, r, id)
	if err != nil {
		return err
	}
	if _, err := notes.Parse(data); errors.Is(err, notes.ErrUnsupportedVersion) {
		return ErrNoteReadOnly
	} else if err != nil {
		return err
	}
	if revision != revisionOf(data) {
		return ErrNoteStale
	}
	p, _ := notePath(id)
	return commit(r, []repo.Change{{Path: p, Delete: true}}, "Delete note", now)
}
