// Package release has what the app knows of its own releases (ADR 0272): the order of versions, and whether there is a
// newer direct download.
package release

import (
	"regexp"
	"strconv"
)

// Version is a release's version: X.Y.Z, or X.Y.Z-beta.N.
type Version struct {
	major, minor, patch int
	// beta is 0 for a release.
	beta int
}

var versionText = regexp.MustCompile(`^v?(\d+)\.(\d+)\.(\d+)(?:-beta\.(\d+))?$`)

// Parse reads a version or its tag. Any other text is not one.
func Parse(text string) (Version, bool) {
	m := versionText.FindStringSubmatch(text)
	if m == nil {
		return Version{}, false
	}
	var n [4]int
	for i, digits := range m[1:] {
		if digits == "" {
			continue
		}
		v, err := strconv.Atoi(digits)
		if err != nil {
			return Version{}, false
		}
		n[i] = v
	}
	return Version{major: n[0], minor: n[1], patch: n[2], beta: n[3]}, true
}

// IsBeta says whether the version is a beta.
func (v Version) IsBeta() bool { return v.beta > 0 }

// After says whether v comes later than other. A release comes after its betas.
func (v Version) After(other Version) bool {
	for _, pair := range [][2]int{{v.major, other.major}, {v.minor, other.minor}, {v.patch, other.patch}} {
		if pair[0] != pair[1] {
			return pair[0] > pair[1]
		}
	}
	if !v.IsBeta() || !other.IsBeta() {
		return !v.IsBeta() && other.IsBeta()
	}
	return v.beta > other.beta
}
