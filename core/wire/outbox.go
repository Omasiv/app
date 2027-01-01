package wire

// OutboxItem asks for one cross-post (ADR 0253): an entry, a destination, who it is sent as, and the text the user saw.
type OutboxItem struct {
	Site       string `json:"site"`
	Collection string `json:"collection"`
	Path       string `json:"path"`
	Title      string `json:"title"`
	Dest       string `json:"dest"`
	Account    string `json:"account"`
	Text       string `json:"text"`
	// Anyway: the entry says not to post it there, and the user chose to.
	Anyway bool `json:"anyway"`
	// Embed is what a Bluesky post has with its text: "card", "pictures", or "" for what the collection says (ADR 0287).
	Embed string `json:"embed"`
}

// OutboxJob is one cross-post in the Outbox. State is "waiting", "sending", "paused", "posted" (its link is not saved
// yet), "failed", "signedOut", "unknown" (it may have been made) or "leftOut". Code is one of the reply codes or
// "skipped", when the app has words for it; Reason is what the service or the core said.
type OutboxJob struct {
	ID         string `json:"id"`
	Site       string `json:"site"`
	Collection string `json:"collection"`
	Path       string `json:"path"`
	Title      string `json:"title"`
	Dest       string `json:"dest"`
	Account    string `json:"account"`
	Text       string `json:"text"`
	State      string `json:"state"`
	Code       string `json:"code"`
	Reason     string `json:"reason"`
	// URL is the post's address: on the web, or the at:// address of a Bluesky post.
	URL string `json:"url"`
	// Device queued it; Holder sends it, or sent it.
	Device string `json:"device"`
	Holder string `json:"holder"`
	// LinkProblem says why the post's link could not be saved to the entry; "" when it could, or was not tried.
	LinkProblem string `json:"linkProblem"`
	At          string `json:"at"` // RFC 3339
}

// Outbox is the queue: its jobs in the order they go out, and about how many seconds are left.
type Outbox struct {
	Jobs    []OutboxJob `json:"jobs"`
	Seconds int         `json:"seconds"`
}

// OutboxDue is what there is to do now. Jobs holds the one job to send, marked as sending, or nothing. Links are the
// sites whose links to save. Wait is how many seconds until something is due, -1 when nothing is left.
type OutboxDue struct {
	Jobs  []OutboxJob `json:"jobs"`
	Links []string    `json:"links"`
	Wait  int         `json:"wait"`
}

// OutboxSent is how sending a job went. Found: the post was there already. The tokens are a Bluesky account's current
// ones, for the shell to store again; "" for the others.
type OutboxSent struct {
	Jobs        []OutboxJob `json:"jobs"`
	Found       bool        `json:"found"`
	LeftOut     string      `json:"leftOut"` // pictures the post went without
	Metadata    string      `json:"metadata"`
	Credentials string      `json:"credentials"`
}

// OutboxLinked is what became of a site's links: how many were saved, how many wait for a sync or a publish, and the
// entries whose Standard.site record could not be written again.
type OutboxLinked struct {
	Saved       int      `json:"saved"`
	Held        int      `json:"held"`
	Records     []string `json:"records"`
	Metadata    string   `json:"metadata"`
	Credentials string   `json:"credentials"`
}

// OutboxRecord is a job as the user's devices share it. Payload is only for the core to read.
type OutboxRecord struct {
	ID      string `json:"id"`
	Rev     int    `json:"rev"`
	Payload string `json:"payload"`
}

// OutboxReviewPost is one post a bulk send would make.
type OutboxReviewPost struct {
	Collection string   `json:"collection"`
	Path       string   `json:"path"`
	Title      string   `json:"title"`
	Dest       string   `json:"dest"`
	Account    string   `json:"account"`
	Text       string   `json:"text"`
	Count      int      `json:"count"`
	Limit      int      `json:"limit"`
	Images     int      `json:"images"`
	Whole      bool     `json:"whole"`
	Draft      bool     `json:"draft"`
	Warnings   []string `json:"warnings"`
}

// OutboxReview is what a bulk send would do, oldest entry first, and how many posts it leaves out for each reason.
type OutboxReview struct {
	Posts   []OutboxReviewPost `json:"posts"`
	Posted  int                `json:"posted"`
	Queued  int                `json:"queued"`
	Skipped int                `json:"skipped"`
	Drafts  int                `json:"drafts"`
	TooLong int                `json:"tooLong"`
}
