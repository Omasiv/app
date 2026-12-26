package links

import (
	"sort"
	"strings"
	"time"
	"unicode"

	"github.com/Omasiv/app/core/content"
	"github.com/Omasiv/app/core/schema"
)

// Problem is a link that needs a look, with the likeliest fix (ADR 0231).
type Problem struct {
	Link
	// Fix is the address that likely repairs it, and FixTitle what is there: "" when nothing is close.
	Fix      string
	FixTitle string
	// Fixed says the entry's draft no longer has this link, so publishing the draft repairs it.
	Fixed bool
}

// Problems lists the links that need a look, in entry order: internal ones that do not resolve, and external ones that
// are gone, have moved or do not answer, from the results given. An ignored link is listed, marked ignored. snap is the
// snapshot that was scanned; its drafts say what is fixed already.
func (x *Index) Problems(snap content.Snapshot, sch schema.Schema, results map[string]Result, ignored map[string]bool, now time.Time) []Problem {
	var paths []string
	for p := range x.outgoing {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	out := []Problem{}
	for _, p := range paths {
		all := Apply(x.outgoing[p], results, ignored, now)
		fixed := fixedLinks(snap, sch, p, all)
		for i, l := range all {
			switch l.Status {
			case "broken", "anchor", "moved", "unreachable":
			default:
				continue
			}
			pr := Problem{Link: l, Fixed: fixed[i]}
			if l.Status == "moved" {
				pr.Fix, pr.FixTitle = l.To, l.To
			} else if l.Kind == "internal" {
				pr.Fix, pr.FixTitle = x.suggest(l)
			}
			out = append(out, pr)
		}
	}
	return out
}

// fixedLinks says which of the published links of entry p its draft no longer has.
func fixedLinks(snap content.Snapshot, sch schema.Schema, p string, published []Link) map[int]bool {
	out := map[int]bool{}
	if !snap.Touched(p) {
		return out
	}
	c, err := content.CollectionOf(sch.Collections, p)
	if err != nil {
		return out
	}
	e, err := content.Open(snap, c, p)
	if err != nil || e.Source != "draft" && e.Pending == "" {
		return out
	}
	type place struct {
		url       string
		line, col int
	}
	left := map[string]int{}
	at := map[place]bool{}
	if e.Pending == "" {
		for _, l := range extractLinks(e.Body) {
			left[l.URL]++
			at[place{l.URL, l.Line, l.Col}] = true
		}
	}
	// A link that is where it was is still there. The others of its address are fixed as far as there are fewer now.
	for _, l := range published {
		if at[place{l.URL, l.BodyLine, l.Col}] {
			left[l.URL]--
		}
	}
	for i, l := range published {
		if at[place{l.URL, l.BodyLine, l.Col}] {
			continue
		}
		if left[l.URL] > 0 {
			left[l.URL]--
			continue
		}
		out[i] = true
	}
	return out
}

// suggest is where a broken internal link most likely meant to go: for a missing heading the nearest one of the page,
// else the entry whose name shares most words with the address.
func (x *Index) suggest(l Link) (address, title string) {
	base, frag, _ := strings.Cut(l.URL, "#")
	if l.Status == "anchor" {
		target := x.scanned[l.Ref.Path]
		if l.Target != nil {
			target = x.scanned[l.Target.Path]
		}
		if target == nil {
			return "", ""
		}
		best, score := "", 0.34
		for _, h := range headingList(target.body) {
			if s := overlap(words(frag), words(h)); s > score {
				best, score = h, s
			}
		}
		if best == "" {
			return "", ""
		}
		return base + "#" + best, "#" + best
	}
	addr, _ := normalizeAddress(base)
	segments := strings.Split(strings.Trim(addr, "/"), "/")
	want := words(strings.TrimSuffix(segments[len(segments)-1], ".md"))
	var paths []string
	for p := range x.scanned {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	var best *scanEntry
	score := 0.49
	for _, p := range paths {
		e := x.scanned[p]
		if p == l.Ref.Path || len(e.addresses) == 0 {
			continue
		}
		if s := overlap(want, words(content.Slug(p))); s > score {
			best, score = e, s
		}
	}
	if best == nil {
		return "", ""
	}
	address = best.addresses[0]
	if frag != "" && best.hasAnchor(frag) {
		address += "#" + frag
	}
	return address, best.title
}

func words(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// overlap is the share of the two names' words that are nearly the same: 1 for the same words, 0 for none.
func overlap(a, b []string) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	used := make([]bool, len(b))
	shared := 0
	for _, w := range a {
		for i, v := range b {
			if !used[i] && nearly(w, v) {
				used[i] = true
				shared++
				break
			}
		}
	}
	return float64(shared) / float64(len(a)+len(b)-shared)
}

// nearly reports whether two words are the same but for one letter added, left out or changed, or two swapped. A short
// word must be the same.
func nearly(a, b string) bool {
	if a == b {
		return true
	}
	x, y := []rune(a), []rune(b)
	if len(x) > len(y) {
		x, y = y, x
	}
	if len(x) < 4 || len(y)-len(x) > 1 {
		return false
	}
	i := 0
	for i < len(x) && x[i] == y[i] {
		i++
	}
	if len(x) < len(y) {
		return string(x[i:]) == string(y[i+1:])
	}
	return string(x[i+1:]) == string(y[i+1:]) ||
		i+1 < len(x) && x[i] == y[i+1] && x[i+1] == y[i] && string(x[i+2:]) == string(y[i+2:])
}
