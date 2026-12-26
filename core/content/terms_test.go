package content

import (
	"reflect"
	"testing"
)

func TestATermChangeKeepsTheOtherItems(t *testing.T) {
	change := TermChange{From: []string{"golang", "go-lang", "2024"}, To: "Go"}
	tests := []struct {
		name     string
		in, want any
	}{
		{"takes the first one's place", []any{"a", "golang", "b", "go-lang"}, []any{"a", "Go", "b"}},
		{"stays where it is", []any{"golang", "a", "Go", "b"}, []any{"a", "Go", "b"}},
		{"once", []any{"Go", "golang", "Go"}, []any{"Go"}},
		{"a number is a term", []any{int64(2024), int64(7)}, []any{"Go", int64(7)}},
		{"text stays text", "golang", "Go"},
		{"another spelling is another term", []any{"GoLang", "golang"}, []any{"GoLang", "Go"}},
	}
	for _, tt := range tests {
		if got := change.apply(tt.in); !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: %v, want %v", tt.name, got, tt.want)
		}
	}
}
