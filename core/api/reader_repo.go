package api

import (
	"bytes"
	"context"
	"path/filepath"

	"github.com/webxsid/pressroom/core/reader"
)

// readerRepoFile holds the Reader repository setting inside <dataDir>/reader.
const readerRepoFile = "repo.json"

// SubscriptionsPath is the OPML file in the Reader repository (ADR 0042).
const SubscriptionsPath = "subscriptions.opml"

func (s *Service) readerDir() string { return filepath.Join(s.dataDir, "reader") }

func (s *Service) readerSlot() repoSlot {
	return repoSlot{
		name: "reader repository", cfgDir: s.readerDir(), cfgFile: readerRepoFile, cloneDir: filepath.Join(s.readerDir(), "repo"), cur: &s.rdr, none: ErrNoReaderRepo,
		seed: func() (map[string][]byte, string, error) {
			var opml bytes.Buffer
			if err := reader.WriteOPML(&opml, "Subscriptions", nil); err != nil {
				return nil, "", err
			}
			readme := []byte(
				"# Reader\n\nThe feeds followed with pressroom, as `" + SubscriptionsPath + "`. Any feed reader can import it.\n",
			)
			return map[string][]byte{
				"README.md":       readme,
				SubscriptionsPath: opml.Bytes(),
			}, "Start the reader repository", nil
		},
	}
}

// GetReaderRepo returns the Reader repository setting; Set is false when there is none.
func (s *Service) GetReaderRepo() (ReaderRepoStatus, error) { return s.slotStatus(s.readerSlot()), nil }

// SetReaderRepo clones repoURL (its branch must have a commit) as the Reader repository,
// replacing any set up before.
func (s *Service) SetReaderRepo(
	ctx context.Context,
	repoURL, branch, accountID string,
) (ReaderRepoStatus, error) {
	return s.slotSet(ctx, s.readerSlot(), repoURL, branch, accountID)
}

// CreateReaderRepo starts the Reader repository on this device with no host behind it.
func (s *Service) CreateReaderRepo() (ReaderRepoStatus, error) { return s.slotCreate(s.readerSlot()) }

// AttachReaderRepo connects a device-only Reader repository to repoURL, like AttachLibrary.
func (s *Service) AttachReaderRepo(
	ctx context.Context,
	repoURL, branch, accountID string,
) (ReaderRepoStatus, error) {
	return s.slotAttach(ctx, s.readerSlot(), repoURL, branch, accountID)
}

// UnlinkReaderRepo disconnects the Reader repository from its host and keeps the subscriptions on this device.
func (s *Service) UnlinkReaderRepo(ctx context.Context) (ReaderRepoStatus, error) {
	return s.slotUnlink(ctx, s.readerSlot())
}

// RemoveReaderRepo forgets the Reader repository on this device (setting and clone); the host is untouched.
func (s *Service) RemoveReaderRepo() error { return s.slotRemove(s.readerSlot()) }

// SyncReaderRepo fetches the Reader repository from its host.
func (s *Service) SyncReaderRepo(ctx context.Context) (ReaderRepoStatus, error) {
	return s.slotSync(ctx, s.readerSlot())
}
