package explore

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/Omasiv/app/core/atproto"
)

// DefaultRelay lists the accounts that hold a given record type.
const DefaultRelay = "https://relay1.us-east.bsky.network"

const (
	pubCollection = "site.standard.publication"
	relayPage     = 50
	resolveAtOnce = 8
)

// Resolver finds an account's PDS from its DID. The shell's atproto client satisfies it.
type Resolver interface {
	ResolveDID(ctx context.Context, did string) (atproto.Identity, error)
}

// Publication is a Standard.site publication that opted in to discovery.
type Publication struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	SiteURL     string `json:"siteURL"`
	// Address is what the Reader subscribes to: at://<did>/site.standard.publication/<rkey>.
	Address string `json:"address"`
}

// Directory pages through the relay's publication accounts. Nil HTTP = http.DefaultClient, "" Relay = DefaultRelay.
type Directory struct {
	HTTP     *http.Client
	Relay    string
	Resolver Resolver
}

func (d *Directory) http() *http.Client {
	if d.HTTP != nil {
		return d.HTTP
	}
	return http.DefaultClient
}

type relayRepos struct {
	Cursor string `json:"cursor"`
	Repos  []struct {
		DID string `json:"did"`
	} `json:"repos"`
}

type pubRecords struct {
	Records []struct {
		URI   string `json:"uri"`
		Value struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			URL         string `json:"url"`
			Preferences struct {
				ShowInDiscover bool `json:"showInDiscover"`
			} `json:"preferences"`
		} `json:"value"`
	} `json:"records"`
}

// Page returns the next page of listed publications and the cursor for the one after ("" = end). An account that cannot
// be looked up is skipped; the page still returns.
func (d *Directory) Page(ctx context.Context, cursor string) ([]Publication, string, error) {
	relay := strings.TrimRight(d.Relay, "/")
	if relay == "" {
		relay = DefaultRelay
	}
	q := url.Values{"collection": {pubCollection}, "limit": {fmt.Sprint(relayPage)}}
	if cursor != "" {
		q.Set("cursor", cursor)
	}
	var repos relayRepos
	if err := d.getJSON(ctx, relay+"/xrpc/com.atproto.sync.listReposByCollection?"+q.Encode(), &repos); err != nil {
		return nil, "", err
	}
	found := make([][]Publication, len(repos.Repos))
	sem := make(chan struct{}, resolveAtOnce)
	var wg sync.WaitGroup
	for i, r := range repos.Repos {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			found[i] = d.publications(ctx, r.DID)
		}()
	}
	wg.Wait()
	var out []Publication
	for _, f := range found {
		out = append(out, f...)
	}
	return out, repos.Cursor, nil
}

func (d *Directory) publications(ctx context.Context, did string) []Publication {
	if d.Resolver == nil {
		return nil
	}
	id, err := d.Resolver.ResolveDID(ctx, did)
	if err != nil || id.PDS == "" {
		return nil
	}
	q := url.Values{"repo": {did}, "collection": {pubCollection}, "limit": {"20"}}
	var recs pubRecords
	if err := d.getJSON(ctx, strings.TrimRight(id.PDS, "/")+"/xrpc/com.atproto.repo.listRecords?"+q.Encode(), &recs); err != nil {
		return nil
	}
	var out []Publication
	for _, r := range recs.Records {
		v := r.Value
		if !v.Preferences.ShowInDiscover || strings.TrimSpace(v.Name) == "" {
			continue
		}
		out = append(out, Publication{
			Name:        strings.TrimSpace(v.Name),
			Description: strings.TrimSpace(v.Description),
			SiteURL:     v.URL,
			Address:     r.URI,
		})
	}
	return out
}

func (d *Directory) getJSON(ctx context.Context, u string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, fetchTimeout)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", userAgent)
	resp, err := d.http().Do(req)
	if err != nil {
		return fmt.Errorf("explore: directory: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode/100 != 2 {
		return fmt.Errorf("explore: directory: HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxOPML+1))
	if err != nil {
		return fmt.Errorf("explore: directory: %w", err)
	}
	return json.Unmarshal(body, out)
}
