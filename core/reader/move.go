package reader

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"
)

// Move is a subscription that goes to the address its site moved it to (ADR 0153).
type Move struct {
	From, To Source
}

// PrepareMove reads the new address of s and puts its posts on this device under the id that the address gives, with the posts and
// read marks that s has. Nothing is taken from s: the caller changes the subscription and then forgets the old id. An address
// that can't be read is an error and changes nothing. ErrNoSource means that s has not moved.
func PrepareMove(ctx context.Context, st *Store, f *Fetcher, s Source, followed []Source) (Move, error) {
	state, err := st.State(s.ID)
	if err != nil {
		return Move{}, err
	}
	if state.MovedTo == "" {
		return Move{}, fmt.Errorf("%w: it has no new address", ErrNoSource)
	}
	to := s
	to.URL, to.ID = state.MovedTo, SourceID(s.Kind, state.MovedTo)
	move := Move{From: s, To: to}
	state.MovedTo = ""
	if to.ID == s.ID {
		return move, st.SetState(s.ID, state)
	}
	if slices.ContainsFunc(followed, func(x Source) bool { return x.ID == to.ID }) {
		// It is followed at the new address already, so the old one only goes.
		return move, nil
	}
	res, err := f.Fetch(ctx, to, Validators{})
	if err != nil {
		return Move{}, err
	}
	old, err := ItemsOf(st, s.ID)
	if err != nil {
		return Move{}, err
	}
	items, marks := carry(old, res.Items, to.ID, state.FirstFetchCutoff)
	if _, err := st.Merge(to.ID, items); err != nil {
		return Move{}, err
	}
	before, err := st.Read(s.ID)
	if err != nil {
		return Move{}, err
	}
	if err := st.updateRead(to.ID, func(r *ReadState) { *r = ReadState{UpTo: before.UpTo, UpToAt: before.UpToAt} }); err != nil {
		return Move{}, err
	}
	for _, read := range []bool{true, false} {
		if err := st.MarkItems(marks[read], read); err != nil {
			return Move{}, err
		}
	}
	state.Validators = res.Validators
	state.LastError, state.ErrorStatus = "", 0
	return move, st.SetState(to.ID, state)
}

// carry returns the items of the new address with the old ones that it no longer lists, and which are read and unread. An item's
// id comes from its source, so the same post is found by its link, or by its title and time. A fetched post that the device did not
// have comes by the rule of a refresh: not when it is from before cutoff.
func carry(old []ItemView, fetched []Item, id string, cutoff time.Time) ([]Item, map[bool][]Item) {
	marks := map[bool][]Item{}
	used := make([]bool, len(old))
	var out []Item
	for _, it := range fetched {
		match := -1
		for i, v := range old {
			same := it.URL != "" && v.Item.URL == it.URL ||
				it.Title != "" && v.Item.Title == it.Title && v.Item.Published.Equal(it.Published)
			if same && !used[i] {
				match = i
				break
			}
		}
		if match >= 0 {
			used[match] = true
			marks[old[match].Read] = append(marks[old[match].Read], it)
		} else if it.Published.Before(cutoff) {
			continue
		}
		out = append(out, it)
	}
	for i, v := range old {
		if used[i] {
			continue
		}
		it := v.Item
		it.SourceID, it.ID = id, hash(id+"\x00"+cmp.Or(it.URL, it.ID))
		out = append(out, it)
		marks[v.Read] = append(marks[v.Read], it)
	}
	return out, marks
}

// ApplyMoves returns sources with each move made, in the same place. One whose new address is followed already is taken out.
func ApplyMoves(sources []Source, moves []Move) []Source {
	var out []Source
	for _, s := range sources {
		i := slices.IndexFunc(moves, func(m Move) bool { return m.From.ID == s.ID })
		if i < 0 {
			out = append(out, s)
			continue
		}
		to := moves[i].To
		if to.ID != s.ID && (slices.ContainsFunc(sources, func(x Source) bool { return x.ID == to.ID }) ||
			slices.ContainsFunc(out, func(x Source) bool { return x.ID == to.ID })) {
			continue
		}
		// What was changed since the move was prepared stays.
		s.ID, s.URL = to.ID, to.URL
		out = append(out, s)
	}
	return out
}
