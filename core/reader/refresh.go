package reader

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"
)

// Outcome is what refreshing one source did.
type Outcome struct {
	Source      Source
	Added       int  // items not stored before
	NotModified bool // the server said nothing changed
	// Title and SiteURL are what the feed calls itself, for a subscription added without a name.
	Title, SiteURL string
	Err            error
}

// Refresh fetches sources, parallel at a time, merges their items into the store and records each
// source's validators or error. One failing source never stops the others; its stored items stay.
func Refresh(
	ctx context.Context,
	st *Store,
	f *Fetcher,
	sources []Source,
	parallel int,
	now time.Time,
) []Outcome {
	if parallel < 1 {
		parallel = 4
	}
	out := make([]Outcome, len(sources))
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for i, s := range sources {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()
			out[i] = refreshOne(ctx, st, f, s, now, FirstPosts, func(v Validators, _ time.Time) (Result, error) {
				return f.Fetch(ctx, s, v)
			})
		}()
	}
	wg.Wait()
	return out
}

// refreshOne keeps what fetch gets, given what the last one left and when that was. The first one keeps the newest posts, as many as
// first says.
func refreshOne(
	ctx context.Context, st *Store, f *Fetcher, s Source, now time.Time, first int,
	fetch func(v Validators, last time.Time) (Result, error),
) Outcome {
	o := Outcome{Source: s}
	prev, err := st.State(s.ID)
	if err != nil {
		o.Err = err
		return o
	}
	res, err := fetch(prev.Validators, prev.LastFetch)
	if err != nil {
		prev.LastError, prev.ErrorStatus = err.Error(), 0
		if prev.FailingSince.IsZero() {
			prev.FailingSince = now
		}
		prev.Failures++
		var se *StatusError
		if errors.As(err, &se) {
			prev.ErrorStatus = se.Code
		}
		o.Err = err
		if serr := st.SetState(s.ID, prev); serr != nil {
			// The fetch failure stays the main error; the failed write is joined to it, so it is not lost.
			o.Err = errors.Join(err, fmt.Errorf("could not record the failure for %s: %w", s.ID, serr))
		}
		return o
	}
	o.NotModified, o.Title, o.SiteURL = res.NotModified, res.Title, res.SiteURL
	if !res.NotModified {
		items := res.Items
		if prev.LastFetch.IsZero() {
			// A feed's first read keeps only its newest posts, not the whole back catalogue.
			items = Newest(items, first)
			for _, item := range items {
				if prev.FirstFetchCutoff.IsZero() || item.Published.Before(prev.FirstFetchCutoff) {
					prev.FirstFetchCutoff = item.Published
				}
			}
		} else if !prev.FirstFetchCutoff.IsZero() {
			kept := items[:0]
			for _, item := range items {
				if !item.Published.Before(prev.FirstFetchCutoff) {
					kept = append(kept, item)
				}
			}
			items = kept
		}
		if o.Added, err = st.Merge(s.ID, items); err != nil {
			o.Err = err
			return o
		}
	}
	prev.Validators, prev.LastFetch, prev.LastError, prev.ErrorStatus = res.Validators, now, "", 0
	prev.FailingSince, prev.Failures, prev.MovedTo = time.Time{}, 0, res.MovedTo
	if res.SiteURL != "" {
		prev.Site = res.SiteURL
	}
	if f.Icons && res.Icon != "" {
		prev.Icon, prev.IconAt = res.Icon, now
	} else if f.Icons && now.Sub(prev.IconAt) >= iconAge {
		if icon := f.icon(ctx, firstNonEmpty(prev.Site, s.SiteURL, resolve(s.URL, "/"))); icon != "" {
			prev.Icon = icon
		}
		prev.IconAt = now
	}
	if err := st.SetState(s.ID, prev); err != nil {
		o.Err = err
	}
	return o
}
