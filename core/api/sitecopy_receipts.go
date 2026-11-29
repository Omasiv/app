package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sync"

	"github.com/webxsid/pressroom/core/gitsync"
)

type siteCopyReceipt struct {
	Version         int                     `json:"version"`
	OperationID     string                  `json:"operationId"`
	Payload         string                  `json:"payload"`
	SourceRev       string                  `json:"sourceRev"`
	DestinationRev  string                  `json:"destinationRev"`
	DestinationSite string                  `json:"destinationSite"`
	Name            string                  `json:"name"`
	Path            string                  `json:"path"`
	Collection      string                  `json:"collection"`
	Files           map[string][]byte       `json:"files,omitempty"`
	Objects         []siteCopyObjectReceipt `json:"objects,omitempty"`
	Phase           string                  `json:"phase"`
	Result          SiteCopyResult          `json:"result"`
}

type siteCopyObjectReceipt struct {
	AssetID   string `json:"assetId"`
	Target    string `json:"target"`
	Key       string `json:"key"`
	Digest    string `json:"digest"`
	PublicURL string `json:"publicUrl"`
	Uploaded  bool   `json:"uploaded"`
}

var siteCopyUUID = regexp.MustCompile(
	`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-8][0-9a-fA-F]{3}-[89aAbB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$`,
)

func (s *Service) siteCopyReceiptPath(id string) string {
	return filepath.Join(s.dataDir, "site-copies", id+".json")
}

func (s *Service) loadSiteCopyReceipt(id string) (siteCopyReceipt, error) {
	if !siteCopyUUID.MatchString(id) {
		return siteCopyReceipt{}, fmt.Errorf("invalid site copy operation ID")
	}
	b, err := os.ReadFile(s.siteCopyReceiptPath(id))
	if err != nil {
		return siteCopyReceipt{}, err
	}
	var r siteCopyReceipt
	if err = json.Unmarshal(b, &r); err != nil {
		return r, err
	}
	if r.Version != 1 {
		return r, fmt.Errorf("unsupported site copy receipt version %d", r.Version)
	}
	if r.OperationID != id {
		return r, fmt.Errorf("site copy receipt identity mismatch")
	}
	return r, nil
}

func (s *Service) saveSiteCopyReceipt(r siteCopyReceipt) error {
	if !siteCopyUUID.MatchString(r.OperationID) {
		return fmt.Errorf("invalid site copy operation ID")
	}
	if r.Version != 1 {
		r.Version = 1
	}
	dir := filepath.Join(s.dataDir, "site-copies")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	data, err := json.Marshal(r)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".receipt-*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = f.Chmod(0o600); err == nil {
		_, err = f.Write(data)
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), s.siteCopyReceiptPath(r.OperationID))
}

func (s *Service) siteCopyOperationLock(id string) *sync.Mutex {
	s.siteCopyMu.Lock()
	defer s.siteCopyMu.Unlock()
	if s.siteCopyOps == nil {
		s.siteCopyOps = map[string]*sync.Mutex{}
	}
	if s.siteCopyOps[id] == nil {
		s.siteCopyOps[id] = &sync.Mutex{}
	}
	return s.siteCopyOps[id]
}

func (s *Service) GetSiteCopyOperation(ctx context.Context, id string) (SiteCopyResult, error) {
	lock := s.siteCopyOperationLock(id)
	lock.Lock()
	defer lock.Unlock()
	return s.getSiteCopyOperationLocked(ctx, id)
}

func (s *Service) getSiteCopyOperationLocked(
	ctx context.Context,
	id string,
) (SiteCopyResult, error) {
	r, err := s.loadSiteCopyReceipt(id)
	if err != nil {
		return SiteCopyResult{}, err
	}
	if r.Phase == "complete" && r.Result.State == "draft" && r.Name != "" && r.Result.Draft != nil {
		exists := false
		err = s.withSiteRepo(
			r.DestinationSite,
			"check site copy operation",
			func(repo *gitsync.Repo, _ string, _ fs.FS) error {
				drafts, e := repo.ListDrafts()
				if e != nil {
					return e
				}
				for _, d := range drafts {
					if d.Name != r.Name || !containsString(d.Touched, r.Path) {
						continue
					}
					owned, markerErr := repo.DraftHasMessage(
						d.Name,
						"Site-Copy-Operation: "+r.OperationID,
					)
					if markerErr != nil {
						return markerErr
					}
					if owned {
						exists = true
						r.Result.Draft.Rev = d.Rev
						break
					}
				}
				return nil
			},
		)
		if err != nil {
			return SiteCopyResult{}, err
		}
		if !exists {
			r.Result.State = "unavailable"
			r.Result.Diagnostics = append(
				r.Result.Diagnostics,
				SiteCopyDiagnostic{
					ID:       "draft-unavailable",
					Severity: "warning",
					Code:     "draftUnavailable",
					Message:  "the copied draft is no longer present; its later outcome cannot be established",
				},
			)
			_ = s.saveSiteCopyReceipt(r)
		}
	}
	if r.Phase != "complete" && r.Result.State == "" {
		return SiteCopyResult{
			OperationID: r.OperationID,
			State:       "incomplete",
			Diagnostics: []SiteCopyDiagnostic{{
				ID: "operation-incomplete", Severity: "warning", Code: "operationIncomplete",
				Message: "the copy did not finish; retry with the same operation ID or review the destination before starting a new copy",
			}},
		}, nil
	}
	_ = ctx
	return r.Result, nil
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}

func (s *Service) observeSiteCopyDraft(siteID, name, state string) {
	dir := filepath.Join(s.dataDir, "site-copies")
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if entry.IsDir() || filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		id := entry.Name()[:len(entry.Name())-len(filepath.Ext(entry.Name()))]
		if !siteCopyUUID.MatchString(id) {
			continue
		}
		lock := s.siteCopyOperationLock(id)
		lock.Lock()
		r, err := s.loadSiteCopyReceipt(id)
		if err == nil && r.DestinationSite == siteID && r.Name == name && r.Phase == "complete" &&
			r.Result.State == "draft" {
			r.Result.State = state
			_ = s.saveSiteCopyReceipt(r)
		}
		lock.Unlock()
	}
}
