package bridge

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/Omasiv/app/core/library"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// savedSaveJSON is a link to save, as the shell sends it.
type savedSaveJSON struct {
	URL        string   `json:"url"`
	Note       string   `json:"note"`
	Highlights []string `json:"highlights"`
	Quotes     []struct {
		Text string `json:"text"`
		Note string `json:"note"`
	} `json:"quotes"`
}

// savedEditJSON changes a saved item. An absent field is left as it is.
type savedEditJSON struct {
	Note       *string `json:"note"`
	Highlights *[]struct {
		Text  string `json:"text"`
		Added string `json:"added"`
		Note  string `json:"note"`
	} `json:"highlights"`
	CopyText *string `json:"copyText"`
}

// savedHTTP is the client for a link's page. Timeouts and size limits are the clip package's.
func savedHTTP() *http.Client { return &http.Client{} }

func rfcOf(t time.Time) string { return t.UTC().Format(time.RFC3339) }

func savedSummaryWire(s library.SavedSummary) wire.SavedItemSummary {
	return wire.SavedItemSummary{
		ID: s.ID, URL: s.URL, Title: s.Title, Site: s.Site, Discussion: s.Discussion, Note: s.Note,
		Saved: rfcOf(s.Saved), Copy: s.Copy, Highlights: s.Highlights,
	}
}

func savedWire(s library.Saved) wire.SavedItem {
	hl := []wire.SavedHighlight{}
	for _, h := range s.HighlightList {
		hl = append(hl, wire.SavedHighlight{Text: h.Text, Added: rfcOf(h.Added), Note: h.Note})
	}
	return wire.SavedItem{
		ID: s.ID, URL: s.URL, Title: s.Title, Site: s.Site, Discussion: s.Discussion, Note: s.Note,
		Saved: rfcOf(s.Saved), Copy: s.Copy, CopyError: s.CopyError, CopyText: s.CopyText, HighlightList: hl,
	}
}

// SavedSave saves the link in inputJSON, with a copy of its text when the page can be read. A link already saved is
// updated. The page is fetched without a credential.
func SavedSave(dataDir, inputJSON string) *Reply {
	var in savedSaveJSON
	if err := json.Unmarshal([]byte(inputJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	input := library.SaveInput{URL: in.URL, Note: in.Note, Highlights: in.Highlights}
	for _, q := range in.Quotes {
		input.Quotes = append(input.Quotes, library.Quote{Text: q.Text, Note: q.Note})
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	s, err := library.SaveItem(context.Background(), savedHTTP(), r, input, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(savedWire(s))}
}

// SavedList returns the saved items, newest first.
func SavedList(dataDir string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	items, err := library.ListSaved(context.Background(), r)
	if err != nil {
		return failureReply(err)
	}
	out := wire.SavedList{Items: []wire.SavedItemSummary{}}
	for _, it := range items {
		out.Items = append(out.Items, savedSummaryWire(it))
	}
	return &Reply{Value: encode(out)}
}

// SavedGet returns one saved item with its copy.
func SavedGet(dataDir, id string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	s, err := library.GetSaved(context.Background(), r, id)
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(savedWire(s))}
}

// SavedUpdate changes a saved item's note, highlights or copy, as set in editJSON.
func SavedUpdate(dataDir, id, editJSON string) *Reply {
	var in savedEditJSON
	if err := json.Unmarshal([]byte(editJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	edit := library.SavedEdit{Note: in.Note, CopyText: in.CopyText}
	if in.Highlights != nil {
		hl := []library.Highlight{}
		for _, h := range *in.Highlights {
			added, err := time.Parse(time.RFC3339, h.Added)
			if err != nil {
				return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
			}
			hl = append(hl, library.Highlight{Text: h.Text, Added: added.UTC(), Note: h.Note})
		}
		edit.Highlights = &hl
	}
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	s, err := library.UpdateSaved(context.Background(), r, id, edit, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(savedWire(s))}
}

// SavedRefetch fetches the item's page again and replaces its copy. A failed fetch keeps the old copy and records why.
func SavedRefetch(dataDir, id string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	s, err := library.RefetchCopy(context.Background(), savedHTTP(), r, id, time.Now())
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(savedWire(s))}
}

// SavedDelete removes a saved item and its copy.
func SavedDelete(dataDir, id string) *Reply {
	r, err := library.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	if err := library.DeleteSaved(context.Background(), r, id, time.Now()); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}
