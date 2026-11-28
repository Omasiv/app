package api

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

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/notes"
)

const scratchpadPath = "scratchpad.md"

var ErrExtractionOperationConflict = errors.New("extraction operation id is already used")

// ScratchpadExtract is the editor's current buffer and a UTF-16 selection.
type ScratchpadExtract struct {
	ExpectedRevision string `json:"expectedRevision"`
	Body             string `json:"body"`
	SelectedText     string `json:"selectedText"`
	Title            string `json:"title"`
	OperationID      string `json:"operationID"`
	Start            int    `json:"start"`
	End              int    `json:"end"`
}

// ScratchpadExtraction is the new note and updated scratchpad from one commit.
type ScratchpadExtraction struct {
	Note       LibraryNote `json:"note"`
	Scratchpad LibraryNote `json:"scratchpad"`
}

// ScratchpadExtractionAttempt returns validation rejections as data so a client can safely release
// its paused editor. Transport and storage errors remain errors because the operation may be
// unsure.
type ScratchpadExtractionAttempt struct {
	Extraction ScratchpadExtraction `json:"extraction"`
	Scratchpad LibraryNote          `json:"scratchpad"`
	Rejected   bool                 `json:"rejected"`
	Error      string               `json:"error"`
}

func readScratchpad(lib *library) ([]byte, string, bool, error) {
	rev, err := lib.repo.MainRev()
	if err != nil {
		return nil, "", false, err
	}
	data, err := lib.repo.ReadFile(rev, scratchpadPath)
	if errors.Is(err, gitsync.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
		return nil, rev, true, nil
	}
	if err != nil {
		return nil, rev, false, err
	}
	doc, err := notes.Parse(data)
	if err != nil {
		if errors.Is(err, notes.ErrUnsupportedVersion) {
			return nil, rev, false, ErrNoteReadOnly
		}
		return nil, rev, false, err
	}
	if doc.ID != notes.ScratchpadID {
		return nil, rev, false, fmt.Errorf("api: invalid scratchpad identity")
	}
	return data, rev, false, nil
}

func missingScratchpad() LibraryNote {
	return LibraryNote{
		NoteSummary: NoteSummary{
			ID:    notes.ScratchpadID,
			Title: notes.ScratchpadTitle,
			Tags:  []string{},
		},
		Body: "",
	}
}

// GetScratchpad reads the persistent scratchpad without creating it.
func (s *Service) GetScratchpad() (LibraryNote, error) {
	var out LibraryNote
	err := s.withLibrary(func(lib *library) error {
		data, _, missing, err := readScratchpad(lib)
		if err != nil {
			return err
		}
		if missing {
			out = missingScratchpad()
			return nil
		}
		out, err = noteFromBytes(data)
		return err
	})
	return out, err
}

// SaveScratchpad writes the editor buffer locally using its last acknowledged revision.
func (s *Service) SaveScratchpad(expectedRevision, body string) (LibraryNote, error) {
	var out LibraryNote
	err := s.withLibrary(func(lib *library) error {
		data, rev, missing, err := readScratchpad(lib)
		if err != nil {
			return err
		}
		var next []byte
		if missing {
			if expectedRevision != "" {
				return ErrNoteStale
			}
			at := s.now().UTC()
			next, err = notes.Encode(
				notes.Document{
					ID:      notes.ScratchpadID,
					Title:   notes.ScratchpadTitle,
					Tags:    []string{},
					Created: at,
					Updated: at,
					Body:    body,
				},
			)
		} else {
			if expectedRevision != noteRevision(data) {
				return ErrNoteStale
			}
			current, parseErr := notes.Parse(data)
			if parseErr != nil {
				return parseErr
			}
			if current.Body == body {
				out, err = noteFromBytes(data)
				return err
			}
			next, err = notes.Patch(data, notes.Edit{Body: &body}, s.now())
		}
		if err != nil {
			return err
		}
		_, err = lib.repo.CommitToMain(
			context.Background(),
			gitsync.Change{
				Base:    rev,
				Files:   map[string][]byte{scratchpadPath: next},
				Message: "Edit scratchpad",
				Author:  s.libraryAuthor(lib),
			},
		)
		if err != nil {
			return fmt.Errorf("api: save scratchpad: %w", err)
		}
		out, err = noteFromBytes(next)
		return err
	})
	return out, err
}

type extractionPayload struct {
	ExpectedRevision string
	Body             string
	SelectedText     string
	Title            string
	Start, End       int
}

func extractionDigest(in ScratchpadExtract) string {
	data, _ := json.Marshal(
		extractionPayload{
			ExpectedRevision: in.ExpectedRevision,
			Body:             in.Body,
			SelectedText:     in.SelectedText,
			Title:            in.Title,
			Start:            in.Start,
			End:              in.End,
		},
	)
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

func findExtraction(
	lib *library,
	rev string,
	in ScratchpadExtract,
	digest string,
	scratch notes.Document,
) (LibraryNote, bool, error) {
	root, err := lib.repo.FS(rev)
	if err != nil {
		return LibraryNote{}, false, err
	}
	entries, err := fs.ReadDir(root, "notes")
	if errors.Is(err, fs.ErrNotExist) {
		entries = nil
	} else if err != nil {
		return LibraryNote{}, false, err
	}
	found := false
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		p := path.Join("notes", entry.Name())
		data, readErr := lib.repo.ReadFile(rev, p)
		if readErr != nil {
			continue
		}
		doc, parseErr := notes.Parse(data)
		if parseErr != nil || doc.OperationID != in.OperationID {
			continue
		}
		found = true
		if doc.Digest != digest {
			return LibraryNote{}, false, ErrExtractionOperationConflict
		}
		if entry.Name() != doc.ID+".md" {
			return LibraryNote{}, false, ErrExtractionOperationConflict
		}
		out, err := noteFromBytes(data)
		return out, true, err
	}
	if found || strings.Contains(scratch.Body, "<!-- extraction:"+in.OperationID+":") {
		return LibraryNote{}, false, ErrExtractionOperationConflict
	}
	return LibraryNote{}, false, nil
}

// ExtractScratchpad creates a note and appends its link in one local commit.
// Matching operation IDs are resolved before checking the stale base so retry
// after a lost response returns the original note.
func (s *Service) ExtractScratchpad(in ScratchpadExtract) (ScratchpadExtraction, error) {
	var out ScratchpadExtraction
	if !validOperationID(in.OperationID) {
		return out, fmt.Errorf("api: invalid extraction operation id")
	}
	digest := extractionDigest(in)
	err := s.withLibrary(func(lib *library) error {
		data, rev, missing, err := readScratchpad(lib)
		if err != nil {
			return err
		}
		var scratch notes.Document
		if missing {
			scratch = notes.Document{
				ID:    notes.ScratchpadID,
				Title: notes.ScratchpadTitle,
				Tags:  []string{},
			}
		} else {
			scratch, err = notes.Parse(data)
			if err != nil {
				return err
			}
		}
		existing, found, err := findExtraction(lib, rev, in, digest, scratch)
		if err != nil {
			return err
		}
		if found {
			out.Note = existing
			if missing {
				out.Scratchpad = missingScratchpad()
			} else {
				out.Scratchpad, err = noteFromBytes(data)
			}
			return err
		}
		actualRevision := ""
		if !missing {
			actualRevision = noteRevision(data)
		}
		if in.ExpectedRevision != actualRevision {
			return ErrNoteStale
		}
		idBytes := [16]byte{}
		if _, err := rand.Read(idBytes[:]); err != nil {
			return fmt.Errorf("api: extraction note id: %w", err)
		}
		noteID := hex.EncodeToString(idBytes[:])
		title := in.Title
		if strings.TrimSpace(title) == "" {
			title = "Untitled note"
		}
		selected, updated, err := notes.Extract(
			in.Body,
			in.Start,
			in.End,
			in.SelectedText,
			noteID,
			title,
		)
		if err != nil {
			return err
		}
		// Keep a durable operation marker on the scratchpad if the generated note
		// is later deleted, so a retry cannot silently recreate it.
		if strings.HasSuffix(updated, "\n") {
			updated = strings.TrimSuffix(
				updated,
				"\n",
			) + fmt.Sprintf(
				" <!-- extraction:%s:%s -->\n",
				in.OperationID,
				digest,
			)
		}
		at := s.now().UTC()
		var scratchBytes []byte
		if missing {
			scratch.Created = at
			scratch.Updated = at
			scratch.Body = updated
			scratchBytes, err = notes.Encode(scratch)
		} else {
			scratchBytes, err = notes.Patch(data, notes.Edit{Body: &updated}, at)
		}
		if err != nil {
			return err
		}
		noteDoc := notes.Document{
			ID:          noteID,
			Title:       title,
			Tags:        []string{},
			Created:     at,
			Updated:     at,
			Body:        selected,
			OperationID: in.OperationID,
			Digest:      digest,
			Source:      "../scratchpad.md",
		}
		noteBytes, err := notes.Encode(noteDoc)
		if err != nil {
			return err
		}
		noteFile, _ := notePath(noteID)
		_, err = lib.repo.CommitToMain(
			context.Background(),
			gitsync.Change{
				Base:    rev,
				Files:   map[string][]byte{scratchpadPath: scratchBytes, noteFile: noteBytes},
				Message: "Extract scratchpad note",
				Author:  s.libraryAuthor(lib),
			},
		)
		if err != nil {
			return fmt.Errorf("api: extract scratchpad: %w", err)
		}
		out.Note, err = noteFromBytes(noteBytes)
		if err != nil {
			return err
		}
		out.Scratchpad, err = noteFromBytes(scratchBytes)
		return err
	})
	return out, err
}

// TryExtractScratchpad distinguishes definite pre-commit validation failures from uncertain errors.
// Only errors that occur before the atomic commit are returned as Rejected; other errors must be
// retried with the same operation ID to preserve idempotency.
func (s *Service) TryExtractScratchpad(in ScratchpadExtract) (ScratchpadExtractionAttempt, error) {
	extraction, err := s.ExtractScratchpad(in)
	if err == nil {
		return ScratchpadExtractionAttempt{
			Extraction: extraction,
			Scratchpad: extraction.Scratchpad,
		}, nil
	}
	if errors.Is(err, ErrNoteStale) || errors.Is(err, notes.ErrUnclosedFence) ||
		errors.Is(err, notes.ErrInvalidSelection) {
		current, readErr := s.GetScratchpad()
		if readErr != nil {
			return ScratchpadExtractionAttempt{}, readErr
		}
		return ScratchpadExtractionAttempt{
			Scratchpad: current,
			Rejected:   true,
			Error:      err.Error(),
		}, nil
	}
	return ScratchpadExtractionAttempt{}, err
}
