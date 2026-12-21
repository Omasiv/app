package wire

// Reader Explore (ADR 0091): curated lists and the Standard.site directory.

// ExploreSource is a curated list. BuiltIn lists have their feeds in the app and nothing to fetch.
type ExploreSource struct {
	ID          string `json:"id"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Group       string `json:"group"`
	URL         string `json:"url"`
	License     string `json:"license"`
	BuiltIn     bool   `json:"builtIn"`
}

// ExploreFeed is one feed in a list. Folder is the list's category, or the group for a built-in list. Kind is "feed" for a
// web feed or "standard-site" for a publication of the directory (ADR 0159); "" on the way in means "feed".
type ExploreFeed struct {
	URL    string `json:"url"`
	Title  string `json:"title"`
	Folder string `json:"folder"`
	Kind   string `json:"kind"`
}

// ExploreList is a list's feeds. FetchedAt is RFC 3339 UTC; Stale means the network failed and this is an older copy.
type ExploreList struct {
	Source    ExploreSource `json:"source"`
	Feeds     []ExploreFeed `json:"feeds"`
	FetchedAt string        `json:"fetchedAt"`
	Stale     bool          `json:"stale"`
}

// ExplorePublication is a Standard.site publication that opted in to discovery. Address is what the Reader subscribes to.
type ExplorePublication struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	SiteURL     string `json:"siteURL"`
	Address     string `json:"address"`
}

// ExplorePage is one page of the directory. Cursor is "" at the end.
type ExplorePage struct {
	Publications []ExplorePublication `json:"publications"`
	Cursor       string               `json:"cursor"`
}

// ExploreFollowed is how many feeds a follow added; the others were already followed.
type ExploreFollowed struct {
	Added int `json:"added"`
}
