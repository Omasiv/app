package myposts

import "time"

// Untold is a row with replies that were neither seen nor told of. Posts are those of its posts that have some.
type Untold struct {
	Row   Row
	Posts []Fresh
}

// Fresh is how many replies of a post are to be told of.
type Fresh struct {
	Key string
	New int
}

// Told is a post whose replies were told of. Replies is how many the page read at Read counted, and Own how many of the new ones
// are the user's.
type Told struct {
	Account      Account
	Key          string
	At, Read     time.Time
	Replies, Own int
}

// Untold is what a notification has to tell of, newest first (ADR 0259). The posts that an account had when it was first read have
// nothing. With an error there is nothing to tell either: what can't be kept would be told of each time.
func (s Store) Untold(pages []Page, links []Link, now time.Time) ([]Untold, error) {
	// A row is wanted also when an older post of a busy account could be missing between.
	all := make([]Page, len(pages))
	for i, p := range pages {
		p.More = false
		all[i] = p
	}
	var out []Untold
	err := s.change(func(m *marks) bool {
		changed := false
		fresh := map[string]int{}
		list := Make(all, links, Filter{}, func(a Account, p Post, read time.Time) int {
			k, isNew := m.of(a, p, read, now)
			changed = changed || isNew
			fresh[p.Key] = max(0, p.Replies-max(k.Seen, k.Told))
			return fresh[p.Key]
		})
		for _, r := range list.Rows {
			if r.New == 0 {
				continue
			}
			u := Untold{Row: r}
			for _, key := range r.Posts {
				if fresh[key] > 0 {
					u.Posts = append(u.Posts, Fresh{Key: key, New: fresh[key]})
				}
			}
			out = append(out, u)
		}
		return changed
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// Tell keeps that replies were told of. The user's own count as seen.
func (s Store) Tell(told []Told) error {
	return s.change(func(m *marks) bool {
		for _, t := range told {
			k, ok := m.Posts[t.Key]
			if !ok {
				k = mark{Account: t.Account.key(), At: t.At}
			}
			// What the user saw since the page was read has these replies in it.
			if !k.When.After(t.Read) {
				k.Seen, k.When = max(k.Seen, min(k.Seen+t.Own, t.Replies)), t.Read
			}
			k.Told = max(k.Told, t.Replies)
			m.Posts[t.Key] = k
		}
		return len(told) > 0
	})
}
