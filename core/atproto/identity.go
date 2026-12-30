package atproto

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

// Identity is an account: its handle (may be empty when known only by DID), DID and PDS.
type Identity struct {
	Handle string
	DID    string
	PDS    string
}

// handleService is Bluesky's public service that finds a handle's account, without a sign-in.
const handleService = "https://public.api.bsky.app/xrpc/com.atproto.identity.resolveHandle?handle="

// TXTLookup answers DNS TXT records for a name. Tests pass a fake; nil uses the system resolver.
type TXTLookup func(ctx context.Context, name string) ([]string, error)

var handlePattern = regexp.MustCompile(
	`^([a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?\.)+` +
		`[a-zA-Z]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$`,
)

// normalizeHandle trims, drops a leading @ and lower-cases a handle.
func normalizeHandle(handle string) string {
	return strings.ToLower(strings.TrimPrefix(strings.TrimSpace(handle), "@"))
}

func validateHandle(handle string) error {
	if len(handle) < 1 || len(handle) > 255 || !handlePattern.MatchString(handle) {
		return invalid("invalid handle")
	}
	return nil
}

// ResolveHandle finds the DID and PDS of a handle, checking that the DID document names the handle.
// It asks DNS (_atproto TXT), then the handle's own site (/.well-known/atproto-did), then Bluesky (ADR 0271). On a phone the
// DNS question always fails: Go reads its servers from /etc/resolv.conf, which is not there.
func (c *Client) ResolveHandle(ctx context.Context, handle string) (Identity, error) {
	handle = normalizeHandle(handle)
	if err := validateHandle(handle); err != nil {
		return Identity{}, err
	}
	did, err := c.resolveHandleDNS(ctx, handle)
	if err != nil {
		did, err = c.resolveHandleHTTPS(ctx, handle)
	}
	if err != nil {
		did, err = c.resolveHandleBluesky(ctx, handle)
	}
	if err != nil {
		return Identity{}, &repo.Error{Code: repo.CodeNotFound, Err: fmt.Errorf("resolve handle %s: %w", handle, err)}
	}
	doc, err := c.resolveDID(ctx, did)
	if err != nil {
		return Identity{}, err
	}
	if doc.ID != did || !slices.Contains(doc.AlsoKnownAs, "at://"+handle) {
		return Identity{}, invalid("the DID document does not name this handle")
	}
	pds, err := findPDS(doc)
	if err != nil {
		return Identity{}, err
	}
	return Identity{Handle: handle, DID: did, PDS: pds}, nil
}

// ResolveDID finds the PDS of an account known by its DID. The handle is left empty: a DID document's
// claim of one is not verified here.
func (c *Client) ResolveDID(ctx context.Context, did string) (Identity, error) {
	if !isSupportedDID(did) {
		return Identity{}, invalid("unsupported DID")
	}
	doc, err := c.resolveDID(ctx, did)
	if err != nil {
		return Identity{}, err
	}
	pds, err := findPDS(doc)
	if err != nil {
		return Identity{}, err
	}
	return Identity{DID: did, PDS: pds}, nil
}

func (c *Client) resolveHandleHTTPS(ctx context.Context, handle string) (string, error) {
	body, err := c.getBody(ctx, "https://"+handle+"/.well-known/atproto-did", 2048)
	if err != nil {
		return "", err
	}
	did := strings.TrimSpace(string(body))
	if !isSupportedDID(did) {
		return "", fmt.Errorf("the handle's well-known file names no DID")
	}
	return did, nil
}

// resolveHandleBluesky asks Bluesky's public service, which can ask DNS. ResolveHandle checks its answer with the account's own
// document, so a wrong one is refused.
func (c *Client) resolveHandleBluesky(ctx context.Context, handle string) (string, error) {
	body, err := c.getBody(ctx, handleService+url.QueryEscape(handle), 2048)
	if err != nil {
		return "", err
	}
	var out struct {
		DID string `json:"did"`
	}
	if err := json.Unmarshal(body, &out); err != nil || !isSupportedDID(out.DID) {
		return "", errors.New("no account with this handle on Bluesky")
	}
	return out.DID, nil
}

func (c *Client) resolveHandleDNS(ctx context.Context, handle string) (string, error) {
	records, err := c.lookupTXT(ctx, "_atproto."+handle)
	if err != nil {
		return "", err
	}
	return parseHandleDNSRecords(records)
}

// parseHandleDNSRecords finds the single supported did= record among TXT records.
func parseHandleDNSRecords(records []string) (string, error) {
	var did string
	for _, record := range records {
		value, found := strings.CutPrefix(record, "did=")
		if !found || !isSupportedDID(value) {
			continue
		}
		if did != "" {
			return "", fmt.Errorf("multiple DID records in DNS")
		}
		did = value
	}
	if did == "" {
		return "", fmt.Errorf("no DID in DNS TXT records")
	}
	return did, nil
}

type didDocument struct {
	ID          string       `json:"id"`
	AlsoKnownAs []string     `json:"alsoKnownAs"`
	Service     []didService `json:"service"`
}

type didService struct {
	ID              string `json:"id"`
	Type            string `json:"type"`
	ServiceEndpoint string `json:"serviceEndpoint"`
}

// resolveDID fetches a DID document: did:plc from the PLC directory, did:web from its host.
func (c *Client) resolveDID(ctx context.Context, did string) (didDocument, error) {
	var u string
	switch {
	case strings.HasPrefix(did, "did:plc:"):
		u = "https://plc.directory/" + did
	case strings.HasPrefix(did, "did:web:"):
		host := strings.TrimPrefix(did, "did:web:")
		if host == "" || strings.Contains(host, ":") {
			return didDocument{}, invalid("unsupported did:web")
		}
		u = "https://" + host + "/.well-known/did.json"
	default:
		return didDocument{}, invalid("unsupported DID method")
	}
	body, err := c.getBody(ctx, u, 1<<20)
	if err != nil {
		return didDocument{}, err
	}
	var doc didDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return didDocument{}, &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("decode DID document: %w", err)}
	}
	return doc, nil
}

// findPDS returns the account's PDS endpoint from its DID document.
func findPDS(doc didDocument) (string, error) {
	for _, s := range doc.Service {
		if s.Type != "AtprotoPersonalDataServer" || !strings.HasSuffix(s.ID, "#atproto_pds") {
			continue
		}
		if err := validatePDSEndpoint(s.ServiceEndpoint); err != nil {
			continue
		}
		return strings.TrimSuffix(s.ServiceEndpoint, "/"), nil
	}
	return "", invalid("the DID document names no usable PDS")
}

// validatePDSEndpoint accepts an https origin with a host and no userinfo, query, fragment or path.
func validatePDSEndpoint(pds string) error {
	u, err := url.Parse(pds)
	if err != nil || u.Scheme != "https" || u.Host == "" || u.User != nil ||
		u.RawQuery != "" || u.Fragment != "" || (u.Path != "" && u.Path != "/") {
		return invalid("the PDS must be an https origin")
	}
	if net.ParseIP(u.Hostname()) == nil && strings.ContainsAny(u.Hostname(), " \t\n\r") {
		return invalid("the PDS must have a valid host")
	}
	return nil
}

func isSupportedDID(did string) bool {
	return did == strings.TrimSpace(did) &&
		(strings.HasPrefix(did, "did:plc:") || strings.HasPrefix(did, "did:web:"))
}

func (c *Client) lookupTXT(ctx context.Context, name string) ([]string, error) {
	if c.txt != nil {
		return c.txt(ctx, name)
	}
	return net.DefaultResolver.LookupTXT(ctx, name)
}

// getBody fetches a document over HTTPS, bounded and without redirects.
func (c *Client) getBody(ctx context.Context, u string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	resp, err := c.noRedirect().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not reach " + hostOf(u))}
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, &repo.Error{Code: repo.CodeNotFound, Err: fmt.Errorf("%s answered %d", hostOf(u), resp.StatusCode)}
	}
	return io.ReadAll(io.LimitReader(resp.Body, limit))
}

func hostOf(u string) string {
	if p, err := url.Parse(u); err == nil {
		return p.Host
	}
	return "the server"
}

// invalid is a bad input from the caller or a document that does not meet the rules.
func invalid(msg string) error {
	return &repo.Error{Code: repo.CodeInvalid, Err: errString(msg)}
}

type errString string

func (e errString) Error() string { return string(e) }
