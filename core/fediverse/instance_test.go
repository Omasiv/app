package fediverse

import "testing"

func TestNormalizeInstance(t *testing.T) {
	ok := map[string]string{
		"mastodon.social":                   "https://mastodon.social",
		"https://mastodon.social/":          "https://mastodon.social",
		"@alice@mastodon.social":            "https://mastodon.social",
		"alice@mastodon.social":             "https://mastodon.social",
		"HTTPS://Mastodon.Social/@alice":    "https://mastodon.social",
		"  mastodon.social  ":               "https://mastodon.social",
		"http://127.0.0.1:8080":             "http://127.0.0.1:8080",
		"http://localhost:3000/":            "http://localhost:3000",
		"social.example.org:8443/some/path": "https://social.example.org:8443",
		"https://mastodon.social:443/":      "https://mastodon.social",
		"mastodon.social:443":               "https://mastodon.social",
		"http://localhost:80":               "http://localhost",
	}
	for in, want := range ok {
		got, err := NormalizeInstance(in)
		if err != nil || got != want {
			t.Errorf("NormalizeInstance(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	for _, in := range []string{"", "   ", "http://example.com", "ftp://example.com", "https://", "not a host", "@alice"} {
		if got, err := NormalizeInstance(in); err == nil {
			t.Errorf("NormalizeInstance(%q) = %q, want an error", in, got)
		}
	}
}
