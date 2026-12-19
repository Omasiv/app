package reader

import (
	"encoding/json"
	"fmt"
	"strconv"
)

type jsonFeed struct {
	Title       string `json:"title"`
	HomePageURL string `json:"home_page_url"`
	Items       []struct {
		ID            string `json:"id"`
		URL           string `json:"url"`
		Title         string `json:"title"`
		ContentHTML   string `json:"content_html"`
		ContentText   string `json:"content_text"`
		Summary       string `json:"summary"`
		DatePublished string `json:"date_published"`
		DateModified  string `json:"date_modified"`
		Author        struct {
			Name string `json:"name"`
		} `json:"author"`
		Authors []struct {
			Name string `json:"name"`
		} `json:"authors"`
		Image       string `json:"image"`
		Attachments []struct {
			URL      string  `json:"url"`
			MimeType string  `json:"mime_type"`
			Size     int64   `json:"size_in_bytes"`
			Duration float64 `json:"duration_in_seconds"`
		} `json:"attachments"`
	} `json:"items"`
}

func parseJSONFeed(body []byte, base string) (Feed, error) {
	var j jsonFeed
	if err := json.Unmarshal(body, &j); err != nil {
		return Feed{}, fmt.Errorf("%w: %v", ErrNotAFeed, err)
	}
	if j.Items == nil && j.Title == "" {
		return Feed{}, ErrNotAFeed
	}
	f := Feed{Title: clean(j.Title), SiteURL: resolve(base, j.HomePageURL)}
	for _, it := range j.Items {
		link := resolve(base, it.URL)
		author := it.Author.Name
		if author == "" && len(it.Authors) > 0 {
			author = it.Authors[0].Name
		}
		item := Item{
			ID: it.ID, Title: clean(it.Title), URL: link, Author: clean(author),
			Published: parseTime(firstNonEmpty(it.DatePublished, it.DateModified)),
		}
		if it.ContentHTML != "" {
			fillBody(&item, it.ContentHTML, true, link, it.Summary)
		} else {
			fillBody(&item, it.ContentText, false, link, it.Summary)
		}
		if item.Summary == "" {
			item.Summary = clean(it.Summary)
		}
		for _, a := range it.Attachments {
			e := enclosureOf(
				resolve(base, a.URL),
				a.MimeType,
				strconv.FormatInt(a.Size, 10),
				"",
				it.Image,
			)
			if e != nil {
				e.Seconds = int(a.Duration)
				item.Enclosure = e
				break
			}
		}
		f.Items = append(f.Items, item)
	}
	return f, nil
}
