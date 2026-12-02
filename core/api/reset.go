package api

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// resetMarker, in the data folder, asks the next launch to delete the folder.
const resetMarker = "reset-pending"

// ResetLocalData forgets everything this device keeps: every site, account, identity, storage
// target, deploy connection, the library and the reader repo, with their stored secrets. Each
// goes through its own remove call, so its keychain entries go with it. The data folder itself
// is deleted at the next launch, before anything opens it (ApplyPendingReset), so a running
// service never writes into a folder that is being removed. Nothing on a host changes, but
// local-only work and saves not yet pushed are lost for good.
func (s *Service) ResetLocalData() error {
	var errs []error
	keep := func(err error) {
		if err != nil && !errors.Is(err, ErrNotFound) {
			errs = append(errs, err)
		}
	}
	sites, err := s.ListSites()
	keep(err)
	for _, site := range sites {
		keep(s.RemoveSite(site.ID))
	}
	accounts, err := s.ListAccounts()
	keep(err)
	for _, a := range accounts {
		keep(s.RemoveAccount(a.ID))
	}
	atproto, err := s.ListAtproto()
	keep(err)
	for _, id := range atproto {
		keep(s.RemoveAtproto(id.ID))
	}
	fediverse, err := s.ListFediverse()
	keep(err)
	for _, id := range fediverse {
		keep(s.RemoveFediverse(id.ID))
	}
	micropub, err := s.ListMicropub()
	keep(err)
	for _, id := range micropub {
		keep(s.RemoveMicropub(id.ID))
	}
	devto, err := s.ListDevto()
	keep(err)
	for _, id := range devto {
		keep(s.RemoveDevto(id.ID))
	}
	storage, err := s.ListStorage()
	keep(err)
	for _, id := range storage {
		keep(s.RemoveStorage(id.ID))
	}
	s.mu.Lock()
	conns := make([]string, 0, len(s.deployConns))
	for id := range s.deployConns {
		conns = append(conns, id)
	}
	s.mu.Unlock()
	for _, id := range conns {
		keep(s.RemoveDeployConnection(id))
	}
	keep(s.RemoveLibrary())
	keep(s.RemoveReaderRepo())
	if len(errs) > 0 {
		// Nothing is marked: the reset can be run again once the cause is fixed.
		return fmt.Errorf("api: reset local data: %w", errors.Join(errs...))
	}
	if err := os.WriteFile(filepath.Join(s.dataDir, resetMarker), nil, 0o600); err != nil {
		return fmt.Errorf("api: reset local data: %w", err)
	}
	return nil
}

// ApplyPendingReset deletes the data folder when a reset asked for it. Call it before New.
func ApplyPendingReset(dataDir string) error {
	_, err := os.Stat(filepath.Join(dataDir, resetMarker))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("api: check reset: %w", err)
	}
	if err := os.RemoveAll(dataDir); err != nil {
		return fmt.Errorf("api: delete data folder: %w", err)
	}
	return nil
}
