package reader

import (
	"context"
	"errors"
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
			out[i] = refreshOne(ctx, st, f, s, now)
		}()
	}
	wg.Wait()
	return out
}

func refreshOne(ctx context.Context, st *Store, f *Fetcher, s Source, now time.Time) Outcome {
	o := Outcome{Source: s}
	prev, err := st.State(s.ID)
	if err != nil {
		o.Err = err
		return o
	}
	res, err := f.Fetch(ctx, s, prev.Validators)
	if err != nil {
		prev.LastFetch, prev.LastError, prev.ErrorStatus = now, err.Error(), 0
		var se *StatusError
		if errors.As(err, &se) {
			prev.ErrorStatus = se.Code
		}
		_ = st.SetState(s.ID, prev)
		o.Err = err
		return o
	}
	o.NotModified, o.Title, o.SiteURL = res.NotModified, res.Title, res.SiteURL
	if !res.NotModified {
		items := res.Items
		if prev.LastFetch.IsZero() {
			// A feed's first read keeps only its newest posts, not the whole back catalogue.
			items = Newest(items, 0)
		}
		if o.Added, err = st.Merge(s.ID, items); err != nil {
			o.Err = err
			return o
		}
	}
	if err := st.SetState(s.ID, SourceState{Validators: res.Validators, LastFetch: now}); err != nil {
		o.Err = err
	}
	return o
}
