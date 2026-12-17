package notes

import (
	"strings"
	"testing"
)

func TestExtractPreservesSelectionAndAppendsLink(t *testing.T) {
	body := "before 😀 after\r\n"
	selected, updated, err := Extract(
		body,
		7,
		9,
		"😀",
		"0123456789abcdef0123456789abcdef",
		"Title [one]",
	)
	if err != nil {
		t.Fatal(err)
	}
	if selected != "😀" {
		t.Fatalf("selected = %q", selected)
	}
	if !strings.HasPrefix(updated, body) {
		t.Fatalf("original body changed: %q", updated)
	}
	if !strings.HasSuffix(
		updated,
		"## Extracted notes\n\n- [Title \\[one\\]](notes/0123456789abcdef0123456789abcdef.md)\n",
	) {
		t.Fatalf("link suffix = %q", updated[len(body):])
	}
}

func TestExtractUnicodeOffsetsAndExistingSection(t *testing.T) {
	body := "one\n\n## Extracted notes\n\n- [Old](notes/old.md)\n"
	selection, updated, err := Extract(body, 0, 3, "one", "11111111111111111111111111111111", "New")
	if err != nil {
		t.Fatal(err)
	}
	if selection != "one" {
		t.Fatalf("selection = %q", selection)
	}
	if strings.Count(updated, "## Extracted notes") != 1 {
		t.Fatalf("duplicated section: %q", updated)
	}
	if !strings.HasPrefix(updated, body) {
		t.Fatalf("body prefix changed: %q", updated)
	}
}

func TestExtractAllowsSelectionInsideMarkdownStructures(t *testing.T) {
	for _, body := range []string{"- item text\n", "[linked text](https://example.com)\n", "```md\ncode text\n```\n"} {
		start := strings.Index(body, "text")
		if start < 0 {
			start = strings.Index(body, "linked")
		}
		selection, updated, err := Extract(
			body,
			len([]rune(body[:start])),
			len([]rune(body[:start+4])),
			body[start:start+4],
			"22222222222222222222222222222222",
			"title",
		)
		if err != nil {
			t.Fatalf("Extract(%q): %v", body, err)
		}
		if selection != body[start:start+4] || !strings.HasPrefix(updated, body) {
			t.Fatalf("selection/body changed for %q", body)
		}
	}
}

func TestExtractRejectsMismatchedRangeAndUnclosedFence(t *testing.T) {
	if _, _, err := Extract("abc", 0, 2, "no", "33333333333333333333333333333333", "title"); err == nil {
		t.Fatal("mismatched selected text accepted")
	}
	for _, body := range []string{"text\n```go\nnot closed\n", "text\n~~~\nnot closed\n"} {
		if _, _, err := Extract(body, 0, 1, "t", "33333333333333333333333333333333", "title"); err == nil ||
			!strings.Contains(err.Error(), "close the code fence") {
			t.Fatalf("unclosed fence error = %v", err)
		}
	}
}
