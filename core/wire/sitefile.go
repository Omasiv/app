package wire

// SiteFile is one single file of a site (ADR 0248): a page such as About, or a data or config file.
type SiteFile struct {
	Name    string `json:"name"`
	Label   string `json:"label"`
	Path    string `json:"path"`
	Section string `json:"section"` // the part of the file that is edited, "" for all of it
	IsData  bool   `json:"isData"`  // fields only, no text
}

// SiteFileContent is a single file, opened. Entry has it as an entry is, with no collection and an empty body for a data
// file.
type SiteFileContent struct {
	File   SiteFile `json:"file"`
	Entry  Entry    `json:"entry"`
	Fields string   `json:"fields"` // JSON: the file's fields, as CollectionDefinitions gives a collection's
	Notes  []string `json:"notes"`
}

// Locked is a key of a file whose list or mapping is shown but can't be changed safely. Why is "comments" when a change would
// lose comments in it, or "layout" when it is written in a way the app can't change on its own.
type Locked struct {
	Key string `json:"key"`
	Why string `json:"why"`
}
