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
	"strings"
	"time"
)

type mastodon struct {
	base  string
	token string
	hc    *http.Client
}

// NewMastodon returns a Provider for a Mastodon-API server. instance is its https origin.
func NewMastodon(instance, token string, hc *http.Client) Provider {
	if hc == nil {
		hc = &http.Client{Timeout: 20 * time.Second}
	}
	return &mastodon{base: strings.TrimRight(instance, "/"), token: token, hc: hc}
}

func (m *mastodon) do(
	ctx context.Context,
	method, path string,
	body any,
	header map[string]string,
	out any,
) error {
	var rd io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rd = bytes.NewReader(b)
	}
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, method, m.base+path, rd)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+m.token)
	req.Header.Set("Accept", "application/json")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := m.hc.Do(req)
	if err != nil {
		return fmt.Errorf("fediverse %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return ErrUnauthorized
	case resp.StatusCode == http.StatusNotFound,
		resp.StatusCode == http.StatusForbidden,
		resp.StatusCode == http.StatusGone:
		return ErrNotFound
	case resp.StatusCode/100 != 2:
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return fmt.Errorf(
			"fediverse %s %s: %s: %s",
			method,
			path,
			resp.Status,
			bytes.TrimSpace(msg),
		)
	}
	if out == nil {
		return nil
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(out)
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
	if err := m.do(ctx, http.MethodGet, "/api/v2/instance", nil, nil, &v); err != nil {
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
	if err := m.do(ctx, http.MethodGet, "/api/v1/accounts/verify_credentials", nil, nil, &a); err != nil {
		return Account{}, err
	}
	return Account{ID: a.ID, Acct: a.Acct, DisplayName: a.DisplayName, Avatar: a.Avatar}, nil
}

func (m *mastodon) Post(ctx context.Context, in PostInput) (Post, error) {
	body := map[string]any{"status": in.Text, "visibility": in.Visibility}
	if in.Language != "" {
		body["language"] = in.Language
	}
	if len(in.Media) > 0 || len(in.MediaIDs) > 0 {
		ids := make([]string, 0, len(in.Media)+len(in.MediaIDs))
		for _, md := range in.Media {
			id, err := m.upload(ctx, md)
			if err != nil {
				return Post{}, err
			}
			ids = append(ids, id)
		}
		ids = append(ids, in.MediaIDs...)
		body["media_ids"] = ids
	}
	h := map[string]string{}
	if in.IdempotencyKey != "" {
		h["Idempotency-Key"] = in.IdempotencyKey
	}
	var v struct {
		ID  string `json:"id"`
		URL string `json:"url"`
	}
	if err := m.do(ctx, http.MethodPost, "/api/v1/statuses", body, h, &v); err != nil {
		return Post{}, err
	}
	return Post{ID: v.ID, URL: v.URL}, nil
}

func (m *mastodon) Replies(ctx context.Context, id string) (Thread, error) {
	var st struct {
		Replies    int `json:"replies_count"`
		Favourites int `json:"favourites_count"`
		Boosts     int `json:"reblogs_count"`
	}
	if err := m.do(ctx, http.MethodGet, "/api/v1/statuses/"+id, nil, nil, &st); err != nil {
		return Thread{}, err
	}
	var c struct {
		Descendants []struct {
			ID        string     `json:"id"`
			URL       string     `json:"url"`
			Content   string     `json:"content"`
			CreatedAt time.Time  `json:"created_at"`
			Account   apiAccount `json:"account"`
		} `json:"descendants"`
	}
	if err := m.do(ctx, http.MethodGet, "/api/v1/statuses/"+id+"/context", nil, nil, &c); err != nil {
		return Thread{}, err
	}
	th := Thread{ReplyCount: st.Replies, Favourites: st.Favourites, Boosts: st.Boosts}
	for _, d := range c.Descendants {
		th.Replies = append(
			th.Replies,
			Reply{
				ID:         d.ID,
				URL:        d.URL,
				AuthorAcct: d.Account.Acct,
				AuthorName: d.Account.DisplayName,
				Avatar:     d.Account.Avatar,
				HTML:       d.Content,
				At:         d.CreatedAt,
			},
		)
	}
	return th, nil
}

// upload sends one image to /api/v2/media and waits (briefly) for the server to process it: a
// status that names unprocessed media is refused.
func (m *mastodon) upload(ctx context.Context, md Media) (string, error) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	h := make(map[string][]string)
	h["Content-Disposition"] = []string{`form-data; name="file"; filename="image"`}
	h["Content-Type"] = []string{md.MIME}
	part, err := w.CreatePart(h)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(md.Data); err != nil {
		return "", err
	}
	if md.Alt != "" {
		if err := w.WriteField("description", md.Alt); err != nil {
			return "", err
		}
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	uctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(uctx, http.MethodPost, m.base+"/api/v2/media", &buf)
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+m.token)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := m.hc.Do(req)
	if err != nil {
		return "", fmt.Errorf("fediverse upload an image: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusUnauthorized {
		return "", ErrUnauthorized
	}
	if resp.StatusCode == http.StatusForbidden {
		return "", ErrNoMediaScope
	}
	if resp.StatusCode/100 != 2 {
		msg, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return "", fmt.Errorf(
			"fediverse upload an image: %s: %s",
			resp.Status,
			bytes.TrimSpace(msg),
		)
	}
	var v struct {
		ID  string  `json:"id"`
		URL *string `json:"url"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&v); err != nil {
		return "", err
	}
	if v.ID == "" {
		return "", fmt.Errorf("fediverse upload an image: no media id")
	}
	// 202: still processing. Ask until it has a URL, for up to ~20 s.
	for i := 0; resp.StatusCode == http.StatusAccepted && (v.URL == nil || *v.URL == "") && i < 20; i++ {
		select {
		case <-ctx.Done():
			return "", ctx.Err()
		case <-time.After(time.Second):
		}
		if err := m.do(ctx, http.MethodGet, "/api/v1/media/"+v.ID, nil, nil, &v); err != nil {
			return "", err
		}
	}
	return v.ID, nil
}

// ErrNoMediaScope: the account was signed in without permission to upload images (sign-ins
// from before images were sent). Signing in again asks for it.
var ErrNoMediaScope = errors.New(
	"this fediverse account can't upload images yet: sign in to it again in Settings > Services to allow it, or post without images",
)

func (m *mastodon) UploadMedia(ctx context.Context, md Media) (string, error) {
	return m.upload(ctx, md)
}
