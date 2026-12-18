package wire

// Sharing tags, the Astro sitemap and the collection fields the tags read (ADR 0089).

// SEOSharing is what the site has for sharing tags. State is "on", "off", "reported" or "notSupported".
type SEOSharing struct {
	State    string   `json:"state"`
	File     string   `json:"file"`
	Writable bool     `json:"writable"`
	Lines    []string `json:"lines"`
	Message  string   `json:"message"`
}

// SEOSitemap is the Astro sitemap. The app reports it and does not write it.
type SEOSitemap struct {
	Supported bool   `json:"supported"`
	On        bool   `json:"on"`
	Message   string `json:"message"`
}

// SEOCollection is a collection and the SEO fields it lacks.
type SEOCollection struct {
	Name    string   `json:"name"`
	Missing []string `json:"missing"`
}

// SEOStatus is Value for SEOStatus. Editable is false for an inferred schema: the fields can't be added here.
type SEOStatus struct {
	Generator   string          `json:"generator"`
	Sharing     SEOSharing      `json:"sharing"`
	Sitemap     SEOSitemap      `json:"sitemap"`
	Collections []SEOCollection `json:"collections"`
	Editable    bool            `json:"editable"`
}
