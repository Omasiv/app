package updates

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

// newTestService builds a Service against f. The schedule is parked (an hour apart) so a test
// decides when a check runs. mod can change the options.
func newTestService(
	t *testing.T,
	f *fakeGitHub,
	pub ed25519.PublicKey,
	mod func(*Options),
) (*Service, *fakeHost) {
	t.Helper()
	host := &fakeHost{}
	opts := Options{
		Version:         "0.0.1",
		Repository:      testRepo,
		ConfigDir:       t.TempDir(),
		APIBaseURL:      f.srv.URL,
		DownloadBaseURL: f.srv.URL,
		StartDelay:      time.Hour,
		Interval:        time.Hour,
	}
	if pub != nil {
		opts.PublicKeyText = base64.StdEncoding.EncodeToString(pub)
	}
	if mod != nil {
		mod(&opts)
	}
	s := New(updater.New(host), func(name string, data any) { host.Emit(name, data) }, opts)
	t.Cleanup(s.Stop)
	return s, host
}

// stubInstall replaces the real install (which swaps the running binary) with one that counts
// its calls and returns err.
func stubInstall(s *Service, err error) *atomic.Int32 {
	var calls atomic.Int32
	s.install = func(context.Context) error {
		calls.Add(1)
		return err
	}
	return &calls
}

// signedFixture serves the stable release, signed with priv.
func signedFixture(t *testing.T, priv ed25519.PrivateKey) *fakeGitHub {
	t.Helper()
	f := newFakeGitHub(t, releasesFixture()...)
	f.signWith("v0.0.2", ed25519.Sign(priv, digest256(f.releases[1].body)))
	return f
}

func TestCheckFindsAndStagesUpdate(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	s, host := newTestService(t, f, pub, nil)
	calls := stubInstall(s, nil)

	s.checkNow(context.Background())

	st := s.Status()
	if st.Phase != PhaseReady {
		t.Fatalf("phase = %s, want ready (error %q)", st.Phase, st.Error)
	}
	if st.AvailableVersion != "0.0.2" {
		t.Errorf("available = %q, want 0.0.2", st.AvailableVersion)
	}
	if !st.Signed {
		t.Error("status says unsigned, but a key is configured")
	}
	if st.LastChecked == "" {
		t.Error("LastChecked not set after a completed check")
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("install ran %d times, want 1", n)
	}
	if !contains(host.emitted(), EventChanged) {
		t.Errorf("no %s event emitted; got %v", EventChanged, host.emitted())
	}
}

func TestCheckUpToDateInstallsNothing(t *testing.T) {
	_, pub := newTestKey(t)
	f := newFakeGitHub(t, releasesFixture()...)
	s, _ := newTestService(t, f, pub, func(o *Options) { o.Version = "0.0.2" })
	calls := stubInstall(s, nil)

	s.checkNow(context.Background())

	st := s.Status()
	if st.Phase != PhaseUpToDate {
		t.Fatalf("phase = %s, want up-to-date", st.Phase)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("install ran %d times for an up-to-date app", n)
	}
	if st.AvailableVersion != "" {
		t.Errorf("available = %q for an up-to-date app", st.AvailableVersion)
	}
}

func TestCheckErrorThenRecovery(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	s, _ := newTestService(t, f, nil, func(o *Options) { o.Version = "0.0.2" })
	stubInstall(s, nil)

	f.failAPI.Store(true)
	s.checkNow(context.Background())
	if st := s.Status(); st.Phase != PhaseError || st.Error == "" {
		t.Fatalf(
			"after failing API: phase=%s error=%q, want error with a message",
			st.Phase,
			st.Error,
		)
	}

	f.failAPI.Store(false)
	s.checkNow(context.Background())
	if st := s.Status(); st.Phase != PhaseUpToDate || st.Error != "" {
		t.Errorf(
			"after recovery: phase=%s error=%q, want up-to-date and no error",
			st.Phase,
			st.Error,
		)
	}
}

func TestInstallFailureIsAnError(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	s, _ := newTestService(t, f, pub, nil)
	stubInstall(s, errors.New("disk full"))

	s.checkNow(context.Background())

	st := s.Status()
	if st.Phase != PhaseError {
		t.Fatalf("phase = %s, want error", st.Phase)
	}
	if !strings.Contains(st.Error, "disk full") {
		t.Errorf("error = %q, want the install failure", st.Error)
	}
}

func TestReadyIsKeptWhenNothingNewerAppears(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	s, _ := newTestService(t, f, pub, nil)
	calls := stubInstall(s, nil)

	s.checkNow(context.Background())
	if s.Status().Phase != PhaseReady {
		t.Fatalf("setup: phase = %s, want ready", s.Status().Phase)
	}

	f.withdraw() // the release is gone: nothing newer now
	s.checkNow(context.Background())

	if st := s.Status(); st.Phase != PhaseReady {
		t.Errorf(
			"phase = %s after an empty check, want ready (the staged update must stay)",
			st.Phase,
		)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("install ran %d times, want 1", n)
	}
}

func TestScheduledCheckSkipsWhenReady(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	s, _ := newTestService(t, f, pub, nil)
	stubInstall(s, nil)
	s.checkNow(context.Background())
	drain(f.latestHits)

	s.scheduled()

	if n := len(f.latestHits); n != 0 {
		t.Errorf("scheduled check ran %d time(s) while an update waits for restart", n)
	}
}

func TestStartChecksOnLaunch(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	s, _ := newTestService(t, f, nil, func(o *Options) {
		o.Version = "0.0.2"
		o.StartDelay = 10 * time.Millisecond
	})
	stubInstall(s, nil)

	s.Start()
	select {
	case <-f.latestHits:
	case <-time.After(5 * time.Second):
		t.Fatal("no check ran after launch")
	}
	waitFor(t, "the launch check to finish", func() bool {
		return s.Status().Phase == PhaseUpToDate
	})
	s.Stop()
	s.Stop() // a second stop must return too
}

func TestDisabledServiceDoesNothing(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	s, _ := newTestService(t, f, nil, func(o *Options) { o.Disabled = true })
	stubInstall(s, nil)

	if st := s.Status(); st.Phase != PhaseDisabled || st.Error != "" {
		t.Fatalf("disabled status = %+v, want disabled with no error", st)
	}
	s.Start()
	s.CheckNow()
	s.checkNow(context.Background())
	if n := len(f.latestHits); n != 0 {
		t.Errorf("a disabled build contacted the release source %d time(s)", n)
	}
	if err := s.Restart(); err == nil {
		t.Error("Restart succeeded in a disabled build")
	}
	if err := s.SetChannel("beta"); err == nil {
		t.Error("SetChannel succeeded in a disabled build")
	}
}

func TestBadPublicKeyDisablesWithReason(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	s, _ := newTestService(t, f, nil, func(o *Options) { o.PublicKeyText = "%%% not a key" })
	st := s.Status()
	if st.Phase != PhaseDisabled {
		t.Fatalf(
			"phase = %s, want disabled: an unusable key must not fall back to unsigned updates",
			st.Phase,
		)
	}
	if !strings.Contains(st.Error, "public key") {
		t.Errorf("error = %q, want it to name the public key", st.Error)
	}
}

func TestMissingRepositoryDisablesWithReason(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	s, _ := newTestService(t, f, nil, func(o *Options) { o.Repository = "" })
	if st := s.Status(); st.Phase != PhaseDisabled || st.Error == "" {
		t.Errorf("status = %+v, want disabled with a reason", st)
	}
}

func TestRestartNeedsAReadyUpdate(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	s, host := newTestService(t, f, nil, func(o *Options) { o.Version = "0.0.2" })
	stubInstall(s, nil)
	s.checkNow(context.Background()) // up to date: nothing ready

	if err := s.Restart(); err == nil {
		t.Fatal("Restart succeeded with no update ready")
	}
	if n := host.quits.Load(); n != 0 {
		t.Errorf("the app was asked to quit %d time(s) with nothing ready", n)
	}
}

func TestSetChannelPersistsAndChecksTheNewChannel(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	// The beta release is signed too, so the new channel can stage it.
	f.signWith("v0.0.3-beta.1", ed25519.Sign(priv, digest256(f.releases[0].body)))
	s, _ := newTestService(t, f, pub, nil)
	stubInstall(s, nil)

	if err := s.SetChannel("nightly"); err == nil {
		t.Fatal("SetChannel accepted an unknown channel")
	}
	if got := s.Status().Channel; got != ChannelStable {
		t.Fatalf("channel after a refused change = %q", got)
	}

	if err := s.SetChannel("beta"); err != nil {
		t.Fatalf("SetChannel(beta): %v", err)
	}
	if got := loadChannel(s.dir); got != ChannelBeta {
		t.Errorf("saved channel = %q, want beta", got)
	}
	if got := s.Status().Channel; got != ChannelBeta {
		t.Errorf("status channel = %q, want beta", got)
	}
	waitFor(t, "the beta check to stage the prerelease", func() bool {
		st := s.Status()
		return st.Phase == PhaseReady && st.AvailableVersion == "0.0.3-beta.1"
	})
}

func contains(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}

func drain(ch chan struct{}) {
	for {
		select {
		case <-ch:
		default:
			return
		}
	}
}

func TestReadyVersionIsAnnouncedOnce(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	var told []string
	s, _ := newTestService(t, f, pub, func(o *Options) {
		o.OnReady = func(v string) { told = append(told, v) }
	})
	stubInstall(s, nil)

	s.checkNow(context.Background())
	s.checkNow(context.Background()) // ready again: same version, nothing new to say

	if len(told) != 1 {
		t.Fatalf("announced %v, want the ready version once", told)
	}
}

func TestRestartRelaunchesOnlyWhenReady(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	s, host := newTestService(t, f, pub, nil)
	stubInstall(s, nil)
	var relaunches atomic.Int32
	s.restart = func(context.Context) error {
		relaunches.Add(1)
		return nil
	}

	if err := s.Restart(); err == nil {
		t.Fatal("Restart succeeded before any check")
	}
	if n := relaunches.Load(); n != 0 {
		t.Fatalf("relaunched %d time(s) with nothing ready", n)
	}

	s.checkNow(context.Background())
	if err := s.Restart(); err != nil {
		t.Fatalf("Restart with an update ready: %v", err)
	}
	if n := relaunches.Load(); n != 1 {
		t.Errorf("relaunched %d time(s), want 1", n)
	}
	if n := host.quits.Load(); n != 0 {
		t.Errorf("the app quit itself %d time(s); the updater quits, not the service", n)
	}
}

func TestSwitchingChannelDropsTheStagedUpdate(t *testing.T) {
	priv, pub := newTestKey(t)
	f := signedFixture(t, priv)
	s, _ := newTestService(t, f, pub, nil)
	stubInstall(s, nil)
	var relaunches atomic.Int32
	s.restart = func(context.Context) error {
		relaunches.Add(1)
		return nil
	}

	s.checkNow(context.Background())
	if s.Status().Phase != PhaseReady {
		t.Fatalf("setup: phase = %s, want ready", s.Status().Phase)
	}

	// The beta channel has nothing newer than this app, so its check finds nothing to stage.
	f.withdraw()
	if err := s.SetChannel("beta"); err != nil {
		t.Fatalf("SetChannel(beta): %v", err)
	}
	waitFor(t, "the beta check to finish", func() bool {
		return s.Status().Phase == PhaseUpToDate
	})

	if err := s.Restart(); err == nil {
		t.Error("Restart relaunched into the stable build after the channel changed")
	}
	if n := relaunches.Load(); n != 0 {
		t.Errorf("relaunched %d time(s) into a build from the old channel", n)
	}
	if st := s.Status(); st.AvailableVersion != "" {
		t.Errorf("available version = %q after the channel changed, want none", st.AvailableVersion)
	}
}

// The Wails updater checks signatures against Config.PublicKey, not the provider's key. A signed
// release is refused unless that field is set (the v0.0.1-beta.4 install error).
func TestUpdaterConfigCarriesThePublicKey(t *testing.T) {
	_, pub := newTestKey(t)
	cp := &channelProvider{}
	cfg := updaterConfig("0.0.1", cp, pub)
	if !bytes.Equal(cfg.PublicKey, pub) {
		t.Fatalf("updater Config.PublicKey = %x, want the release key %x", cfg.PublicKey, pub)
	}
}
