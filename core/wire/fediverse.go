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
