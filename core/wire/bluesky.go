package wire

// Bluesky (ADR 0047). Settings and posts are JSON. An account is two JSON strings the shell keeps apart: Metadata
// (non-secret: the account's identity and server) and Credentials (secret: tokens and the proof key), as the core
// splits a session (atproto.Session.Metadata and Credentials). The shell stores both and passes both back.

// Codes for Bluesky. The shell switches on them as on the codes in wire.go.
const (
	CodeSignedOut       = "signedOut"       // no account, or the account's session was refused and cannot be refreshed
	CodeWrongAccount    = "wrongAccount"    // the signed-in account is not the one the Bluesky settings name
	CodeDraftPending    = "draftPending"    // the entry has a draft; publish or discard it first
	CodeAlreadyPosted   = "alreadyPosted"   // the entry already has its Bluesky post
	CodeFeatureOff      = "featureOff"      // the site does not cross-post to Bluesky
	CodeCollectionOff   = "collectionOff"   // this collection does not cross-post to Bluesky
	CodeInvalidSettings = "invalidSettings" // the settings would not be valid for this site; the message says why
)

// BlueskyCollection is how one collection posts to Bluesky, named by the collection. Post is "explicit", "auto" or
// "off". Save takes a list of these too.
type BlueskyCollection struct {
	Name     string `json:"name"`
	Post     string `json:"post"`
	URL      string `json:"url"`
	Template string `json:"template"`
	LinkCard bool   `json:"linkCard"`
}

// BlueskyStatus is Value for BlueskyStatus: the settings as committed, and a suggestion for turning them on. On is
// false for a site with no settings or with an invalid file (Problem says which).
type BlueskyStatus struct {
	On         bool            `json:"on"`
	Settings   BlueskySettings `json:"settings"`
	Suggestion BlueskySettings `json:"suggestion"`
	Problem    string          `json:"problem"`
}

// BlueskySettings is the site's Bluesky settings, the account aside.
type BlueskySettings struct {
	DID         string              `json:"did"`
	URL         string              `json:"url"`
	Key         string              `json:"key"`
	Collections []BlueskyCollection `json:"collections"`
}

// BlueskyPreviewImage is one image of an entry, and why it would be left out ("" = it goes).
type BlueskyPreviewImage struct {
	Src     string `json:"src"`
	Alt     string `json:"alt"`
	Problem string `json:"problem"`
}

// BlueskyPreview is the suggested post for an entry, which the shell shows before the author posts.
type BlueskyPreview struct {
	Text        string                `json:"text"`
	Link        string                `json:"link"`
	Title       string                `json:"title"`
	Description string                `json:"description"`
	Limit       int                   `json:"limit"`
	Image       string                `json:"image"`
	Images      []BlueskyPreviewImage `json:"images"`
}

// BlueskyPosted is Value for BlueskyPost, and is returned with a code too: a post made before a later step failed
// still says what it made, and the account carries any token the post refreshed. The shell stores the account
// again whatever the outcome.
type BlueskyPosted struct {
	URI         string `json:"uri"`
	CID         string `json:"cid"`
	LeftOut     string `json:"leftOut"`
	Metadata    string `json:"metadata"`
	Credentials string `json:"credentials"`
}

// BlueskySignInStart is Value for BlueskyBeginSignIn: the page the user approves, and the sign-in's pending state.
// Pending holds the sign-in's verifier and proof key: the shell keeps it in its secrets store until the sign-in
// finishes or is abandoned, then drops it.
type BlueskySignInStart struct {
	Handle       string `json:"handle"`
	DID          string `json:"did"`
	AuthorizeURL string `json:"authorizeURL"`
	Pending      string `json:"pending"`
}

// BlueskySignedIn is Value for BlueskyFinishSignIn: the account, as the two strings posting takes (Metadata and
// Credentials, ADR 0047). The shell stores both as it stores any Bluesky account.
type BlueskySignedIn struct {
	DID         string `json:"did"`
	Handle      string `json:"handle"`
	Metadata    string `json:"metadata"`
	Credentials string `json:"credentials"`
}
