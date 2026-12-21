package reader

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

var (
	iframeTag = regexp.MustCompile(`(?is)<iframe\b[^>]*>(?:.*?</iframe\s*>)?`)
	attrValue = regexp.MustCompile(`(?is)\b(src|title)\s*=\s*(?:"([^"]*)"|'([^']*)'|([^\s>]+))`)
	videoID   = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
)

// youtubeEmbeds turns each YouTube player in a post's HTML into the video's thumbnail linking to it, as a YouTube channel's
// own feed gives (ADR 0165). The converter drops iframes, and the video would be lost; the app plays the link when it is
// tapped. Other iframes are left for the converter to drop.
func youtubeEmbeds(body string) string {
	if !strings.Contains(strings.ToLower(body), "<iframe") {
		return body
	}
	return iframeTag.ReplaceAllStringFunc(body, func(tag string) string {
		var src, title string
		for _, m := range attrValue.FindAllStringSubmatch(tag, -1) {
			v := html.UnescapeString(m[2] + m[3] + m[4])
			switch strings.ToLower(m[1]) {
			case "src":
				if src == "" {
					src = v
				}
			case "title":
				if title == "" {
					title = v
				}
			}
		}
		id := youtubeEmbedID(src)
		if id == "" {
			return tag
		}
		if strings.TrimSpace(title) == "" {
			title = "Video"
		}
		watch := "https://www.youtube.com/watch?v=" + id
		thumb := "https://i.ytimg.com/vi/" + id + "/hqdefault.jpg"
		return `<p><a href="` + watch + `"><img src="` + thumb + `" alt="` + html.EscapeString(title) + `"></a></p>`
	})
}

// youtubeEmbedID is the video of a YouTube player's address, "" when it is not one.
func youtubeEmbedID(src string) string {
	if strings.HasPrefix(src, "//") {
		src = "https:" + src
	}
	u, err := url.Parse(strings.TrimSpace(src))
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") {
		return ""
	}
	switch strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.") {
	case "youtube.com", "m.youtube.com", "youtube-nocookie.com":
	default:
		return ""
	}
	id, ok := strings.CutPrefix(u.Path, "/embed/")
	if !ok || !videoID.MatchString(id) {
		return ""
	}
	return id
}
