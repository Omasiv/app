package wire

// LinkResult is what a check found for one address on another site (ADR 0231). The shell keeps it on the device. Checked is
// RFC 3339.
type LinkResult struct {
	URL     string `json:"url"`
	Status  string `json:"status"` // ok, moved, broken, unreachable, unknown
	Detail  string `json:"detail"`
	To      string `json:"to"` // a moved page's new address
	Checked string `json:"checked"`
}

// LinkProblem is a link that needs a look. Status is broken, anchor, moved or unreachable; Kind internal or external.
type LinkProblem struct {
	Ref      EntryRef `json:"ref"`
	Title    string   `json:"title"`
	Line     int      `json:"line"`
	BodyLine int      `json:"bodyLine"`
	Col      int      `json:"col"`
	Text     string   `json:"text"`
	URL      string   `json:"url"`
	Kind     string   `json:"kind"`
	Status   string   `json:"status"`
	Detail   string   `json:"detail"`
	Ignored  bool     `json:"ignored"`
	// Fix is the address that likely repairs it, and FixTitle what is there. "" when nothing is close.
	Fix      string `json:"fix"`
	FixTitle string `json:"fixTitle"`
	// Fixed says the post's draft no longer has this link.
	Fixed bool `json:"fixed"`
}

// SiteLinks is the site's links that need a look, and how far the check of the other sites is.
type SiteLinks struct {
	Problems []LinkProblem `json:"problems"`
	// ToCheck are the addresses with no result, or an old one, in the order to ask.
	ToCheck []string `json:"toCheck"`
	// External is how many addresses on other sites the posts link to, without the ignored ones; Unknown is how many of
	// them would not say.
	External int `json:"external"`
	Unknown  int `json:"unknown"`
}
