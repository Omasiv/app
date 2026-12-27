package atproto

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/repo"
)

// Request is one XRPC call: a JSON body, or raw bytes with their type, and query parameters.
type Request struct {
	Method, NSID string
	Query        url.Values
	Body         any
	Raw          []byte
	RawType      string
	// MaxAnswer is the most bytes that are read of the answer; 0 is 4 MiB.
	MaxAnswer int64
}

// XRPCError is a failed XRPC answer. Code is the PDS's error name ("RecordNotFound", "ExpiredToken").
type XRPCError struct {
	Status  int
	Code    string
	Message string
}

func (e *XRPCError) Error() string {
	if e.Code != "" {
		return fmt.Sprintf("the PDS answered %d: %s", e.Status, e.Code)
	}
	return fmt.Sprintf("the PDS answered %d", e.Status)
}

// Do makes an authenticated XRPC call and decodes its JSON answer into out (nil to ignore it). It
// retries once with a DPoP nonce the PDS asks for, and once after a refresh when the token is refused.
// It returns the session, updated if either happened.
func (c *Client) Do(ctx context.Context, s Session, r Request, out any) (Session, error) {
	return c.do(ctx, s, r, out, false, false)
}

func (c *Client) do(ctx context.Context, s Session, r Request, out any, nonceRetried, refreshed bool) (Session, error) {
	endpoint, err := xrpcEndpoint(s.Identity.PDS, r.NSID)
	if err != nil {
		return s, err
	}
	target := endpoint
	if len(r.Query) > 0 {
		target += "?" + r.Query.Encode()
	}
	var payload io.Reader
	switch {
	case r.Raw != nil:
		payload = bytes.NewReader(r.Raw)
	case r.Body != nil:
		data, err := json.Marshal(r.Body)
		if err != nil {
			return s, &repo.Error{Code: repo.CodeInvalid, Err: err}
		}
		payload = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, r.Method, target, payload)
	if err != nil {
		return s, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	switch {
	case r.Raw != nil:
		req.Header.Set("Content-Type", r.RawType)
	case r.Body != nil:
		req.Header.Set("Content-Type", "application/json")
	}
	proof, err := s.dpop.resourceProof(r.Method, endpoint, s.DPoPNonce, s.AccessToken)
	if err != nil {
		return s, err
	}
	req.Header.Set("Authorization", "DPoP "+s.AccessToken)
	req.Header.Set("DPoP", proof)
	resp, err := c.noRedirect().Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return s, ctx.Err()
		}
		return s, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not reach the PDS")}
	}
	defer func() { _ = resp.Body.Close() }()
	most := r.MaxAnswer
	if most <= 0 {
		most = 4 << 20
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, most))
	if err != nil {
		return s, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("could not read the PDS's answer")}
	}
	nonce := resp.Header.Get("DPoP-Nonce")
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		xe := xrpcErr(resp.StatusCode, data)
		if nonce != "" && !nonceRetried &&
			(strings.Contains(resp.Header.Get("WWW-Authenticate"), "use_dpop_nonce") || xe.Code == "use_dpop_nonce") {
			s.DPoPNonce = nonce
			return c.do(ctx, s, r, out, true, refreshed)
		}
		if resp.StatusCode == http.StatusUnauthorized && !refreshed && s.RefreshToken != "" &&
			(xe.Code == "ExpiredToken" || xe.Code == "InvalidToken" ||
				strings.Contains(resp.Header.Get("WWW-Authenticate"), "invalid_token")) {
			updated, err := c.Refresh(ctx, s)
			if err != nil {
				return s, err
			}
			return c.do(ctx, updated, r, out, false, true)
		}
		return s, posterr.FromResponse(resp, time.Now(), xe)
	}
	if nonce != "" {
		s.DPoPNonce = nonce
	}
	if out != nil && len(data) > 0 {
		if err := json.Unmarshal(data, out); err != nil {
			return s, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("the PDS's answer is not the expected JSON")}
		}
	}
	return s, nil
}

// xrpcEndpoint is the XRPC URL for an NSID on a PDS. The NSID must not carry a path.
func xrpcEndpoint(pds, nsid string) (string, error) {
	u, err := url.Parse(pds)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", invalid("the PDS address is not a URL")
	}
	if nsid == "" || strings.ContainsAny(nsid, "/?#") {
		return "", invalid("the XRPC method name is not valid")
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/xrpc/" + nsid
	u.RawQuery, u.Fragment = "", ""
	return u.String(), nil
}

// xrpcErr reads a failed answer. The message is the PDS's own, never the request.
func xrpcErr(status int, data []byte) *XRPCError {
	e := &XRPCError{Status: status}
	var w struct {
		Code    string `json:"error"`
		Message string `json:"message"`
	}
	if json.Unmarshal(data, &w) == nil {
		e.Code, e.Message = w.Code, w.Message
	}
	return e
}
