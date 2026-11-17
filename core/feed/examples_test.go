package feed

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/webxsid/pressroom/core/schema"
)

// TestExamplesBuild writes the app's feed into a copy of examples/astro and
// examples/eleventy and builds them. Opt-in: it needs Node and the examples'
// installs (npm install in each folder).
//
//	PRESSROOM_EXAMPLES=1 go test ./core/feed -run Examples -v
func TestExamplesBuild(t *testing.T) {
	if os.Getenv("PRESSROOM_EXAMPLES") == "" {
		t.Skip("set PRESSROOM_EXAMPLES=1 to build the example sites")
	}
	for _, tc := range []struct {
		gen, coll, out string
		build          []string
	}{
		{"astro", "src/content/posts", "dist/rss.xml", []string{"npx", "astro", "build"}},
		{"eleventy", "src/posts", "_site/feed.xml", []string{"npx", "eleventy"}},
	} {
		t.Run(tc.gen, func(t *testing.T) {
			src, _ := filepath.Abs(filepath.Join("..", "..", "examples", tc.gen))
			dir := t.TempDir()
			if err := os.CopyFS(dir, os.DirFS(src)); err != nil {
				t.Fatal(err)
			}
			site := os.DirFS(dir)
			sc, err := schema.Load(site)
			if err != nil {
				t.Fatal(err)
			}
			st, err := Detect(site, sc.Collections)
			if err != nil || st.Kind != KindNone {
				t.Fatalf("status = %+v, %v", st, err)
			}
			w := st.Settings
			w.Enabled, w.Title, w.Description, w.FullContent = true, "Example & feed", "Testing <feeds>", true
			// Served from a folder, like a GitHub Pages project site: links must keep it.
			w.SiteURL = "https://" + tc.gen + ".example.com/repo/"
			files, err := Apply(site, sc.Collections, w)
			if err != nil {
				t.Fatal(err)
			}
			for p, b := range files {
				if err := os.WriteFile(filepath.Join(dir, p), b, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			cmd := exec.Command(tc.build[0], tc.build[1:]...)
			cmd.Dir = dir
			if out, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("build: %v\n%s", err, out)
			}
			xml, err := os.ReadFile(filepath.Join(dir, tc.out))
			if err != nil {
				t.Fatal(err)
			}
			got := string(xml)
			t.Logf("%s:\n%s", tc.out, got)
			for _, want := range []string{"<rss version=\"2.0\">", "<title>Example &amp; feed</title>", "<title>Second post</title>", ".example.com/repo/posts/second-post/</link>", "&lt;strong&gt;Second post&lt;/strong&gt;", "Sat, 14 Feb 2026"} {
				if !strings.Contains(got, want) {
					t.Errorf("feed lacks %q", want)
				}
			}
			if strings.Index(got, "Second post") > strings.Index(got, "First post") {
				t.Error("not newest first")
			}
		})
	}
}
