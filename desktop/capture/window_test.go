package capture

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// fakeWindow records calls and reports the visibility it was given.
type fakeWindow struct {
	visible bool
	shows   int
	focuses int
	hides   int
}

func (f *fakeWindow) Show()           { f.shows++; f.visible = true }
func (f *fakeWindow) Focus()          { f.focuses++ }
func (f *fakeWindow) Hide()           { f.hides++; f.visible = false }
func (f *fakeWindow) IsVisible() bool { return f.visible }

// fakeOpener counts how many windows were created and remembers the last one.
type fakeOpener struct {
	opened int
	last   *fakeWindow
	opts   application.WebviewWindowOptions
}

func (o *fakeOpener) open(opts application.WebviewWindowOptions) WindowHandle {
	o.opened++
	o.opts = opts
	o.last = &fakeWindow{}
	return o.last
}

// Review Focus 5: pressing the key twice must not create a second window.
func TestShowCreatesWindowOnce(t *testing.T) {
	o := &fakeOpener{}
	w := NewWindow(o.open)
	w.Show()
	w.Hide()
	w.Show()
	if o.opened != 1 {
		t.Fatalf("opened %d windows, want 1", o.opened)
	}
}

// Warming creates the window hidden, so the first Show reuses it and shows nothing extra.
func TestWarmCreatesHiddenWindowOnce(t *testing.T) {
	o := &fakeOpener{}
	w := NewWindow(o.open)
	w.Warm()
	w.Warm()
	if o.opened != 1 {
		t.Fatalf("opened %d windows, want 1", o.opened)
	}
	if o.last.shows != 0 || o.last.IsVisible() {
		t.Fatalf("after Warm: shows=%d visible=%v, want hidden and not shown", o.last.shows, o.last.IsVisible())
	}
	w.Show()
	if o.opened != 1 || o.last.shows != 1 {
		t.Fatalf("after Show: opened=%d shows=%d, want the warmed window shown", o.opened, o.last.shows)
	}
}

func TestShowWhileVisibleFocusesWithoutNewWindow(t *testing.T) {
	o := &fakeOpener{}
	w := NewWindow(o.open)
	w.Show()
	before := o.last.focuses
	w.Show()
	if o.opened != 1 {
		t.Fatalf("opened %d windows, want 1", o.opened)
	}
	if o.last.focuses != before+1 {
		t.Fatalf("focuses = %d, want %d (a visible window is focused)", o.last.focuses, before+1)
	}
}

func TestHideKeepsWindow(t *testing.T) {
	o := &fakeOpener{}
	w := NewWindow(o.open)
	w.Show()
	w.Hide()
	if o.last.hides != 1 || o.last.IsVisible() {
		t.Fatalf("after Hide: hides=%d visible=%v, want hidden once", o.last.hides, o.last.IsVisible())
	}
	w.Show()
	if o.opened != 1 || o.last.shows != 2 {
		t.Fatalf("after reopen: opened=%d shows=%d, want the same window shown again", o.opened, o.last.shows)
	}
}

func TestWindowOptionsFullScreen(t *testing.T) {
	opts := WindowOptions()
	if opts.URL != "/capture" {
		t.Fatalf("URL = %q, want /capture", opts.URL)
	}
	if opts.Mac.WindowLevel != application.MacWindowLevelFloating {
		t.Fatalf("WindowLevel = %q, want floating", opts.Mac.WindowLevel)
	}
	want := application.MacWindowCollectionBehaviorCanJoinAllSpaces |
		application.MacWindowCollectionBehaviorFullScreenAuxiliary
	if opts.Mac.CollectionBehavior&want != want {
		t.Fatalf("CollectionBehavior = %d, want it to include %d", opts.Mac.CollectionBehavior, want)
	}
	if !opts.AlwaysOnTop {
		t.Fatal("AlwaysOnTop = false, want true")
	}
	// Showing a plain window activates omasiv, and macOS then switches to omasiv's own Space, away
	// from the full-screen app. A non-activating floating panel keeps the other app active.
	if opts.Mac.WindowClass != application.MacWindowClassPanel {
		t.Fatalf("WindowClass = %v, want the panel class", opts.Mac.WindowClass)
	}
	if !opts.Mac.PanelPreferences.NonActivating || !opts.Mac.PanelPreferences.FloatingPanel {
		t.Fatalf("PanelPreferences = %+v, want non-activating floating", opts.Mac.PanelPreferences)
	}
	if !opts.Hidden {
		t.Fatal("Hidden = false: the window must be created hidden, so Show is the only thing that shows it")
	}
}
