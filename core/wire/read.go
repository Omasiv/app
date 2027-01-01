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
	// Icon is the collection's sidebar icon, one of schema.Icons: the one it names, else a guess (ADR 0203).
	Icon string `json:"icon"`
	// View is how the collection's entry list is set up (ADR 0182).
	View ListView `json:"view"`
}

// ListView sets up a collection's entry list, from the schema's view block (ADR 0182). Empty lists mean the defaults.
type ListView struct {
	Fields       []string `json:"fields"`       // the field columns, in order; empty = the tags field, or the first list field
	Sort         []string `json:"sort"`         // the columns a reader may sort by; empty = all
	Search       []string `json:"search"`       // the fields the filter text matches besides the title and slug
	DefaultSort  string   `json:"defaultSort"`  // the column the list opens sorted by; "" = the title
	DefaultOrder string   `json:"defaultOrder"` // "asc" or "desc"; "" = asc
}

// FieldValue is one field of a list row: its name and its values as text, one for a scalar, each item of a list.
type FieldValue struct {
	Name   string   `json:"name"`
	Values []string `json:"values"`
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
	// Fields are the entry's scalar and list values the schema declares, for the list's columns and filters (ADR 0182).
	Fields []FieldValue `json:"fields"`
}

// EntryList is Value for Entries.
type EntryList struct {
	Entries   []EntrySummary `json:"entries"`
	Truncated bool           `json:"truncated"`
}

// CollectionEntries is a collection with its entries, and the names of its fields that are lists of words, such as tags.
// Value for SiteEntries is a list of them.
type CollectionEntries struct {
	Collection Collection     `json:"collection"`
	TagFields  []string       `json:"tagFields"`
	Entries    []EntrySummary `json:"entries"`
}

// DataRecord is one record of a data file, which DataRecords lists for a ref field: the key the field stores, and the
// record's name.
type DataRecord struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Entry is Value for Entry.
type Entry struct {
	Ref            EntryRef `json:"ref"`
	Slug           string   `json:"slug"`
	FieldsJSON     string   `json:"fieldsJSON"`
	Keys           []string `json:"keys"`
	Body           string   `json:"body"`
	Format         string   `json:"format"`
	Source         string   `json:"source"` // "main" or "draft"; "" for a single file the site does not have yet
	Base           string   `json:"base"`
	ReadOnly       bool     `json:"readOnly"`
	ReadOnlyReason string   `json:"readOnlyReason"`
	Pending        string   `json:"pending"`
	Locked         []Locked `json:"locked"`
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

// BulkAction is what BulkEntries does to each entry (ADR 0183). Kind is "tag" (add Value to the list field Field),
// "set" (set Field to Value, read as the field's type), "move" (into Collection) or "delete".
type BulkAction struct {
	Kind       string `json:"kind"`
	Field      string `json:"field"`
	Value      string `json:"value"`
	Collection string `json:"collection"`
}

// TermList is the values of one field over a collection, with drafts applied, by name (ADR 0232). Unreadable counts the
// posts that could not be read; Truncated says that there are more posts than were read.
type TermList struct {
	Terms      []Term `json:"terms"`
	Unreadable int    `json:"unreadable"`
	Truncated  bool   `json:"truncated"`
}

// Term is one tag, category or other value, as written, and the paths of the posts that have it.
type Term struct {
	Value string   `json:"value"`
	Paths []string `json:"paths"`
}

// BulkOutcome is what BulkEntries did to one entry. Result is "done", "skipped" or "failed"; Detail says why it was
// skipped, or the failure's message, and Code is the failure's reply code.
type BulkOutcome struct {
	Path   string `json:"path"`
	Title  string `json:"title"`
	Result string `json:"result"`
	Detail string `json:"detail"`
	Code   string `json:"code"`
}
