package wire

// Micropub (ADR 0048). The shell signs in to the endpoint and keeps the token; each call takes the endpoint and the
// token, and the core keeps neither. Settings are JSON, as they are for Bluesky (ADR 0047).

// Codes for Micropub that are not shared with Bluesky. Shared ones are in bluesky.go: signedOut, draftPending,
// alreadyPosted, featureOff, collectionOff, invalidSettings and readOnly.
const (
	CodeNotLinked     = "notLinked"     // the post is made but the entry is not linked yet; Value.URL is the post, to pass back as remembered
	CodeWrongEndpoint = "wrongEndpoint" // the endpoint signed in to is not the one the settings name
)

// MicropubCollection is how one collection posts to Micropub, named by the collection.
type MicropubCollection struct {
	Name     string `json:"name"`
	Post     string `json:"post"`
	URL      string `json:"url"`
	Template string `json:"template"`
	Title    bool   `json:"title"` // also send the entry's title as the post's name
	Tags     bool   `json:"tags"`  // also send the entry's tags as categories
}

// MicropubSettings is the site's Micropub settings.
type MicropubSettings struct {
	Endpoint    string               `json:"endpoint"`
	URL         string               `json:"url"`
	Key         string               `json:"key"`
	Collections []MicropubCollection `json:"collections"`
}

// MicropubStatus is Value for MicropubStatus. On is false for a site with no settings or an invalid file (Problem says which).
type MicropubStatus struct {
	On         bool             `json:"on"`
	Settings   MicropubSettings `json:"settings"`
	Suggestion MicropubSettings `json:"suggestion"`
	Problem    string           `json:"problem"`
}

// MicropubImage is one image of an entry.
type MicropubImage struct {
	Src string `json:"src"`
	Alt string `json:"alt"`
}

// MicropubPreview is the suggested post for an entry. Problems is aligned with Images: the reason an image would be
// left out, or "" when it goes.
type MicropubPreview struct {
	Text     string          `json:"text"`
	Link     string          `json:"link"`
	Title    string          `json:"title"`
	Name     bool            `json:"name"`
	Tags     []string        `json:"tags"`
	Images   []MicropubImage `json:"images"`
	Problems []string        `json:"problems"`
}

// MicropubPosted is Value for MicropubPost. It is set even when Code is notLinked: URL is the post the server made,
// which the shell passes back as remembered so the retry writes only the link.
type MicropubPosted struct {
	URL     string `json:"url"`
	LeftOut string `json:"leftOut"`
}

// MicropubSignedIn is Value for MicropubSignIn: the endpoint the token was checked against and the account's label.
// The shell keeps the token in its secrets store, under the endpoint's account, and the endpoint string as the
// settings name it (ADR 0058 in pressroom; sign-in is a pasted token here, not a browser step).
type MicropubSignedIn struct {
	Endpoint string `json:"endpoint"` // the https address, as the token was checked against it
	Label    string `json:"label"`    // the endpoint's host, to tell accounts apart
}
