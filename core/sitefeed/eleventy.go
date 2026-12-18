package sitefeed

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

// Eleventy builds its feed, sitemap and robots.txt from JavaScript templates in the input folder (ADR 0085). The app
// writes them as plain CommonJS with no dependencies. Each file's first line holds its settings; a file is the app's only
// if it matches what the app writes from them (ADR 0083).

// Eleventy file names, relative to the input folder.
const (
	eleventyFeed    = "feed.11ty.cjs"
	eleventySitemap = "sitemap.11ty.cjs"
	eleventyRobots  = "robots.11ty.cjs"
)

const (
	eleventySitemapMarker = "// omasiv-sitemap: "
	eleventyRobotsMarker  = "// omasiv-robots"
)

// ErrComputedInput is a config whose input folder is not a plain string the app can read.
var ErrComputedInput = errors.New("the Eleventy input folder is not a plain string in the config, so the app cannot find it")

var eleventyConfigs = []string{".eleventy.js", "eleventy.config.js", "eleventy.config.cjs", "eleventy.config.mjs"}

var inputLiteral = regexp.MustCompile(`\binput\s*:\s*(['"])([^'"]*)(['"])`)

// EleventyInput returns the input folder, relative to the site root: the plain string after "input:" in the config, or "."
// when the config does not set one.
func EleventyInput(site fs.FS) (string, error) {
	var src []byte
	for _, name := range eleventyConfigs {
		b, err := fs.ReadFile(site, name)
		if err == nil {
			src = b
			break
		}
	}
	if src == nil {
		return ".", nil
	}
	text := string(src)
	if !strings.Contains(text, "input") {
		return ".", nil
	}
	m := inputLiteral.FindStringSubmatch(text)
	if m == nil {
		return "", ErrComputedInput
	}
	in := path.Clean(strings.Trim(m[2], "/"))
	if in == ".." || strings.HasPrefix(in, "../") || strings.HasPrefix(in, "/") {
		return "", fmt.Errorf("the Eleventy input folder must be inside the site: %q", m[2])
	}
	return in, nil
}

// EleventyPaths are the three files' paths for an input folder.
func EleventyPaths(input string) (feed, sitemap, robots string) {
	return path.Join(input, eleventyFeed), path.Join(input, eleventySitemap), path.Join(input, eleventyRobots)
}

// EleventyFeed renders feed.11ty.cjs for settings.
func EleventyFeed(s Settings) ([]byte, error) {
	line, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return []byte(feedMarker + string(line) + "\n" + eleventyHeader + "const settings = " + string(line) + ";\n" + eleventyFeedBody), nil
}

// EleventySitemap renders sitemap.11ty.cjs for settings. Only the site address is used.
func EleventySitemap(s Settings) ([]byte, error) {
	line, err := json.Marshal(s)
	if err != nil {
		return nil, err
	}
	return []byte(eleventySitemapMarker + string(line) + "\n" + eleventyHeader + "const settings = " + string(line) + ";\n" + eleventySitemapBody), nil
}

// EleventyRobots renders robots.11ty.cjs: every crawler may read the site.
func EleventyRobots() []byte {
	return []byte(eleventyRobotsMarker + "\n" + eleventyHeader + eleventyRobotsBody)
}

const eleventyHeader = "// Written by Omasiv (ADR 0085). Change it in Omasiv; a hand edit makes this the site's own file.\n"

const eleventyFeedBody = `
const escape = (s) =>
  String(s ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;');

module.exports = class {
  data() {
    return { permalink: '/feed.xml', eleventyExcludeFromCollections: true };
  }

  render({ collections }) {
    const site = new URL(settings.url);
    const items = collections.all
      .filter((item) => item.inputPath.includes('/' + settings.collection + '/') && item.data.title)
      .sort((a, b) => new Date(b.date ?? 0) - new Date(a.date ?? 0))
      .slice(0, settings.limit)
      .map((item) => {
        const link = new URL(item.url, site).href;
        const date = item.date ? '<pubDate>' + new Date(item.date).toUTCString() + '</pubDate>' : '';
        return '    <item>\n' +
          '      <title>' + escape(item.data.title) + '</title>\n' +
          '      <link>' + escape(link) + '</link>\n' +
          '      <guid isPermaLink="true">' + escape(link) + '</guid>\n' +
          '      <description>' + escape(item.data.description) + '</description>\n' +
          (date ? '      ' + date + '\n' : '') +
          '    </item>';
      })
      .join('\n');
    return '<?xml version="1.0" encoding="UTF-8"?>\n' +
      '<rss version="2.0">\n  <channel>\n' +
      '    <title>' + escape(settings.title) + '</title>\n' +
      '    <link>' + escape(site.href) + '</link>\n' +
      '    <description>' + escape(settings.description) + '</description>\n' +
      items + (items ? '\n' : '') +
      '  </channel>\n</rss>\n';
  }
};
`

const eleventySitemapBody = `
const escape = (s) =>
  String(s ?? '')
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;');

module.exports = class {
  data() {
    return { permalink: '/sitemap.xml', eleventyExcludeFromCollections: true };
  }

  render({ collections }) {
    const site = new URL(settings.url);
    const urls = collections.all
      .filter((item) => item.url)
      .map((item) => '  <url><loc>' + escape(new URL(item.url, site).href) + '</loc></url>')
      .join('\n');
    return '<?xml version="1.0" encoding="UTF-8"?>\n' +
      '<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n' +
      urls + (urls ? '\n' : '') +
      '</urlset>\n';
  }
};
`

const eleventyRobotsBody = `
module.exports = class {
  data() {
    return { permalink: '/robots.txt', eleventyExcludeFromCollections: true };
  }

  render() {
    return 'User-agent: *\nAllow: /\n';
  }
};
`

// ownedEleventy reads one of the app's Eleventy files: it is the app's only if its first line's settings render to exactly
// the file's content. It returns the file's state and, for the feed and sitemap, its settings.
func ownedEleventy(site fs.FS, p, marker string, render func(Settings) ([]byte, error)) (File, error) {
	b, err := fs.ReadFile(site, p)
	if errors.Is(err, fs.ErrNotExist) {
		return File{}, nil
	}
	if err != nil {
		return File{}, err
	}
	f := File{Present: true, FirstLine: firstLine(b)}
	if marker == "" {
		f.Owned = string(b) == string(EleventyRobots())
		return f, nil
	}
	raw, ok := strings.CutPrefix(firstLine(b), marker)
	if !ok {
		return f, nil
	}
	var s Settings
	if err := json.Unmarshal([]byte(raw), &s); err != nil {
		return f, nil
	}
	want, err := render(s)
	if err != nil || string(want) != string(b) {
		return f, nil
	}
	f.Owned, f.Settings = true, s
	return f, nil
}

// ReadEleventyFeed reports feed.11ty.cjs in the input folder.
func ReadEleventyFeed(site fs.FS, feed string) (File, error) {
	return ownedEleventy(site, feed, feedMarker, EleventyFeed)
}

// ReadEleventySitemap reports sitemap.11ty.cjs in the input folder.
func ReadEleventySitemap(site fs.FS, sitemap string) (File, error) {
	return ownedEleventy(site, sitemap, eleventySitemapMarker, EleventySitemap)
}

// ReadEleventyRobots reports robots.11ty.cjs in the input folder.
func ReadEleventyRobots(site fs.FS, robots string) (File, error) {
	return ownedEleventy(site, robots, "", nil)
}

// Plan returns the change that turns a file on or off, given what the site has there now. Turning a file on writes it,
// unless the site wrote its own file there (ErrSiteOwned). Turning it off deletes the app's own file, and leaves a site's
// own file alone (ErrSiteOwned when the caller asked for a change). It returns false when nothing changes.
func Plan(cur File, wantOn bool, p string, content func() []byte) (repo.Change, bool, error) {
	if wantOn {
		if cur.Present && !cur.Owned {
			return repo.Change{}, false, ErrSiteOwned
		}
		return repo.Change{Path: p, Content: content()}, true, nil
	}
	if !cur.Present {
		return repo.Change{}, false, nil
	}
	if !cur.Owned {
		return repo.Change{}, false, ErrSiteOwned
	}
	return repo.Change{Path: p, Delete: true}, true, nil
}

// EleventyConfigs are the names of the Eleventy config files, which the snapshot must fetch before EleventyInput reads them.
func EleventyConfigs() []string { return append([]string(nil), eleventyConfigs...) }
