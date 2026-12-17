package wire

// SavedHighlight is a passage kept from a saved item, with what the reader thought of it (ADR 0074). Added is RFC3339 UTC.
type SavedHighlight struct {
	Text  string `json:"text"`
	Added string `json:"added"`
	Note  string `json:"note"`
}

// SavedItemSummary is a saved item without its copy. Copy is "fetched", "pasted" or "none". Discussion is the Hacker News
// discussion, or "" when there is none.
type SavedItemSummary struct {
	ID         string `json:"id"`
	URL        string `json:"url"`
	Title      string `json:"title"`
	Site       string `json:"site"`
	Discussion string `json:"discussion"`
	Note       string `json:"note"`
	Saved      string `json:"saved"`
	Copy       string `json:"copy"`
	Highlights int    `json:"highlights"`
}

// SavedItem is a saved item with its copy and highlights. CopyError says why a fetch of the copy failed.
type SavedItem struct {
	ID            string           `json:"id"`
	URL           string           `json:"url"`
	Title         string           `json:"title"`
	Site          string           `json:"site"`
	Discussion    string           `json:"discussion"`
	Note          string           `json:"note"`
	Saved         string           `json:"saved"`
	Copy          string           `json:"copy"`
	CopyError     string           `json:"copyError"`
	CopyText      string           `json:"copyText"`
	HighlightList []SavedHighlight `json:"highlightList"`
}

// SavedList is the saved items, newest first.
type SavedList struct {
	Items []SavedItemSummary `json:"items"`
}
