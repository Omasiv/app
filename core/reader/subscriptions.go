package reader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// SubscriptionsFile is the OPML file of subscriptions, in the Reader's repository (ADR 0066). The shell keeps that
// repository in git; this package reads and writes the file.
const SubscriptionsFile = "subscriptions.opml"

// ErrDuplicate is an address that is already subscribed to.
var ErrDuplicate = errors.New("reader: already subscribed")

// ErrAddress is an address that is not a web address this build can fetch.
var ErrAddress = errors.New("reader: the address must be http or https")

// LoadSubscriptions reads the subscriptions in dir. A missing file is no subscriptions.
func LoadSubscriptions(dir string) ([]Source, error) {
	data, err := os.ReadFile(filepath.Join(dir, SubscriptionsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return []Source{}, nil
	}
	if err != nil {
		return nil, err
	}
	sources, err := ReadOPML(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	if sources == nil {
		sources = []Source{}
	}
	return sources, nil
}

// SaveSubscriptions writes the subscriptions in dir, whole, through a temporary file so a crash never leaves half a file.
func SaveSubscriptions(dir string, sources []Source) error {
	var buf bytes.Buffer
	if err := WriteOPML(&buf, "Subscriptions", sources); err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, SubscriptionsFile)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, buf.Bytes(), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// AddFeed subscribes to a feed at address, in folder ("" for none). It is ErrDuplicate when the address is already in
// dir, and ErrAddress unless the address is http or https.
func AddFeed(dir, address, title, folder string) (Source, error) {
	return AddSource(dir, KindFeed, address, title, folder)
}

// AddSource subscribes to a source of any kind. A feed needs an http or https address; a Bluesky or Standard.site source
// needs an at:// address or handle that names an actor (ErrAddress otherwise). A source already in dir is ErrDuplicate.
func AddSource(dir string, kind Kind, address, title, folder string) (Source, error) {
	address = strings.TrimSpace(address)
	if err := checkAddress(kind, address); err != nil {
		return Source{}, err
	}
	sources, err := LoadSubscriptions(dir)
	if err != nil {
		return Source{}, err
	}
	s := NewSource(kind, address, strings.TrimSpace(title))
	s.Folder = strings.TrimSpace(folder)
	if slices.ContainsFunc(sources, func(x Source) bool { return x.ID == s.ID }) {
		return Source{}, ErrDuplicate
	}
	if err := SaveSubscriptions(dir, append(sources, s)); err != nil {
		return Source{}, err
	}
	return s, nil
}

// checkAddress is the address rule for a kind of source.
func checkAddress(kind Kind, address string) error {
	switch kind {
	case KindFeed:
		u, err := url.Parse(address)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
			return ErrAddress
		}
	case KindBluesky, KindStandard:
		if actor, _ := atAddress(address); actor == "" {
			return ErrAddress
		}
	default:
		return ErrAddress
	}
	return nil
}

// RemoveSubscription unsubscribes from source id: it leaves the subscriptions file and its items and state are forgotten
// on this device. It is a no-op for an unknown id.
func RemoveSubscription(dir string, st *Store, id string) error {
	sources, err := LoadSubscriptions(dir)
	if err != nil {
		return err
	}
	kept := slices.DeleteFunc(slices.Clone(sources), func(s Source) bool { return s.ID == id })
	if len(kept) != len(sources) {
		if err := SaveSubscriptions(dir, kept); err != nil {
			return err
		}
	}
	return st.Forget(id)
}

// ItemView is an item with its read mark.
type ItemView struct {
	Item Item
	Read bool
}

// ItemsOf lists a source's stored items, newest first, each with its read mark.
func ItemsOf(st *Store, sourceID string) ([]ItemView, error) {
	items, err := st.Items(sourceID)
	if err != nil {
		return nil, err
	}
	rs, err := st.Read(sourceID)
	if err != nil {
		return nil, err
	}
	out := make([]ItemView, 0, len(items))
	for _, it := range items {
		out = append(out, ItemView{Item: it, Read: rs.IsRead(it)})
	}
	return out, nil
}

// SetRead marks the items with the given ids read or unread. Ids that the source does not hold are ignored.
func SetRead(st *Store, sourceID string, ids []string, read bool) error {
	items, err := st.Items(sourceID)
	if err != nil {
		return err
	}
	var picked []Item
	for _, it := range items {
		if slices.Contains(ids, it.ID) {
			picked = append(picked, it)
		}
	}
	if len(picked) == 0 {
		return nil
	}
	return st.MarkItems(picked, read)
}

// RefreshSources fetches the given sources into st and returns what each fetch did. The shell chooses the sources: a
// paused source is fetched only when it is named.
func RefreshSources(ctx context.Context, st *Store, f *Fetcher, sources []Source, now time.Time) ([]Outcome, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("reader: refresh: %w", err)
	}
	return Refresh(ctx, st, f, sources, 4, now), nil
}
