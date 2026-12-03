package api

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
	linkTimeout      = 10 * time.Second
	linkWorkers      = 8
	linkMaxRedirects = 5
	linkFlushEvery   = 25
	linkUserAgent    = "omasiv-link-check"
)

// ExternalCheckStatus is the progress of the external link pass.
type ExternalCheckStatus struct {
	Running   bool `json:"running"`
	Done      int  `json:"done"`
	Total     int  `json:"total"`
	Cancelled bool `json:"cancelled"`
}

// linkRun is one site's external pass.
type linkRun struct {
	mu     sync.Mutex
	status ExternalCheckStatus
	cancel context.CancelFunc
}

func (r *linkRun) snapshot() ExternalCheckStatus {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.status
}

var errLocalAddress = errors.New("local address")

func isLocalIP(ip net.IP) bool {
	return ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() ||
		ip.IsLinkLocalMulticast() ||
		ip.IsUnspecified()
}

// rejectLocalDial is a net.Dialer Control hook: it refuses to connect to a
// loopback, private or link-local address, whatever name led there.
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

// newLinkClient is the client for external checks. Unless allowLocal, its
// connections to local addresses are refused at dial time.
func newLinkClient(allowLocal bool) *http.Client {
	tr := http.DefaultTransport.(*http.Transport).Clone()
	if !allowLocal {
		tr.DialContext = (&net.Dialer{Timeout: linkTimeout, KeepAlive: 30 * time.Second, Control: rejectLocalDial}).DialContext
	}
	return &http.Client{Timeout: linkTimeout, Transport: tr}
}

// isLocalHost reports hosts that must not be requested: localhost names and
// private, loopback, link-local and unspecified addresses.
func isLocalHost(host string) bool {
	h := strings.ToLower(strings.TrimSuffix(host, "."))
	if h == "localhost" || strings.HasSuffix(h, ".localhost") || strings.HasSuffix(h, ".local") ||
		strings.HasSuffix(h, ".internal") {
		return true
	}
	ip := net.ParseIP(h)
	return ip != nil && isLocalIP(ip)
}

// checkURL asks one URL whether it is alive: HEAD (GET when HEAD is refused),
// following up to five redirects itself, with no credentials and no cookies.
// A cancelled ctx gives Status "cancelled", which callers must not store.
func checkURL(ctx context.Context, c *http.Client, raw string, allowLocal bool) linkResult {
	done := func(status, detail, to string) linkResult {
		return linkResult{Status: status, Detail: detail, To: to, Checked: time.Now()}
	}
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" {
		return done("unknown", "Can't tell", "")
	}
	cc := *c
	cc.Jar = nil
	cc.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	ctx, stop := context.WithTimeout(ctx, linkTimeout)
	defer stop()

	permanent := false
	frag := u.Fragment // kept on a moved link's new address
	for hop := 0; ; hop++ {
		u.User = nil
		u.Fragment = ""
		if !allowLocal && isLocalHost(u.Hostname()) {
			return done("unknown", "Skipped: local address", "")
		}
		resp, err := doLinkRequest(ctx, &cc, http.MethodHead, u.String())
		if err == nil &&
			(resp.StatusCode == 405 || resp.StatusCode == 403 || resp.StatusCode == 501 || resp.StatusCode == 404 || resp.StatusCode == 410) {
			resp.Body.Close()
			resp, err = doLinkRequest(ctx, &cc, http.MethodGet, u.String())
		}
		if err != nil {
			return failedLink(ctx, err)
		}
		resp.Body.Close()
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
			if hop >= linkMaxRedirects {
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

func doLinkRequest(ctx context.Context, c *http.Client, method, u string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, method, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", linkUserAgent)
	return c.Do(req)
}

func failedLink(ctx context.Context, err error) linkResult {
	res := func(status, detail string) linkResult {
		return linkResult{Status: status, Detail: detail, Checked: time.Now()}
	}
	var ne net.Error
	var dns *net.DNSError
	switch {
	case errors.Is(err, errLocalAddress):
		return res("unknown", "Skipped: local address")
	case errors.Is(ctx.Err(), context.Canceled):
		return res("cancelled", "")
	case errors.Is(err, context.DeadlineExceeded) || (errors.As(err, &ne) && ne.Timeout()):
		return res("unreachable", "Timed out")
	case errors.As(err, &dns):
		return res("unreachable", "Couldn't find the server")
	default:
		return res("unreachable", "Couldn't connect")
	}
}

// StartExternalCheck checks the site's external links in the background: those
// with no result yet or one older than a week, except ignored ones. It does
// nothing when a pass is already running for the site.
func (s *Service) StartExternalCheck(siteID string) error {
	if run := s.linkRun(siteID); run != nil && run.snapshot().Running {
		return nil
	}
	scan, _, _, err := s.linkInputs(siteID)
	if err != nil {
		return err
	}
	store := s.linkStoreFor(siteID)
	results, ignored, err := store.Results()
	if err != nil {
		return err
	}
	now := s.now()
	seen := map[string]bool{}
	var urls []string
	for _, l := range scan.External {
		if seen[l.URL] || ignored[l.URL] {
			continue
		}
		seen[l.URL] = true
		if r, ok := results[l.URL]; ok && now.Sub(r.Checked) <= linkStaleAfter {
			continue
		}
		urls = append(urls, l.URL)
	}
	urls = interleaveByHost(urls)

	ctx, cancel := context.WithCancel(context.Background())
	run := &linkRun{cancel: cancel, status: ExternalCheckStatus{Running: true, Total: len(urls)}}
	s.mu.Lock()
	if cur := s.linkRuns[siteID]; cur != nil && cur.snapshot().Running {
		s.mu.Unlock()
		cancel()
		return nil
	}
	s.linkRuns[siteID] = run
	s.mu.Unlock()

	s.notifyExternalCheck(siteID)
	go s.runExternalCheck(ctx, siteID, run, store, urls)
	return nil
}

// notifyExternalCheck tells the app that a site's external link pass moved.
func (s *Service) notifyExternalCheck(siteID string) {
	if s.onExternalCheckChanged != nil {
		s.onExternalCheckChanged(siteID)
	}
}

func (s *Service) linkRun(siteID string) *linkRun {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.linkRuns[siteID]
}

// interleaveByHost orders urls so neighbours are on different hosts.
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
	out := make([]string, 0, len(urls))
	for len(out) < len(urls) {
		for _, h := range hosts {
			if q := byHost[h]; len(q) > 0 {
				out, byHost[h] = append(out, q[0]), q[1:]
			}
		}
	}
	return out
}

func hostOf(raw string) string {
	if strings.HasPrefix(raw, "//") {
		raw = "https:" + raw
	}
	if u, err := url.Parse(raw); err == nil {
		return strings.ToLower(u.Host)
	}
	return ""
}

func (s *Service) runExternalCheck(
	ctx context.Context,
	siteID string,
	run *linkRun,
	store *linkStore,
	urls []string,
) {
	defer run.cancel()
	var (
		wg      sync.WaitGroup
		pmu     sync.Mutex // guards pending
		pending = map[string]linkResult{}
		hmu     sync.Mutex
		hostSem = map[string]chan struct{}{}
	)
	flush := func(all bool) {
		pmu.Lock()
		if len(pending) == 0 || (!all && len(pending) < linkFlushEvery) {
			pmu.Unlock()
			return
		}
		batch := pending
		pending = map[string]linkResult{}
		pmu.Unlock()
		_ = store.PutAll(batch) // a failed write loses these results; the next pass asks again
	}
	hostLock := func(h string) chan struct{} {
		hmu.Lock()
		defer hmu.Unlock()
		if hostSem[h] == nil {
			hostSem[h] = make(chan struct{}, 1)
		}
		return hostSem[h]
	}
	jobs := make(chan string)
	for i := 0; i < linkWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for u := range jobs {
				sem := hostLock(hostOf(u))
				select {
				case sem <- struct{}{}:
				case <-ctx.Done():
					continue
				}
				r := checkURL(ctx, s.linkClient, u, s.allowLocalLinks)
				<-sem
				if r.Status == "cancelled" {
					continue
				}
				pmu.Lock()
				pending[u] = r
				pmu.Unlock()
				run.mu.Lock()
				run.status.Done++
				run.mu.Unlock()
				s.notifyExternalCheck(siteID)
				flush(false)
			}
		}()
	}
feed:
	for _, u := range urls {
		select {
		case jobs <- u:
		case <-ctx.Done():
			break feed
		}
	}
	close(jobs)
	wg.Wait()
	flush(true)
	run.mu.Lock()
	run.status.Running = false
	run.status.Cancelled = ctx.Err() != nil
	run.mu.Unlock()
	s.notifyExternalCheck(siteID)
}

// ExternalCheckStatus reports the site's external pass: all zero when none ran.
func (s *Service) ExternalCheckStatus(siteID string) ExternalCheckStatus {
	if run := s.linkRun(siteID); run != nil {
		return run.snapshot()
	}
	return ExternalCheckStatus{}
}

// CancelExternalCheck stops the site's running pass; what finished is kept.
func (s *Service) CancelExternalCheck(siteID string) {
	if run := s.linkRun(siteID); run != nil && run.snapshot().Running {
		run.cancel()
	}
}

// RecheckLink asks one external URL again, now, and caches the answer.
// Internal addresses are ErrNotFound: the screen re-runs CheckLinks for those.
func (s *Service) RecheckLink(siteID, raw string) (Link, error) {
	s.mu.Lock()
	_, ok := s.sites[siteID]
	s.mu.Unlock()
	if !ok || !isExternal(raw) {
		return Link{}, ErrNotFound
	}
	r := checkURL(context.Background(), s.linkClient, raw, s.allowLocalLinks)
	if err := s.linkStoreFor(siteID).Put(raw, r); err != nil {
		return Link{}, err
	}
	return Link{URL: raw, Kind: "external", Status: r.Status, Detail: r.Detail, To: r.To}, nil
}
