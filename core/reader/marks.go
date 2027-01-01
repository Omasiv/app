package reader

import (
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"time"
)

// maxMarks is how many marks a source keeps, the newest ones: twice its posts, as two devices can hold different ones.
const maxMarks = 2 * maxItems

// ReadState is a source's read marks (ADR 0042, 0286). A post with a mark is as the mark says. Any other is read when it
// was published at or before UpTo.
type ReadState struct {
	UpTo time.Time `json:"upTo,omitzero"`
	// UpToAt is when everything was marked read, in milliseconds. It settles every mark made until then.
	UpToAt int64           `json:"upToAt,omitempty"`
	Marks  map[string]Mark `json:"marks,omitempty"`
}

// Mark is what the user made of one post, and when, in milliseconds.
type Mark struct {
	Read bool  `json:"read"`
	At   int64 `json:"at"`
}

// UnmarshalJSON also reads the marks that builds before ADR 0286 kept: lists of ids without times.
func (r *ReadState) UnmarshalJSON(b []byte) error {
	type plain ReadState
	var in struct {
		plain
		Read   []string `json:"read"`
		Unread []string `json:"unread"`
	}
	if err := json.Unmarshal(b, &in); err != nil {
		return err
	}
	*r = ReadState(in.plain)
	if r.UpToAt == 0 && !r.UpTo.IsZero() {
		r.UpToAt = r.UpTo.UnixMilli()
	}
	for _, list := range []struct {
		ids  []string
		read bool
	}{{in.Unread, false}, {in.Read, true}} {
		for _, id := range list.ids {
			r.set(id, list.read, 0)
		}
	}
	return nil
}

// IsRead reports whether an item is read.
func (r ReadState) IsRead(it Item) bool {
	if m, ok := r.Marks[it.ID]; ok {
		return m.Read
	}
	return !r.UpTo.IsZero() && !it.Published.After(r.UpTo)
}

// set marks a post. The time is later than that of every mark it replaces, also when another device's clock is ahead.
func (r *ReadState) set(id string, read bool, at int64) {
	if r.Marks == nil {
		r.Marks = map[string]Mark{}
	}
	r.Marks[id] = Mark{Read: read, At: max(at, r.UpToAt+1, r.Marks[id].At+1)}
}

// tidy drops the marks that a later "mark all read" settled, and the oldest when there are too many.
func (r *ReadState) tidy() {
	r.UpTo = r.UpTo.UTC()
	maps.DeleteFunc(r.Marks, func(_ string, m Mark) bool { return m.At <= r.UpToAt })
	if len(r.Marks) <= maxMarks {
		return
	}
	ids := slices.SortedFunc(maps.Keys(r.Marks), func(a, b string) int {
		return cmp.Or(cmp.Compare(r.Marks[b].At, r.Marks[a].At), cmp.Compare(a, b))
	})
	for _, id := range ids[maxMarks:] {
		delete(r.Marks, id)
	}
}

func (r ReadState) equal(o ReadState) bool {
	return r.UpTo.Equal(o.UpTo) && r.UpToAt == o.UpToAt && maps.Equal(r.Marks, o.Marks)
}

// MergeReadStates is the marks of two devices as one: for each post the newest, and read when they are as old. The order of the two
// makes no difference.
func MergeReadStates(a, b ReadState) ReadState {
	out := ReadState{UpTo: a.UpTo, UpToAt: max(a.UpToAt, b.UpToAt), Marks: map[string]Mark{}}
	if b.UpTo.After(a.UpTo) {
		out.UpTo = b.UpTo
	}
	maps.Copy(out.Marks, a.Marks)
	for id, m := range b.Marks {
		if have, ok := out.Marks[id]; !ok || m.At > have.At || m.At == have.At && m.Read {
			out.Marks[id] = m
		}
	}
	out.tidy()
	return out
}

// MergeMarks puts the marks of other devices, by source, into this one's. It returns whether that changed any here, and
// those that the others do not have as they are now.
func (s *Store) MergeMarks(theirs map[string]ReadState) (changed bool, send map[string]ReadState, err error) {
	storeMu.Lock()
	defer storeMu.Unlock()
	all := map[string]ReadState{}
	if err := readJSON(s.readPath(), &all); err != nil {
		return false, nil, err
	}
	for id, their := range theirs {
		merged := MergeReadStates(all[id], their)
		if !merged.equal(all[id]) {
			all[id], changed = merged, true
		}
	}
	send = map[string]ReadState{}
	for id, mine := range all {
		mine.tidy()
		if their, ok := theirs[id]; !mine.equal(ReadState{}) && (!ok || !mine.equal(their)) {
			send[id] = mine
		}
	}
	if changed {
		err = writeJSON(s.readPath(), all)
	}
	return changed, send, err
}

// MarkItems marks items read or unread, one write per source however many items it has.
func (s *Store) MarkItems(items []Item, read bool) error {
	bySource := map[string][]Item{}
	var order []string
	for _, it := range items {
		if _, ok := bySource[it.SourceID]; !ok {
			order = append(order, it.SourceID)
		}
		bySource[it.SourceID] = append(bySource[it.SourceID], it)
	}
	now := time.Now().UnixMilli()
	for _, id := range order {
		err := s.updateRead(id, func(r *ReadState) {
			for _, it := range bySource[id] {
				if r.IsRead(it) != read {
					r.set(it.ID, read, now)
				}
			}
			r.tidy()
		})
		if err != nil {
			return err
		}
	}
	return nil
}

// MarkAllRead reads everything published up to now or to the newest stored item, whichever is later,
// and clears the exceptions, so the state stays small.
func (s *Store) MarkAllRead(sourceID string, now time.Time) error {
	return s.MarkSourcesRead([]string{sourceID}, now)
}

// MarkSourcesRead is MarkAllRead for several sources, in one write: all of them are marked, or none.
func (s *Store) MarkSourcesRead(sourceIDs []string, now time.Time) error {
	if len(sourceIDs) == 0 {
		return nil
	}
	storeMu.Lock()
	defer storeMu.Unlock()
	all := map[string]ReadState{}
	if err := readJSON(s.readPath(), &all); err != nil {
		return err
	}
	for _, id := range sourceIDs {
		items, err := s.items(id)
		if err != nil {
			return err
		}
		old := all[id]
		state := ReadState{UpTo: now, UpToAt: max(now.UnixMilli(), old.UpToAt)}
		if old.UpTo.After(state.UpTo) {
			state.UpTo = old.UpTo
		}
		for _, it := range items {
			if it.Published.After(state.UpTo) {
				state.UpTo = it.Published
			}
		}
		// A device whose clock is ahead can have made a later mark.
		for _, m := range old.Marks {
			state.UpToAt = max(state.UpToAt, m.At)
		}
		state.tidy()
		all[id] = state
	}
	return writeJSON(s.readPath(), all)
}
