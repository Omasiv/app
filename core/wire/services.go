package wire

// SiteServices is Value for SiteServices: the accounts a site's committed settings name (ADR 0128). Bluesky holds the
// DIDs of the Bluesky and Standard.site settings, each once. Fediverse is the full name, alice@example.social. A service
// the site does not use is empty.
type SiteServices struct {
	Bluesky   []string `json:"bluesky"`
	Fediverse string   `json:"fediverse"`
	Micropub  string   `json:"micropub"`
	Devto     string   `json:"devto"`
}
