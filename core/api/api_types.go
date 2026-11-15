package api

import (
	"time"

	"github.com/webxsid/pressroom/core/schema"
)

type SiteSummary struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Host     string    `json:"host"`
	RepoURL  string    `json:"repoUrl"`
	Branch   string    `json:"branch"`
	LastSync time.Time `json:"lastSync"`
}

// The schema types are the core/schema types: one definition for the config
// parsers, inference and the shells.
type (
	Schema       = schema.Schema
	Collection   = schema.Collection
	Field        = schema.Field
	FieldType    = schema.FieldType
	Format       = schema.Format
	SchemaSource = schema.Source
)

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
