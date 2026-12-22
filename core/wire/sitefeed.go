package wire

// The site feed and robots.txt for Astro sites (ADR 0083). Settings are JSON; the shell passes them back on save.

// SiteFeedSettings are what the feed says about the site.
type SiteFeedSettings struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Collection  string `json:"collection"`
	Limit       int    `json:"limit"`
	// Eleventy only: whether the sitemap and robots.txt files are written. Astro always writes robots.txt and has no sitemap.
	Robots  bool `json:"robots"`
	Sitemap bool `json:"sitemap"`
}

// SiteFeedFile is a file the site may have. Owned is true only for a file the app wrote and has not been edited.
type SiteFeedFile struct {
	Present   bool   `json:"present"`
	Owned     bool   `json:"owned"`
	FirstLine string `json:"firstLine"`
}

// SiteFeedStatus is Value for SiteFeedStatus. Supported is false for any generator but Astro; Settings are set only when
// the app wrote the feed.
type SiteFeedStatus struct {
	Generator   string           `json:"generator"`
	Supported   bool             `json:"supported"`
	Feed        SiteFeedFile     `json:"feed"`
	Robots      SiteFeedFile     `json:"robots"`
	Sitemap     SiteFeedFile     `json:"sitemap"`
	Input       string           `json:"input"` // Eleventy: the input folder
	Problem     string           `json:"problem"`
	Settings    SiteFeedSettings `json:"settings"`
	Collections []string         `json:"collections"`
	// Own is the site's own feed, made its own way, when it has one beside where the app would write (ADR 0198): a
	// file, or the Eleventy RSS plugin. The app shows it and does not add a second feed. OwnAddress is its address on
	// the site, when the file says it ("" otherwise).
	Own        string `json:"own"`
	OwnAddress string `json:"ownAddress"`
}

// ConfigFeedStatus is Value for ConfigFeedStatus: a Hugo or Zola site's feed, robots.txt and sitemap settings, read from
// its config (ADR 0084). A setting the generator does not offer is not editable.
type ConfigFeedStatus struct {
	Generator           string `json:"generator"`
	File                string `json:"file"`
	Supported           bool   `json:"supported"`
	Problem             string `json:"problem"`
	Title               string `json:"title"`
	Description         string `json:"description"`
	DescriptionEditable bool   `json:"descriptionEditable"`
	FeedOn              bool   `json:"feedOn"`
	FeedPath            string `json:"feedPath"`
	RobotsOn            bool   `json:"robotsOn"`
	RobotsEditable      bool   `json:"robotsEditable"`
	SitemapOn           bool   `json:"sitemapOn"`
	SitemapEditable     bool   `json:"sitemapEditable"`
	// Jekyll: robots.txt is a file; RobotsOn is true when the site has one. Note tells the shell what to run after a save.
	Note string `json:"note"`
	// Editable is false for a JSON config, which the app reads but does not change (ADR 0086).
	Editable bool `json:"editable"`
	// Limit is the feed's item limit, 0 when unset. LimitNote says why it can't be changed here (ADR 0092).
	Limit         int    `json:"limit"`
	LimitEditable bool   `json:"limitEditable"`
	LimitNote     string `json:"limitNote"`
}

// ConfigFeedDesired is the state a save asks for. Every value is sent; the core writes only the ones that differ.
type ConfigFeedDesired struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	FeedOn      bool   `json:"feedOn"`
	RobotsOn    bool   `json:"robotsOn"`
	SitemapOn   bool   `json:"sitemapOn"`
	// Limit is 1 to 100; 0 leaves the limit as it is (ADR 0092).
	Limit int `json:"limit"`
}
