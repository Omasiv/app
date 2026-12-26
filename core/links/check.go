package links

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"syscall"
	"time"
)

const (
	checkTimeout      = 10 * time.Second
	checkWorkers      = 8
	checkMaxRedirects = 5
	checkUserAgent    = "omasiv-link-check"
	// StaleAfter is how old a result may be before the link should be checked again.
	StaleAfter = 7 * 24 * time.Hour
)

// Result is what a check found for one external URL. A check whose context was cancelled is not a result: Check
// does not report it, so it is not stored as one.
type Result struct {
	URL     string    `json:"url"`
	Status  string    `json:"status"` // ok, moved, broken, unreachable, unknown
	Detail  string    `json:"detail,omitempty"`
	To      string    `json:"to,omitempty"` // a permanent move's new address
	Checked time.Time `json:"checked"`
}

// CheckOptions say how a check is made. A nil HTTP gets a client that refuses local addresses when AllowLocal is
// false; a client the caller gives is used as it is.
type CheckOptions struct {
	HTTP       *http.Client
	AllowLocal bool
	Workers    int // 0: 8
	Now        func() time.Time
}

var errLocalAddress = errors.New("local address")

func isLocalIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsUnspecified()
}

// rejectLocalDial is a net.Dialer Control hook: it refuses to connect to a loopback, private or link-local address,
// whatever name led there.
func rejectLocalDial(_, address string, _ syscall.RawConn) error {
	host, _, err := net.SplitHostPort(address)
	if err != nil {
		return err
	}
	if ip := net.ParseIP(host); ip != nil && isLocalIP(ip) {
		return errLocalAddress
	}
	return nil
}

// newLinkClient is the client for external checks. Unless allowLocal, its connections to local addresses are refused
// at dial time.
func newLinkClient(allowLocal bool) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if !allowLocal {
		tr.DialContext = (&net.Dialer{Timeout: checkTimeout, KeepAlive: 30 * time.Second, Control: rejectLocalDial}).DialContext
	}
	return &http.Client{Timeout: checkTimeout, Transport: tr}
}

// isLocalHost reports hosts that must not be requested: localhost names and private, loopback, link-local and
// unspecified addresses.
func isLocalHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") || strings.HasSuffix(h, ".internal") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && isLocalIP(ip)
}

// Check asks each URL whether it is alive, with a few workers, and calls each with every result as it is known. It
// returns when every URL is done or ctx is cancelled; cancelled checks are not reported.
func Check(ctx context.Context, urls []string, o CheckOptions, each func(Result)) {
	c := o.HTTP
	if c == nil {
		c = newLinkClient(o.AllowLocal)
	}
	now := o.Now
	if now == nil {
		now = time.Now
	}
	workers := o.Workers
	if workers <= 0 {
		workers = checkWorkers
	}
	queue := make(chan string)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range queue {
				r, ok := checkURL(ctx, c, u, o.AllowLocal, now)
				if ok {
					each(r)
				}
			}
		}()
	}
	for _, u := range interleaveByHost(urls) {
		select {
		case <-ctx.Done():
		case queue <- u:
		}
		if ctx.Err() != nil {
			break
		}
	}
	close(queue)
	wg.Wait()
}

// interleaveByHost orders URLs so that consecutive ones go to different hosts where possible, so a host with many links
// is not hit all at once.
func interleaveByHost(urls []string) []string {
	byHost := map[string][]string{}
	var hosts []string
	for _, u := range urls {
		h := hostOf(u)
		if _, ok := byHost[h]; !ok {
			hosts = append(hosts, h)
		}
		byHost[h] = append(byHost[h], u)
	}
	sort.Strings(hosts)
	var out []string
	for more := true; more; {
		more = false
		for _, h := range hosts {
			if q := byHost[h]; len(q) > 0 {
				out = append(out, q[0])
				byHost[h] = q[1:]
				more = more || len(q) > 1
			}
		}
	}
	return out
}

func hostOf(raw string) string {
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return strings.ToLower(u.Hostname())
}

// checkURL asks one URL whether it is alive: HEAD (GET when HEAD is refused), following up to five redirects itself,
// with no credentials and no cookies. The bool is false when the check was cancelled.
func checkURL(ctx context.Context, c *http.Client, raw string, allowLocal bool, now func() time.Time) (Result, bool) {
	done := func(status, detail, to string) (Result, bool) {
		return Result{URL: raw, Status: status, Detail: detail, To: to, Checked: now()}, true
	}
	full := raw // the result keeps the address as the link has it
	if strings.HasPrefix(full, "//") {
		full = "https:" + full
	}
	u, err := url.Parse(full)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return done("unknown", "Can't tell", "")
	}
	cc := *c
	cc.Jar = nil
	cc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	ctx, stop := context.WithTimeout(ctx, checkTimeout)
	defer stop()
	permanent := false
	frag := u.Fragment // kept on a moved link's new address
	for hop := 0; ; hop++ {
		u.User = nil
		u.Fragment = ""
		if !allowLocal && isLocalHost(u.Hostname()) {
			return done("unknown", "Skipped: local address", "")
		}
		resp, err := doCheckRequest(ctx, &cc, http.MethodHead, u.String())
		if err == nil && (resp.StatusCode == 405 || resp.StatusCode == 403 || resp.StatusCode == 501 ||
			resp.StatusCode == 404 || resp.StatusCode == 410) {
			_ = resp.Body.Close()
			resp, err = doCheckRequest(ctx, &cc, http.MethodGet, u.String())
		}
		if err != nil {
			if errors.Is(ctx.Err(), context.Canceled) {
				return Result{}, false
			}
			return done(failedCheck(err))
		}
		_ = resp.Body.Close()
		code := resp.StatusCode
		switch {
		case code >= 300 && code < 400:
			loc, lerr := resp.Location()
			if lerr != nil {
				return done("unreachable", fmt.Sprintf("Bad redirect (%d)", code), "")
			}
			if hop == 0 && (code == 301 || code == 308) {
				permanent = true
			}
			if hop >= checkMaxRedirects {
				return done("unreachable", "Too many redirects", "")
			}
			if loc.Scheme != "http" && loc.Scheme != "https" {
				return done("unknown", "Can't tell", "")
			}
			u = loc
		case code >= 200 && code < 300:
			if permanent {
				u.User = nil
				if frag != "" {
					u.Fragment = frag
				}
				return done("moved", "Moved permanently", u.String())
			}
			return done("ok", "", "")
		case code == 404 || code == 410:
			return done("broken", fmt.Sprint(code), "")
		case code >= 500:
			return done("unreachable", fmt.Sprint(code), "")
		default: // 401, 403, 429, 999, other 4xx: the server will not say
			return done("unknown", fmt.Sprintf("Can't tell (%d)", code), "")
		}
	}
}

func doCheckRequest(ctx context.Context, c *http.Client, method, u string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", checkUserAgent)
	return c.Do(req)
}

// failedCheck says why a request got no answer: a status and a detail, and no new address.
func failedCheck(err error) (status, detail, to string) {
	var ne net.Error
	var dns *net.DNSError
	switch {
	case errors.Is(err, errLocalAddress):
		return "unknown", "Skipped: local address", ""
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()):
		return "unreachable", "Timed out", ""
	case errors.As(err, &dns):
		return "unreachable", "Couldn't find the server", ""
	default:
		return "unreachable", "Couldn't connect", ""
	}
}

// Apply fills in the external links among ls from results the shell kept: the status, detail and new address of each
// link's URL. A URL with no result is "unchecked"; a result older than StaleAfter is marked stale; an ignored URL is
// marked ignored. Internal links are returned as they are.
func Apply(ls []Link, results map[string]Result, ignored map[string]bool, now time.Time) []Link {
	out := make([]Link, len(ls))
	copy(out, ls)
	for i := range out {
		l := &out[i]
		if l.Kind != "external" {
			continue
		}
		l.Ignored = ignored[l.URL]
		r, ok := results[l.URL]
		if !ok {
			l.Status = "unchecked"
			continue
		}
		l.Status, l.Detail, l.To = r.Status, r.Detail, r.To
		l.Stale = now.Sub(r.Checked) > StaleAfter
	}
	return out
}

// ToCheck lists the external URLs a check should ask now: the ones with no result, or an old one. Neighbours are on
// different hosts where possible, so a check made in parts does not ask one host for a whole part.
func (x *Index) ToCheck(results map[string]Result, ignored map[string]bool, now time.Time) []string {
	var out []string
	for _, u := range x.ExternalURLs(ignored) {
		if r, ok := results[u]; !ok || now.Sub(r.Checked) > StaleAfter {
			out = append(out, u)
		}
	}
	return interleaveByHost(out)
}

// ExternalURLs lists each distinct external URL in the index, sorted, skipping the ones marked ignored.
func (x *Index) ExternalURLs(ignored map[string]bool) []string {
	seen := map[string]bool{}
	var out []string
	var paths []string
	for p := range x.outgoing {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	for _, p := range paths {
		for _, l := range x.outgoing[p] {
			if l.Kind != "external" || seen[l.URL] || ignored[l.URL] {
				continue
			}
			seen[l.URL] = true
			out = append(out, l.URL)
		}
	}
	return out
}
