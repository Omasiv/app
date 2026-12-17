package clip

import (
	"strings"
	"testing"
)

func TestHTMLToMarkdownDropsMarkupAndScripts(t *testing.T) {
	md, err := HTMLToMarkdown(`<p>Read <a href="https://example.org/a">this</a> <b>now</b>.</p><script>alert(1)</script>`)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(md, "[this](https://example.org/a)") || !strings.Contains(md, "**now**") {
		t.Fatalf("markdown = %q", md)
	}
	if strings.Contains(md, "<") || strings.Contains(md, "alert") {
		t.Fatalf("markup or script survived: %q", md)
	}
	if empty, _ := HTMLToMarkdown("  <p></p>  "); empty != "" {
		t.Fatalf("empty input gave %q", empty)
	}
}
