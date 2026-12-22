package wire

// SiteIcon is one icon a live site offers (ADR 0193). Data is the icon's bytes in base64.
type SiteIcon struct {
	URL      string `json:"url"`
	Type     string `json:"type"`
	Size     int    `json:"size"`
	TooLarge bool   `json:"tooLarge"`
	Data     string `json:"data"`
}
