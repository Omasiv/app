package hosts

import (
	"net"
	"strings"
)

// Kind is the kind of git host an account is for. It decides the user name
// sent with a token, and later which sign-in flow and API a host offers.
type Kind string

const (
	GitHub    Kind = "github"
	GitLab    Kind = "gitlab"
	Bitbucket Kind = "bitbucket"
	Gitea     Kind = "gitea" // also Forgejo and Codeberg
	Generic   Kind = "generic"
)

// Detect guesses the kind of host from its name (with or without a port).
// Only exact names match: a sub-domain or a look-alike is Generic.
func Detect(host string) Kind {
	name := strings.ToLower(host)
	if h, _, err := net.SplitHostPort(name); err == nil {
		name = h
	}
	// Only the public hosts are known. A self-hosted server cannot be told
	// from its name, so the caller states its kind.
	switch name {
	case "github.com":
		return GitHub
	case "gitlab.com":
		return GitLab
	case "bitbucket.org":
		return Bitbucket
	case "codeberg.org":
		return Gitea
	}
	return Generic
}

// Valid reports whether k is one of the kinds above.
func (k Kind) Valid() bool {
	switch k {
	case GitHub, GitLab, Bitbucket, Gitea, Generic:
		return true
	}
	return false
}

// GitUsername is the user name to send with a token over HTTPS: username if
// the account has one, else the kind's convention. The Bitbucket name is for
// API tokens and has not been checked against a live Bitbucket account.
func GitUsername(k Kind, username string) string {
	if username != "" {
		return username
	}
	switch k {
	case GitHub:
		return "x-access-token"
	case GitLab:
		return "oauth2"
	case Bitbucket:
		return "x-bitbucket-api-token-auth"
	}
	return "git"
}
