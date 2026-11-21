package api

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestDetectGenerator(t *testing.T) {
	for name, tc := range map[string]struct {
		files map[string]string
		want  string
	}{
		"hugo":     {map[string]string{"hugo.toml": "title='x'"}, "hugo"},
		"zola":     {map[string]string{"config.toml": "base_url = \"https://x.test\"\n", "content/_index.md": "+++\n+++"}, "zola"},
		"jekyll":   {map[string]string{"_config.yml": "title: x\n", "Gemfile": "gem 'jekyll'"}, "jekyll"},
		"astro":    {map[string]string{"astro.config.mjs": "export default {}"}, "astro"},
		"eleventy": {map[string]string{".eleventy.js": "module.exports = {}"}, "eleventy"},
		"unknown":  {map[string]string{"content/a.md": "x"}, ""},
	} {
		site := fstest.MapFS{}
		for p, c := range tc.files {
			site[p] = &fstest.MapFile{Data: []byte(c)}
		}
		if got := detectGenerator(site); got != tc.want {
			t.Errorf("%s: %q, want %q", name, got, tc.want)
		}
	}
}

func TestPreviewCommands(t *testing.T) {
	for _, g := range []string{"hugo", "zola", "jekyll", "astro", "eleventy"} {
		c, ok := previewCommandFor(g, "/work/dir")
		if !ok || len(c.Argv) == 0 || len(c.Needs) == 0 {
			t.Fatalf("%s: %+v %v", g, c, ok)
		}
		if !strings.Contains(strings.Join(c.Argv, " "), "{port}") {
			t.Errorf("%s: argv has no {port}: %v", g, c.Argv)
		}
		if !strings.Contains(strings.Join(c.Argv, " "), "127.0.0.1") != c.Exposed {
			t.Errorf(
				"%s: bound to 127.0.0.1 = %v but Exposed = %v: %v",
				g,
				!c.Exposed,
				c.Exposed,
				c.Argv,
			)
		}
		for _, n := range c.Needs {
			if n.Name == "" || (n.Program == "" && n.Path == "") || n.Command == "" || n.URL == "" {
				t.Errorf("%s: incomplete need %+v", g, n)
			}
		}
	}
	if _, ok := previewCommandFor("", "/x"); ok {
		t.Error("an unknown generator has no command")
	}
	node, _ := previewCommandFor("astro", "/work/my dir")
	for _, n := range node.Needs {
		if n.Path == "node_modules" && !strings.Contains(n.Command, "'/work/my dir'") {
			t.Errorf("the install command must name the workspace, quoted: %q", n.Command)
		}
	}
}
