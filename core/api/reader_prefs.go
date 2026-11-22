package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/webxsid/pressroom/core/gitsync"
	"github.com/webxsid/pressroom/core/reader"
)

// Reader quality of life: per-subscription options (kept in the OPML), mute filters (a file in
// the Reader repository, so every device hides the same posts), marking older posts read, and the
// counts the list shows (reading time, Hacker News points).

// FiltersPath is the Reader repository's mute filters.
const FiltersPath = "filters.json"

// FeedOptions are a subscription's own settings. EveryMinutes 0 = fetch on every refresh.
type FeedOptions struct {
	Paused       bool `json:"paused"`
	EveryMinutes int  `json:"everyMinutes"`
	Readable     bool `json:"readable"`
}

// SetFeedOptions changes a subscription's options.
func (s *Service) SetFeedOptions(ctx context.Context, sourceID string, o FeedOptions) error {
	if o.EveryMinutes < 0 {
		return errors.New("api: feed options: a refresh interval can't be negative")
	}
	want := reader.Options{
		Paused: o.Paused, Readable: o.Readable, Every: time.Duration(o.EveryMinutes) * time.Minute,
	}
	found := false
	if err := s.editSubscriptions(ctx, func(cur []reader.Source) ([]reader.Source, string, error) {
		for i := range cur {
			if cur[i].ID != sourceID {
				continue
			}
			found = true
			if cur[i].Options == want {
				return nil, "", nil
			}
			cur[i].Options = want
			return cur, "Set options for " + firstText2(cur[i].Title, cur[i].URL), nil
		}
		return nil, "", nil
	}); err != nil {
		return err
	}
	if !found {
		return ErrNotFound
	}
	return nil
}

// due reports whether refreshing everything should fetch src now.
func due(src reader.Source, st reader.SourceState, now time.Time) bool {
	if src.Paused {
		return false
	}
	return src.Every <= 0 || st.LastFetch.IsZero() || !now.Before(st.LastFetch.Add(src.Every))
}

// ReaderFilters hide posts everywhere in the Reader. Words match a post's title and summary,
// whole words, any case; Domains match its link's host and the hosts under it; MinHNPoints hides
// Hacker News stories below that score (0 = none hidden).
type ReaderFilters struct {
	Words       []string `json:"words"`
	Domains     []string `json:"domains"`
	MinHNPoints int      `json:"minHNPoints"`
}

// GetReaderFilters reads the mute filters; none set is the zero value.
func (s *Service) GetReaderFilters() (ReaderFilters, error) {
	var f ReaderFilters
	err := s.slotWith(s.readerSlot(), func(lib *library) error {
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		b, err := lib.repo.ReadFile(rev, FiltersPath)
		if errors.Is(err, gitsync.ErrNotFound) || errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		return json.Unmarshal(b, &f)
	})
	if errors.Is(err, ErrNoReaderRepo) {
		return ReaderFilters{}, nil
	}
	return f, err
}

// SaveReaderFilters writes the mute filters as one commit in the Reader repository.
func (s *Service) SaveReaderFilters(ctx context.Context, f ReaderFilters) error {
	f = cleanFilters(f)
	if st, _ := s.GetReaderRepo(); !st.Set {
		if _, err := s.CreateReaderRepo(); err != nil {
			return err
		}
	}
	b, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	sl := s.readerSlot()
	return s.slotWith(sl, func(lib *library) error {
		if err := s.slotFetch(ctx, sl, lib); err != nil {
			return err
		}
		rev, err := lib.repo.MainRev()
		if err != nil {
			return err
		}
		if old, err := lib.repo.ReadFile(rev, FiltersPath); err == nil && string(old) == string(b) {
			return nil
		}
		if _, err := lib.repo.CommitToMain(ctx, gitsync.Change{
			Base: rev, Files: map[string][]byte{FiltersPath: b}, Message: "Update filters", Author: s.slotAuthor(lib),
		}); err != nil {
			return fmt.Errorf("api: save filters: %w", authErr(err))
		}
		return nil
	})
}

func cleanFilters(f ReaderFilters) ReaderFilters {
	clean := func(xs []string, fn func(string) string) []string {
		seen := map[string]bool{}
		out := []string{}
		for _, x := range xs {
			x = fn(strings.TrimSpace(x))
			if x != "" && !seen[x] {
				seen[x] = true
				out = append(out, x)
			}
		}
		return out
	}
	f.Words = clean(f.Words, strings.ToLower)
	f.Domains = clean(f.Domains, func(d string) string {
		d = strings.ToLower(d)
		if u, err := url.Parse(d); err == nil && u.Host != "" {
			d = u.Hostname()
		}
		return strings.TrimPrefix(strings.Trim(d, "/"), "www.")
	})
	if f.MinHNPoints < 0 {
		f.MinHNPoints = 0
	}
	return f
}

// muter decides whether a post is hidden.
type muter struct {
	words   []*regexp.Regexp
	domains []string
	minHN   int
}

func newMuter(f ReaderFilters) muter {
	m := muter{domains: f.Domains, minHN: f.MinHNPoints}
	for _, w := range f.Words {
		m.words = append(m.words, regexp.MustCompile(`(?i)(^|\W)`+regexp.QuoteMeta(w)+`($|\W)`))
	}
	return m
}

func (m muter) muted(it reader.Item) bool {
	if len(m.domains) > 0 {
		if u, err := url.Parse(it.URL); err == nil {
			h := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
			for _, d := range m.domains {
				if h == d || strings.HasSuffix(h, "."+d) {
					return true
				}
			}
		}
	}
	if len(m.words) > 0 {
		text := it.Title + "\n" + it.Summary
		for _, re := range m.words {
			if re.MatchString(text) {
				return true
			}
		}
	}
	if m.minHN > 0 {
		if p, ok := hnPoints(it); ok && p < m.minHN {
			return true
		}
	}
	return false
}

var hnPointsRe = regexp.MustCompile(`(?i)Points:\s*(\d+)`)

// hnPoints reads an hnrss post's score from its body.
func hnPoints(it reader.Item) (int, bool) {
	body := it.Summary + "\n" + it.Content
	if !strings.Contains(body, "news.ycombinator.com/item?id=") {
		return 0, false
	}
	m := hnPointsRe.FindStringSubmatch(body)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
}

// words counts a post's words (its body, or its summary when there is none), for reading time.
func words(it reader.Item) int {
	text := it.Content
	if strings.TrimSpace(text) == "" {
		text = it.Summary
	}
	return len(strings.FieldsFunc(text, func(r rune) bool {
		return unicode.IsSpace(r) || r == '#' || r == '*' || r == '>' || r == '-'
	}))
}

// MarkFeedsReadBefore marks read every post published before `before`, in one subscription, one
// folder, or (both empty) everywhere. Later posts keep their marks.
func (s *Service) MarkFeedsReadBefore(sourceID, folder string, before time.Time) error {
	srcs, err := s.subscriptions()
	if err != nil {
		return err
	}
	st := s.feedStore()
	var old []reader.Item
	for _, src := range srcs {
		if sourceID != "" && src.ID != sourceID || folder != "" && src.Folder != folder {
			continue
		}
		items, err := st.Items(src.ID)
		if err != nil {
			return err
		}
		for _, it := range items {
			if it.Published.Before(before) {
				old = append(old, it)
			}
		}
	}
	return st.MarkItems(old, true)
}

func (s *Service) muter() (muter, error) {
	f, err := s.GetReaderFilters()
	return newMuter(f), err
}
