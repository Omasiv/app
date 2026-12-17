package site

import (
	"errors"
	"fmt"
	"testing"

	"github.com/Omasiv/app/core/repo"
)

// Each code string is part of the bridge contract (ADR 0010): a change to one breaks the shells.
func TestCodeOf(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"conflict", &Conflict{Draft: "posts/a"}, CodeConflict},
		{"wrapped conflict", fmt.Errorf("publish: %w", &Conflict{}), CodeConflict},
		{"sync conflict", &SyncConflict{}, CodeSyncConflict},
		{"no draft", ErrNoDraft, CodeNoDraft},
		{"no publish branch", ErrNoPublishBranch, CodeNoPublishBranch},
		{"repo stale", &repo.Error{Code: repo.CodeStale}, "stale"},
		{"repo auth", &repo.Error{Code: repo.CodeAuth}, "auth"},
		{"plain error", errors.New("boom"), CodeUnknown},
	}
	for _, tc := range cases {
		if got := CodeOf(tc.err); got != tc.want {
			t.Errorf("%s: CodeOf = %q, want %q", tc.name, got, tc.want)
		}
	}
}
