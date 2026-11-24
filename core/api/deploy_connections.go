package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/webxsid/pressroom/core/secrets"
)

// Deploy host tokens (ADR 0052): a host can have several, one per set of
// accounts (a Cloudflare token can read one account or many). A site's link
// names its account, and reads through the token that covers it. Tokens live
// only in the secrets store; deploy-connections.json lists what each covers.

const (
	deployConnsFile    = "deploy-connections.json"
	deployConnsVersion = 1
)

func deployConnTokenKey(host, id string) string { return "deployhost:" + host + ":" + id }
func deployConnAccountKey(host, id string) string {
	return "deployhost:" + host + ":" + id + ":account"
}

// ErrDeployTokenInUse: a site's link reads through the token and no other covers its account.
var ErrDeployTokenInUse = errors.New("a site reads its builds through this token")

// DeployHostAccount is one account a token can read.
type DeployHostAccount struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// DeployConnection is one saved token for a host. It never holds the token.
type DeployConnection struct {
	ID        string              `json:"id"`
	Host      string              `json:"host"`
	Label     string              `json:"label"` // the accounts it reads, for display
	Accounts  []DeployHostAccount `json:"accounts"`
	CreatedAt time.Time           `json:"createdAt"`
}

type deployConnsDoc struct {
	Version     int                `json:"version"`
	Connections []DeployConnection `json:"connections"`
}

func loadDeployConns(dir string) (map[string]DeployConnection, error) {
	out := map[string]DeployConnection{}
	b, err := os.ReadFile(filepath.Join(dir, deployConnsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read deploy tokens: %w", err)
	}
	var doc deployConnsDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse %s: %w", deployConnsFile, err)
	}
	if doc.Version > deployConnsVersion {
		return nil, fmt.Errorf(
			"api: deploy tokens version %d is newer than this app supports (%d)",
			doc.Version,
			deployConnsVersion,
		)
	}
	for _, c := range doc.Connections {
		out[c.ID] = c
	}
	return out, nil
}

func saveDeployConns(dir string, m map[string]DeployConnection) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(
		deployConnsDoc{Version: deployConnsVersion, Connections: sortedConns(m, "")},
		"",
		"  ",
	)
	if err != nil {
		return fmt.Errorf("api: encode deploy tokens: %w", err)
	}
	return writeFileAtomic(dir, deployConnsFile, append(b, '\n'), "deploy tokens")
}

// sortedConns lists the connections, oldest first; host "" = every host.
func sortedConns(m map[string]DeployConnection, host string) []DeployConnection {
	out := []DeployConnection{}
	for _, c := range m {
		if host == "" || c.Host == host {
			out = append(out, c)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if !out[i].CreatedAt.Equal(out[j].CreatedAt) {
			return out[i].CreatedAt.Before(out[j].CreatedAt)
		}
		return out[i].ID < out[j].ID
	})
	return out
}

func sameAccounts(a, b []DeployHostAccount) bool {
	if len(a) != len(b) {
		return false
	}
	ids := map[string]bool{}
	for _, x := range a {
		ids[x.ID] = true
	}
	for _, x := range b {
		if !ids[x.ID] {
			return false
		}
	}
	return true
}

func covers(c DeployConnection, accountID string) bool {
	for _, a := range c.Accounts {
		if a.ID == accountID {
			return true
		}
	}
	return false
}

// SaveDeployHostToken saves a host's API token in the keychain after checking that it works.
// account is the host's optional account field; name is an optional label (empty keeps the
// one it had, or the accounts' names for a new token). A token that reads the same accounts as one
// already saved replaces it; otherwise it is added. A token is never returned by any call.
func (s *Service) SaveDeployHostToken(
	ctx context.Context,
	host, token, account, name string,
) (DeployConnection, error) {
	p, err := s.deployProvider(host)
	if err != nil {
		return DeployConnection{}, err
	}
	token, account, name = strings.TrimSpace(
		token,
	), strings.TrimSpace(
		account,
	), strings.TrimSpace(
		name,
	)
	if token == "" {
		return DeployConnection{}, fmt.Errorf("paste the %s API token", p.Name())
	}
	if err := p.Verify(ctx, token, account); err != nil {
		return DeployConnection{}, err
	}
	as, err := p.Accounts(ctx, token, account)
	if err != nil {
		return DeployConnection{}, err
	}
	accounts := make([]DeployHostAccount, 0, len(as))
	names := make([]string, 0, len(as))
	for _, a := range as {
		accounts = append(accounts, DeployHostAccount{ID: a.ID, Name: a.Name})
		names = append(names, a.Name)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	var c DeployConnection
	for _, old := range s.deployConns {
		if old.Host == host && sameAccounts(old.Accounts, accounts) {
			c = old
		}
	}
	isNew := c.ID == ""
	if isNew {
		id, err := s.newIDLocked(func(id string) bool { _, ok := s.deployConns[id]; return ok })
		if err != nil {
			return DeployConnection{}, err
		}
		c = DeployConnection{ID: id, Host: host, CreatedAt: s.now().UTC()}
	}
	c.Accounts = accounts
	switch {
	case name != "":
		c.Label = name
	case c.Label == "":
		c.Label = strings.Join(names, ", ")
		if c.Label == "" {
			c.Label = p.Name()
		}
	}
	if account != "" {
		if err := s.store.Set(deployConnAccountKey(host, c.ID), account); err != nil {
			return DeployConnection{}, fmt.Errorf("api: save the %s account: %w", p.Name(), err)
		}
	} else {
		_ = s.store.Delete(deployConnAccountKey(host, c.ID))
	}
	if err := s.store.Set(deployConnTokenKey(host, c.ID), token); err != nil {
		return DeployConnection{}, fmt.Errorf("api: save the %s token: %w", p.Name(), err)
	}
	old, had := s.deployConns[c.ID]
	s.deployConns[c.ID] = c
	if err := saveDeployConns(s.dataDir, s.deployConns); err != nil {
		if had {
			s.deployConns[c.ID] = old
		} else {
			delete(s.deployConns, c.ID)
			_ = s.store.Delete(deployConnTokenKey(host, c.ID))
		}
		return DeployConnection{}, err
	}
	return c, nil
}

// RemoveDeployConnection deletes a saved token. Refused while a site's link reads through
// it and no other token covers that site's account.
func (s *Service) RemoveDeployConnection(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	c, ok := s.deployConns[id]
	if !ok {
		return ErrNotFound
	}
	users := s.sitesUsingLocked(func(site SiteSummary) bool {
		l := site.DeployHost
		if l == nil || l.Host != c.Host {
			return false
		}
		got, ok := s.connForLocked(l.Host, l.AccountID)
		return ok && got.ID == id && !s.otherConnCoversLocked(id, l.Host, l.AccountID)
	})
	if len(users) > 0 {
		return fmt.Errorf(
			"api: remove deploy token: %w: %s",
			ErrDeployTokenInUse,
			strings.Join(users, ", "),
		)
	}
	for _, k := range []string{deployConnTokenKey(c.Host, id), deployConnAccountKey(c.Host, id)} {
		if err := s.store.Delete(k); err != nil && !errors.Is(err, secrets.ErrNotFound) {
			return fmt.Errorf("api: remove deploy token: %w", err)
		}
	}
	delete(s.deployConns, id)
	return saveDeployConns(s.dataDir, s.deployConns)
}

func (s *Service) otherConnCoversLocked(not, host, accountID string) bool {
	for _, c := range s.deployConns {
		if c.ID != not && c.Host == host && covers(c, accountID) {
			return true
		}
	}
	return false
}

// connForLocked is the token a link reads through: the newest covering its account,
// else the host's only token.
func (s *Service) connForLocked(host, accountID string) (DeployConnection, bool) {
	list := sortedConns(s.deployConns, host)
	for i := len(list) - 1; i >= 0; i-- {
		if covers(list[i], accountID) {
			return list[i], true
		}
	}
	if len(list) == 1 {
		return list[0], true
	}
	return DeployConnection{}, false
}

// deployTokenFor is the saved token (and account field) for a host's account.
func (s *Service) deployTokenFor(host, accountID string) (token, account string, ok bool) {
	s.mu.Lock()
	c, found := s.connForLocked(host, accountID)
	s.mu.Unlock()
	if !found {
		return "", "", false
	}
	t, err := s.store.Get(deployConnTokenKey(host, c.ID))
	if err != nil || t == "" {
		return "", "", false
	}
	a, _ := s.store.Get(deployConnAccountKey(host, c.ID))
	return t, a, true
}
