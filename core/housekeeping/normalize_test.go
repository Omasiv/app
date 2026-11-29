package housekeeping

import "testing"

func TestNormalizeAddress(t *testing.T) {
	same := []struct{ name, a, b string }{
		{"scheme", "http://example.com/feed.xml", "https://example.com/feed.xml"},
		{"www", "https://www.example.com/feed.xml", "https://example.com/feed.xml"},
		{"trailing slash", "https://example.com/blog/", "https://example.com/blog"},
		{
			"utm params",
			"https://example.com/feed?utm_source=x&utm_medium=y",
			"https://example.com/feed",
		},
		{"fbclid", "https://example.com/feed?fbclid=abc", "https://example.com/feed"},
		{"host case", "https://Example.COM/feed", "https://example.com/feed"},
		{"kept param order", "https://example.com/f?b=2&a=1", "https://example.com/f?a=1&b=2"},
	}
	for _, tc := range same {
		t.Run(tc.name, func(t *testing.T) {
			if got, want := NormalizeAddress(tc.a), NormalizeAddress(tc.b); got != want {
				t.Fatalf("NormalizeAddress(%q) = %q, want same as %q = %q", tc.a, got, tc.b, want)
			}
		})
	}

	different := []struct{ name, a, b string }{
		{"different path", "https://example.com/blog", "https://example.com/news"},
		{"non-tracking query", "https://example.com/f?page=2", "https://example.com/f"},
		{"path case", "https://example.com/Blog", "https://example.com/blog"},
	}
	for _, tc := range different {
		t.Run(tc.name, func(t *testing.T) {
			if got, other := NormalizeAddress(tc.a), NormalizeAddress(tc.b); got == other {
				t.Fatalf("NormalizeAddress(%q) and %q both = %q, want different", tc.a, tc.b, got)
			}
		})
	}
}
