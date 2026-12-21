package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"github.com/Omasiv/app/core/explore"
	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/subscriptions"
	"github.com/Omasiv/app/core/wire"
)

// Tests replace these to avoid the network. The relay is the one in explore.DefaultRelay.
var (
	exploreRelay    = explore.DefaultRelay
	exploreResolver = func() explore.Resolver { return newATProto() }
	exploreHTTP     = func() *http.Client { return nil }
)

// exploreClient caches each list under the Reader's data folder (ADR 0091).
func exploreClient(dataDir string) *explore.Client {
	return &explore.Client{HTTP: exploreHTTP(), Dir: filepath.Join(dataDir, "reader", "explore")}
}

// ExploreSources lists the curated lists. Nothing is fetched.
func ExploreSources() *Reply {
	out := []wire.ExploreSource{}
	for _, s := range explore.Sources() {
		out = append(out, exploreSourceWire(s))
	}
	return &Reply{Value: encode(out)}
}

func exploreSourceWire(s explore.Source) wire.ExploreSource {
	return wire.ExploreSource{ID: s.ID, Title: s.Title, Description: s.Description, Group: s.Group,
		URL: s.URL, License: s.License, BuiltIn: len(s.Feeds) > 0}
}

// ExploreList returns a list's feeds. refresh forces a fetch; otherwise a cached copy within 24 hours is used. A list
// that is not known is "notFound"; a list that cannot be read and has no cached copy fails.
func ExploreList(dataDir, sourceID string, refresh bool) *Reply {
	src, ok := explore.Find(sourceID)
	if !ok {
		return failureReply(&repo.Error{Code: repo.CodeNotFound, Err: errExploreUnknown})
	}
	l, err := exploreClient(dataDir).List(context.Background(), src, refresh)
	if err != nil {
		return failureReply(err)
	}
	out := wire.ExploreList{Source: exploreSourceWire(src), Feeds: []wire.ExploreFeed{},
		FetchedAt: l.FetchedAt.UTC().Format(time.RFC3339), Stale: l.Stale}
	for _, f := range l.Feeds {
		out.Feeds = append(out.Feeds, wire.ExploreFeed{URL: f.URL, Title: f.Title, Folder: f.Folder, Kind: string(reader.KindFeed)})
	}
	return &Reply{Value: encode(out)}
}

// ExploreDirectory returns one page of the Standard.site directory from the relay. cursor "" is the first page.
func ExploreDirectory(cursor string) *Reply {
	d := &explore.Directory{Relay: exploreRelay, Resolver: exploreResolver()}
	pubs, next, err := d.Page(context.Background(), cursor)
	if err != nil {
		return failureReply(err)
	}
	out := wire.ExplorePage{Publications: []wire.ExplorePublication{}, Cursor: next}
	for _, p := range pubs {
		out.Publications = append(out.Publications, wire.ExplorePublication{
			Name: p.Name, Description: p.Description, SiteURL: p.SiteURL, Address: p.Address,
		})
	}
	return &Reply{Value: encode(out)}
}

// ExploreFollow subscribes to the feeds in feedsJSON (a JSON array of {url, title, folder, kind}) in the Reader repository,
// without fetching them. kind is "feed" ("" too) or "standard-site" (ADR 0159); any other kind is "invalid". folder groups them when it is not "". Feeds already followed are skipped; the reply says how many
// were added. An address the Reader rejects is "invalid" and nothing is changed.
func ExploreFollow(dataDir, feedsJSON, folder string) *Reply {
	var in []wire.ExploreFeed
	if err := json.Unmarshal([]byte(feedsJSON), &in); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	feeds := make([]reader.Source, 0, len(in))
	for _, f := range in {
		kind, err := exploreKind(f.Kind)
		if err != nil {
			return failureReply(err)
		}
		s := reader.NewSource(kind, f.URL, f.Title)
		s.Folder = f.Folder
		feeds = append(feeds, s)
	}
	r, err := subscriptions.Open(dataDir, repo.Options{})
	if err != nil {
		return failureReply(err)
	}
	added := 0
	err = subscriptions.Change(context.Background(), r, "Follow feeds from Explore", time.Now(), func(cur []reader.Source) ([]reader.Source, error) {
		next, n, err := explore.Follow(cur, feeds, folder)
		added = n
		return next, err
	})
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(wire.ExploreFollowed{Added: added})}
}

// exploreKind is the kind of source a followed item is. A list holds web feeds and the directory publications.
func exploreKind(kind string) (reader.Kind, error) {
	switch reader.Kind(kind) {
	case "", reader.KindFeed:
		return reader.KindFeed, nil
	case reader.KindStandard:
		return reader.KindStandard, nil
	}
	return "", &repo.Error{Code: repo.CodeInvalid, Err: fmt.Errorf("explore: a list can't follow a %q", kind)}
}

var errExploreUnknown = errors.New("explore: no list has that id")
