package deploy

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/repo"
)

// client is the HTTP side shared by the providers. The base URL is a field so tests point it at a
// fake server; the real providers set it to the host's API.
type client struct {
	base string
	http *http.Client
}

func newClient(base string) client {
	return client{base: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 30 * time.Second}}
}

// getJSON sends a GET with a bearer token and decodes the JSON body into out. Query values are
// added to the path.
func (c client) getJSON(ctx context.Context, token, path string, query url.Values, out any) error {
	u := c.base + path
	if len(query) > 0 {
		u += "?" + query.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return &repo.Error{Code: repo.CodeNetwork, Err: err}
	}
	defer func() { _ = resp.Body.Close() }()
	if err := statusError(resp); err != nil {
		return err
	}
	if out == nil {
		return nil
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out); err != nil {
		return &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("decode %s: %w", path, err)}
	}
	return nil
}

// statusError maps an HTTP status to a core code. The message never carries the token: it is the
// host's status text, not the request.
func statusError(resp *http.Response) error {
	switch {
	case resp.StatusCode == http.StatusUnauthorized, resp.StatusCode == http.StatusForbidden:
		return &repo.Error{Code: repo.CodeAuth, Err: fmt.Errorf("host refused the token: %s", resp.Status)}
	case resp.StatusCode == http.StatusNotFound:
		return &repo.Error{Code: repo.CodeNotFound, Err: fmt.Errorf("not found: %s", resp.Status)}
	case resp.StatusCode >= 300:
		return &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("host answered %s", resp.Status)}
	}
	return nil
}

// userAccount is the account of a host whose tokens belong to one user. An answer without an ID is an
// error: two tokens are compared by it.
func userAccount(id, name, email string) ([]Account, error) {
	if id == "" {
		return nil, &repo.Error{Code: repo.CodeNetwork, Err: errors.New("the host did not say who the token belongs to")}
	}
	if name == "" {
		name = email
	}
	if name == "" {
		name = id
	}
	return []Account{{ID: id, Name: name}}, nil
}
