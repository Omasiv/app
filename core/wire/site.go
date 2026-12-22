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
