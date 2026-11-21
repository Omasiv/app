package feed

import "io/fs"

func zolaStatus(site fs.FS) (Status, *config, error) {
	st := Status{
		Generator: "zola",
		Kind:      KindBuiltin,
		How:       "Zola's built-in feed",
		Files:     []string{"config.toml"},
	}
	st.Settings.Collections = []Source{}
	c, err := readConfig(site, "config.toml")
	if err != nil {
		return Status{}, nil, err
	}
	key := zolaKey(c)
	_, on, _ := lookup(c.fields, key)
	st.Settings.Enabled, _ = on.(bool)
	feed := "atom.xml"
	if _, v, ok := lookup(c.fields, "feed_filenames"); ok && len(list(v)) > 0 {
		feed = list(v)[0]
	} else if _, v, ok := lookup(c.fields, "feed_filename"); ok && str(v) != "" {
		feed = str(v)
	}
	st.FeedPath = "/" + feed
	_, t, _ := lookup(c.fields, "title")
	_, d, _ := lookup(c.fields, "description")
	_, l, _ := lookup(c.fields, "feed_limit")
	_, b, _ := lookup(c.fields, "base_url")
	st.Settings.Title, st.Settings.Description, st.Settings.SiteURL = str(t), str(d), str(b)
	st.Settings.Limit, _ = num(l)
	st.Settings.FullContent = true
	st.Fixed = []string{
		"Zola's built-in feed lists every page, newest first, with its full content.",
	}
	if exists(site, "templates/"+feed) {
		st.Kind, st.How = KindCustom, "Zola, with the site's own feed template (templates/"+feed+")"
		st.Files = append(st.Files, "templates/"+feed)
		st.Fixed = []string{"What each item holds is up to templates/" + feed + "."}
	}
	if c.readOnly != "" {
		st.Notes = append(st.Notes, c.readOnly)
		return st, c, nil
	}
	st.Can = Can{Enabled: true, Title: true, Description: true, Limit: true}
	if key == "generate_feeds" {
		if _, _, ok := lookup(c.fields, key); !ok {
			st.Notes = append(
				st.Notes,
				"Turning the feed on writes generate_feeds, which needs Zola 0.19 or later; older versions use generate_feed.",
			)
		}
	}
	st.Notes = append(
		st.Notes,
		"The title and description are the site's own: changing them changes the whole site's.",
	)
	return st, c, nil
}

func zolaKey(c *config) string {
	if k, _, ok := lookup(c.fields, "generate_feeds"); ok {
		return k
	}
	if k, _, ok := lookup(c.fields, "generate_feed"); ok {
		return k
	}
	return "generate_feeds"
}

func applyZola(site fs.FS, st Status, want Settings) (map[string][]byte, error) {
	_, c, err := zolaStatus(site)
	if err != nil {
		return nil, err
	}
	cur := st.Settings
	sets := []struct {
		diff bool
		key  string
		v    any
	}{
		{want.Enabled != cur.Enabled, zolaKey(c), want.Enabled},
		{want.Title != cur.Title, "title", want.Title},
		{want.Description != cur.Description, "description", want.Description},
	}
	for _, s := range sets {
		if s.diff {
			if err := c.set(s.key, s.v); err != nil {
				return nil, err
			}
		}
	}
	if want.Limit != cur.Limit {
		if want.Limit == 0 {
			err = c.del("feed_limit")
		} else {
			err = c.set("feed_limit", int64(want.Limit))
		}
		if err != nil {
			return nil, err
		}
	}
	return changed(site, c)
}
