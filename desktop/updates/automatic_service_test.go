package updates

import (
	"context"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/updater"
)

func TestAutomaticOffSkipsScheduledCheckOnly(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	s, _ := newTestService(t, f, nil, func(o *Options) { o.Version = "0.0.2" })
	stubInstall(s, nil)
	if err := s.SetAutomatic(false); err != nil {
		t.Fatalf("SetAutomatic(false): %v", err)
	}
	if s.Status().Automatic {
		t.Fatal("status still says automatic after turning it off")
	}

	s.scheduled()
	if n := len(f.latestHits); n != 0 {
		t.Errorf("a scheduled check ran %d time(s) with automatic checks off", n)
	}

	// The person can still check by hand.
	s.checkNow(context.Background())
	if n := len(f.latestHits); n != 1 {
		t.Errorf("a manual check ran %d time(s), want 1", n)
	}
	if st := s.Status(); st.Phase != PhaseUpToDate {
		t.Errorf("phase after a manual check = %s, want up-to-date", st.Phase)
	}
}

func TestAutomaticChoiceSurvivesRestart(t *testing.T) {
	f := newFakeGitHub(t, releasesFixture()...)
	first, _ := newTestService(t, f, nil, nil)
	dir := first.dir
	if err := first.SetAutomatic(false); err != nil {
		t.Fatal(err)
	}

	// A new service on the same folder starts with the saved choice.
	second := New(updater.New(&fakeHost{}), nil, Options{
		Version:    "0.0.1",
		Repository: testRepo,
		ConfigDir:  dir,
		Disabled:   true,
	})
	if second.Status().Automatic {
		t.Error("a relaunch forgot that automatic checks were turned off")
	}
}

func TestSetAutomaticRefusedWhenDisabled(t *testing.T) {
	s := New(nil, nil, Options{Version: "0.0.1", ConfigDir: t.TempDir(), Disabled: true})
	if err := s.SetAutomatic(false); err == nil {
		t.Error("SetAutomatic succeeded in a disabled build")
	}
}
