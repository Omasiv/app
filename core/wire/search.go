package wire

// SearchHit is one match on the site (ADR 0064). Kind is "entry" or "tag". Snippet is set for entry hits; Collection
// and Field for tag hits. Draft says the entry has a draft that changes it.
type SearchHit struct {
	Kind       string   `json:"kind"`
	Title      string   `json:"title"`
	Snippet    string   `json:"snippet"`
	Ref        EntryRef `json:"ref"`
	Collection string   `json:"collection"`
	Field      string   `json:"field"`
	Draft      bool     `json:"draft"`
	Score      int      `json:"score"`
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
