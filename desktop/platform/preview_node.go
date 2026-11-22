package platform

import (
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
)

// The Node a site's preview runs with. A desktop app doesn't get the version manager's shell
// set-up (nvm and fnm hook into .zshrc, which a login shell doesn't read), so the PATH it finds
// often leads to an older system Node than the site needs. The site's own pin (.node-version or
// .nvmrc) is honoured instead, looked for in the usual version managers' install folders; with no
// pin, nvm's default is used. "" = leave the PATH as it is.

// nodeBin is the bin folder of the Node to run dir's preview with, or "".
func nodeBin(dir, home string) string {
	if runtime.GOOS == "windows" || home == "" {
		return ""
	}
	installs := nodeInstalls(home)
	if len(installs) == 0 {
		return ""
	}
	want := pinnedNode(dir)
	if want == "" {
		want = nvmDefault(home)
	}
	if want == "" {
		return ""
	}
	return pickNode(installs, want)
}

// pinnedNode reads the site's Node pin, without a leading "v"; "" = none.
func pinnedNode(dir string) string {
	for _, f := range []string{".node-version", ".nvmrc", ".tool-versions"} {
		b, err := os.ReadFile(filepath.Join(dir, f))
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			line = strings.TrimSpace(line)
			if f == ".tool-versions" {
				fs := strings.Fields(line)
				if len(fs) >= 2 && fs[0] == "nodejs" {
					return strings.TrimPrefix(fs[1], "v")
				}
				continue
			}
			if line != "" && !strings.HasPrefix(line, "#") {
				return strings.TrimPrefix(line, "v")
			}
		}
	}
	return ""
}

func nvmDefault(home string) string {
	b, err := os.ReadFile(filepath.Join(home, ".nvm", "alias", "default"))
	if err != nil {
		return ""
	}
	return strings.TrimPrefix(strings.TrimSpace(string(b)), "v")
}

type nodeInstall struct {
	ver [3]int
	bin string
}

// nodeInstalls lists the Node versions the version managers and Homebrew have installed.
func nodeInstalls(home string) []nodeInstall {
	var out []nodeInstall
	scan := func(root, prefix string, bin func(dir string) string) {
		ents, err := os.ReadDir(root)
		if err != nil {
			return
		}
		for _, e := range ents {
			v, ok := parseVer(strings.TrimPrefix(e.Name(), prefix))
			if !ok {
				continue
			}
			b := bin(filepath.Join(root, e.Name()))
			if st, err := os.Stat(filepath.Join(b, "node")); err == nil && !st.IsDir() {
				out = append(out, nodeInstall{v, b})
			}
		}
	}
	plain := func(d string) string { return filepath.Join(d, "bin") }
	scan(filepath.Join(home, ".nvm", "versions", "node"), "v", plain)
	for _, fnm := range []string{
		filepath.Join(home, ".local", "share", "fnm", "node-versions"),
		filepath.Join(home, "Library", "Application Support", "fnm", "node-versions"),
		filepath.Join(home, ".fnm", "node-versions"),
	} {
		scan(fnm, "v", func(d string) string { return filepath.Join(d, "installation", "bin") })
	}
	scan(filepath.Join(home, ".volta", "tools", "image", "node"), "", plain)
	scan(filepath.Join(home, ".asdf", "installs", "nodejs"), "", plain)
	scan(filepath.Join(home, ".local", "share", "mise", "installs", "node"), "", plain)
	for _, brew := range []string{"/opt/homebrew/Cellar", "/usr/local/Cellar"} {
		ents, _ := os.ReadDir(brew)
		for _, e := range ents {
			if e.Name() == "node" || strings.HasPrefix(e.Name(), "node@") {
				scan(filepath.Join(brew, e.Name()), "", plain)
			}
		}
	}
	return out
}

// parseVer reads "22", "22.12" or "22.12.0"; a "lts/..." or other alias isn't a version.
func parseVer(s string) ([3]int, bool) {
	var v [3]int
	parts := strings.Split(strings.TrimSpace(s), ".")
	if len(parts) == 0 || len(parts) > 3 {
		return v, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// pickNode chooses for a pin: the exact version, else the newest with the same major (for "22"
// or "22.12", the newest 22 at or above it). "" = nothing installed fits.
func pickNode(installs []nodeInstall, want string) string {
	w, ok := parseVer(want)
	if !ok {
		return ""
	}
	parts := len(strings.Split(want, "."))
	sort.Slice(installs, func(i, j int) bool { return less(installs[j].ver, installs[i].ver) })
	for _, in := range installs {
		if in.ver == w && parts == 3 {
			return in.bin
		}
	}
	for _, in := range installs {
		if in.ver[0] == w[0] && !less(in.ver, w) {
			return in.bin
		}
	}
	for _, in := range installs { // an exact patch that isn't installed: the newest of its major
		if in.ver[0] == w[0] {
			return in.bin
		}
	}
	return ""
}

func less(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}
