package wire

// The live feed check (ADR 0093). State is "ok", "warning", "notFound", "notAFeed", "unreachable" or "neutral".

// FeedLiveCheck is what the check found on the deployed site.
type FeedLiveCheck struct {
	State   string `json:"state"`
	URL     string `json:"url"`
	Title   string `json:"title"`
	Items   int    `json:"items"`
	Message string `json:"message"`
}
