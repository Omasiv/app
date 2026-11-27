package api

import (
	"io/fs"
	"strings"

	"github.com/webxsid/pressroom/core/maps"
)

// mapScan is what one discovery pass saw of the sites: the sites scanned
// successfully and the title of every entry in them (any collection).
type mapScan struct {
	sites   map[string]bool
	entries maps.Titles
}

// mapLiveTitles returns the live titles that decide which nodes of p are
// missing. Every Library note and saved item is live (whatever the scope),
// and so is every entry found by scan. An entry node whose site was not
// scanned this time (no scan at all, a site outside the scope, or one whose
// scan failed) keeps its stored title and so is not missing; only an entry
// absent from a site that was scanned is missing. The same answer is used by
// RefreshMap, GetMap, EditMap, SaveMapLayout and UpdateMapScope. A nil scan
// is GetMap's cheap path: no site is scanned.
func mapLiveTitles(root fs.FS, p parsedMap, scan *mapScan) (maps.Titles, error) {
	titles, err := mapTitles(root)
	if err != nil {
		return nil, err
	}
	if scan != nil {
		for key, title := range scan.entries {
			titles[key] = title
		}
	}
	nodes := make([]maps.Node, 0, len(p.m.Nodes)+len(p.d.Nodes))
	nodes = append(append(nodes, p.m.Nodes...), p.d.Nodes...)
	for _, n := range nodes {
		if n.Type != maps.Entry {
			continue
		}
		if _, ok := titles[n.Key]; ok {
			continue
		}
		if scan == nil || !scan.scanned(n.Key) {
			titles[n.Key] = n.Title
		}
	}
	return titles, nil
}

// scanned reports whether the site of entry key was scanned.
func (m *mapScan) scanned(key string) bool {
	for id := range m.sites {
		if strings.HasPrefix(key, "entry:"+id+":") {
			return true
		}
	}
	return false
}
