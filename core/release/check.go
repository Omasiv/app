package release

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// API is where GitHub lists the app's published releases.
const API = "https://api.github.com/repos/Omasiv/app/releases"

const (
	// releasesAt starts every address that is offered, so that an answer can't lead elsewhere.
	releasesAt = "https://github.com/Omasiv/app/releases/"
	maxAnswer  = 4 << 20
)

// Update is a release that is newer than the app. It is empty when there is none.
type Update struct {
	Version string
	// Download is the disk image, and Page the release's own page.
	Download, Page string
}

// Check asks GitHub, at api, for the newest direct download after current. A beta gets betas and releases, a release only
// releases. The request says nothing of the user.
func Check(ctx context.Context, client *http.Client, api, current string) (Update, error) {
	now, ok := Parse(current)
	if !ok {
		return Update{}, errors.New("this build has no version to compare")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, api+"?per_page=30", nil)
	if err != nil {
		return Update{}, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Omasiv")
	res, err := client.Do(req)
	if err != nil {
		return Update{}, err
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		return Update{}, fmt.Errorf("the list of releases: %s", res.Status)
	}
	var releases []struct {
		Tag    string `json:"tag_name"`
		Draft  bool   `json:"draft"`
		Page   string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, maxAnswer)).Decode(&releases); err != nil {
		return Update{}, fmt.Errorf("the list of releases: %w", err)
	}
	var found Update
	newest := now
	for _, r := range releases {
		v, ok := Parse(r.Tag)
		if !ok || r.Draft || !v.After(newest) || v.IsBeta() && !now.IsBeta() || !strings.HasPrefix(r.Page, releasesAt) {
			continue
		}
		for _, a := range r.Assets {
			if strings.HasSuffix(a.Name, "-macos.dmg") && strings.HasPrefix(a.URL, releasesAt) {
				newest = v
				found = Update{Version: strings.TrimPrefix(r.Tag, "v"), Download: a.URL, Page: r.Page}
				break
			}
		}
	}
	return found, nil
}
