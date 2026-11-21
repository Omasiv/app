package feed

import (
	"io/fs"
	"strings"
)

var hugoConfigs = []string{
	"hugo.toml", "hugo.yaml", "hugo.yml", "hugo.json",
	"config.toml", "config.yaml", "config.yml", "config.json",
	"config/_default/hugo.toml", "config/_default/hugo.yaml", "config/_default/hugo.yml",
	"config/_default/config.toml", "config/_default/config.yaml", "config/_default/config.yml",
}

var hugoTemplates = []string{
	"layouts/_default/rss.xml", "layouts/rss.xml", "layouts/index.rss.xml", "layouts/home.rss.xml",
	"layouts/_default/index.rss.xml", "layouts/_default/home.rss.xml",
	"layouts/_default/list.rss.xml", "layouts/list.rss.xml",
}

// hugoTemplate finds an RSS template in the site's layouts, then its theme's.
func hugoTemplate(site fs.FS, f map[string]any) string {
	if t := firstFile(site, hugoTemplates...); t != "" {
		return t
	}
	_, th, _ := lookup(f, "theme")
	for _, theme := range list(th) {
		for _, n := range hugoTemplates {
			if p := "themes/" + theme + "/" + n; exists(site, p) {
				return p
			}
		}
	}
	return ""
}

func hugoStatus(site fs.FS) (Status, *config, error) {
	st := Status{
		Generator: "hugo",
		Kind:      KindBuiltin,
		How:       "Hugo's built-in RSS feed",
		FeedPath:  "/index.xml",
	}
	st.Settings.Collections = []Source{}
	st.Fixed = []string{
		"Hugo's built-in feed lists the pages of every section, newest first, with their summaries.",
	}
	name := firstFile(site, hugoConfigs...)
	if name == "" {
		st.Files = []string{}
		st.Notes = []string{"No Hugo config file was found."}
		return st, nil, nil
	}
	c, err := readConfig(site, name)
	if err != nil {
		return Status{}, nil, err
	}
	st.Files = []string{name}
	if t := hugoTemplate(site, c.fields); t != "" {
		st.Kind, st.How = KindCustom, "Hugo, with an RSS template of the site's ("+t+")"
		st.Files = append(st.Files, t)
		st.Fixed = []string{"What each item holds is up to " + t + "."}
	}
	_, dk, _ := lookup(c.fields, "disableKinds")
	st.Settings.Enabled = !hasFold(list(dk), "rss")
	_, t, _ := lookup(c.fields, "title")
	st.Settings.Title = str(t)
	st.Settings.Limit = hugoLimit(c.fields)
	_, b, _ := lookup(c.fields, "baseURL")
	st.Settings.SiteURL = str(b)
	if c.readOnly != "" {
		st.Notes = append(st.Notes, c.readOnly)
		return st, c, nil
	}
	st.Can = Can{Enabled: true, Title: true}
	if _, o, ok := lookup(c.fields, "outputs"); ok {
		if _, home, ok := lookup(copyMap(o), "home"); ok && !hasFold(list(home), "rss") {
			st.Settings.Enabled, st.Can.Enabled = false, false
			st.Notes = append(
				st.Notes,
				"The site's outputs.home leaves out RSS; add it there to have a feed.",
			)
		}
	}
	if probe, err := readConfig(site, name); err == nil &&
		setHugoLimit(probe, st.Settings.Limit+1) == nil {
		st.Can.Limit = true
	} else {
		st.Notes = append(st.Notes, "The feed's length is set in a part of "+name+" the app can't edit safely.")
	}
	st.Notes = append(
		st.Notes,
		"The title is the site's title: changing it changes the whole site's.",
	)
	return st, c, nil
}

func hugoLimit(f map[string]any) int {
	if _, v, ok := lookup(f, "rssLimit"); ok {
		if n, ok := num(v); ok && n > 0 {
			return n
		}
		return 0
	}
	_, svc, _ := lookup(f, "services")
	_, rss, _ := lookup(copyMap(svc), "rss")
	_, l, _ := lookup(copyMap(rss), "limit")
	if n, ok := num(l); ok && n > 0 {
		return n
	}
	return 0
}

func setHugoLimit(c *config, n int) error {
	if k, _, ok := lookup(c.fields, "rssLimit"); ok {
		if n == 0 {
			return c.del(k)
		}
		return c.set(k, int64(n))
	}
	k, v, had := lookup(c.fields, "services")
	if !had {
		k = "services"
	}
	svc := copyMap(v)
	rk, rv, _ := lookup(svc, "rss")
	if rk == "" {
		rk = "rss"
	}
	rss := copyMap(rv)
	lk, _, _ := lookup(rss, "limit")
	if lk == "" {
		lk = "limit"
	}
	if n == 0 {
		delete(rss, lk)
	} else {
		rss[lk] = int64(n)
	}
	if len(rss) == 0 {
		delete(svc, rk)
	} else {
		svc[rk] = rss
	}
	if len(svc) == 0 {
		if !had {
			return nil
		}
		return c.del(k)
	}
	return c.set(k, svc)
}

func applyHugo(site fs.FS, st Status, want Settings) (map[string][]byte, error) {
	_, c, err := hugoStatus(site)
	if err != nil || c == nil {
		return nil, err
	}
	cur := st.Settings
	if want.Enabled != cur.Enabled {
		k, v, had := lookup(c.fields, "disableKinds")
		if !had {
			k = "disableKinds"
		}
		var kinds []string
		for _, x := range list(v) {
			if !strings.EqualFold(x, "rss") {
				kinds = append(kinds, x)
			}
		}
		if !want.Enabled {
			kinds = append(kinds, "rss")
		}
		if len(kinds) == 0 {
			err = c.del(k)
		} else {
			err = c.set(k, anyList(kinds))
		}
		if err != nil {
			return nil, err
		}
	}
	if want.Title != cur.Title {
		k, _, had := lookup(c.fields, "title")
		if !had {
			k = "title"
		}
		if err := c.set(k, want.Title); err != nil {
			return nil, err
		}
	}
	if want.Limit != cur.Limit {
		if err := setHugoLimit(c, want.Limit); err != nil {
			return nil, err
		}
	}
	return changed(site, c)
}

func hasFold(xs []string, s string) bool {
	for _, x := range xs {
		if strings.EqualFold(x, s) {
			return true
		}
	}
	return false
}

// changed returns c as the one file to commit, or nothing if it is unchanged.
func changed(site fs.FS, c *config) (map[string][]byte, error) {
	if c.doc == nil {
		return map[string][]byte{}, nil
	}
	old, err := fs.ReadFile(site, c.path)
	if err != nil {
		return nil, err
	}
	b := c.bytes()
	if string(b) == string(old) {
		return map[string][]byte{}, nil
	}
	return map[string][]byte{c.path: b}, nil
}
