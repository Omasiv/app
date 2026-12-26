package wire

// SearchHit is one post that matches (ADR 0064, 0233). Snippet is the text around the match, or the start of the post; Tags
// are the tags that match. Draft says the post has a draft that changes it.
type SearchHit struct {
	Title   string   `json:"title"`
	Snippet string   `json:"snippet"`
	Ref     EntryRef `json:"ref"`
	Tags    []string `json:"tags"`
	Draft   bool     `json:"draft"`
	Score   int      `json:"score"`
}

// SearchCoverage says whether every entry of the site was searched. When Complete is false, Skipped counts the entries
// left out and Reason says why.
type SearchCoverage struct {
	Complete bool   `json:"complete"`
	Skipped  int    `json:"skipped"`
	Reason   string `json:"reason"`
}

// SearchPage is the ranked hits and what was searched. Hits is never null.
type SearchPage struct {
	Hits     []SearchHit    `json:"hits"`
	Coverage SearchCoverage `json:"coverage"`
}

// SearchSite is a site to search with others: its id, and its clone, branch and prefix as the other calls take them.
type SearchSite struct {
	ID     string `json:"id"`
	Dir    string `json:"dir"`
	Branch string `json:"branch"`
	Prefix string `json:"prefix"`
}

// SiteSearchHit is a post that matches, and its site.
type SiteSearchHit struct {
	SiteID     string    `json:"siteID"`
	Collection string    `json:"collection"` // the collection's label, or its name
	Hit        SearchHit `json:"hit"`
}

// SiteSearchGap is a site that was not searched whole. Skipped counts the posts left out that are known. Reason is
// notLocal (posts are not on this device), limit (more posts than are read), unread or failed (none was searched).
type SiteSearchGap struct {
	SiteID  string `json:"siteID"`
	Skipped int    `json:"skipped"`
	Reason  string `json:"reason"`
}

// SitesSearchPage is the posts that match over several sites, best first. More says that there are others.
type SitesSearchPage struct {
	Hits []SiteSearchHit `json:"hits"`
	Gaps []SiteSearchGap `json:"gaps"`
	More bool            `json:"more"`
}
