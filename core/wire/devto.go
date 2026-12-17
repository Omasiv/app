package wire

// DevtoCollection is one collection's dev.to posting: how it posts, the address pattern, and what is sent.
type DevtoCollection struct {
	Name    string `json:"name"`
	Post    string `json:"post"`    // explicit, auto or off
	URL     string `json:"url"`     // path pattern on the site: /blog/{slug}/
	Publish bool   `json:"publish"` // publish at once instead of saving a draft
	Tags    bool   `json:"tags"`    // send the entry's tags
	Cover   bool   `json:"cover"`   // send the entry's image as the cover
}

// DevtoSettings is a site's dev.to settings, its collections sorted by name.
type DevtoSettings struct {
	Account     string            `json:"account"`
	URL         string            `json:"url"`
	Key         string            `json:"key"`
	Collections []DevtoCollection `json:"collections"`
}

// DevtoStatus is Value for DevtoStatus: the saved settings (when on), a suggestion for turning them on, and a problem
// when the settings file exists but is invalid.
type DevtoStatus struct {
	On         bool          `json:"on"`
	Settings   DevtoSettings `json:"settings"`
	Suggestion DevtoSettings `json:"suggestion"`
	Problem    string        `json:"problem"`
}

// DevtoPreview is the article a post would send: its title and body, its address on the site, and what dev.to will
// probably not render. Publish is false when it is saved as a draft.
type DevtoPreview struct {
	Title        string   `json:"title"`
	Markdown     string   `json:"markdown"`
	CanonicalURL string   `json:"canonicalUrl"`
	Tags         []string `json:"tags"`
	Cover        string   `json:"cover"`
	Publish      bool     `json:"publish"`
	Warnings     []string `json:"warnings"`
}

// DevtoPosted is Value for DevtoPost: the article dev.to made. Set even when the post failed after dev.to made it:
// with notLinked, pass URL and ID back as remembered on the retry, so no second article is made.
type DevtoPosted struct {
	URL string `json:"url"`
	ID  int64  `json:"id"`
}

// DevtoSignedIn is Value for DevtoSignIn: the account the key belongs to. The shell keeps the key in its secrets store.
type DevtoSignedIn struct {
	Account string `json:"account"`
}
