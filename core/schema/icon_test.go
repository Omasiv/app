package schema

import "testing"

func TestSidebarIconIsTheNamedOneOrAGuess(t *testing.T) {
	for _, tc := range []struct {
		c    Collection
		want string
	}{
		{Collection{Name: "posts", Icon: "book"}, "book"},
		{Collection{Name: "posts", Icon: "rocket"}, "pen"}, // not one of Icons: guessed
		{Collection{Name: "projects"}, "folder"},
		{Collection{Name: "x", Label: "Short Stories"}, "pen"},
		{Collection{Name: "talks"}, "calendar"},
		{Collection{Name: "things", Fields: []Field{{Name: "when", Type: Date}}}, "pen"},
		{Collection{Name: "things", Fields: []Field{{Name: "cover", Type: Image}}}, "media"},
		{Collection{Name: "things", Fields: []Field{{Name: "URL", Type: String}}}, "link"},
		{Collection{Name: "things"}, "doc"},
	} {
		if got := tc.c.SidebarIcon(); got != tc.want {
			t.Errorf("%s/%s/%s: icon %q, want %q", tc.c.Name, tc.c.Label, tc.c.Icon, got, tc.want)
		}
	}
}
