package reader

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/Omasiv/app/core/repo"
)

// maxChapters is the largest chapters file that is read. Real ones are a few kilobytes.
const maxChapters = 1 << 20

// Chapter is a part of an episode that starts at Start seconds (ADR 0161).
type Chapter struct {
	Start float64
	Title string
}

// chaptersFile is the Podcasting 2.0 JSON chapters format. A chapter with "toc": false is not listed.
type chaptersFile struct {
	Chapters []struct {
		StartTime float64 `json:"startTime"`
		Title     string  `json:"title"`
		TOC       *bool   `json:"toc"`
	} `json:"chapters"`
}

// FetchChapters reads an episode's chapters file at address: http or https. Chapters come back in order of their start,
// without those marked as left out of the table of contents, and without a second chapter at the same time. A missing
// file is "notFound"; one that is not a chapters file, or is too large, is "invalid".
func FetchChapters(ctx context.Context, client *http.Client, address string) ([]Chapter, error) {
	u, err := url.Parse(address)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return nil, &repo.Error{Code: repo.CodeInvalid, Ref: address, Err: errors.New("reader: chapters: not a web address")}
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, fmt.Errorf("reader: chapters: %w", err)
	}
	req.Header.Set("User-Agent", UserAgent)
	req.Header.Set("Accept", "application/json+chapters, application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("reader: chapters: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return nil, &repo.Error{Code: repo.CodeNotFound, Ref: address, Err: fmt.Errorf("reader: chapters: HTTP %d", resp.StatusCode)}
	case resp.StatusCode/100 != 2:
		return nil, fmt.Errorf("reader: chapters: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxChapters+1))
	if err != nil {
		return nil, fmt.Errorf("reader: chapters: %w", err)
	}
	if len(body) > maxChapters {
		return nil, &repo.Error{Code: repo.CodeInvalid, Ref: address, Err: errors.New("reader: chapters: file too large")}
	}
	return parseChapters(body, address)
}

func parseChapters(body []byte, address string) ([]Chapter, error) {
	var f chaptersFile
	if err := json.Unmarshal(body, &f); err != nil {
		return nil, &repo.Error{Code: repo.CodeInvalid, Ref: address, Err: fmt.Errorf("reader: chapters: %w", err)}
	}
	out := make([]Chapter, 0, len(f.Chapters))
	for _, c := range f.Chapters {
		if (c.TOC != nil && !*c.TOC) || c.StartTime < 0 {
			continue
		}
		out = append(out, Chapter{Start: c.StartTime, Title: strings.TrimSpace(c.Title)})
	}
	slices.SortStableFunc(out, func(a, b Chapter) int {
		switch {
		case a.Start < b.Start:
			return -1
		case a.Start > b.Start:
			return 1
		}
		return 0
	})
	return slices.CompactFunc(out, func(a, b Chapter) bool { return a.Start == b.Start }), nil
}
