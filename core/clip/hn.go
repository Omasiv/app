package clip

import (
	"net/url"
	"strconv"
	"strings"
)

// HNDiscussion is the discussion page of item id.
func HNDiscussion(id int) string {
	return "https://news.ycombinator.com/item?id=" + strconv.Itoa(id)
}

// HNItemID reports the item ID if rawURL is a Hacker News item page.
func HNItemID(rawURL string) (int, bool) {
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return 0, false
	}
	if strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") != "news.ycombinator.com" ||
		u.Path != "/item" {
		return 0, false
	}
	id, err := strconv.Atoi(u.Query().Get("id"))
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}
