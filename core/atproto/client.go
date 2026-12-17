package atproto

import (
	"net/http"
	"time"
)

// Client makes atproto calls. It holds no sessions; see the package doc.
type Client struct {
	http *http.Client
	txt  TXTLookup
}

// Options configures a Client. Both fields are optional.
type Options struct {
	// HTTP is the transport for every call. Nil means a 20-second client.
	HTTP *http.Client
	// LookupTXT answers the _atproto DNS records for handle resolution. Nil uses the system resolver.
	LookupTXT TXTLookup
}

// New returns a Client.
func New(opts Options) *Client {
	hc := opts.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	return &Client{http: hc, txt: opts.LookupTXT}
}

// noRedirect is the transport for calls whose answer must come from the host named: a redirect would
// carry a signed request, or a token, to a host it was never sent to.
func (c *Client) noRedirect() *http.Client {
	cp := *c.http
	cp.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	return &cp
}
