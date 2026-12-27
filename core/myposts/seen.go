package myposts

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"
)

const (
	version = 1
	// maxPosts is how many posts the marks are kept of.
	maxPosts = 1000
)

// writeMu serialises every change of the marks on this process, from reading the file to writing it.
var writeMu sync.Mutex

// Store keeps, in one file at Path, how many replies of each post were seen on this device: post keys and numbers only.
type Store struct{ Path string }

type marks struct {
	Version int `json:"version"`
	// Since is when each account was first listed. What its older posts had then counts as seen.
	Since map[string]time.Time `json:"since"`
	// Floor is the time of the newest post whose mark was dropped to make room. Posts up to it start as seen again.
	Floor time.Time       `json:"floor"`
	Posts map[string]mark `json:"posts"`
}

type mark struct {
	Account string    `json:"account"`
	At      time.Time `json:"at"`   // when the post was made
	Seen    int       `json:"seen"` // how many replies were seen
	When    time.Time `json:"when"` // when that was
	// Told is how many replies there were when a notification told of them (ADR 0259).
	Told int `json:"told,omitempty"`
}

func (a Account) key() string { return a.Network + "|" + a.ID }

// Seen is how many replies of a post the user has seen.
type Seen struct {
	Account Account
	Key     string
	At      time.Time
	Replies int
}

func (s Store) read() (marks, error) {
	m := marks{Version: version, Since: map[string]time.Time{}, Posts: map[string]mark{}}
	b, err := os.ReadFile(s.Path)
	if errors.Is(err, fs.ErrNotExist) {
		return m, nil
	}
	if err != nil {
		return m, fmt.Errorf("my posts: %w", err)
	}
	var got marks
	// Marks that can't be read are started again: all that is lost is which replies are new.
	if json.Unmarshal(b, &got) != nil || got.Version != version || got.Since == nil || got.Posts == nil {
		return m, nil
	}
	return got, nil
}

// change reads the marks, applies f, and writes them when f says it changed them.
func (s Store) change(f func(*marks) bool) error {
	writeMu.Lock()
	defer writeMu.Unlock()
	m, err := s.read()
	if err != nil {
		return err
	}
	if !f(&m) {
		return nil
	}
	m.trim()
	b, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("my posts: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.Path), 0o700); err != nil {
		return fmt.Errorf("my posts: %w", err)
	}
	tmp, err := os.CreateTemp(filepath.Dir(s.Path), ".myposts-*")
	if err != nil {
		return fmt.Errorf("my posts: %w", err)
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	_, err = tmp.Write(b)
	if err = errors.Join(err, tmp.Close()); err == nil {
		err = os.Rename(tmp.Name(), s.Path)
	}
	if err != nil {
		return fmt.Errorf("my posts: %w", err)
	}
	return nil
}

// trim drops the marks of the oldest posts over maxPosts.
func (m *marks) trim() {
	if len(m.Posts) <= maxPosts {
		return
	}
	keys := make([]string, 0, len(m.Posts))
	for k := range m.Posts {
		keys = append(keys, k)
	}
	slices.SortFunc(keys, func(a, b string) int { return m.Posts[b].At.Compare(m.Posts[a].At) })
	for _, k := range keys[maxPosts:] {
		if at := m.Posts[k].At; at.After(m.Floor) {
			m.Floor = at
		}
		delete(m.Posts, k)
	}
}

// of is the mark of a post as a page read at read shows it, and whether that changed the marks.
func (m *marks) of(a Account, p Post, read, now time.Time) (k mark, changed bool) {
	since, ok := m.Since[a.key()]
	if !ok {
		since, changed = now, true
		m.Since[a.key()] = now
	}
	k, ok = m.Posts[p.Key]
	switch {
	case !ok && (!p.At.After(since) || !p.At.After(m.Floor)):
		k, changed = mark{Account: a.key(), At: p.At, Seen: p.Replies, When: read}, true
		m.Posts[p.Key] = k
	case p.Replies < max(k.Seen, k.Told) && read.After(k.When): // a reply was deleted
		k.Seen, k.Told, k.When, changed = min(k.Seen, p.Replies), min(k.Told, p.Replies), read, true
		m.Posts[p.Key] = k
	}
	return k, changed
}

// List is Make with the replies that were not seen. The posts an account had when it was first listed start as seen. The list is
// also right with an error: then the marks could not be kept.
func (s Store) List(pages []Page, links []Link, f Filter, now time.Time) (List, error) {
	var out List
	made := false
	err := s.change(func(m *marks) bool {
		changed := false
		out, made = Make(pages, links, f, func(a Account, p Post, read time.Time) int {
			k, isNew := m.of(a, p, read, now)
			changed = changed || isNew
			return max(0, p.Replies-k.Seen)
		}), true
		return changed
	})
	if !made {
		out = Make(pages, links, f, func(Account, Post, time.Time) int { return 0 })
	}
	return out, err
}

// See marks replies as seen.
func (s Store) See(seen []Seen, now time.Time) error {
	return s.change(func(m *marks) bool {
		for _, v := range seen {
			m.Posts[v.Key] = mark{Account: v.Account.key(), At: v.At, Seen: v.Replies, When: now}
		}
		return len(seen) > 0
	})
}

// Forget drops what is kept of an account that was removed.
func (s Store) Forget(a Account) error {
	return s.change(func(m *marks) bool {
		_, had := m.Since[a.key()]
		delete(m.Since, a.key())
		for k, v := range m.Posts {
			if v.Account == a.key() {
				delete(m.Posts, k)
				had = true
			}
		}
		return had
	})
}
