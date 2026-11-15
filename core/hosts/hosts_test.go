package hosts_test

import (
	"testing"

	"github.com/webxsid/pressroom/core/hosts"
)

func TestDetect(t *testing.T) {
	cases := []struct {
		host string
		want hosts.Kind
	}{
		{"github.com", hosts.GitHub},
		{"GITHUB.COM", hosts.GitHub},
		{"github.com:443", hosts.GitHub},
		{"gitlab.com", hosts.GitLab},
		{"bitbucket.org", hosts.Bitbucket},
		{"codeberg.org", hosts.Gitea},
		{"gitlab.example.com", hosts.Generic},
		{"git.example.org", hosts.Generic},
		{"127.0.0.1:8080", hosts.Generic},
		{"[::1]:8080", hosts.Generic},
		{"", hosts.Generic},
		{"notgithub.com", hosts.Generic},
		{"github.com.evil.example", hosts.Generic},
		{"www.github.com", hosts.Generic},
	}
	for _, c := range cases {
		if got := hosts.Detect(c.host); got != c.want {
			t.Errorf("Detect(%q) = %q, want %q", c.host, got, c.want)
		}
	}
}

func TestGitUsername(t *testing.T) {
	cases := []struct {
		kind     hosts.Kind
		username string
		want     string
	}{
		{hosts.GitHub, "", "x-access-token"},
		{hosts.GitLab, "", "oauth2"},
		{hosts.Bitbucket, "", "x-bitbucket-api-token-auth"},
		{hosts.Gitea, "", "git"},
		{hosts.Generic, "", "git"},
		{hosts.Kind("svn"), "", "git"},
		{hosts.GitHub, "sid", "sid"},
		{hosts.Bitbucket, "sid", "sid"},
		{hosts.Generic, "sid", "sid"},
	}
	for _, c := range cases {
		if got := hosts.GitUsername(c.kind, c.username); got != c.want {
			t.Errorf("GitUsername(%q, %q) = %q, want %q", c.kind, c.username, got, c.want)
		}
	}
}

func TestKindValid(t *testing.T) {
	for _, k := range []hosts.Kind{hosts.GitHub, hosts.GitLab, hosts.Bitbucket, hosts.Gitea, hosts.Generic} {
		if !k.Valid() {
			t.Errorf("%q.Valid() = false", k)
		}
	}
	for _, k := range []hosts.Kind{"", "svn", "GitHub"} {
		if k.Valid() {
			t.Errorf("%q.Valid() = true", k)
		}
	}
}
