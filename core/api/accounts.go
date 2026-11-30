package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// accountsFile holds the accounts inside dataDir. It never holds a token.
const accountsFile = "accounts.json"

// accountsVersion is bumped when the file format changes incompatibly.
const accountsVersion = 1

type accountsDoc struct {
	Version  int       `json:"version"`
	Accounts []Account `json:"accounts"`
}

// loadAccounts reads the accounts from dir. A missing file is an empty list.
func loadAccounts(dir string) (map[string]Account, error) {
	accounts := map[string]Account{}
	b, err := os.ReadFile(filepath.Join(dir, accountsFile))
	if errors.Is(err, fs.ErrNotExist) {
		return accounts, nil
	}
	if err != nil {
		return nil, fmt.Errorf("api: read accounts: %w", err)
	}
	var doc accountsDoc
	if err := json.Unmarshal(b, &doc); err != nil {
		return nil, fmt.Errorf("api: parse accounts %s: %w", accountsFile, err)
	}
	if doc.Version > accountsVersion {
		return nil, fmt.Errorf(
			"api: accounts version %d is newer than this app supports (%d)",
			doc.Version,
			accountsVersion,
		)
	}
	for _, a := range doc.Accounts {
		accounts[a.ID] = a
	}
	return accounts, nil
}

// saveAccounts writes the accounts to dir atomically.
func saveAccounts(dir string, accounts map[string]Account) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("api: create data dir: %w", err)
	}
	b, err := json.MarshalIndent(
		accountsDoc{
			Version:  accountsVersion,
			Accounts: sortedAccounts(accounts),
		},
		"",
		"  ",
	)
	if err != nil {
		return fmt.Errorf("api: encode accounts: %w", err)
	}
	return writeFileAtomic(dir, accountsFile, append(b, '\n'), "accounts")
}

// sortedAccounts returns accounts ordered by ID, so the file and ListAccounts are stable.
func sortedAccounts(accounts map[string]Account) []Account {
	out := make([]Account, 0, len(accounts))
	for _, a := range accounts {
		out = append(out, a)
	}
	sort.Slice(
		out,
		func(i, j int) bool {
			return out[i].ID < out[j].ID
		},
	)
	return out
}
