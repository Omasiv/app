package fediverse

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/Omasiv/app/core/posterr"
	"github.com/Omasiv/app/core/repo"
)

// requestTimeout bounds one API call; an upload gets uploadTimeout.
const (
	requestTimeout = 20 * time.Second
	uploadTimeout  = 60 * time.Second
	// mediaPolls is how many seconds to wait for a processing image (about 20 s).
	mediaPolls = 20
	// maxAnswer bounds an answer. A long thread is several MiB.
	maxAnswer = 32 << 20
)

type mastodon struct {
	base  string
	token string
	hc    *http.Client
}

// NewMastodon returns a Provider for a Mastodon-API server. instance is its https origin, as
// NormalizeInstance returns it. A nil client is a default one.
func NewMastodon(instance, token string, hc *http.Client) Provider {
	if hc == nil {
		hc = &http.Client{Timeout: requestTimeout}
	}
	return &mastodon{base: strings.TrimRight(instance, "/"), token: token, hc: hc}
}

// call makes one JSON request and returns the status. Error text carries the server's status and a
// little of its message, never the token or the request body.
func (m *mastodon) call(ctx context.Context, method, path string, body any, hdr map[string]string, out any) (int, error) {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return 0, &repo.Error{Code: repo.CodeInvalid, Err: err}
		}
		rd = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, m.base+path, rd)
	if err != nil {
		return 0, &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	req.Header.Set("Authorization", "Bearer "+m.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range hdr {
		req.Header.Set(k, v)
	}
	resp, err := m.hc.Do(req)
	if err != nil {
		return 0, networkError(ctx, method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if err := statusError(resp, method, path); err != nil {
		return resp.StatusCode, err
	}
	if out != nil {
		if err := json.NewDecoder(io.LimitReader(resp.Body, maxAnswer)).Decode(out); err != nil {
			return resp.StatusCode, &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("%s %s: invalid answer: %w", method, path, posterr.ErrAnswer)}
		}
	}
	return resp.StatusCode, nil
}

// statusError maps a failed answer to a core code. 403, 404 and 410 mean the post is not visible
// to this account; 401 means the token was refused.
func statusError(resp *http.Response, method, path string) error {
	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent:
		return nil
	case http.StatusUnauthorized:
		return ErrUnauthorized
	case http.StatusNotFound, http.StatusForbidden, http.StatusGone:
		return ErrNotFound
	}
	if resp.StatusCode/100 == 2 {
		return nil
	}
	msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
	return posterr.FromResponse(resp, time.Now(), &repo.Error{Code: repo.CodeNetwork,
		Err: fmt.Errorf("%s %s: %s: %s", method, path, resp.Status, bytes.TrimSpace(msg))})
}

func networkError(ctx context.Context, method, path string, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return &repo.Error{Code: repo.CodeNetwork, Err: fmt.Errorf("%s %s: %w", method, path, err)}
}

func (m *mastodon) Instance(ctx context.Context) (InstanceInfo, error) {
	var v struct {
		Configuration struct {
			Statuses struct {
				MaxCharacters            int `json:"max_characters"`
				CharactersReservedPerURL int `json:"characters_reserved_per_url"`
			} `json:"statuses"`
		} `json:"configuration"`
	}
	if _, err := m.call(ctx, http.MethodGet, "/api/v2/instance", nil, nil, &v); err != nil {
		return InstanceInfo{}, err
	}
	st := v.Configuration.Statuses
	if st.MaxCharacters == 0 {
		st.MaxCharacters = 500
	}
	if st.CharactersReservedPerURL == 0 {
		st.CharactersReservedPerURL = 23
	}
	return InstanceInfo{MaxChars: st.MaxCharacters, URLChars: st.CharactersReservedPerURL}, nil
}

type apiAccount struct {
	ID          string `json:"id"`
	Acct        string `json:"acct"`
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
}

func (m *mastodon) Verify(ctx context.Context) (Account, error) {
	var a apiAccount
	if _, err := m.call(ctx, http.MethodGet, "/api/v1/accounts/verify_credentials", nil, nil, &a); err != nil {
		return Account{}, err
	}
	return Account(a), nil
}

func (m *mastodon) Post(ctx context.Context, in PostInput) (Post, error) {
	body := map[string]any{"status": in.Text, "visibility": in.Visibility}
	if in.Language != "" {
		body["language"] = in.Language
	}
	if len(in.Media)+len(in.MediaIDs) > 0 {
		ids := make([]string, 0, len(in.Media)+len(in.MediaIDs))
		for _, md := range in.Media {
			id, err := m.UploadMedia(ctx, md)
			if err != nil {
				return Post{}, err
			}
			ids = append(ids, id)
		}
		body["media_ids"] = append(ids, in.MediaIDs...)
	}
	hdr := map[string]string{}
	if in.IdempotencyKey != "" {
		hdr["Idempotency-Key"] = in.IdempotencyKey
	}
	var v struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if _, err := m.call(ctx, http.MethodPost, "/api/v1/statuses", body, hdr, &v); err != nil {
		return Post{}, err
	}
	return Post{ID: v.ID, URL: v.URL}, nil
}

func (m *mastodon) Own(ctx context.Context, accountID string) ([]OwnPost, error) {
	var v []struct {
		ID      string `json:"id"`
		URL     string `json:"url"`
		Content string `json:"content"`
	}
	if err := m.Statuses(ctx, accountID, url.Values{"limit": {"40"}, "exclude_reblogs": {"true"}}, &v); err != nil {
		return nil, err
	}
	out := make([]OwnPost, 0, len(v))
	for _, p := range v {
		out = append(out, OwnPost{Post: Post{ID: p.ID, URL: p.URL}, HTML: p.Content})
	}
	return out, nil
}

func (m *mastodon) Statuses(ctx context.Context, accountID string, q url.Values, out any) error {
	_, err := m.call(ctx, http.MethodGet, "/api/v1/accounts/"+url.PathEscape(accountID)+"/statuses?"+q.Encode(), nil, nil, out)
	return err
}

func (m *mastodon) Home(ctx context.Context, q url.Values, out any) error {
	_, err := m.call(ctx, http.MethodGet, "/api/v1/timelines/home?"+q.Encode(), nil, nil, out)
	return err
}

func (m *mastodon) Status(ctx context.Context, id string, out any) error {
	_, err := m.call(ctx, http.MethodGet, "/api/v1/statuses/"+url.PathEscape(id), nil, nil, out)
	return err
}

func (m *mastodon) Context(ctx context.Context, id string, out any) error {
	_, err := m.call(ctx, http.MethodGet, "/api/v1/statuses/"+url.PathEscape(id)+"/context", nil, nil, out)
	return err
}

func (m *mastodon) Favourite(ctx context.Context, id string, on bool) error {
	action := "/unfavourite"
	if on {
		action = "/favourite"
	}
	status, err := m.call(ctx, http.MethodPost, "/api/v1/statuses/"+url.PathEscape(id)+action, nil, nil, nil)
	if status == http.StatusForbidden {
		return ErrNoLikeScope
	}
	return err
}

func (m *mastodon) Reply(ctx context.Context, in ReplyInput, out any) error {
	body := map[string]any{"status": in.Text, "in_reply_to_id": in.To, "visibility": in.Visibility}
	if in.Warning != "" {
		body["spoiler_text"] = in.Warning
	}
	if len(in.MediaIDs) > 0 {
		body["media_ids"] = in.MediaIDs
	}
	hdr := map[string]string{}
	if in.IdempotencyKey != "" {
		hdr["Idempotency-Key"] = in.IdempotencyKey
	}
	_, err := m.call(ctx, http.MethodPost, "/api/v1/statuses", body, hdr, out)
	return err
}

// UploadMedia sends one image and waits, for up to mediaPolls seconds, while the server processes
// it (a 202 answer). It returns the media ID.
func (m *mastodon) UploadMedia(ctx context.Context, md Media) (string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreatePart(map[string][]string{
		"Content-Disposition": {`form-data; name="file"; filename="image"`},
		"Content-Type":        {md.MIME},
	})
	if err != nil {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	if _, err := part.Write(md.Data); err != nil {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	if md.Alt != "" {
		if err := w.WriteField("description", md.Alt); err != nil {
			return "", &repo.Error{Code: repo.CodeInvalid, Err: err}
		}
	}
	if err := w.Close(); err != nil {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	uctx, cancel := context.WithTimeout(ctx, uploadTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(uctx, http.MethodPost, m.base+"/api/v2/media", &buf)
	if err != nil {
		return "", &repo.Error{Code: repo.CodeInvalid, Err: err}
	}
	req.Header.Set("Authorization", "Bearer "+m.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := m.hc.Do(req)
	if err != nil {
		return "", networkError(uctx, http.MethodPost, "/api/v2/media", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode == http.StatusForbidden {
		return "", ErrNoMediaScope
	}
	if err := statusError(resp, http.MethodPost, "/api/v2/media"); err != nil {
		return "", err
	}
	var v struct {
		ID  string  `json:"id"`
		URL *string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&v); err != nil || v.ID == "" {
		return "", &repo.Error{Code: repo.CodeNetwork, Err: errors.New("upload an image: no media ID")}
	}
	if resp.StatusCode != http.StatusAccepted {
		return v.ID, nil
	}
	seg := url.PathEscape(v.ID)
	for i := 0; i < mediaPolls && (v.URL == nil || *v.URL == ""); i++ {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Second):
		}
		v.URL = nil
		status, err := m.call(ctx, http.MethodGet, "/api/v1/media/"+seg, nil, nil, &v)
		if err != nil {
			return "", err
		}
		if status != http.StatusAccepted {
			break
		}
	}
	return v.ID, nil
}
