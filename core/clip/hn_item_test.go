package clip

import "testing"

func TestHNItemID(t *testing.T) {
	tests := []struct {
		url string
		id  int
		ok  bool
	}{
		{"https://news.ycombinator.com/item?id=42", 42, true},
		{"http://www.news.ycombinator.com/item?id=7", 7, true},
		{"https://news.ycombinator.com/item?id=abc", 0, false},
		{"https://news.ycombinator.com/news", 0, false},
		{"https://example.com/item?id=1", 0, false},
	}
	for _, tt := range tests {
		id, ok := HNItemID(tt.url)
		if id != tt.id || ok != tt.ok {
			t.Errorf("HNItemID(%q) = %d, %v; want %d, %v", tt.url, id, ok, tt.id, tt.ok)
		}
	}
}
