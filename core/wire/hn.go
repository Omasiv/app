package wire

// HNReply is one comment of a Hacker News thread, flattened in reading order. Depth is how far it is nested (1 for a
// comment on the story). Text is Markdown: HN's HTML is converted, never rendered. Removed says the comment was deleted or
// flagged; its replies stay.
type HNReply struct {
	ID      int    `json:"id"`
	Author  string `json:"author"`
	Text    string `json:"text"`
	At      string `json:"at"`
	Removed bool   `json:"removed"`
	Depth   int    `json:"depth"`
}

// HNThread is a Hacker News story with its discussion (ADR 0070). URL is "" for a text post. Text is the story's own text,
// as Markdown. Trimmed says the discussion was longer than the client keeps; Replies is never null.
type HNThread struct {
	ID           int       `json:"id"`
	Title        string    `json:"title"`
	URL          string    `json:"url"`
	Author       string    `json:"author"`
	Points       int       `json:"points"`
	CommentCount int       `json:"commentCount"`
	At           string    `json:"at"`
	Text         string    `json:"text"`
	Link         string    `json:"link"`
	Trimmed      bool      `json:"trimmed"`
	Replies      []HNReply `json:"replies"`
}
