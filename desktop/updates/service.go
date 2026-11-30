// Package updates runs the desktop app's update checks and reports them to the page. It drives the
// Wails updater (app.Updater) with its own schedule and never opens a window: the page shows the
// state in Settings > About & updates, and a notice appears only when an update is ready to
// install (ADR 0073).
package updates

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// Phase is where the updater is now.
type Phase string

const (
	// PhaseDisabled: updates are off (a development build, or the updater could not start).
	PhaseDisabled Phase = "disabled"
	// PhaseIdle: no check has run yet this session.
	PhaseIdle Phase = "idle"
	// PhaseChecking: asking the release source for a newer version.
	PhaseChecking Phase = "checking"
	// PhaseUpToDate: the last check found nothing newer.
	PhaseUpToDate Phase = "up-to-date"
	// PhaseDownloading: a newer version was found and is being downloaded and checked.
	PhaseDownloading Phase = "downloading"
	// PhaseReady: the new version is installed and waits for a restart.
	PhaseReady Phase = "ready"
	// PhaseError: the last check or install failed; Error says why.
	PhaseError Phase = "error"
)

// EventChanged is the event the page listens to. Its payload is a Status.
const EventChanged = "updates:changed"

const (
	defaultStartDelay = 10 * time.Second
	defaultInterval   = 24 * time.Hour
)

// Status is everything the About view shows about updates.
type Status struct {
	CurrentVersion   string  `json:"currentVersion"`
	Channel          Channel `json:"channel"`
	Phase            Phase   `json:"phase"`
	AvailableVersion string  `json:"availableVersion,omitempty"`
	// Signed is true when releases must carry a signature that this build checks.
	Signed bool `json:"signed"`
	// Automatic is true when checks run on start and daily. Off, only "Check for updates" checks.
	Automatic bool `json:"automatic"`
	// LastChecked is the time of the last completed check, RFC 3339 in UTC.
	LastChecked string `json:"lastChecked,omitempty"`
	// Error is the last failure, kept until the next check that succeeds.
	Error string `json:"error,omitempty"`
}

// Options configure a Service. The zero value of each duration uses the default.
type Options struct {
	// Version is the running app's version without a "v" prefix.
	Version string
	// Repository is the GitHub repository ("owner/name") releases come from.
	Repository string
	// ConfigDir holds the persisted channel choice.
	ConfigDir string
	// Disabled turns updates off (a development build). Nothing is checked or initialised.
	Disabled bool
	// PublicKeyText is the release signing key (base64, see EmbeddedPublicKey). Blank: unsigned.
	PublicKeyText string
	// APIBaseURL and DownloadBaseURL override the GitHub hosts. Tests use them.
	APIBaseURL      string
	DownloadBaseURL string
	// StartDelay is how long after launch the first check runs.
	StartDelay time.Duration
	// Interval is how often checks run after the first.
	Interval time.Duration
	// OnReady is told once for each version that is downloaded and ready to restart into. nil = not told.
	OnReady func(version string)
}

// Service checks for updates on a schedule, on demand, and on the page's request.
type Service struct {
	emit     func(name string, data any)
	disabled bool
	u        *updater.Updater
	provider *channelProvider
	dir      string

	startDelay time.Duration
	interval   time.Duration
	// onReady is told once per ready version; announced is the last one told. Guarded by flow.
	onReady   func(version string)
	announced string
	// install downloads, verifies and stages a release Check found. It is DownloadAndInstall in
	// production; tests replace it, since the real one swaps the running binary.
	install func(context.Context) error
	// restart quits and relaunches into the staged update. It is Updater.Restart in production;
	// tests replace it, since the real one quits the process.
	restart func(context.Context) error

	// flow lets one check or install run at a time.
	flow sync.Mutex
	// mu guards status.
	mu     sync.Mutex
	status Status

	ctx      context.Context
	cancel   context.CancelFunc
	stopOnce sync.Once
	wg       sync.WaitGroup
}

// New returns a Service. It never fails: a configuration it cannot use leaves the service disabled
// with the reason in Status.Error, so the About view can say so. u is initialised here unless the
// service is disabled. emit receives EventChanged; it may be nil.
func New(u *updater.Updater, emit func(name string, data any), opts Options) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	if emit == nil {
		emit = func(string, any) {}
	}
	s := &Service{
		emit:       emit,
		dir:        opts.ConfigDir,
		startDelay: opts.StartDelay,
		interval:   opts.Interval,
		onReady:    opts.OnReady,
		ctx:        ctx,
		cancel:     cancel,
		status: Status{
			CurrentVersion: opts.Version,
			Channel:        loadChannel(opts.ConfigDir),
			Automatic:      loadAutomatic(opts.ConfigDir),
			Phase:          PhaseIdle,
		},
	}
	if s.startDelay == 0 {
		s.startDelay = defaultStartDelay
	}
	if s.interval == 0 {
		s.interval = defaultInterval
	}
	if opts.Disabled {
		s.disableWith(nil)
		return s
	}
	if err := s.setup(u, opts); err != nil {
		s.disableWith(err)
	}
	return s
}

// setup initialises the Wails updater. It returns an error when that cannot be done, and nil
// when the service is ready to check.
func (s *Service) setup(u *updater.Updater, opts Options) error {
	if u == nil {
		return errors.New("the app has no updater")
	}
	key, err := ParsePublicKey(opts.PublicKeyText)
	if err != nil {
		return err
	}
	repo := opts.Repository
	if repo == "" {
		return errors.New("no update repository configured")
	}
	cp, err := newChannelProvider(s.status.Channel, providerOptions{
		Repository:      repo,
		APIBaseURL:      opts.APIBaseURL,
		DownloadBaseURL: opts.DownloadBaseURL,
		PublicKey:       key,
	})
	if err != nil {
		return err
	}
	// No window ever opens (WindowNone) and the Wails schedule stays off (CheckInterval zero):
	// this service calls Check and DownloadAndInstall itself, so it knows each phase.
	if err := u.Init(updaterConfig(opts.Version, cp, key)); err != nil {
		return fmt.Errorf("init updater: %w", err)
	}
	s.u = u
	s.provider = cp
	s.install = u.DownloadAndInstall
	s.restart = u.Restart
	s.status.Signed = len(key) > 0
	return nil
}

// disableWith turns updates off. A non-nil reason is shown as the error.
func (s *Service) disableWith(reason error) {
	s.disabled = true
	s.status.Phase = PhaseDisabled
	if reason != nil {
		s.status.Error = reason.Error()
	}
}

// Start begins the schedule: a first check after StartDelay, then one every Interval. It does
// nothing when updates are off.
func (s *Service) Start() {
	if s.disabled {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		start := time.NewTimer(s.startDelay)
		defer start.Stop()
		select {
		case <-s.ctx.Done():
			return
		case <-start.C:
		}
		s.scheduled()
		tick := time.NewTicker(s.interval)
		defer tick.Stop()
		for {
			select {
			case <-s.ctx.Done():
				return
			case <-tick.C:
				s.scheduled()
			}
		}
	}()
}

// scheduled runs a check unless automatic checks are off or an update is already waiting for a
// restart.
func (s *Service) scheduled() {
	st := s.Status()
	if !st.Automatic || st.Phase == PhaseReady {
		return
	}
	s.checkNow(s.ctx)
}

// Stop ends the schedule and waits for a running check to return. Safe to call more than once.
func (s *Service) Stop() {
	s.stopOnce.Do(s.cancel)
	s.wg.Wait()
}

// Status returns the current state.
func (s *Service) Status() Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.status
}

// CheckNow starts a check in the background and returns at once. A check already running is left
// to finish. The page and the menu both call it.
func (s *Service) CheckNow() {
	if s.disabled {
		return
	}
	go s.checkNow(s.ctx)
}

// Restart quits the app and starts the new version. It fails unless an update is ready.
func (s *Service) Restart() error {
	if s.disabled {
		return errors.New("updates are off in this build")
	}
	if s.Status().Phase != PhaseReady {
		return errors.New("no update is ready to install")
	}
	return s.restart(s.ctx)
}

// SetChannel switches between stable and beta, saves the choice and checks the new channel.
func (s *Service) SetChannel(channel string) error {
	c := Channel(channel)
	if c != ChannelStable && c != ChannelBeta {
		return fmt.Errorf("unknown update channel %q", channel)
	}
	if s.disabled {
		return errors.New("updates are off in this build")
	}
	if err := saveChannel(s.dir, c); err != nil {
		return err
	}
	s.provider.Set(c)
	s.update(func(st *Status) {
		st.Channel = c
		// A staged update belongs to the channel it was found on. Stop offering it here: Restart
		// refuses until the new channel's check stages one of its own.
		if st.Phase == PhaseReady {
			st.Phase = PhaseIdle
			st.AvailableVersion = ""
		}
	})
	go s.checkNow(s.ctx)
	return nil
}

// SetAutomatic turns checks on start and daily on or off, and saves the choice. A manual check
// still works when they are off.
func (s *Service) SetAutomatic(on bool) error {
	if s.disabled {
		return errors.New("updates are off in this build")
	}
	if err := saveAutomatic(s.dir, on); err != nil {
		return err
	}
	s.update(func(st *Status) { st.Automatic = on })
	return nil
}

// checkNow runs one check, and an install when one is found. It returns at once when another
// check or install is already running.
func (s *Service) checkNow(ctx context.Context) {
	if s.disabled {
		return
	}
	if !s.flow.TryLock() {
		return
	}
	defer s.flow.Unlock()

	prev := s.Status().Phase
	if prev != PhaseReady {
		s.update(func(st *Status) { st.Phase = PhaseChecking })
	}
	rel, err := s.u.Check(ctx)
	checked := time.Now().UTC().Format(time.RFC3339)
	switch {
	case err != nil:
		s.update(func(st *Status) {
			st.LastChecked = checked
			st.Error = err.Error()
			if prev != PhaseReady {
				st.Phase = PhaseError
			}
		})
	case rel == nil:
		s.update(func(st *Status) {
			st.LastChecked = checked
			st.Error = ""
			if prev != PhaseReady {
				st.Phase = PhaseUpToDate
			}
		})
	default:
		s.update(func(st *Status) {
			st.Phase = PhaseDownloading
			st.AvailableVersion = rel.Version
			st.Error = ""
		})
		if err := s.install(ctx); err != nil {
			s.update(func(st *Status) {
				st.Phase = PhaseError
				st.Error = err.Error()
				st.LastChecked = checked
			})
			return
		}
		s.update(func(st *Status) {
			st.Phase = PhaseReady
			st.LastChecked = checked
		})
		if v := rel.Version; s.onReady != nil && v != s.announced {
			s.announced = v
			s.onReady(v)
		}
	}
}

// update applies change to the status and tells the page.
func (s *Service) update(change func(*Status)) {
	s.mu.Lock()
	change(&s.status)
	snapshot := s.status
	s.mu.Unlock()
	s.emit(EventChanged, snapshot)
}

// updaterConfig is the Wails updater's config. Its PublicKey is the trust root Wails checks every
// release signature against; without it a signed release fails with "none configured", so the key
// goes here as well as to the provider, which only attaches the signature.
func updaterConfig(version string, cp *channelProvider, key []byte) updater.Config {
	return updater.Config{
		CurrentVersion: version,
		Providers:      []updater.Provider{cp},
		Window:         updater.WindowNone,
		PublicKey:      key,
	}
}
