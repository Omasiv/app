package site

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/go-git/go-git/v6/plumbing"
)

// Trailer names are part of the on-disk format (ADR 0008): changing them needs a migration.
const (
	trailerBase    = "Draft-Base"
	trailerTouched = "Draft-Touched"
)

// draftMeta is what a draft's tip records about the draft: the publish commit it started from,
// and the paths it changes. Publish reads these instead of walking history.
type draftMeta struct {
	Base    plumbing.Hash
	Touched []string // sorted, unique, slash-separated
}

// formatDraftMessage is the message of a draft commit: a subject, then the two trailers.
func formatDraftMessage(subject string, m draftMeta) string {
	var b strings.Builder
	b.WriteString(subject)
	b.WriteString("\n\n")
	fmt.Fprintf(&b, "%s: %s\n", trailerBase, m.Base)
	for _, p := range m.Touched {
		fmt.Fprintf(&b, "%s: %s\n", trailerTouched, p)
	}
	return b.String()
}

// parseDraftMessage reads the trailers of a draft commit message. A message without a valid
// Draft-Base is not a draft commit.
func parseDraftMessage(msg string) (draftMeta, error) {
	var m draftMeta
	seen := map[string]bool{}
	for _, line := range strings.Split(msg, "\n") {
		key, val, ok := strings.Cut(line, ": ")
		if !ok {
			continue
		}
		switch key {
		case trailerBase:
			if !plumbing.IsHash(val) {
				return m, fmt.Errorf("site: %s is not a commit hash: %q", trailerBase, val)
			}
			m.Base = plumbing.NewHash(val)
		case trailerTouched:
			if val == "" {
				return m, errors.New("site: empty " + trailerTouched)
			}
			if !seen[val] {
				seen[val] = true
				m.Touched = append(m.Touched, val)
			}
		}
	}
	if m.Base.IsZero() {
		return m, errors.New("site: draft commit has no " + trailerBase + " trailer")
	}
	sort.Strings(m.Touched)
	return m, nil
}
