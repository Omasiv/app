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

// AddressError is ErrAddress with the address, for a file that has many.
type AddressError struct{ Address string }

func (e *AddressError) Error() string { return ErrAddress.Error() + ": " + e.Address }
func (e *AddressError) Unwrap() error { return ErrAddress }

// ParseSubscriptions reads a subscriptions document. An empty document is no subscriptions.
func ParseSubscriptions(b []byte) ([]Source, error) {
	sources, err := ReadOPML(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if sources == nil {
		sources = []Source{}
	}
	return sources, nil
}

// EncodeSubscriptions writes sources as a subscriptions document.
func EncodeSubscriptions(sources []Source) ([]byte, error) {
	var buf bytes.Buffer
	if err := WriteOPML(&buf, "Subscriptions", sources); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// Subscribe returns sources with a new subscription added, and that subscription. A feed needs an http or https address; a
// Bluesky or Standard.site source needs an address that names an actor (ErrAddress otherwise). A source already in sources is
// ErrDuplicate. sources itself is not changed.
func Subscribe(sources []Source, kind Kind, address, title, folder string) ([]Source, Source, error) {
	address = strings.TrimSpace(address)
	if err := checkAddress(kind, address); err != nil {
		return nil, Source{}, err
	}
	s := NewSource(kind, address, strings.TrimSpace(title))
	s.Folder = strings.TrimSpace(folder)
	if slices.ContainsFunc(sources, func(x Source) bool { return x.ID == s.ID }) {
		return nil, Source{}, ErrDuplicate
	}
	return append(slices.Clone(sources), s), s, nil
}

// Unsubscribe returns sources without the subscriptions ids. An unknown id is ignored.
func Unsubscribe(sources []Source, ids ...string) []Source {
	return slices.DeleteFunc(slices.Clone(sources), func(s Source) bool { return slices.Contains(ids, s.ID) })
}

// SourceChange is what to change in a subscription. A nil field stays as it is.
type SourceChange struct {
	Title, Folder    *string
	Paused, Readable *bool
	Every            *time.Duration
}

// ChangeSources returns sources with c made to each subscription in ids. ErrNoSource when one is not there, and ErrOptions for a
// negative interval, an empty title, or one title for several subscriptions; then nothing is changed. sources itself is not changed.
func ChangeSources(sources []Source, ids []string, c SourceChange) ([]Source, error) {
	if c.Every != nil && *c.Every < 0 {
		return nil, fmt.Errorf("%w: an interval can't be negative", ErrOptions)
	}
	if c.Title != nil && (len(ids) != 1 || strings.TrimSpace(*c.Title) == "") {
		return nil, fmt.Errorf("%w: a title is for one subscription, and can't be empty", ErrOptions)
	}
	out := slices.Clone(sources)
	for _, id := range ids {
		i := slices.IndexFunc(out, func(s Source) bool { return s.ID == id })
		if i < 0 {
			return nil, ErrNoSource
		}
		if c.Title != nil {
			out[i].Title = strings.TrimSpace(*c.Title)
		}
		if c.Folder != nil {
			out[i].Folder = strings.TrimSpace(*c.Folder)
		}
		if c.Paused != nil {
			out[i].Paused = *c.Paused
		}
		if c.Readable != nil {
			out[i].Readable = *c.Readable
		}
		if c.Every != nil {
			out[i].Every = *c.Every
		}
	}
	return out, nil
}

// LoadSubscriptions reads the subscriptions file in dir. A missing file is no subscriptions.
func LoadSubscriptions(dir string) ([]Source, error) {
	data, err := os.ReadFile(filepath.Join(dir, SubscriptionsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return []Source{}, nil
	}
	if err != nil {
		return nil, err
	}
	return ParseSubscriptions(data)
}

// SaveSubscriptions writes the subscriptions file in dir, whole, through a temporary file so a crash never leaves half a file.
func SaveSubscriptions(dir string, sources []Source) error {
	data, err := EncodeSubscriptions(sources)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	path := filepath.Join(dir, SubscriptionsFile)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// AddFeed subscribes to a feed at address, in folder ("" for none), in the file in dir. See Subscribe.
func AddFeed(dir, address, title, folder string) (Source, error) {
	return AddSource(dir, KindFeed, address, title, folder)
}

// AddSource subscribes to a source of any kind, in the file in dir. See Subscribe.
func AddSource(dir string, kind Kind, address, title, folder string) (Source, error) {
	sources, err := LoadSubscriptions(dir)
	if err != nil {
		return Source{}, err
	}
	next, s, err := Subscribe(sources, kind, address, title, folder)
	if err != nil {
		return Source{}, err
	}
	if err := SaveSubscriptions(dir, next); err != nil {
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
	case KindFediverseFollowing:
		if fediverseServer(address) == "" {
			return ErrAddress
		}
	case KindBluesky, KindStandard, KindBlueskyFollowing:
		if actor, _ := atAddress(address); actor == "" {
			return ErrAddress
		}
	default:
		return ErrAddress
	}
	return nil
}

// RemoveSubscription unsubscribes from source id in the file in dir, and forgets its items and state on this device. It is a
// no-op for an unknown id.
func RemoveSubscription(dir string, st *Store, id string) error {
	sources, err := LoadSubscriptions(dir)
	if err != nil {
		return err
	}
	kept := Unsubscribe(sources, id)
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
