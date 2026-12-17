package wire

// The JSON shapes the read operations return (ADR 0043). Each is the Value of a bridge Reply. Times are RFC 3339
// strings; an entry's fields are a JSON object string (FieldsJSON), since their types vary by collection.

// Collection is one collection the site's schema declares.
type Collection struct {
	Name   string `json:"name"`
	Label  string `json:"label"`
	Path   string `json:"path"`
	Format string `json:"format"`
	URL    string `json:"url"` // the page address rule, "" when the collection has none
}

// EntryRef names an entry by its collection and its path in the repository.
type EntryRef struct {
	Collection string `json:"collection"`
	Path       string `json:"path"`
}

// EntrySummary is one row of an entry list.
type EntrySummary struct {
	Ref       EntryRef `json:"ref"`
	Slug      string   `json:"slug"`
	Title     string   `json:"title"`
	Date      string   `json:"date"`
	HasDraft  bool     `json:"hasDraft"`
	DraftOnly bool     `json:"draftOnly"`
	Pending   string   `json:"pending"` // "delete" when a draft deletes the entry, else ""
	EditedAt  string   `json:"editedAt"`
}

// EntryList is Value for Entries.
type EntryList struct {
	Entries   []EntrySummary `json:"entries"`
	Truncated bool           `json:"truncated"`
}

// Entry is Value for Entry.
type Entry struct {
	Ref            EntryRef `json:"ref"`
	Slug           string   `json:"slug"`
	FieldsJSON     string   `json:"fieldsJSON"`
	Keys           []string `json:"keys"`
	Body           string   `json:"body"`
	Format         string   `json:"format"`
	Source         string   `json:"source"` // "main" or "draft"
	Base           string   `json:"base"`
	ReadOnly       bool     `json:"readOnly"`
	ReadOnlyReason string   `json:"readOnlyReason"`
	Pending        string   `json:"pending"`
}

// Draft is one unpublished draft.
type Draft struct {
	Name    string   `json:"name"`
	Tip     string   `json:"tip"` // the draft's latest commit; publish can be asked to refuse if it has moved
	Base    string   `json:"base"`
	Touched []string `json:"touched"`
	When    string   `json:"when"`
}

// Link is one link found in an entry, and what is known about it. Status is "ok", "broken", "anchor" or "unknown"
// for internal links; external links come back "unchecked" until the shell runs a check.
type Link struct {
	Ref      EntryRef `json:"ref"`
	Title    string   `json:"title"`
	Line     int      `json:"line"`
	BodyLine int      `json:"bodyLine"`
	Col      int      `json:"col"`
	Text     string   `json:"text"`
	URL      string   `json:"url"`
	Kind     string   `json:"kind"`
	Status   string   `json:"status"`
	Detail   string   `json:"detail"`
	Linked   bool     `json:"linked"` // true when an internal link reaches an entry; Target is then set
	Target   EntryRef `json:"target"`
}

// EntryLinks is Value for Links: the links in an entry and the links to it.
type EntryLinks struct {
	Outgoing []Link `json:"outgoing"`
	Incoming []Link `json:"incoming"`
}
