package api

import (
	"time"

	"github.com/webxsid/pressroom/core/hosts"
	"github.com/webxsid/pressroom/core/schema"
)

type SiteSummary struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Host     string    `json:"host"`
	RepoURL  string    `json:"repoUrl"`
	Branch   string    `json:"branch"`
	LastSync time.Time `json:"lastSync"`
	// AccountID is the account whose token is used; "" = no sign-in (a public
	// or local repository).
	AccountID string `json:"accountId,omitempty"`
}

// HostKind is the kind of git host an account is for.
type HostKind = hosts.Kind

// Account is a saved sign-in for one git host. Its token is in the secrets
// store, never here.
type Account struct {
	ID        string    `json:"id"`
	Host      string    `json:"host"` // lower-case host name, with the port if not the default
	Kind      HostKind  `json:"kind"`
	Username  string    `json:"username,omitempty"` // sent with the token; "" = the kind's convention
	Label     string    `json:"label"`              // shown to the user
	CreatedAt time.Time `json:"createdAt"`
	// Auth is how the account signs in. Files written before the field
	// existed have none, which means AuthToken.
	Auth AuthKind `json:"auth,omitempty"`
	// RemoteID is the host's own ID for the user, when known. Unlike the
	// user name it survives a rename on the host.
	RemoteID string `json:"remoteId,omitempty"`
}

// AddAccountRequest carries a new account and its token.
type AddAccountRequest struct {
	Host     string   `json:"host"`               // host name or a URL on the host
	Kind     HostKind `json:"kind,omitempty"`     // "" = detect from the host
	Username string   `json:"username,omitempty"` // "" = the kind's convention
	Label    string   `json:"label,omitempty"`    // "" = "<username or kind>@<host>"
	Token    string   `json:"token"`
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
