package api

import (
	"reflect"
	"strings"
	"testing"
)

func TestExtractLinks(t *testing.T) {
	body := strings.Join([]string{
		`Intro [a](/posts/x/ "t") and [b](rel/y.md#sec).`,          // 1
		`<a href="https://e.test/z">z</a> and <https://auto.test>`, // 2
		`See https://bare.test/p. Then (https://paren.test/q).`,    // 3
		`[ref]: /defs/d/`, // 4
		`![img](/i.png) and <img src="https://img.test/a.png">`, // 5
		"```",                  // 6
		`[fenced](/in/fence/)`, // 7
		"```",                  // 8
		"~~~",                  // 9
		`[tilde](/in/tilde/)`,  // 10
		"~~~",                  // 11
		"Inline `[code](/in/code/)` and <!-- [c](/in/comment/) --> done",        // 12
		`[m](mailto:a@b.c) and [wiki](https://en.wikipedia.org/wiki/Go_(game))`, // 13
		`é [after](/utf8/) text`, // 14
	}, "\n")
	type want struct {
		url, text string
		line      int
	}
	wants := []want{
		{"/posts/x/", "a", 1},
		{"rel/y.md#sec", "b", 1},
		{"https://e.test/z", "", 2},
		{"https://auto.test", "", 2},
		{"https://bare.test/p", "", 3},
		{"https://paren.test/q", "", 3},
		{"/defs/d/", "", 4},
		{"mailto:a@b.c", "m", 13},
		{"https://en.wikipedia.org/wiki/Go_(game)", "wiki", 13},
		{"/utf8/", "after", 14},
	}
	got := extractLinks(body)
	if len(got) != len(wants) {
		t.Fatalf("got %d links, want %d: %+v", len(got), len(wants), got)
	}
	lines := strings.Split(body, "\n")
	for i, w := range wants {
		g := got[i]
		if g.URL != w.url || g.Text != w.text || g.Line != w.line {
			t.Errorf("link %d = %+v, want %+v", i, g, w)
			continue
		}
		if line := lines[g.Line-1]; g.Col < 0 || !strings.HasPrefix(line[g.Col:], g.URL) {
			t.Errorf("link %d: Col %d does not point at %q in %q", i, g.Col, g.URL, line)
		}
	}
	if !skipScheme("mailto:a@b.c") || skipScheme("/x") {
		t.Error("skipScheme")
	}
}

func TestExtractLinksCutsLongText(t *testing.T) {
	got := extractLinks("[" + strings.Repeat("é", 100) + "](/x/)")
	if len(got) != 1 || len([]rune(got[0].Text)) != 80 {
		t.Fatalf("%+v", got)
	}
}

func TestHeadingAnchors(t *testing.T) {
	body := strings.Join([]string{
		"# Setup",
		"## Hello, World!",
		"## Setup",
		"### With {#custom-id}",
		`<h2 id="raw">Raw</h2>`,
		"```",
		"# Not a heading",
		"```",
		"## The `code` flag",
	}, "\n")
	got := headingAnchors(body)
	want := map[string]bool{
		"setup":         true,
		"hello-world":   true,
		"setup-1":       true,
		"custom-id":     true,
		"raw":           true,
		"the-code-flag": true,
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func TestBodyStartLine(t *testing.T) {
	for name, c := range map[string]struct {
		file, body string
		want       int
	}{
		"front matter": {"---\na: 1\n---\nBody\n", "Body\n", 4},
		"none":         {"Body\n", "Body\n", 1},
		"crlf":         {"---\r\na: 1\r\n---\r\nBody\r\n", "Body\r\n", 4},
		"empty body":   {"---\na: 1\n---\n", "", 1},
	} {
		if got := bodyStartLine([]byte(c.file), []byte(c.body)); got != c.want {
			t.Errorf("%s: %d, want %d", name, got, c.want)
		}
	}
}

func TestIsExternal(t *testing.T) {
	for u, want := range map[string]bool{
		"https://x": true, "http://x": true, "//x/y": true,
		"/x": false, "x/y": false, "#a": false, "mailto:a@b.c": false,
	} {
		if isExternal(u) != want {
			t.Errorf("isExternal(%q) != %v", u, want)
		}
	}
}
