package fediverse

import (
	"strings"
	"testing"
	"unicode/utf8"
)

const tmpl = "{title}\n\n{url}"

func TestCountChars(t *testing.T) {
	long := "https://example.com/" + strings.Repeat("a", 180)
	cases := []struct {
		in   string
		want int
	}{
		{"hello", 5},
		{"héllo 😀", 7},
		{"日本語", 3},
		{"see " + long, 4 + 23},
		{long + " and " + long, 23 + 5 + 23},
	}
	for _, c := range cases {
		if got := CountChars(c.in, 23); got != c.want {
			t.Errorf("CountChars(%.30q…) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestBuildText(t *testing.T) {
	url := "https://example.com/blog/hello/"
	long := "https://example.com/" + strings.Repeat("a", 200)
	t.Run("fits unchanged", func(t *testing.T) {
		got := BuildText(tmpl, TextFields{Title: "Hello", URL: url}, 100, 23)
		if got != "Hello\n\n"+url {
			t.Errorf("got %q", got)
		}
	})
	t.Run("a long URL counts as the reserved length", func(t *testing.T) {
		title := strings.Repeat("x", 70)
		got := BuildText(tmpl, TextFields{Title: title, URL: long}, 100, 23)
		if got != title+"\n\n"+long {
			t.Errorf("a 70-char title plus a link (23) fits in 100, got %q", got)
		}
	})
	t.Run("emoji and CJK are counted as characters and the link survives", func(t *testing.T) {
		for _, title := range []string{strings.Repeat("😀", 150), strings.Repeat("日本語", 60), strings.Repeat("é", 90)} {
			got := BuildText(tmpl, TextFields{Title: title, URL: long}, 100, 23)
			if !strings.HasSuffix(got, "\n\n"+long) || strings.Count(got, long) != 1 {
				t.Fatalf("the link was cut or lost: %q", got)
			}
			if n := CountChars(got, 23); n > 100 {
				t.Errorf("%d characters, over 100", n)
			}
			if !utf8.ValidString(got) {
				t.Errorf("broken UTF-8: %q", got)
			}
			if !strings.Contains(got, "…\n\n") {
				t.Errorf("a shortened title ends with an ellipsis: %q", got)
			}
		}
	})
	t.Run("tags become hashtags", func(t *testing.T) {
		got := BuildText(
			"{title}\n\n{url}\n\n{tags}",
			TextFields{Title: "Hi", URL: url, Tags: []string{"go", "static site", "c++", "  "}},
			200,
			23,
		)
		if got != "Hi\n\n"+url+"\n\n#go #staticsite #c" {
			t.Errorf("got %q", got)
		}
	})
	t.Run("the summary is shortened before the title", func(t *testing.T) {
		got := BuildText(
			"{title}\n\n{summary}\n\n{url}",
			TextFields{Title: "A good title", URL: url, Summary: strings.Repeat("word ", 60)},
			100,
			23,
		)
		if !strings.HasPrefix(got, "A good title\n\n") || !strings.Contains(got, "…\n\n"+url) ||
			CountChars(got, 23) > 100 {
			t.Errorf("got %q (%d)", got, CountChars(got, 23))
		}
	})
	t.Run("tags go before the title is cut", func(t *testing.T) {
		got := BuildText(
			"{title}\n\n{url}\n\n{tags}",
			TextFields{
				Title: strings.Repeat("t", 60),
				URL:   url,
				Tags:  []string{"alpha", "beta", "gamma", "delta"},
			},
			100,
			23,
		)
		if !strings.HasPrefix(got, strings.Repeat("t", 60)+"\n\n") || CountChars(got, 23) > 100 {
			t.Errorf("got %q (%d)", got, CountChars(got, 23))
		}
	})
	t.Run("an empty summary leaves no gap", func(t *testing.T) {
		got := BuildText(
			"{title}\n\n{summary}\n\n{url}",
			TextFields{Title: "Hello", URL: url},
			100,
			23,
		)
		if got != "Hello\n\n"+url {
			t.Errorf("got %q", got)
		}
	})
}

func TestBuildTextNeverCutsALinkInTheSummary(t *testing.T) {
	const link = "https://example.com/a/very/long/path/that/goes/on/and/on/forever"
	f := TextFields{
		Title:   "T",
		URL:     "https://blog.example.com/p/",
		Summary: "Notes from the trip, more at " + link + " and then some more words",
	}
	// Every limit that forces a cut around the link must leave whole links or none.
	for limit := 40; limit <= 120; limit++ {
		got := BuildText("{title}\n\n{summary}\n\n{url}", f, limit, 23)
		for _, m := range urlPattern.FindAllString(got, -1) {
			if m != link && m != f.URL {
				t.Fatalf("limit %d: a link was cut: %q in %q", limit, m, got)
			}
		}
		if !strings.Contains(got, f.URL) {
			t.Fatalf("limit %d: the entry link is missing: %q", limit, got)
		}
	}
}

func TestBuildTextBodyAndFields(t *testing.T) {
	url := "https://example.com/n/1/"
	body := strings.Repeat("word ", 100) // 500 characters
	t.Run("the body fills the room the rest leaves, cut at a word", func(t *testing.T) {
		got := BuildText(
			"{body}\n\n{url}",
			TextFields{Body: body, URL: url},
			300,
			utf8.RuneCountInString(url),
		)
		if n := CountChars(got, utf8.RuneCountInString(url)); n > 300 || n < 250 {
			t.Errorf("%d characters in %q", n, got)
		}
		if !strings.HasSuffix(got, "…\n\n"+url) || strings.Contains(got, "wor…") {
			t.Errorf("cut badly: %q", got)
		}
	})
	t.Run("the body goes before the summary, tags and title", func(t *testing.T) {
		got := BuildText(
			"{title} {summary} {tags} {body} {url}",
			TextFields{Title: "T", Summary: "S", Tags: []string{"go"}, Body: body, URL: url},
			120,
			23,
		)
		if !strings.HasPrefix(got, "T S #go ") || CountChars(got, 23) > 120 {
			t.Errorf("got %q", got)
		}
	})
	t.Run("date and any field by name", func(t *testing.T) {
		got := BuildText(
			"{date} by {author} in {read_time}: {missing}{url}",
			TextFields{
				Date:   "2026-11-21",
				Fields: map[string]string{"author": "Ana", "read_time": "4 min"},
				URL:    url,
			},
			500,
			23,
		)
		if got != "2026-11-21 by Ana in 4 min: "+url {
			t.Errorf("got %q", got)
		}
	})
	t.Run("a value that looks like a token is not filled twice", func(t *testing.T) {
		got := BuildText("{title} {body}", TextFields{Title: "{body}", Body: "x"}, 500, 23)
		if got != "{body} x" {
			t.Errorf("got %q", got)
		}
	})
}

func TestBuildTextNoLimit(t *testing.T) {
	body := strings.Repeat("word ", 400)
	got := BuildText("{body} {url}", TextFields{Body: body, URL: "https://example.com/a/"}, 0, 23)
	if !strings.HasPrefix(got, strings.TrimSpace(body)) || strings.Contains(got, "…") {
		t.Errorf("a limit of 0 means none, but the text was cut: %.60q…", got)
	}
}
