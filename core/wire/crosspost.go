package wire

// CrossPostPreview is what publishing an entry would send to one destination (ADR 0199). Mode is "auto" or
// "explicit". Count is as the service counts the text, against Limit (0: none). Whole is true for dev.to, which sends
// the whole article (Text is then its title). Posted is the address of the post the entry already has there.
type CrossPostPreview struct {
	Dest   string `json:"dest"`
	Mode   string `json:"mode"`
	Text   string `json:"text"`
	Count  int    `json:"count"`
	Limit  int    `json:"limit"`
	Link   string `json:"link"`
	Images int    `json:"images"`
	// LinkCard: the collection attaches a card that links the entry. Bluesky only; a post has a card or pictures (ADR 0287).
	LinkCard bool   `json:"linkCard"`
	Whole    bool   `json:"whole"`
	Draft    bool   `json:"draft"`
	Posted   string `json:"posted"`
	// PostID names that post to its network, for its conversation (ADR 0254); "" where there are none. PostElsewhere is the
	// fediverse server it is on, when the site's settings name another one now.
	PostID        string `json:"postId"`
	PostElsewhere string `json:"postElsewhere"`
	// Skipped: the entry says not to post it here (`crosspost: {dest: false}`, ADR 0056, 0204).
	Skipped  bool     `json:"skipped"`
	Warnings []string `json:"warnings"`
}

// CrossPostCount is text counted as a destination counts it.
type CrossPostCount struct {
	Count int `json:"count"`
	Limit int `json:"limit"`
}
