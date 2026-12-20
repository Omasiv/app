package reader

import (
	"errors"
	"slices"
	"time"
)

// ErrNoSource is a subscription id that is not in the subscriptions file.
var ErrNoSource = errors.New("reader: no such subscription")

// ErrOptions is a subscription option this build refuses, such as a negative interval.
var ErrOptions = errors.New("reader: invalid subscription options")

// Due reports whether refreshing everything should fetch src now (ADR 0068). A paused source is never due. A source with no
// interval is due at every refresh, and one that has never been fetched is due at once. Otherwise it is due once its
// interval has passed since its last successful fetch. A failed fetch does not move that time, so a failing source is
// tried again on the next refresh after its interval.
func Due(src Source, st SourceState, now time.Time) bool {
	if src.Paused {
		return false
	}
	return src.Every <= 0 || st.LastFetch.IsZero() || !now.Before(st.LastFetch.Add(src.Every))
}

// Schedule is what a refresh of everything would do now: the sources due, and when the next one will be, when none is due.
type Schedule struct {
	// Due are the ids of the sources due now, in subscription order.
	Due []string
	// Next is when the first source that is not paused and not yet due becomes due; the zero time when there is none.
	Next time.Time
}

// ScheduleOf works out the schedule of sources at now, reading each source's fetch state from st. One that needs an
// account is not in it.
func ScheduleOf(sources []Source, st *Store, now time.Time) (Schedule, error) {
	out := Schedule{Due: []string{}}
	for _, s := range sources {
		if s.Paused || s.Kind.NeedsAccount() {
			continue
		}
		state, err := st.State(s.ID)
		if err != nil {
			return Schedule{}, err
		}
		if Due(s, state, now) {
			out.Due = append(out.Due, s.ID)
			continue
		}
		next := state.LastFetch.Add(s.Every)
		if out.Next.IsZero() || next.Before(out.Next) {
			out.Next = next
		}
	}
	return out, nil
}

// DueSources is the sources due now, in subscription order.
func DueSources(sources []Source, st *Store, now time.Time) ([]Source, error) {
	sched, err := ScheduleOf(sources, st, now)
	if err != nil {
		return nil, err
	}
	return slices.DeleteFunc(slices.Clone(sources), func(s Source) bool {
		return !slices.Contains(sched.Due, s.ID)
	}), nil
}

// SetOptions changes the options of subscription id in the file in dir: whether it is paused, how often it is fetched when
// refreshing everything (0 for every refresh), and whether its posts are read in full. Its address, title and folder are
// unchanged.
func SetOptions(dir, id string, o Options) error {
	sources, err := LoadSubscriptions(dir)
	if err != nil {
		return err
	}
	next, err := ChangeSources(sources, []string{id}, SourceChange{Paused: &o.Paused, Readable: &o.Readable, Every: &o.Every})
	if err != nil {
		return err
	}
	return SaveSubscriptions(dir, next)
}
