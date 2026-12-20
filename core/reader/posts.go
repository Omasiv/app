package reader

import (
	"cmp"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"
)

// ErrNoItem is an item that the device does not hold, such as one that newer posts pushed out.
var ErrNoItem = errors.New("reader: this post is no longer on the device")

// DefaultPosts is how many posts a list holds when the query does not say.
const DefaultPosts = 500

// readers is how many sources' files are read at a time.
const readers = 4

// PostQuery chooses posts (ADR 0147). A SourceID goes before a Folder; neither means every source but
// those that need an account.
type PostQuery struct {
	SourceID string
	Folder   string
	// Unread leaves out what was read.
	Unread bool
	// Words must all be in a post, its title, its author or who boosted it or its source's title. Their case does not matter.
	Words string
	// Limit is the most posts returned; 0 or less means DefaultPosts.
	Limit int
}

// Pick returns the sources that the query is about.
func (q PostQuery) Pick(sources []Source) []Source {
	var out []Source
	for _, s := range sources {
		switch {
		case q.SourceID != "":
			if s.ID == q.SourceID {
				out = append(out, s)
			}
		case s.Kind.NeedsAccount():
		case q.Folder == "" || s.Folder == q.Folder:
			out = append(out, s)
		}
	}
	return out
}

// Posts returns the posts of the query from all of its sources, newest first and without their content, and how many there
// are without the limit.
func Posts(st *Store, sources []Source, q PostQuery) ([]ItemView, int, error) {
	picked := q.Pick(sources)
	words := strings.Fields(strings.ToLower(q.Words))
	read := st.heads
	if len(words) > 0 {
		read = st.Items
	}
	lists, err := views(st, picked, read)
	if err != nil {
		return nil, 0, err
	}
	var all []ItemView
	for i, list := range lists {
		for _, v := range list {
			if q.Unread && v.Read || !hasWords(v.Item, picked[i].Title, words) {
				continue
			}
			v.Item.Content = ""
			// The summary in a Hacker News feed is only links.
			if strings.HasPrefix(v.Item.Summary, "Article URL:") {
				v.Item.Summary = ""
			}
			all = append(all, v)
		}
	}
	slices.SortFunc(all, func(a, b ItemView) int {
		return cmp.Or(
			b.Item.Published.Compare(a.Item.Published),
			cmp.Compare(a.Item.SourceID, b.Item.SourceID),
			cmp.Compare(a.Item.ID, b.Item.ID),
		)
	})
	limit := q.Limit
	if limit <= 0 {
		limit = DefaultPosts
	}
	return all[:min(limit, len(all))], len(all), nil
}

// hasWords says whether an item has every one of words, which are in lower case.
func hasWords(it Item, source string, words []string) bool {
	if len(words) == 0 {
		return true
	}
	text := strings.ToLower(strings.Join([]string{it.Title, it.Author, it.BoostedBy, source, it.Summary, it.Content}, "\n"))
	for _, w := range words {
		if !strings.Contains(text, w) {
			return false
		}
	}
	return true
}

// Post returns one item with its content and read mark, or ErrNoItem.
func Post(st *Store, sourceID, id string) (ItemView, error) {
	views, err := ItemsOf(st, sourceID)
	if err != nil {
		return ItemView{}, err
	}
	for _, v := range views {
		if v.Item.ID == id {
			return v, nil
		}
	}
	return ItemView{}, fmt.Errorf("%w: %s", ErrNoItem, id)
}

// UnreadCounts returns how many unread posts each source has, by its id.
func UnreadCounts(st *Store, sources []Source) (map[string]int, error) {
	lists, err := views(st, sources, st.heads)
	if err != nil {
		return nil, err
	}
	out := make(map[string]int, len(sources))
	for i, list := range lists {
		for _, v := range list {
			if !v.Read && !sources[i].Kind.NeedsAccount() {
				out[sources[i].ID]++
			}
		}
	}
	return out, nil
}

// views reads the items of each source, with their read marks.
func views(st *Store, sources []Source, read func(id string) ([]Item, error)) ([][]ItemView, error) {
	marks, err := st.reads()
	if err != nil {
		return nil, err
	}
	out := make([][]ItemView, len(sources))
	errs := make([]error, len(sources))
	slots := make(chan struct{}, readers)
	var wg sync.WaitGroup
	for i, s := range sources {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			items, err := read(s.ID)
			if err != nil {
				errs[i] = err
				return
			}
			for _, it := range items {
				out[i] = append(out[i], ItemView{Item: it, Read: marks[s.ID].IsRead(it)})
			}
		})
	}
	wg.Wait()
	return out, errors.Join(errs...)
}
