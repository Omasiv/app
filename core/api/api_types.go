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
	// StorageBindings maps the site's S3 media targets to storage identities
	// on this device (ADR 0015). Never committed to the site.
	StorageBindings map[string]string `json:"storageBindings,omitempty"`
	// AtprotoDID is the DID the site publishes as (from its
	// .pressroom/atproto.yml as last read); "" = atproto is off.
	AtprotoDID string `json:"atprotoDid,omitempty"`
	// FediverseAcct is the account the site posts as (from its
	// .pressroom/fediverse.yml as last read); "" = fediverse posting is off.
	FediverseAcct string `json:"fediverseAcct,omitempty"`
	// BlueskyDID is the account the site cross-posts to Bluesky as (from its
	// .pressroom/bluesky.yml as last read); "" = Bluesky posting is off.
	BlueskyDID string `json:"blueskyDid,omitempty"`
	// MicropubEndpoint is the endpoint the site cross-posts to (from its
	// .pressroom/micropub.yml as last read); "" = Micropub posting is off.
	MicropubEndpoint string `json:"micropubEndpoint,omitempty"`
	// DevtoOn: the site posts to dev.to (from its .pressroom/devto.yml as last read).
	DevtoOn bool `json:"devtoOn,omitempty"`
	// DevtoAccount: the dev.to username its settings post as ("" = the device's only account).
	DevtoAccount string `json:"devtoAccount,omitempty"`
	// Root is the site's folder in the repository; "" = the whole repository.
	Root string `json:"root,omitempty"`
	// SaveHistory is how a draft's saves that are not on the host yet are
	// kept: "each" (the default) sends every save as its own commit, so a
	// file's history is kept; "squash" sends one commit per sync. This device
	// only. See SetSaveHistory.
	SaveHistory string `json:"saveHistory"`
	// LiveURL is the address of the deployed site, as the user set it for the
	// deploy check (ADR 0050); "" = use the address in the site's config. This
	// device only. See SetLiveURL.
	LiveURL string `json:"liveUrl,omitempty"`
	// DeployHost is the hosting project this site deploys to, for build status and logs (ADR 0052).
	// This device only. See LinkDeployHost.
	DeployHost *DeployHostLink `json:"deployHost,omitempty"`
	// Held is how many changes to the publish branch wait on this device for
	// Push changes or a Publish (ADR 0062), not counting quiet ones (links
	// written back after a cross-post). Filled in by ListSites.
	Held int `json:"held"`
}

// Save history modes.
const (
	SaveHistoryEach   = "each"
	SaveHistorySquash = "squash"
)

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
	// Auth is how the account signs in.
	Auth AuthKind `json:"auth"`
	// RemoteID is the host's own ID for the user, when known. Unlike the
	// user name it survives a rename on the host.
	RemoteID string `json:"remoteId,omitempty"`
	// AvatarURL is the host's picture of the user (GitHub sign-ins), loaded by the interface.
	AvatarURL string `json:"avatarUrl,omitempty"`
	// AuthorName and AuthorEmail, when set, replace the host's default commit
	// author for this identity's commits.
	AuthorName  string `json:"authorName,omitempty"`
	AuthorEmail string `json:"authorEmail,omitempty"`
}

// AccountUpdate changes a git identity. A nil field is left as it is; an
// empty author field clears it (back to the host's default).
type AccountUpdate struct {
	Label       *string `json:"label,omitempty"`
	AuthorName  *string `json:"authorName,omitempty"`
	AuthorEmail *string `json:"authorEmail,omitempty"`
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

// EntryRef names an entry by its file: the repo path, e.g.
// "content/posts/hello.md". Slugs are derived from paths, never the key.
type EntryRef struct {
	Collection string `json:"collection"`
	Path       string `json:"path"`
}
