package library

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"
	"time"

	"github.com/Omasiv/app/core/notes"
	"github.com/Omasiv/app/core/repo"
)

// scratchpadPath is the scratchpad's file: one ongoing note at the root of the library.
const scratchpadPath = "scratchpad.md"

// ErrExtractionOperationConflict is an extraction whose operation id was already used for different text, or whose
// note or marker is in the library under that id with a different digest.
var ErrExtractionOperationConflict = errors.New("library: extraction operation id is already used")

// ErrOperationInvalid is an extraction operation id that is not 32 lowercase hex characters.
var ErrOperationInvalid = errors.New("library: extraction operation id is not valid")

// Extract is the editor's buffer and the selection to pull out of it. Start and End are JavaScript UTF-16 offsets. The
// operation id makes a retry after a lost reply return the original note.
type Extract struct {
	ExpectedRevision string
	Body             string
	SelectedText     string
	Title            string
	OperationID      string
	Start, End       int
}

// Extraction is the new note and the scratchpad after one extraction commit.
type Extraction struct {
	Note       Note
	Scratchpad Note
}

// Attempt is an extraction that was either made or definitely rejected before any commit. A rejection carries the
// current scratchpad, so the editor can carry on from it; an uncertain failure is returned as an error instead.
type Attempt struct {
	Note       Note
	Scratchpad Note
	Rejected   bool
	Error      string
}

// missingScratchpad is what a library with no scratchpad yet shows: empty, with no revision, so the first save names none.
func missingScratchpad() Note {
	return Note{NoteSummary: NoteSummary{ID: notes.ScratchpadID, Title: notes.ScratchpadTitle, Tags: []string{}}}
}

// readScratchpad returns the scratchpad's bytes at the tip, or missing when there is no scratchpad yet.
func readScratchpad(ctx context.Context, r *repo.Repo) (data []byte, missing bool, err error) {
	data, err = r.FetchFile(ctx, ref, scratchpadPath)
	if repo.CodeOf(err) == repo.CodeNotFound {
		return nil, true, nil
	}
	if err != nil {
		return nil, false, err
	}
	doc, err := notes.Parse(data)
	if err != nil {
		if errors.Is(err, notes.ErrUnsupportedVersion) {
			return nil, false, fmt.Errorf("%w: %v", ErrNoteReadOnly, err)
		}
		return nil, false, err
	}
	if doc.ID != notes.ScratchpadID {
		return nil, false, fmt.Errorf("%w: scratchpad identity is %q", notes.ErrInvalidDocument, doc.ID)
	}
	return data, false, nil
}

// GetScratchpad returns the scratchpad without creating it.
func GetScratchpad(ctx context.Context, r *repo.Repo) (Note, error) {
	data, missing, err := readScratchpad(ctx, r)
	if err != nil {
		return Note{}, err
	}
	if missing {
		return missingScratchpad(), nil
	}
	return parseNote(data)
}

// SaveScratchpad writes the editor's body against the revision the editor last read. A save that changes nothing
// commits nothing.
func SaveScratchpad(ctx context.Context, r *repo.Repo, expectedRevision, body string, now time.Time) (Note, error) {
	writeMu.Lock()
	defer writeMu.Unlock()
	data, missing, err := readScratchpad(ctx, r)
	if err != nil {
		return Note{}, err
	}
	var next []byte
	if missing {
		if expectedRevision != "" {
			return Note{}, ErrNoteStale
		}
		next, err = notes.Encode(notes.Document{
			ID: notes.ScratchpadID, Title: notes.ScratchpadTitle, Tags: []string{},
			Created: now.UTC(), Updated: now.UTC(), Body: body,
		})
	} else {
		if expectedRevision != revisionOf(data) {
			return Note{}, ErrNoteStale
		}
		var current notes.Document
		if current, err = notes.Parse(data); err != nil {
			return Note{}, err
		}
		if current.Body == body {
			return parseNote(data)
		}
		next, err = notes.Patch(data, notes.Edit{Body: &body}, now)
	}
	if err != nil {
		return Note{}, err
	}
	if err := commit(r, []repo.Change{{Path: scratchpadPath, Content: next}}, "Edit scratchpad", now); err != nil {
		return Note{}, err
	}
	return parseNote(next)
}

// extractionPayload is what an extraction's digest covers: every field of the request, so a retry with different text
// under the same operation id is a conflict.
type extractionPayload struct {
	ExpectedRevision string
	Body             string
	SelectedText     string
	Title            string
	Start, End       int
}

func extractionDigest(in Extract) string {
	data, _ := json.Marshal(extractionPayload{
		ExpectedRevision: in.ExpectedRevision, Body: in.Body, SelectedText: in.SelectedText,
		Title: in.Title, Start: in.Start, End: in.End,
	})
	h := sha256.Sum256(data)
	return hex.EncodeToString(h[:])
}

func validOperationID(id string) bool {
	if len(id) != 32 || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

// findExtraction looks for a note this operation already made. The note's operation id and digest identify it. A
// marker left in the scratchpad counts too, so a note deleted since still blocks a replay.
func findExtraction(ctx context.Context, r *repo.Repo, in Extract, digest string, scratch notes.Document) (Note, bool, error) {
	root, err := r.FS(ref)
	if err != nil {
		return Note{}, false, err
	}
	entries, err := fs.ReadDir(root, "notes")
	if errors.Is(err, fs.ErrNotExist) {
		entries = nil
	} else if err != nil {
		return Note{}, false, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		p := path.Join("notes", e.Name())
		data, err := r.FetchFile(ctx, ref, p)
		if err != nil {
			continue
		}
		doc, err := notes.Parse(data)
		if err != nil || doc.OperationID != in.OperationID {
			continue
		}
		if doc.Digest != digest || e.Name() != doc.ID+".md" {
			return Note{}, false, ErrExtractionOperationConflict
		}
		n, err := parseNote(data)
		return n, true, err
	}
	if strings.Contains(scratch.Body, "<!-- extraction:"+in.OperationID+":") {
		return Note{}, false, ErrExtractionOperationConflict
	}
	return Note{}, false, nil
}

// ExtractScratchpad makes a note from the selected text and appends its link to the scratchpad, in one local commit.
// A retry with the same operation id returns the note the first call made.
func ExtractScratchpad(ctx context.Context, r *repo.Repo, in Extract, now time.Time) (Extraction, error) {
	if !validOperationID(in.OperationID) {
		return Extraction{}, ErrOperationInvalid
	}
	digest := extractionDigest(in)
	writeMu.Lock()
	defer writeMu.Unlock()
	data, missing, err := readScratchpad(ctx, r)
	if err != nil {
		return Extraction{}, err
	}
	scratch := notes.Document{ID: notes.ScratchpadID, Title: notes.ScratchpadTitle, Tags: []string{}}
	if !missing {
		if scratch, err = notes.Parse(data); err != nil {
			return Extraction{}, err
		}
	}
	existing, found, err := findExtraction(ctx, r, in, digest, scratch)
	if err != nil {
		return Extraction{}, err
	}
	if found {
		out := Extraction{Note: existing, Scratchpad: missingScratchpad()}
		if !missing {
			if out.Scratchpad, err = parseNote(data); err != nil {
				return Extraction{}, err
			}
		}
		return out, nil
	}
	actual := ""
	if !missing {
		actual = revisionOf(data)
	}
	if in.ExpectedRevision != actual {
		return Extraction{}, ErrNoteStale
	}
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return Extraction{}, fmt.Errorf("library: extraction note id: %w", err)
	}
	noteID := hex.EncodeToString(raw[:])
	title := in.Title
	if strings.TrimSpace(title) == "" {
		title = untitled
	}
	selected, updated, err := notes.Extract(in.Body, in.Start, in.End, in.SelectedText, noteID, title)
	if err != nil {
		return Extraction{}, err
	}
	// The marker keeps the operation on the scratchpad, so a retry after the note is deleted cannot make it again.
	if strings.HasSuffix(updated, "\n") {
		updated = strings.TrimSuffix(updated, "\n") + fmt.Sprintf(" <!-- extraction:%s:%s -->\n", in.OperationID, digest)
	}
	var scratchBytes []byte
	if missing {
		scratch.Created, scratch.Updated, scratch.Body = now.UTC(), now.UTC(), updated
		scratchBytes, err = notes.Encode(scratch)
	} else {
		scratchBytes, err = notes.Patch(data, notes.Edit{Body: &updated}, now)
	}
	if err != nil {
		return Extraction{}, err
	}
	noteBytes, err := notes.Encode(notes.Document{
		ID: noteID, Title: title, Tags: []string{},
		Created: now.UTC(), Updated: now.UTC(), Body: selected,
		OperationID: in.OperationID, Digest: digest, Source: "../scratchpad.md",
	})
	if err != nil {
		return Extraction{}, err
	}
	noteFile, _ := notePath(noteID)
	changes := []repo.Change{{Path: scratchpadPath, Content: scratchBytes}, {Path: noteFile, Content: noteBytes}}
	if err := commit(r, changes, "Extract scratchpad note", now); err != nil {
		return Extraction{}, err
	}
	var out Extraction
	if out.Note, err = parseNote(noteBytes); err != nil {
		return Extraction{}, err
	}
	out.Scratchpad, err = parseNote(scratchBytes)
	return out, err
}

// TryExtractScratchpad is ExtractScratchpad, except that a rejection before any commit is returned as data, with the
// current scratchpad. Any other failure is an error: the commit may or may not have happened, so the caller retries
// with the same operation id.
func TryExtractScratchpad(ctx context.Context, r *repo.Repo, in Extract, now time.Time) (Attempt, error) {
	ext, err := ExtractScratchpad(ctx, r, in, now)
	if err == nil {
		return Attempt{Note: ext.Note, Scratchpad: ext.Scratchpad}, nil
	}
	if errors.Is(err, ErrNoteStale) || errors.Is(err, notes.ErrUnclosedFence) || errors.Is(err, notes.ErrInvalidSelection) {
		current, readErr := GetScratchpad(ctx, r)
		if readErr != nil {
			return Attempt{}, readErr
		}
		return Attempt{Scratchpad: current, Rejected: true, Error: err.Error()}, nil
	}
	return Attempt{}, err
}
