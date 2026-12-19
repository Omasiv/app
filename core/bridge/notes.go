package bridge

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Omasiv/app/core/library"
	"github.com/Omasiv/app/core/notes"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// noteEditJSON is an edit as the shell sends it. An absent field is left as it is.
type noteEditJSON struct {
	Title *string   `json:"title"`
	Body  *string   `json:"body"`
	Tags  *[]string `json:"tags"`
}

func rfc(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func noteSummaryWire(s library.NoteSummary) wire.NoteSummary {
	tags := append([]string{}, s.Tags...)
	return wire.NoteSummary{ID: s.ID, Title: s.Title, Revision: s.Revision, Tags: tags, Created: rfc(s.Created), Updated: rfc(s.Updated)}
}

// tagsFrom reads a JSON array of tags; "" means none.
func tagsFrom(tagsJSON string) ([]string, error) {
	if tagsJSON == "" {
		return nil, nil
	}
	var tags []string
	if err := json.Unmarshal([]byte(tagsJSON), &tags); err != nil {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	return tags, nil
}

// NotesList returns the library's notes, newest first, with a diagnostic for each file that is not a note.
func NotesList(dataDir string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	list, err := library.ListNotes(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	out := wire.NoteList{Notes: []wire.NoteSummary{}, Diagnostics: []wire.NoteDiagnostic{}}
	for _, n := range list.Notes {
		out.Notes = append(out.Notes, noteSummaryWire(n))
	}
	for _, d := range list.Diagnostics {
		out.Diagnostics = append(out.Diagnostics, wire.NoteDiagnostic{Path: d.Path, Message: d.Message})
	}
	return &Reply{Value: encode(out)}
}

func noteWire(n library.Note) wire.Note {
	s := noteSummaryWire(n.NoteSummary)
	return wire.Note{ID: s.ID, Title: s.Title, Revision: s.Revision, Tags: s.Tags, Created: s.Created, Updated: s.Updated, Body: n.Body}
}

// NoteGet returns one note.
func NoteGet(dataDir, id string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	n, err := library.GetNote(context.Background(), r, id)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(noteWire(n))}
}

// NoteCreate commits a new note. tagsJSON is a JSON array of tags, or "".
func NoteCreate(dataDir, title, body, tagsJSON string) *Reply {
	tags, err := tagsFrom(tagsJSON)
	if err != nil {
		return failureReply(err)
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	n, err := library.CreateNote(r, library.NoteCreate{Title: title, Body: body, Tags: tags}, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(noteWire(n))}
}

// NoteUpdate changes the fields in editJSON, against the revision the shell last read. A stale revision is "stale".
func NoteUpdate(dataDir, id, revision, editJSON string) *Reply {
	var in noteEditJSON
	if err := json.Unmarshal([]byte(editJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	n, err := library.UpdateNote(context.Background(), r, id, revision, notes.Edit{Title: in.Title, Body: in.Body, Tags: in.Tags}, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(noteWire(n))}
}

// NoteDelete removes a note against the revision the shell last read.
func NoteDelete(dataDir, id, revision string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	if err := library.DeleteNote(context.Background(), r, id, revision, time.Now()); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}
