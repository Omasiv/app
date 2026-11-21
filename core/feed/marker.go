package feed

import (
	"encoding/json"
	"io/fs"
	"path"
	"strings"
)

// The build marker (ADR 0050): a tiny file the site serves, rewritten by every publish with a fresh
// token. The app fetches it from the live site and compares: when it matches the commit it just
// published, the site has been built and deployed. It works for any host, with no API.

// MarkerName is the file name the live site serves, at its root.
const MarkerName = "pressroom-build.json"

// Marker is where the build marker goes for a site.
type Marker struct {
	Generator string `json:"generator"`
	// Supported is false for a generator the app can't place a static file for.
	Supported bool `json:"supported"`
	// File is the repository path of the marker (or, for Eleventy, of the template that serves it).
	File string `json:"file"`
	// Path is where the live site serves it.
	Path string `json:"path"`
	// On is true when the marker file exists.
	On bool `json:"on"`
	// SiteURL is the site's address as its config says; "" if unknown.
	SiteURL string `json:"siteUrl"`
	// ConfigURL is the address in the site's own config; SiteURL is the address the deploy check uses (set on this device, else this one).
	ConfigURL string `json:"configUrl"`
}

// DetectMarker reports the site's build marker.
func DetectMarker(site fs.FS) Marker {
	gen := Generator(site)
	m := Marker{Generator: gen, Path: "/" + MarkerName}
	switch gen {
	case "hugo", "zola":
		m.File = "static/" + MarkerName
	case "jekyll":
		m.File = MarkerName
	case "astro":
		m.File = "public/" + MarkerName
	case "eleventy":
		m.File = path.Join(path.Dir(eleventySitemapFile(site)), "pressroom-build.11ty.cjs")
	default:
		return m
	}
	m.Supported = true
	_, err := fs.Stat(site, m.File)
	m.On = err == nil
	if f, err := Detect(site, nil); err == nil {
		m.SiteURL = f.Settings.SiteURL
	}
	return m
}

type markerBody struct {
	Build string `json:"build"`
}

// MarkerFile is the marker's contents for a build token.
func MarkerFile(m Marker, token string) []byte {
	b, _ := json.Marshal(markerBody{Build: token})
	if m.Generator == "eleventy" {
		return []byte(
			"// Build marker written by the app (Settings > Deploy check). Every publish changes the token.\nmodule.exports = class BuildMarker {\n  data() {\n    return { permalink: \"/" + MarkerName + "\", eleventyExcludeFromCollections: true };\n  }\n\n  render() {\n    return " + jsString(
				string(b),
			) + ";\n  }\n};\n",
		)
	}
	return append(b, '\n')
}

// MarkerToken reads the token out of a marker file's contents, either the plain file or the Eleventy template.
func MarkerToken(data []byte) string {
	s := string(data)
	if i := strings.Index(s, `{\"build\"`); i >= 0 { // inside the Eleventy template's string
		s = strings.ReplaceAll(s[i:], `\"`, `"`)
	} else if i := strings.Index(s, `{"build"`); i >= 0 {
		s = s[i:]
	} else {
		return ""
	}
	if j := strings.Index(s, "}"); j >= 0 {
		s = s[:j+1]
	}
	var b markerBody
	if json.Unmarshal([]byte(s), &b) != nil {
		return ""
	}
	return b.Build
}

// ParseLiveMarker reads the token out of what the live site served.
func ParseLiveMarker(body []byte) string {
	var b markerBody
	if json.Unmarshal(body, &b) != nil {
		return ""
	}
	return b.Build
}
