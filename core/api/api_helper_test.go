package api

import "testing"

func TestSiteNameAndHost(t *testing.T) {
	tests := []struct{ url, name, host string }{
		{"https://github.com/example/blog.git", "blog", "github.com"},
		{"https://gitlab.com/group/sub/docs", "docs", "gitlab.com"},
		{"https://git.example.com:8443/site.git/", "site", "git.example.com"},
		{"http://127.0.0.1:5000/site", "site", "127.0.0.1"},
		{"git@github.com:example/blog.git", "blog", "github.com"},
		{"git@github.com:blog.git", "blog", "github.com"},
		{"ssh://git@GitHub.com:22/example/blog.git", "blog", "github.com"},
		{"/srv/git/site.git", "site", ""},
	}
	for _, tt := range tests {
		if got := siteName(tt.url); got != tt.name {
			t.Errorf("siteName(%q) = %q, want %q", tt.url, got, tt.name)
		}
		if got := siteHost(tt.url); got != tt.host {
			t.Errorf("siteHost(%q) = %q, want %q", tt.url, got, tt.host)
		}
	}
}

func TestNewSiteIDIsUnique(t *testing.T) {
	seen := map[string]bool{}
	for range 100 {
		id, err := newSiteID()
		if err != nil || len(id) != 16 || seen[id] {
			t.Fatalf("newSiteID = %q, %v (seen before: %v)", id, err, seen[id])
		}
		seen[id] = true
	}
}

func TestRepoKey(t *testing.T) {
	same := []string{
		"https://github.com/example/blog",
		"https://github.com/example/blog.git",
		"https://github.com/example/blog/",
		"https://GitHub.com/example/blog.git/",
		"HTTPS://github.com/example/blog",
		// The transport does not make it a different repo.
		"http://github.com/example/blog",
		"ssh://git@github.com/example/blog.git",
		"git@github.com:example/blog.git",
		"github.com:example/blog",
	}
	for _, u := range same {
		if repoKey(u) != repoKey(same[0]) {
			t.Errorf("repoKey(%q) = %q, want %q", u, repoKey(u), repoKey(same[0]))
		}
	}
	different := []string{
		"https://github.com/example/Blog", // path case matters on most hosts
		"https://github.com/other/blog",
		"https://gitlab.com/example/blog",
		"https://github.com:8443/example/blog", // another port is another server
		"git@gitlab.com:example/blog.git",
	}
	for _, u := range different {
		if repoKey(u) == repoKey(same[0]) {
			t.Errorf("repoKey(%q) matches %q, want different", u, same[0])
		}
	}
}

func TestParseRepoURLSpotsSecrets(t *testing.T) {
	tests := []struct {
		url    string
		secret bool
	}{
		{"https://github.com/example/blog.git", false},
		{"git@github.com:example/blog.git", false},
		{"ssh://git@github.com/example/blog.git", false}, // SSH user name, not a secret
		{"/srv/git/site.git", false},
		{"https://token@github.com/example/blog.git", true},
		{"https://user:pass@github.com/example/blog.git", true},
		{"HTTP://token@example.com/site", true},
		{"ssh://git:pass@github.com/example/blog.git", true},
		{"https://user:pa ss@exa mple.com/site", true}, // unparseable but has userinfo
	}
	for _, tt := range tests {
		if got := parseRepoURL(tt.url).secret; got != tt.secret {
			t.Errorf("parseRepoURL(%q).secret = %v, want %v", tt.url, got, tt.secret)
		}
	}
}
