package wire

// SiteIcon is one icon a live site offers (ADR 0193). Data is the icon's bytes in base64.
type SiteIcon struct {
	URL      string `json:"url"`
	Type     string `json:"type"`
	Size     int    `json:"size"`
	TooLarge bool   `json:"tooLarge"`
	Data     string `json:"data"`
}

// PostTemplatePreview is the post a cross-post template makes, from PostTemplatePreview (ADR 0197). Count is as the
// service counts it, against Limit (0: none). Fields are the collection's own fields the template can use.
type PostTemplatePreview struct {
	Text     string   `json:"text"`
	Count    int      `json:"count"`
	Limit    int      `json:"limit"`
	HasEntry bool     `json:"hasEntry"`
	Entry    string   `json:"entry"`
	Fields   []string `json:"fields"`
}

// CollectionSchema is where a site's collections come from, with them (ADR 0201). Source is "omasiv.yml", ".pages.yml",
// "decap" or "inferred". Collections is the JSON of the list, as CollectionDefinitions returns it and SaveCollections
// takes back as opened. Media are the site's media folder names.
type CollectionSchema struct {
	Source      string   `json:"source"`
	Collections string   `json:"collections"`
	Media       []string `json:"media"`
	// Icons are the sidebar icons a collection can name, in the order a picker shows them (ADR 0203).
	Icons []string `json:"icons"`
}

// MediaSchema is a site's media targets, for the Media settings page (ADR 0202). Source is where the schema comes from,
// as in CollectionSchema. Media is the JSON of the targets, which SaveMediaSettings takes back as opened.
// DefaultMaxWidth is the width pictures are made at most when a target sets none.
type MediaSchema struct {
	Source          string `json:"source"`
	Media           string `json:"media"`
	DefaultMaxWidth int    `json:"defaultMaxWidth"`
}
