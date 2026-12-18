package wire

// The site feed and robots.txt for Astro sites (ADR 0083). Settings are JSON; the shell passes them back on save.

// SiteFeedSettings are what the feed says about the site.
type SiteFeedSettings struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	URL         string `json:"url"`
	Collection  string `json:"collection"`
	Limit       int    `json:"limit"`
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
	Settings    SiteFeedSettings `json:"settings"`
	Collections []string         `json:"collections"`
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
}

// ConfigFeedDesired is the state a save asks for. Every value is sent; the core writes only the ones that differ.
type ConfigFeedDesired struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	FeedOn      bool   `json:"feedOn"`
	RobotsOn    bool   `json:"robotsOn"`
	SitemapOn   bool   `json:"sitemapOn"`
}
