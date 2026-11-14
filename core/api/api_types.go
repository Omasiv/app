package api

import "time"

type SiteSummary struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Host     string    `json:"host"`
	RepoURL  string    `json:"repoUrl"`
	Branch   string    `json:"branch"`
	LastSync time.Time `json:"lastSync"`
}

type FieldType string

const (
	FieldString   FieldType = "string"
	FieldMarkdown FieldType = "markdown"
	FieldDate     FieldType = "date"
	FieldImage    FieldType = "image"
)

type Field struct {
	Name     string    `json:"name"`
	Type     FieldType `json:"type"`
	Required bool      `json:"required,omitempty"`
	Options  []string  `json:"options,omitempty"`
}

type Collection struct {
	Name   string  `json:"name"`
	Label  string  `json:"label"`
	Path   string  `json:"path"`
	Fields []Field `json:"fields"`
}

type Schema struct {
	Source      string       `json:"source"` // pressroom.yml | .pages.yml | decap | inferred
	Collections []Collection `json:"collections"`
}

type EntryRef struct {
	Collection string `json:"collection"`
	Slug       string `json:"slug"`
}

type Entry struct {
	Ref    EntryRef       `json:"ref"`
	Fields map[string]any `json:"fields"`
	Body   string         `json:"body"`
	Draft  bool           `json:"draft"`
}

type DraftRef struct {
	Branch string   `json:"branch"`
	Entry  EntryRef `json:"entry"`
}
