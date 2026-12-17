package wire

// The fediverse (ADR 0049). The shell signs in to its server (ADR 0032) and keeps the token; each call takes the
// instance and the token, and the core keeps neither. Settings and posts are JSON, as for the other destinations.

// FediverseCollection is how one collection posts to the fediverse, named by the collection. Post is "explicit" or "off".
type FediverseCollection struct {
	Name       string `json:"name"`
	Post       string `json:"post"`
	URL        string `json:"url"`
	Template   string `json:"template"`
	Visibility string `json:"visibility"` // public or unlisted
}

// FediverseSettings is the site's fediverse settings: the account they name, and where it is.
type FediverseSettings struct {
	Acct        string                `json:"acct"`
	Instance    string                `json:"instance"`
	URL         string                `json:"url"`
	Key         string                `json:"key"`
	Collections []FediverseCollection `json:"collections"`
}

// FediverseStatus is Value for FediverseStatus. On is false for a site with no settings or an invalid file (Problem says which).
type FediverseStatus struct {
	On         bool              `json:"on"`
	Settings   FediverseSettings `json:"settings"`
	Suggestion FediverseSettings `json:"suggestion"`
	Problem    string            `json:"problem"`
}

// FediverseImage is one image of an entry.
type FediverseImage struct {
	Src string `json:"src"`
	Alt string `json:"alt"`
}

// FediversePreview is the suggested post for an entry. Used counts the characters the text takes against Limit.
// Problems is aligned with Images: the reason an image would be left out, or "" when it goes.
type FediversePreview struct {
	Text       string           `json:"text"`
	Visibility string           `json:"visibility"`
	Link       string           `json:"link"`
	Limit      int              `json:"limit"`
	Used       int              `json:"used"`
	Images     []FediverseImage `json:"images"`
	Problems   []string         `json:"problems"`
}

// FediversePosted is Value for FediversePost: the post's address, id and instance, and any image left out.
type FediversePosted struct {
	URL      string `json:"url"`
	ID       string `json:"id"`
	Instance string `json:"instance"`
	LeftOut  string `json:"leftOut"`
}

// FediverseSignInStart is Value for FediverseBeginSignIn: what the shell keeps while the user approves the app in a
// browser. ClientSecret, Verifier and State are secrets for that short time only: the shell keeps them in its secrets
// store and passes them back to FediverseFinishSignIn, then drops them.
type FediverseSignInStart struct {
	Instance     string `json:"instance"` // the server's origin, normalized
	ClientID     string `json:"clientID"`
	ClientSecret string `json:"clientSecret"`
	AuthorizeURL string `json:"authorizeURL"` // open this in the browser
	Verifier     string `json:"verifier"`
	State        string `json:"state"`
}

// FediverseSignedIn is Value for FediverseFinishSignIn: the account the token belongs to. The shell stores AccessToken
// in its secrets and Acct, which the settings name.
type FediverseSignedIn struct {
	Instance    string `json:"instance"`
	Acct        string `json:"acct"`
	DisplayName string `json:"displayName"`
	Avatar      string `json:"avatar"`
	AccessToken string `json:"accessToken"`
}
