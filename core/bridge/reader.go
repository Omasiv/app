package bridge

import (
	"context"
	"encoding/json"
	"time"

	"github.com/Omasiv/app/core/reader"
	"github.com/Omasiv/app/core/repo"
	"github.com/Omasiv/app/core/wire"
)

// readerSourceWire is a subscription with its device state: the unread count and the last fetch.
func readerSourceWire(s reader.Source, st *reader.Store) (wire.ReaderSource, error) {
	unread, err := st.Unread(s.ID)
	if err != nil {
		return wire.ReaderSource{}, err
	}
	state, err := st.State(s.ID)
	if err != nil {
		return wire.ReaderSource{}, err
	}
	out := wire.ReaderSource{
		ID: s.ID, Kind: string(s.Kind), URL: s.URL, Title: s.Title, SiteURL: s.SiteURL, Folder: s.Folder,
		Paused: s.Paused, Readable: s.Readable, Supported: s.Kind == reader.KindFeed,
		Unread: unread, LastError: state.LastError, ErrorStatus: state.ErrorStatus, MovedTo: state.MovedTo,
	}
	if !state.LastFetch.IsZero() {
		out.LastFetch = state.LastFetch.UTC().Format(time.RFC3339)
	}
	return out, nil
}

// ReaderSources lists the subscriptions in readerDir, with their unread counts and last fetches from dataDir. readerDir
// is the Reader's repository (its subscriptions file); dataDir is this device's Reader data.
func ReaderSources(readerDir, dataDir string) *Reply {
	sources, err := reader.LoadSubscriptions(readerDir)
	if err != nil {
		return failureReply(err)
	}
	st := reader.NewStore(dataDir)
	out := []wire.ReaderSource{}
	for _, s := range sources {
		row, err := readerSourceWire(s, st)
		if err != nil {
			return failureReply(err)
		}
		out = append(out, row)
	}
	return &Reply{Value: encode(out)}
}

// ReaderAddFeed subscribes to a feed. A duplicate is "alreadyExists"; an address that is not http or https is "invalid".
func ReaderAddFeed(readerDir, dataDir, address, title, folder string) *Reply {
	s, err := reader.AddFeed(readerDir, address, title, folder)
	if err != nil {
		return failureReply(err)
	}
	row, err := readerSourceWire(s, reader.NewStore(dataDir))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(row)}
}

// ReaderRemoveSource unsubscribes from source id and forgets its items on this device.
func ReaderRemoveSource(readerDir, dataDir, id string) *Reply {
	if err := reader.RemoveSubscription(readerDir, reader.NewStore(dataDir), id); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

// ReaderRefresh fetches sources and returns what each did. idsJSON is a JSON array of source ids; "" or "[]" means every
// subscription that is not paused. A source that fails keeps its items and records its error; one failure never fails
// the refresh. Sources this build does not fetch come back with an error.
func ReaderRefresh(readerDir, dataDir, idsJSON string) *Reply {
	sources, err := reader.LoadSubscriptions(readerDir)
	if err != nil {
		return failureReply(err)
	}
	var ids []string
	if idsJSON != "" {
		if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
			return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
		}
	}
	var chosen []reader.Source
	for _, s := range sources {
		switch {
		case len(ids) > 0 && containsString(ids, s.ID):
			chosen = append(chosen, s)
		case len(ids) == 0 && !s.Paused:
			chosen = append(chosen, s)
		}
	}
	outcomes, err := reader.RefreshSources(context.Background(), reader.NewStore(dataDir), &reader.Fetcher{}, chosen, time.Now())
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ReaderOutcome{}
	for _, o := range outcomes {
		row := wire.ReaderOutcome{
			SourceID: o.Source.ID, Added: o.Added, NotModified: o.NotModified, Title: o.Title, SiteURL: o.SiteURL,
		}
		if o.Err != nil {
			row.Error = o.Err.Error()
		}
		out = append(out, row)
	}
	return &Reply{Value: encode(out)}
}

// ReaderItems lists a source's items on this device, newest first, with their read marks.
func ReaderItems(dataDir, sourceID string) *Reply {
	views, err := reader.ItemsOf(reader.NewStore(dataDir), sourceID)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ReaderItem{}
	for _, v := range views {
		it := v.Item
		row := wire.ReaderItem{
			ID: it.ID, SourceID: it.SourceID, Title: it.Title, URL: it.URL, Author: it.Author,
			Summary: it.Summary, Content: it.Content, Comments: it.Comments, Tags: nonNilStrings(it.Tags),
			Image: it.Image, Read: v.Read,
		}
		if !it.Published.IsZero() {
			row.Published = it.Published.UTC().Format(time.RFC3339)
		}
		out = append(out, row)
	}
	return &Reply{Value: encode(out)}
}

// ReaderSetRead marks the items named by idsJSON (a JSON array of item ids) read or unread.
func ReaderSetRead(dataDir, sourceID, idsJSON string, read bool) *Reply {
	var ids []string
	if err := json.Unmarshal([]byte(idsJSON), &ids); err != nil {
		return failureReply(&repo.Error{Code: repo.CodeInvalid, Err: err})
	}
	if err := reader.SetRead(reader.NewStore(dataDir), sourceID, ids, read); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

// ReaderMarkAllRead marks every item of a source read.
func ReaderMarkAllRead(dataDir, sourceID string) *Reply {
	if err := reader.NewStore(dataDir).MarkAllRead(sourceID, time.Now()); err != nil {
		return failureReply(err)
	}
	return &Reply{}
}

func containsString(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

func nonNilStrings(list []string) []string {
	if list == nil {
		return []string{}
	}
	return list
}

// ReaderDiscover finds the sources an author's input names: a feed address, a web page that names feeds or has one at a
// usual path, a Bluesky handle, or a Standard.site publication. It subscribes to nothing. No feed found is "notFound".
func ReaderDiscover(input string) *Reply {
	found, err := (&reader.Fetcher{}).Discover(context.Background(), input)
	if err != nil {
		return failureReply(err)
	}
	out := []wire.ReaderCandidate{}
	for _, c := range found {
		out = append(out, wire.ReaderCandidate{Kind: string(c.Kind), URL: c.URL, Title: c.Title})
	}
	return &Reply{Value: encode(out)}
}

// ReaderAddSource subscribes to a source of any kind, as discovery names it. kind is "feed", "bluesky" or
// "standard-site"; the address must suit the kind.
func ReaderAddSource(readerDir, dataDir, kind, address, title, folder string) *Reply {
	s, err := reader.AddSource(readerDir, reader.Kind(kind), address, title, folder)
	if err != nil {
		return failureReply(err)
	}
	row, err := readerSourceWire(s, reader.NewStore(dataDir))
	if err != nil {
		return failureReply(err)
	}
	return &Reply{Value: encode(row)}
}
