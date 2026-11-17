package media

import (
	"path"
	"strings"
)

// LFSTracked reports whether a .gitattributes file sends repoPath through
// Git LFS (filter=lfs). The last matching line that sets or unsets the
// filter wins, as in git. Patterns without a slash match a file name at any
// depth; others are relative to the repository root; "**" matches any number
// of folders.
func LFSTracked(gitattributes []byte, repoPath string) bool {
	lfs, _ := LFSRule(gitattributes, repoPath)
	return lfs
}

// LFSRule is LFSTracked that also says whether the file decides at all, so
// a nearer .gitattributes can override a farther one, as in git. repoPath is
// relative to the folder the file is in.
func LFSRule(gitattributes []byte, repoPath string) (lfs, decided bool) {
	for _, line := range strings.Split(string(gitattributes), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 || strings.HasPrefix(fields[0], "#") {
			continue
		}
		set, ok := filterAttr(fields[1:])
		if !ok || !matchAttr(fields[0], repoPath) {
			continue
		}
		lfs, decided = set, true
	}
	return lfs, decided
}

// filterAttr returns whether the attributes turn LFS on, and whether they
// mention the filter at all.
func filterAttr(attrs []string) (lfs, mentioned bool) {
	for _, a := range attrs {
		switch {
		case a == "filter=lfs":
			lfs, mentioned = true, true
		case strings.HasPrefix(a, "filter="), a == "-filter", a == "!filter":
			lfs, mentioned = false, true
		}
	}
	return lfs, mentioned
}

func matchAttr(pattern, p string) bool {
	if strings.HasSuffix(pattern, "/") {
		return false // gitattributes ignores directory-only patterns
	}
	if !strings.Contains(pattern, "/") {
		ok, _ := path.Match(pattern, path.Base(p))
		return ok
	}
	return matchSegs(strings.Split(strings.TrimPrefix(pattern, "/"), "/"), strings.Split(p, "/"))
}

func matchSegs(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	if pat[0] == "**" {
		for i := 0; i <= len(segs); i++ {
			if matchSegs(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	ok, _ := path.Match(pat[0], segs[0])
	return ok && matchSegs(pat[1:], segs[1:])
}
