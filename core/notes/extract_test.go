package notes

import (
	"errors"
	"strings"
	"testing"
	"unicode/utf16"
)

const testNoteID = "0123456789abcdef0123456789abcdef"

func TestExtractPutsTheLinkInThePlaceOfThePassage(t *testing.T) {
	const link = "[Title \\[one\\]](notes/" + testNoteID + ".md) <!-- m -->"
	for _, c := range []struct{ name, body, passage, want string }{
		{"inside a line", "before 😀 after\r\n", "😀", "before " + link + " after\r\n"},
		{"a whole line", "a\nb\nc\n", "b", "a\n- " + link + "\nc\n"},
		{"lines with their end", "a\nb\n\nc\n\nd", "b\n\nc\n\n", "a\n- " + link + "\n\nd"},
		{"the whole text", "all", "all", "- " + link},
		{"a list item's words", "- item\n- two\n", "item", "- " + link + "\n- two\n"},
		{"a nested item", "- a\n  - b\r\n", "  - b", "- a\n  - " + link + "\r\n"},
		{"the start of a line", "one two", "one", link + " two"},
		{"a whole block of code", "a\n```\nx\n```\nb", "```\nx\n```", "a\n- " + link + "\nb"},
		{
			"inside code", "```md\ncode text\n```\n", "text",
			"```md\ncode text\n```\n\n## Extracted notes\n\n- " + link + "\n",
		},
		{
			"across the start of code", "a\n```\nx\n```\n\n## Extracted notes\n\n- old\n", "a\n```",
			"a\n```\nx\n```\n\n## Extracted notes\n\n- old\n- " + link + "\n",
		},
	} {
		at := strings.Index(c.body, c.passage)
		start := len(utf16.Encode([]rune(c.body[:at])))
		end := start + len(utf16.Encode([]rune(c.passage)))
		selected, updated, err := Extract(c.body, start, end, c.passage, testNoteID, "Title [one]", "<!-- m -->")
		if err != nil || selected != c.passage || updated != c.want {
			t.Errorf("%s: selected = %q, updated = %q, %v", c.name, selected, updated, err)
		}
	}
}

func TestExtractRefusesWhiteSpace(t *testing.T) {
	for _, end := range []int{1, 3} {
		if _, _, err := Extract("a \n b", 1, end, "a \n b"[1:end], testNoteID, "t", ""); !errors.Is(err, ErrInvalidSelection) {
			t.Errorf("white space up to %d: %v", end, err)
		}
	}
}

func TestExtractRejectsMismatchedRangeAndUnclosedFence(t *testing.T) {
	if _, _, err := Extract("abc", 0, 2, "no", "33333333333333333333333333333333", "title", ""); err == nil {
		t.Fatal("mismatched selected text accepted")
	}
	for _, body := range []string{"text\n```go\nnot closed\n", "text\n~~~\nnot closed\n"} {
		if _, _, err := Extract(body, 0, 1, "t", "33333333333333333333333333333333", "title", ""); err == nil ||
			!strings.Contains(err.Error(), "close the code fence") {
			t.Fatalf("unclosed fence error = %v", err)
		}
	}
}
