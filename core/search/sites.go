package search

import (
	"context"
	"slices"
	"sync"

	"github.com/Omasiv/app/core/content"
)

// Site is one site to search. Open gives its snapshot, one that does not fetch.
type Site struct {
	ID   string
	Open func() (content.Snapshot, error)
}

// SiteHit is a hit and its site.
type SiteHit struct {
	SiteID string
	Hit
}

// SiteCoverage says that a site was not searched whole. Err is set when it could not be searched at all.
type SiteCoverage struct {
	SiteID string
	Coverage
	Err error
}

// SitesPage is the hits over all the sites, best first.
type SitesPage struct {
	Hits []SiteHit
	// Partial lists only the sites that were not searched whole, in the order given.
	Partial []SiteCoverage
	More    bool
}

// searchers is how many sites are searched at a time.
const searchers = 4

// Sites searches each site, and ranks all their hits together: by score, then in the order the sites are given. A site
// that fails is named in Partial, and the others are still searched.
func Sites(ctx context.Context, sites []Site, q Query) (SitesPage, error) {
	if err := q.check(); err != nil {
		return SitesPage{}, err
	}
	pages, errs := make([]Page, len(sites)), make([]error, len(sites))
	var wg sync.WaitGroup
	slots := make(chan struct{}, searchers)
	for i, s := range sites {
		wg.Add(1)
		go func() {
			defer wg.Done()
			slots <- struct{}{}
			defer func() { <-slots }()
			snap, err := s.Open()
			if err == nil {
				pages[i], err = Run(ctx, snap, q)
			}
			errs[i] = err
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return SitesPage{}, err
	}
	out := SitesPage{Hits: []SiteHit{}, Partial: []SiteCoverage{}}
	for i, s := range sites {
		if errs[i] != nil {
			out.Partial = append(out.Partial, SiteCoverage{SiteID: s.ID, Err: errs[i]})
			continue
		}
		if !pages[i].Coverage.Complete {
			out.Partial = append(out.Partial, SiteCoverage{SiteID: s.ID, Coverage: pages[i].Coverage})
		}
		out.More = out.More || pages[i].More
		for _, h := range pages[i].Hits {
			out.Hits = append(out.Hits, SiteHit{SiteID: s.ID, Hit: h})
		}
	}
	slices.SortStableFunc(out.Hits, func(a, b SiteHit) int { return b.Score - a.Score })
	if limit := q.limit(); len(out.Hits) > limit {
		out.Hits, out.More = out.Hits[:limit], true
	}
	return out, nil
}

// limit is the most hits the query returns.
func (q Query) limit() int {
	if q.Limit <= 0 {
		return DefaultLimit
	}
	return min(q.Limit, MaxLimit)
}
