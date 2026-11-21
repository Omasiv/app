package fediverse

import (
	"errors"
	"net"
	"net/url"
	"strings"
)

// NormalizeInstance turns what a user typed into an instance's https origin:
// "mastodon.social", "https://mastodon.social/@alice" and "@alice@mastodon.social"
// all give "https://mastodon.social". Plain http is accepted only for a loopback host.
func NormalizeInstance(in string) (string, error) {
	s := strings.TrimSpace(in)
	scheme := "https"
	if i := strings.Index(s, "://"); i >= 0 {
		scheme = strings.ToLower(s[:i])
		s = s[i+3:]
	} else {
		s = strings.TrimPrefix(s, "@")
	}
	host := strings.SplitN(s, "/", 2)[0]
	if i := strings.LastIndex(host, "@"); i >= 0 {
		host = host[i+1:]
	}
	host = strings.ToLower(host)
	if scheme != "http" && scheme != "https" {
		return "", errors.New("the server address must start with https://")
	}
	if host == "" || strings.ContainsAny(host, " \t") {
		return "", errors.New("enter the address of your server, like mastodon.social")
	}
	u, err := url.Parse(scheme + "://" + host)
	if err != nil || u.Hostname() == "" {
		return "", errors.New("enter the address of your server, like mastodon.social")
	}
	loop := isLoopback(u.Hostname())
	if scheme == "http" && !loop {
		return "", errors.New("the server address must use https")
	}
	if !loop && !strings.Contains(u.Hostname(), ".") {
		return "", errors.New("enter the address of your server, like mastodon.social")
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
