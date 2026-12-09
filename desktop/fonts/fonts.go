// Package fonts lists the font families installed on this computer, for the editor's font picker.
// A web page cannot read the installed fonts, so the shell lists them and the page asks for the list.
package fonts

import (
	"encoding/json"
	"os/exec"
	"runtime"
	"sort"
	"strings"
	"sync"
)

// Lister reads the installed families once and keeps them. Warm starts that read in the background,
// because the macOS listing takes several seconds; Families waits for it if it is still running.
type Lister struct {
	once     sync.Once
	families []string
	err      error
}

// NewLister returns a Lister; nothing is read until Warm or Families is called.
func NewLister() *Lister {
	return &Lister{}
}

// Warm starts the read in the background, so the first Families call usually finds it done.
func (l *Lister) Warm() {
	go l.Families()
}

// Families returns the installed family names, sorted, without duplicates. It waits for the read
// to finish, and returns an error when the computer's font listing cannot be read.
func (l *Lister) Families() ([]string, error) {
	l.once.Do(func() {
		l.families, l.err = installed()
	})
	return append([]string(nil), l.families...), l.err
}

// installed reads the platform's own font listing.
func installed() ([]string, error) {
	switch runtime.GOOS {
	case "darwin":
		out, err := exec.Command("/usr/sbin/system_profiler", "SPFontsDataType", "-json").Output()
		if err != nil {
			return nil, err
		}
		return parseSystemProfiler(out)
	case "linux":
		out, err := exec.Command("fc-list", ":", "family").Output()
		if err != nil {
			// No fontconfig: there is no list to show, and the picker keeps its built-in choices.
			return nil, nil
		}
		return parseFcList(out), nil
	default:
		return nil, nil
	}
}

// profile is the part of `system_profiler SPFontsDataType -json` the listing uses.
type profile struct {
	Fonts []struct {
		Typefaces []struct {
			Family  string `json:"family"`
			Enabled string `json:"enabled"`
			Valid   string `json:"valid"`
		} `json:"typefaces"`
	} `json:"SPFontsDataType"`
}

// parseSystemProfiler returns the families of the enabled, valid typefaces. Hidden names (leading
// dot) and typefaces with no family are left out.
func parseSystemProfiler(data []byte) ([]string, error) {
	var p profile
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	var names []string
	for _, f := range p.Fonts {
		for _, t := range f.Typefaces {
			if t.Family == "" || strings.HasPrefix(t.Family, ".") || t.Enabled == "no" || t.Valid == "no" {
				continue
			}
			names = append(names, t.Family)
		}
	}
	return sortedUnique(names), nil
}

// parseFcList reads `fc-list : family` output: one line per font, with a comma-separated list of
// family names of which the first is the usual one.
func parseFcList(data []byte) []string {
	var names []string
	for _, line := range strings.Split(string(data), "\n") {
		family, _, _ := strings.Cut(strings.TrimSpace(line), ",")
		if family == "" || strings.HasPrefix(family, ".") {
			continue
		}
		names = append(names, family)
	}
	return sortedUnique(names)
}

func sortedUnique(names []string) []string {
	seen := make(map[string]bool, len(names))
	var out []string
	for _, n := range names {
		if !seen[n] {
			seen[n] = true
			out = append(out, n)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i]), strings.ToLower(out[j])
		if a != b {
			return a < b
		}
		return out[i] < out[j]
	})
	return out
}
