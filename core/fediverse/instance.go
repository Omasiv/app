package fediverse

import (
	"net"
	"net/url"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

var errAddress = &repo.Error{Code: repo.CodeInvalid, Err: errString("enter the address of your server, like mastodon.social")}

// NormalizeInstance turns what the user typed into an instance's origin: "mastodon.social",
// "https://mastodon.social/@alice" and "@alice@mastodon.social" all give "https://mastodon.social".
// Plain http is accepted only for a loopback host.
func NormalizeInstance(in string) (string, error) {
	s := strings.TrimSpace(in)
	scheme := "https"
	if i := strings.Index(s, "://"); i >= 0 {
		scheme = strings.ToLower(s[:i])
		s = s[i+3:]
	} else {
		s = strings.TrimPrefix(s, "@")
	}
	if scheme != "http" && scheme != "https" {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: errString("the server address must start with https://")}
	}
	host := strings.SplitN(s, "/", 2)[0]
	if i := strings.LastIndex(host, "@"); i >= 0 {
		host = host[i+1:]
	}
	host = strings.ToLower(host)
	if host == "" || strings.ContainsAny(host, " \t") {
		return "", errAddress
	}
	u, err := url.Parse(scheme + "://" + host)
	if err != nil || u.Hostname() == "" {
		return "", errAddress
	}
	loop := isLoopback(u.Hostname())
	if scheme == "http" && !loop {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: errString("the server address must use https")}
	}
	if !loop && !strings.Contains(u.Hostname(), ".") {
		return "", errAddress
	}
	port := u.Port()
	if (scheme == "https" && port == "443") || (scheme == "http" && port == "80") {
		port = "" // the scheme's default port is not part of the origin
	}
	h := u.Hostname()
	if strings.Contains(h, ":") {
		h = "[" + h + "]"
	}
	if port != "" {
		h += ":" + port
	}
	return scheme + "://" + h, nil
}

func isLoopback(h string) bool {
	if h == "localhost" {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && ip.IsLoopback()
}

// FullAcct adds the server to an account name that has none, as a server gives its own accounts.
func FullAcct(acct, instance string) string {
	u, err := url.Parse(instance)
	if acct == "" || strings.Contains(acct, "@") || err != nil || u.Host == "" {
		return acct
	}
	return acct + "@" + u.Host
}

// SameAcct says whether two names on an instance are one account, each with or without its server.
func SameAcct(a, b, instance string) bool {
	return strings.EqualFold(FullAcct(a, instance), FullAcct(b, instance))
}
