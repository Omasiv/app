// Package api is the one public surface of the core, shared by desktop (Wails) and mobile (Expo) shells.
package api

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/omasiv/app/core/explore"

	"github.com/omasiv/app/core/atproto"
	"github.com/omasiv/app/core/gitsync"
	"github.com/omasiv/app/core/hosts"
	"github.com/omasiv/app/core/secrets"
)

var (
	ErrNotFound = errors.New("not found")
	// ErrSiteExists: a site for this repository is already added (on any branch).
	ErrSiteExists = errors.New("site already exists")
	// ErrCredentialsInURL: the repo URL carries a password or token. Credentials
	// only go through core/secrets, never into the site list or the clone's config.
	ErrCredentialsInURL = errors.New("repo URL must not contain credentials")
	// ErrNotImplemented: the method's milestone has not landed yet (docs/plan.md).
	ErrNotImplemented = errors.New("not implemented")
)

// Service is implemented once in core and exposed by each shell.
// Sites, sync and schemas are real; methods whose milestone has not landed return
// ErrNotImplemented (docs/plan.md).
type Service struct {
	searchMu               sync.Mutex
	siteCopyMu             sync.Mutex
	siteCopyOps            map[string]*sync.Mutex
	searchIndexes          map[string]searchIndex
	activityMu             sync.Mutex
	activityUnavailable    bool
	deploySequence         uint64
	deployApplied          map[string]uint64
	overviewMu             sync.Mutex
	timesMu                sync.Mutex // media-times.json
	cloneProgress          func(CloneProgress)
	onOutboxFinished       func(OutboxRunSummary)
	onSyncFailed           func(SyncFailure)
	onHeldChanged          func(siteID string)
	onOutboxChanged        func(siteID string)
	onExternalCheckChanged func(siteID string)
	onDeploysChanged       func(siteID string)
	onFeedsChanged         func()
	watch                  watchState            // the background watchers (watch.go)
	repoTransitionHook     func(string) error    // deterministic interruption point for durable repo transitions
	siteCopyTransitionHook func(string) error    // deterministic site-copy crash-window tests
	cleanupApplyHook       func(sourceID string) // test seam: runs between an entry's two checks
	dataDir                string
	store                  secrets.Store // tokens; the only place they are kept

	mu       sync.Mutex // guards sites, repos and accounts; shells may call methods concurrently
	sites    map[string]SiteSummary
	repos    map[string]*siteRepo // open clones, by site ID; filled lazily
	accounts map[string]Account
	storage  map[string]StorageIdentity // object storage identities; keys in store
	atproto  map[string]AtprotoIdentity // atproto identities; sessions in store
	// fediverse identities (sessions in store) and sign-ins in progress; guarded by mu.
	fediverse        map[string]FediverseIdentity
	fediverseSignIns map[string]*fediverseSignIn
	// fediversePending holds posts in progress by site and entry; guarded by mu.
	fediversePending map[string]fediversePending
	// micropub accounts (tokens in store); guarded by mu.
	micropub map[string]MicropubIdentity
	// the dev.to account (key in store), nil = none; guarded by mu.
	devto map[string]DevtoIdentity // dev.to accounts by ID
	// atprotoMu holds one lock per atproto identity: one refresh at a time.
	atprotoMu      map[string]*sync.Mutex
	atprotoSignIns map[string]*atprotoSignIn // in progress; guarded by mu
	tids           atproto.TIDClock          // record keys
	likesMu        sync.Mutex                // the Reader's likes file
	lookupTXT      func(ctx context.Context, name string) ([]string, error)
	// refreshMu holds one lock per account: only one token refresh (or
	// sign-in update) runs for an account at a time. Taken before mu, never
	// while holding it.
	refreshMu map[string]*sync.Mutex

	gh *hosts.GitHubClient
	gl *hosts.GitLabClient
	// deployProviders are the hosting companies the app can read build status and logs from (deploy_provider.go).
	deployProviders map[string]deployProvider
	// deployConns are the deploy host tokens on this device (deploy_connections.go); guarded by mu.
	deployConns map[string]DeployConnection
	httpc       *http.Client // media uploads
	now         func() time.Time
	sleep       func(ctx context.Context, d time.Duration) error // how WaitSignIn waits between polls
	signIns     map[string]*signIn                               // sign-ins in progress, by ID; guarded by mu
	// suggest caches SuggestValues by site, publish-branch revision and
	// collection; guarded by mu.
	suggest map[string][]FieldValues

	linkClient      *http.Client          // external link checks; no cookies, own redirect handling
	allowLocalLinks bool                  // tests only: check loopback and private addresses too
	linkRuns        map[string]*linkRun   // external checks by site ID; guarded by mu
	linkStores      map[string]*linkStore // one per site, so writes from a pass, Ignore and Recheck do not lose each other; guarded by mu
	waybackBase     string

	outboxMu       sync.Mutex // the Outbox files and every site's scheduler state
	outboxRuns     map[string]*outboxRun
	postingMu      sync.Mutex
	posting        map[string]bool // posts in flight (site, entry, destination): one sender at a time
	outboxPace     time.Duration   // between two posts to one destination
	outboxRateWait time.Duration   // how long a rate-limited destination waits

	queueMu  sync.Mutex             // serialises the publish-request files
	syncErrs map[string]syncFailure // the last failed sync per site; guarded by mu

	renderPDF     func(context.Context, []byte) ([]byte, error)
	previewRunner PreviewRunner          // nil = this device cannot run a generator
	localGit      LocalGit               // nil = local sites cannot be added or written
	previews      map[string]*previewRun // by site ID; guarded by mu

	lib            *library         // the library (saved items); nil = none set up. Guarded by mu.
	appViewBase    string           // Bluesky AppView for the Reader; "" = the real one
	exploreSources []explore.Source // nil = the built-in lists
	exploreRelay   string           // "" = the real relay
	rdr            *library         // the Reader repository (subscriptions); nil = none set up. Guarded by mu.
	hnBase         string           // Hacker News API; "" = the real one
	hnAlgoliaBase  string           // Algolia's Hacker News API, for threads; "" = the real one
}

// Options configures a Service beyond its data folder and secrets store.
type Options struct {
	// CloneProgress receives transient lifecycle events for AddSiteTracked.
	CloneProgress func(CloneProgress)
	// OnOutboxFinished is told when a cross-post run drains its queue, with what it sent (not
	// when Stop ends a run). OnSyncFailed is told when a site's sync starts failing, once per
	// failure, not while it is offline. Both are called from the goroutine that found the change,
	// and may not call back into Service while holding a lock. nil = not told.
	OnOutboxFinished func(OutboxRunSummary)
	OnSyncFailed     func(SyncFailure)
	// OnHeldChanged is told, with the site ID, when a site's changes waiting to push may have
	// moved (a save, a sync, a push, a discard or a resolve). Called after the write has
	// succeeded, from the goroutine that made it; it may not call back into Service. nil = not told.
	OnHeldChanged func(siteID string)
	// OnOutboxChanged is told, with the site ID, when a site's Outbox changes: a job is added,
	// changes state, or the run starts or ends. It is called while the Outbox's lock is held, so
	// it must only hand the change on (an event) and never call back into Service. nil = not told.
	OnOutboxChanged func(siteID string)
	// OnExternalCheckChanged is told, with the site ID, when a site's external link pass starts,
	// checks a link, or ends (finished or cancelled). Called from the pass's goroutines, never while
	// its own lock is held, and it may not call back into Service. nil = not told.
	OnExternalCheckChanged func(siteID string)
	// OnDeploysChanged is told, with the site ID, after the watcher reads a site's deploy status and
	// history again while the window is shown. Called from the watcher's goroutine, and it may not
	// call back into Service. nil = not told.
	OnDeploysChanged func(siteID string)
	// OnFeedsChanged is told after the feed watcher's check brought new posts or left a feed in
	// error. Called from the watcher's goroutine, and it may not call back into Service. nil = not told.
	OnFeedsChanged func()

	GitHub hosts.GitHubConfig // ClientID "" = GitHub sign-in is off
	GitLab hosts.GitLabConfig // ClientID "" = GitLab sign-in is off
	// CloudflareAPI is the Cloudflare API address; "" = the real one (tests point it at a fake).
	CloudflareAPI string
	HTTPClient    *http.Client     // for sign-in and media upload requests; nil = a client with a 30 s timeout
	Now           func() time.Time // nil = time.Now
	// LookupTXT resolves atproto handles over DNS; nil = the system
	// resolver. Tests pass a fake.
	LookupTXT func(ctx context.Context, name string) ([]string, error)
	// HNBase is the Hacker News API base URL; "" = the real one. Tests pass a fake.
	HNBase string
	// HNAlgoliaBase is Algolia's Hacker News API base URL, for discussions; "" = the real one.
	HNAlgoliaBase string
	// OutboxPace is the wait between two Outbox posts to one destination; 0 = 30 seconds.
	// OutboxRateWait is how long a rate-limited destination waits; 0 = 5 minutes. Tests shorten both.
	OutboxPace, OutboxRateWait time.Duration
	// AppViewBase is the Bluesky AppView base URL the Reader uses; "" = the real one. Tests pass a fake.
	AppViewBase string
	// ExploreSources and ExploreRelay replace the built-in Explore lists and the atproto relay. Tests pass fakes.
	ExploreSources []explore.Source
	ExploreRelay   string
	// LinkClient makes the external link check's requests; nil = a client with
	// a 10 s timeout. Tests pass one for an httptest server.
	LinkClient *http.Client
	// PreviewRunner runs a site's generator for the live preview (ADR 0031);
	// nil = the preview is unavailable on this device.
	PreviewRunner PreviewRunner
	// LocalGit is the shell's system git for local sites (a folder the user already has);
	// nil = local sites are unavailable on this device.
	LocalGit LocalGit
	// RenderPDF renders a local first-page thumbnail as PNG.
	RenderPDF func(context.Context, []byte) ([]byte, error)
	// AllowLocalLinks lets the external link check request loopback and private
	// addresses. For tests only: the app never sets it.
	AllowLocalLinks bool
	// WaybackBase is the Internet Archive's base URL; "" = https://archive.org.
	// Tests pass a fake.
	WaybackBase string
}

// New returns a Service that keeps its clones and site list under dataDir,
// loading any sites saved there before. The shell picks dataDir (e.g. the OS
// app-data folder); core never guesses it. store keeps the accounts' tokens:
// the shell passes its OS keychain.
func New(dataDir string, store secrets.Store, opts Options) (*Service, error) {
	if store == nil {
		return nil, errors.New("api: New needs a secrets store")
	}
	sites, err := loadSites(dataDir)
	if err != nil {
		return nil, err
	}
	markUnavailable(sites)
	accounts, err := loadAccounts(dataDir)
	if err != nil {
		return nil, err
	}
	storage, err := loadStorage(dataDir)
	if err != nil {
		return nil, err
	}
	atp, err := loadAtproto(dataDir)
	if err != nil {
		return nil, err
	}
	fed, err := loadFediverse(dataDir)
	if err != nil {
		return nil, err
	}
	fedPending, err := loadFediversePending(dataDir)
	if err != nil {
		return nil, err
	}
	dtv, err := loadDevtoIdentities(dataDir)
	if err != nil {
		return nil, err
	}
	conns, err := loadDeployConns(dataDir)
	if err != nil {
		return nil, err
	}
	mpub, err := loadMicropubIdentities(dataDir)
	if err != nil {
		return nil, err
	}
	lib, err := loadLibrary(dataDir)
	if err != nil {
		return nil, err
	}
	rdr, err := loadRepoState(filepath.Join(dataDir, "reader"), readerRepoFile)
	if err != nil {
		return nil, err
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	pace, rateWait := opts.OutboxPace, opts.OutboxRateWait
	if pace <= 0 {
		pace = 30 * time.Second
	}
	if rateWait <= 0 {
		rateWait = 5 * time.Minute
	}
	httpc := opts.HTTPClient
	if httpc == nil {
		httpc = &http.Client{Timeout: 2 * time.Minute}
	}
	linkc := opts.LinkClient
	if linkc == nil {
		linkc = newLinkClient(opts.AllowLocalLinks)
	}
	s := &Service{
		cloneProgress: opts.CloneProgress, onOutboxFinished: opts.OnOutboxFinished, onSyncFailed: opts.OnSyncFailed, onHeldChanged: opts.OnHeldChanged, onOutboxChanged: opts.OnOutboxChanged, onExternalCheckChanged: opts.OnExternalCheckChanged, onDeploysChanged: opts.OnDeploysChanged, onFeedsChanged: opts.OnFeedsChanged, renderPDF: opts.RenderPDF, siteCopyOps: map[string]*sync.Mutex{},
		linkClient: linkc, allowLocalLinks: opts.AllowLocalLinks, waybackBase: opts.WaybackBase, linkRuns: map[string]*linkRun{}, linkStores: map[string]*linkStore{}, previewRunner: opts.PreviewRunner, localGit: opts.LocalGit, previews: map[string]*previewRun{}, syncErrs: map[string]syncFailure{},
		dataDir: dataDir, store: store, httpc: httpc,
		sites: sites, repos: map[string]*siteRepo{}, accounts: accounts, storage: storage, atproto: atp, atprotoMu: map[string]*sync.Mutex{}, fediverse: fed, fediverseSignIns: map[string]*fediverseSignIn{}, fediversePending: fedPending, micropub: mpub, devto: dtv, deployConns: conns,
		atprotoSignIns: map[string]*atprotoSignIn{}, lookupTXT: opts.LookupTXT, refreshMu: map[string]*sync.Mutex{},
		gh: hosts.NewGitHub(
			opts.GitHub,
			opts.HTTPClient,
		), gl: hosts.NewGitLab(opts.GitLab, opts.HTTPClient), deployProviders: newDeployProviders(hosts.NewCloudflare(opts.CloudflareAPI, opts.HTTPClient)), now: now,
		sleep: defaultSleep, signIns: map[string]*signIn{}, outboxPace: pace, outboxRateWait: rateWait,
		lib: lib, rdr: rdr, hnBase: opts.HNBase, hnAlgoliaBase: opts.HNAlgoliaBase, appViewBase: opts.AppViewBase, exploreSources: opts.ExploreSources, exploreRelay: opts.ExploreRelay,
	}
	return s, nil
}

func (s *Service) Version() string { return "0.0.0-dev" }

// ListSites returns the saved sites, ordered by ID.
func (s *Service) ListSites() ([]SiteSummary, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := sortedSites(s.sites)
	for i := range out {
		if out[i].SaveHistory == "" {
			out[i].SaveHistory = SaveHistoryEach // not stored until chosen
		}
	}
	s.mu.Unlock()
	for i := range out {
		if sr, err := s.openRepo(out[i].ID); err == nil {
			sr.mu.Lock()
			if !sr.removed {
				out[i].Held = heldCount(sr.repo)
			}
			sr.mu.Unlock()
		}
	}
	s.mu.Lock()
	return out, nil
}

// AddSite clones repoURL into dataDir and saves the site. accountID names the
// account whose token is used for this site, now and later; "" clones
// anonymously (a public or local repository).
// root is the site's folder in the repository ("" = the whole repository),
// for monorepos: the site's config, content and media paths are relative to
// it. It can't change later; remove and add the site again.
func (s *Service) AddSite(
	ctx context.Context,
	repoURL, branch, accountID, root string,
) (SiteSummary, error) {
	site, err := s.AddSiteWithProgress(
		ctx,
		AddSiteRequest{RepoURL: repoURL, Branch: branch, AccountID: accountID, Root: root},
		nil,
	)
	if err == nil {
		s.recordActivity(site.ID, "site-added", nil, "", 0)
	}
	return site, err
}

func (s *Service) addSite(
	ctx context.Context,
	repoURL, branch, accountID, root, name string,
	emit func(string),
) (SiteSummary, error) {
	if repoURL == "" || branch == "" {
		return SiteSummary{}, errors.New("api: repo URL and branch are required")
	}
	repoURL = strings.TrimSpace(repoURL)
	if parseRepoURL(repoURL).secret {
		// Not wrapped with the URL: the error may be logged or shown.
		return SiteSummary{}, ErrCredentialsInURL
	}
	acc, err := s.checkAccountURL(repoURL, accountID)
	if err != nil {
		return SiteSummary{}, err
	}

	root, err = cleanRoot(root)
	if err != nil {
		return SiteSummary{}, err
	}
	if err := s.checkNewRepo(repoURL, root); err != nil {
		return SiteSummary{}, err
	}
	id, err := newSiteID()
	if err != nil {
		return SiteSummary{}, err
	}
	site := SiteSummary{
		ID:      id,
		Name:    siteName(repoURL),
		Host:    siteHost(repoURL),
		RepoURL: repoURL,
		Branch:  branch,
		Root:    root,

		AccountID: accountID,
	}
	if root != "" {
		site.Name += "/" + root
	}
	if name = strings.TrimSpace(name); name != "" {
		site.Name = name
	}

	// Clone outside the lock: it is slow and touches only its own new folder.
	dir := s.siteDir(id)
	emit("cloning")
	repo, err := gitsync.Clone(ctx, dir, s.gitOptions(site))
	if err != nil {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, s.explainNotInstalled(
			ctx,
			acc,
			repoURL,
			fmt.Errorf("api: add site: %w", authErr(err)),
		)
	}
	emit("checking")
	if root != "" {
		rev, err := repo.MainRev()
		if err == nil {
			_, err = repo.FS(rev)
		}
		if err != nil {
			_ = os.RemoveAll(dir)
			return SiteSummary{}, fmt.Errorf(
				"api: add site: the folder %s is not on branch %s: %w: %w",
				root,
				branch,
				ErrNotFound,
				errFolderMissing,
			)
		}
	}
	// After the clone, so a missing repository is told apart from a readable
	// one: the app must be on it, or publishing would fail later.
	if err := s.requireInstalled(ctx, acc, repoURL); err != nil {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, err
	}
	if err := ctx.Err(); err != nil {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, err
	}
	emit("registering")
	site.LastSync = time.Now()

	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, err
	}
	// Check again: another AddSite for the same repo may have finished while we cloned.
	if err := s.checkNewRepoLocked(repoURL, root); err != nil {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, err
	}
	// And the account may have been removed while we cloned.
	if _, ok := s.accounts[accountID]; accountID != "" && !ok {
		_ = os.RemoveAll(dir)
		return SiteSummary{}, fmt.Errorf("api: add site: account %s: %w", accountID, ErrNotFound)
	}
	s.sites[id] = site
	s.repos[id] = &siteRepo{repo: repo}
	if err := saveSites(s.dataDir, s.sites); err != nil {
		delete(s.sites, id)
		delete(s.repos, id)
		_ = os.RemoveAll(dir)
		return SiteSummary{}, err
	}
	return site, nil
}

// SyncResult is what Sync found on the remote and sent to it.
type SyncResult struct {
	Site    SiteSummary `json:"site"`
	MainRev string      `json:"mainRev"` // publish-branch revision after the fetch
	// Published names the drafts whose queued publish this sync carried out.
	Published []string `json:"published"` // never null
	// Pushed names the drafts whose saves this sync sent to the host.
	Pushed []string `json:"pushed"` // never null
	// Blocked lists drafts with saves on this device that were not sent: they
	// changed on another device, or were published or discarded there. The
	// work here is kept.
	Blocked []SyncBlock `json:"blocked"` // never null
}

// SyncBlock is a draft Sync could not send.
type SyncBlock struct {
	Draft   string `json:"draft"`   // "<collection>/<slug>"
	Message string `json:"message"` // why, for the user
}

// Sync fetches the site's publish branch and drafts, and sends the drafts
// that have saves not yet on the host (ADR 0032): one fetch and at most one
// push however many saves there are. With nothing to send it is one fetch.
func (s *Service) Sync(ctx context.Context, siteID string) (res SyncResult, err error) {
	changed := false
	defer func() {
		if !errors.Is(err, ErrNotFound) && s.noteSync(siteID, err) && s.onSyncFailed != nil {
			s.onSyncFailed(SyncFailure{SiteID: siteID, Message: errorMessage(err), SignIn: errors.Is(err, ErrAuth)})
		}
		if err == nil && (changed || len(res.Published) > 0 || len(res.Pushed) > 0) {
			s.recordActivity(siteID, "sync", nil, "", len(res.Published)+len(res.Pushed))
		}
	}()
	if site, ok := s.localSiteOf(siteID); ok { // nothing to sync: the user's own git pushes
		return s.localSyncResult(site)
	}
	sr, err := s.openRepo(siteID)
	if err != nil {
		return SyncResult{}, err
	}
	// Publishes asked for with no connection go first: each builds from its
	// draft, so the draft need not be pushed before it is published.
	published, perr := s.runPublishRequests(ctx, siteID)
	if perr != nil {
		return SyncResult{}, fmt.Errorf("api: sync %s: %w", siteID, authErr(perr))
	}

	// Fetch under the site's own lock only, so other sites and ListSites stay responsive.
	sr.mu.Lock()
	if sr.removed {
		sr.mu.Unlock()
		return SyncResult{}, ErrNotFound
	}
	beforeRev, beforeErr := sr.repo.RemoteMainRev()
	beforeDrafts, beforeDraftErr := sr.repo.ListDrafts()
	pushed := []string{}
	blocked := []SyncBlock{}
	if infos, lerr := sr.repo.ListDrafts(); lerr == nil && anyPending(infos) {
		var pr gitsync.PushResult
		pr, err = sr.repo.PushDrafts(ctx) // fetches first
		pushed = append(pushed, pr.Pushed...)
		for _, b := range pr.Blocked {
			blocked = append(blocked, SyncBlock{Draft: b.Name, Message: b.Err.Error()})
		}
	} else {
		err = sr.repo.Fetch(ctx)
	}
	var rev string
	if err == nil {
		rev, err = sr.repo.RemoteMainRev()
		afterDrafts, afterErr := sr.repo.ListDrafts()
		if beforeErr == nil && beforeDraftErr == nil && afterErr == nil {
			before := make(map[string]string, len(beforeDrafts))
			for _, draft := range beforeDrafts {
				before[draft.Name] = draft.Rev
			}
			changed = beforeRev != rev || len(beforeDrafts) != len(afterDrafts)
			for _, draft := range afterDrafts {
				if before[draft.Name] != draft.Rev {
					changed = true
				}
			}
		}
	}
	sr.mu.Unlock()
	if err != nil {
		err = fmt.Errorf("api: sync %s: %w", siteID, authErr(err))
		s.mu.Lock()
		site := s.sites[siteID]
		acc, ok := s.accounts[site.AccountID]
		s.mu.Unlock()
		if ok {
			err = s.explainNotInstalled(ctx, &acc, site.RepoURL, err)
		}
		return SyncResult{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	site, ok := s.sites[siteID]
	if !ok { // removed while we fetched
		return SyncResult{}, ErrNotFound
	}
	site.LastSync = time.Now()
	s.sites[siteID] = site
	if err := saveSites(s.dataDir, s.sites); err != nil {
		return SyncResult{}, err
	}
	return SyncResult{
		Site:      site,
		MainRev:   rev,
		Published: published,
		Pushed:    pushed,
		Blocked:   blocked,
	}, nil
}

func anyPending(infos []gitsync.DraftInfo) bool {
	for _, d := range infos {
		if d.Pending {
			return true
		}
	}
	return false
}
