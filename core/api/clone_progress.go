package api

import (
	"context"
	"errors"
)

// AddSiteRequest identifies a clone operation before the site is registered.
type AddSiteRequest struct {
	OperationID string `json:"operationId"`
	RepoURL     string `json:"repoUrl"`
	Branch      string `json:"branch"`
	AccountID   string `json:"accountId"`
	Root        string `json:"root"`
	// Name is what the site is called on this device; "" = taken from the repository.
	Name string `json:"name,omitempty"`
}

// CloneProgress reports lifecycle phases without estimating percentages.
type CloneProgress struct {
	OperationID string `json:"operationId"`
	Phase       string `json:"phase"`
	SiteID      string `json:"siteId,omitempty"`
}

// AddSiteTracked adds a site and reports progress through the configured reporter.
func (s *Service) AddSiteTracked(ctx context.Context, request AddSiteRequest) (SiteSummary, error) {
	site, err := s.AddSiteWithProgress(ctx, request, s.cloneProgress)
	if err == nil {
		s.recordActivity(site.ID, "site-added", nil, "", 0)
	}
	return site, err
}

// AddSiteWithProgress adds a site with a request-scoped lifecycle reporter.
//
//wails:ignore
func (s *Service) AddSiteWithProgress(
	ctx context.Context,
	request AddSiteRequest,
	reporter func(CloneProgress),
) (out SiteSummary, err error) {
	emit := func(phase string) {
		if reporter != nil {
			reporter(CloneProgress{OperationID: request.OperationID, Phase: phase, SiteID: out.ID})
		}
	}
	emit("validating")
	defer func() {
		switch {
		case ctx.Err() != nil && err != nil:
			emit("cancelled")
		case err != nil:
			emit("failed")
		default:
			emit("completed")
		}
	}()
	if err = ctx.Err(); err != nil {
		return out, err
	}
	site, err := s.addSite(
		ctx,
		request.RepoURL,
		request.Branch,
		request.AccountID,
		request.Root,
		request.Name,
		emit,
	)
	return site, tagAddFailure(err)
}

var errFolderMissing = errors.New("the folder is not in the repository")

// addFailure tags why adding a site failed, as "[add:<kind>]" or "[add:<kind>:<detail>]" at the end of the
// message, so the interface can explain it without reading prose. Kinds: not-installed (detail: where to
// install the app), auth (the host refused the sign-in or token), folder (the folder is not on the branch).
// Offline and cancelled failures keep their own tags.
type addFailure struct {
	kind, detail string
	err          error
}

func (e *addFailure) Error() string {
	tag := "[add:" + e.kind
	if e.detail != "" {
		tag += ":" + e.detail
	}
	return e.err.Error() + " " + tag + "]"
}
func (e *addFailure) Unwrap() error { return e.err }

func tagAddFailure(err error) error {
	if err == nil || errors.Is(err, context.Canceled) {
		return err
	}
	var off *offlineError
	if errors.As(err, &off) {
		return err
	}
	var ni *notInstalledError
	switch {
	case errors.As(err, &ni):
		return &addFailure{"not-installed", ni.installURL, err}
	case errors.Is(err, errFolderMissing):
		return &addFailure{"folder", "", err}
	case errors.Is(err, ErrAuth):
		return &addFailure{"auth", "", err}
	}
	return err
}
