package feed

import (
	"fmt"
	"io/fs"
	"regexp"
	"strings"
)

func jekyllStatus(site fs.FS) (Status, *config, error) {
	st := Status{Generator: "jekyll", Kind: KindBuiltin, How: "the jekyll-feed plugin"}
	st.Settings.Collections = []Source{}
	name := firstFile(site, "_config.yml", "_config.yaml")
	c, err := readConfig(site, name)
	if err != nil {
		return Status{}, nil, err
	}
	st.Files = []string{name}
	_, plugins, _ := lookup(c.fields, jekyllPluginsKey(c))
	gem, _ := fs.ReadFile(site, "Gemfile")
	inGroup := feedGemInGroup(string(gem))
	st.Settings.Enabled = hasFold(list(plugins), "jekyll-feed") || inGroup
	_, fv, _ := lookup(c.fields, "feed")
	feed := copyMap(fv)
	path := "feed.xml"
	if p := str(feed["path"]); p != "" {
		path = strings.TrimPrefix(p, "/")
	}
	_, u, _ := lookup(c.fields, "url")
	_, bu, _ := lookup(c.fields, "baseurl")
	st.FeedPath = strings.TrimSuffix(str(bu), "/") + "/" + path
	st.Settings.SiteURL = str(u)
	_, t, _ := lookup(c.fields, "title")
	_, d, _ := lookup(c.fields, "description")
	st.Settings.Title, st.Settings.Description = str(t), str(d)
	st.Settings.Limit = 10
	if n, ok := num(feed["posts_limit"]); ok {
		st.Settings.Limit = n
	}
	excerpt, _ := feed["excerpt_only"].(bool)
	st.Settings.FullContent = !excerpt
	st.Fixed = []string{"jekyll-feed lists the site's posts (the _posts folder)."}
	if !st.Settings.Enabled {
		if own := firstFile(site, "feed.xml", "atom.xml", "rss.xml", "feed.atom"); own != "" {
			st.Kind, st.FeedPath = KindCustom, strings.TrimSuffix(str(bu), "/")+"/"+own
			st.Settings = Settings{Enabled: true, Collections: []Source{}, SiteURL: str(u)}
			st.Files = append(st.Files, own)
			st.Fixed = nil
			st.How = own
			readOwn(site, &st, own)
			st.Settings.Title, st.Read.Title = str(t), str(t) != ""
			st.Settings.Description, st.Read.Description = str(d), str(d) != ""
			st.Read.SiteURL = st.Settings.SiteURL != ""
			return st, c, nil
		}
	}
	if c.readOnly != "" {
		st.Notes = append(st.Notes, c.readOnly)
		return st, c, nil
	}
	st.Can = Can{Enabled: true, Title: true, Description: true, Limit: true, FullContent: true}
	if gem != nil {
		st.Files = append(st.Files, "Gemfile")
		if inGroup && exists(site, "Gemfile.lock") {
			st.Notes = append(
				st.Notes,
				"The Gemfile loads jekyll-feed in its jekyll_plugins group; turning the feed off removes that line too, so run bundle install and commit Gemfile.lock.",
			)
		}
		if !st.Settings.Enabled && !strings.Contains(string(gem), "jekyll-feed") &&
			!strings.Contains(string(gem), "github-pages") &&
			exists(site, "Gemfile.lock") {
			st.Notes = append(
				st.Notes,
				"Turning the feed on adds jekyll-feed to the Gemfile: run bundle install and commit Gemfile.lock, or the site's build may fail.",
			)
		}
	}
	st.Notes = append(
		st.Notes,
		"The title and description are the site's own: changing them changes the whole site's.",
	)
	return st, c, nil
}

// gemRe matches a Gemfile line loading the named gem.
func gemRe(name string) *regexp.Regexp {
	return regexp.MustCompile(`^\s*gem\s+["']` + regexp.QuoteMeta(name) + `["']`)
}

// feedGemInGroup reports whether the Gemfile loads jekyll-feed through the
// jekyll_plugins group, which Jekyll loads without it being in plugins.
func feedGemInGroup(gem string) bool { return gemInGroup(gem, "jekyll-feed") }

func gemInGroup(gem, name string) bool {
	_, ok := gemLine(gem, name)
	return ok
}

// gemLine is the index of the gem's line inside the jekyll_plugins group.
func gemLine(gem, name string) (int, bool) {
	re := gemRe(name)
	lines := strings.SplitAfter(gem, "\n")
	in := false
	for i, l := range lines {
		switch {
		case gemGroup.MatchString(strings.TrimRight(l, "\n")):
			in = true
		case in && strings.TrimSpace(l) == "end":
			in = false
		case in && re.MatchString(l):
			return i, true
		}
	}
	return 0, false
}

// removeFeedGem drops jekyll-feed's line from the jekyll_plugins group.
func removeFeedGem(gem string) string { return removeGem(gem, "jekyll-feed") }

func removeGem(gem, name string) string {
	i, ok := gemLine(gem, name)
	if !ok {
		return gem
	}
	lines := strings.SplitAfter(gem, "\n")
	return strings.Join(append(lines[:i:i], lines[i+1:]...), "")
}

func jekyllPluginsKey(c *config) string {
	if k, _, ok := lookup(c.fields, "plugins"); ok {
		return k
	}
	if k, _, ok := lookup(c.fields, "gems"); ok {
		return k
	}
	return "plugins"
}

var gemGroup = regexp.MustCompile(`(?m)^([ \t]*)group[ \t]+:jekyll_plugins[ \t]+do[ \t]*\r?$`)

// addFeedGem adds jekyll-feed to a Gemfile, inside the jekyll_plugins group
// when there is one, changing no other line.
func addFeedGem(gem string) string { return addGem(gem, "jekyll-feed") }

func addGem(gem, name string) string {
	eol := "\n"
	if strings.Contains(gem, "\r\n") {
		eol = "\r\n"
	}
	line := `gem "` + name + `"`
	if m := gemGroup.FindStringSubmatchIndex(gem); m != nil {
		at := m[1]
		if at < len(gem) && gem[at] == '\n' {
			at++
		}
		indent := gem[m[2]:m[3]] + "  "
		return gem[:at] + indent + line + eol + gem[at:]
	}
	if gem != "" && !strings.HasSuffix(gem, "\n") {
		gem += eol
	}
	return gem + line + eol
}

func applyJekyll(site fs.FS, st Status, want Settings) (map[string][]byte, error) {
	if want.Enabled && want.Limit < 1 {
		return nil, fmt.Errorf(
			"%w: jekyll-feed needs a number of items (it shows 10 by default)",
			ErrInvalid,
		)
	}
	_, c, err := jekyllStatus(site)
	if err != nil {
		return nil, err
	}
	cur := st.Settings
	extra := map[string][]byte{}
	if want.Enabled != cur.Enabled {
		k := jekyllPluginsKey(c)
		_, v, _ := lookup(c.fields, k)
		var ps []string
		for _, p := range list(v) {
			if !strings.EqualFold(p, "jekyll-feed") {
				ps = append(ps, p)
			}
		}
		if want.Enabled {
			ps = append(ps, "jekyll-feed")
		}
		if err := c.set(k, anyList(ps)); err != nil {
			return nil, err
		}
		if gem, err := fs.ReadFile(site, "Gemfile"); err == nil {
			switch g := string(gem); {
			case want.Enabled && !strings.Contains(g, "jekyll-feed") && !strings.Contains(g, "github-pages"):
				extra["Gemfile"] = []byte(addFeedGem(g))
			case !want.Enabled && feedGemInGroup(g):
				extra["Gemfile"] = []byte(removeFeedGem(g))
			}
		}
	}
	for _, s := range []struct {
		diff bool
		key  string
		v    string
	}{{want.Title != cur.Title, "title", want.Title}, {want.Description != cur.Description, "description", want.Description}} {
		if s.diff {
			if err := c.set(s.key, s.v); err != nil {
				return nil, err
			}
		}
	}
	if want.Limit != cur.Limit || want.FullContent != cur.FullContent {
		k, fv, had := lookup(c.fields, "feed")
		if !had {
			k = "feed"
		}
		feed := copyMap(fv)
		delete(feed, "posts_limit")
		delete(feed, "excerpt_only")
		if want.Limit != 10 {
			feed["posts_limit"] = int64(want.Limit)
		}
		if !want.FullContent {
			feed["excerpt_only"] = true
		}
		if len(feed) == 0 {
			if had {
				err = c.del(k)
			}
		} else {
			err = c.set(k, feed)
		}
		if err != nil {
			return nil, err
		}
	}
	files, err := changed(site, c)
	if err != nil {
		return nil, err
	}
	for k, v := range extra {
		files[k] = v
	}
	return files, nil
}
