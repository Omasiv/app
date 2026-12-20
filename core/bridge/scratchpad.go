package bridge

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Omasiv/app/core/library"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// scratchpadExtractJSON is an extraction as the shell sends it.
type scratchpadExtractJSON struct {
	ExpectedRevision string `json:"expectedRevision"`
	Body             string `json:"body"`
	SelectedText     string `json:"selectedText"`
	Title            string `json:"title"`
	OperationID      string `json:"operationID"`
	Start            int    `json:"start"`
	End              int    `json:"end"`
}

func (in scratchpadExtractJSON) library() library.Extract {
	return library.Extract{
		ExpectedRevision: in.ExpectedRevision, Body: in.Body, SelectedText: in.SelectedText, Title: in.Title,
		OperationID: in.OperationID, Start: in.Start, End: in.End,
	}
}

// ScratchpadGet returns the scratchpad without creating it.
func ScratchpadGet(dataDir string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	s, err := library.GetScratchpad(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(noteWire(s))}
}

// ScratchpadSave writes the scratchpad's body against the revision the shell last read. "" means none has been read.
func ScratchpadSave(dataDir, expectedRevision, body string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	s, err := library.SaveScratchpad(context.Background(), r, expectedRevision, body, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(noteWire(s))}
}

// ScratchpadExtract makes a note from the selection in inputJSON and puts its link in its place, in one commit. A retry with the same
// operation id returns the first note.
func ScratchpadExtract(dataDir, inputJSON string) *Reply {
	var in scratchpadExtractJSON
	if err := json.Unmarshal([]byte(inputJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	ext, err := library.ExtractScratchpad(context.Background(), r, in.library(), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.ScratchpadExtraction{Note: noteWire(ext.Note), Scratchpad: noteWire(ext.Scratchpad)})}
}

// ScratchpadTryExtract is ScratchpadExtract, except a rejection before any commit is data (Rejected), not an error.
func ScratchpadTryExtract(dataDir, inputJSON string) *Reply {
	var in scratchpadExtractJSON
	if err := json.Unmarshal([]byte(inputJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	a, err := library.TryExtractScratchpad(context.Background(), r, in.library(), time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.ScratchpadAttempt{
		Rejected: a.Rejected, Error: a.Error, Note: noteWire(a.Note), Scratchpad: noteWire(a.Scratchpad),
	})}
}
