package wire

// NoteSummary is a note's metadata in the library (ADR 0072). Revision identifies the note's bytes: an edit or a delete
// names it, and is refused as stale when the note has changed since. Times are RFC3339 in UTC.
type NoteSummary struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Revision string   `json:"revision"`
	Tags     []string `json:"tags"`
	Created  string   `json:"created"`
	Updated  string   `json:"updated"`
}

// Note is a note with its Markdown body.
type Note struct {
	ID       string   `json:"id"`
	Title    string   `json:"title"`
	Revision string   `json:"revision"`
	Tags     []string `json:"tags"`
	Created  string   `json:"created"`
	Updated  string   `json:"updated"`
	Body     string   `json:"body"`
}

// NoteDiagnostic says why a file under notes/ is not a note. It is listed, so no file is hidden.
type NoteDiagnostic struct {
	Path    string `json:"path"`
	Message string `json:"message"`
}

// NoteList is the valid notes, newest first, and the files that are not notes.
type NoteList struct {
	Notes       []NoteSummary    `json:"notes"`
	Diagnostics []NoteDiagnostic `json:"diagnostics"`
}
