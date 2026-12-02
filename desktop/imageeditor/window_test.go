package imageeditor

import (
	"errors"
	"testing"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// fakeWindow records calls and reports the visibility it was given.
type fakeWindow struct {
	visible bool
	shows   int
	focuses int
	closes  int
}

func (f *fakeWindow) Show()           { f.shows++; f.visible = true }
func (f *fakeWindow) Focus()          { f.focuses++ }
func (f *fakeWindow) Hide()           { f.visible = false }
func (f *fakeWindow) Close()          { f.closes++; f.visible = false }
func (f *fakeWindow) IsVisible() bool { return f.visible }

// fakeOpener counts how many windows were created and remembers the last one.
type fakeOpener struct {
	opened int
	last   *fakeWindow
}

func (o *fakeOpener) open(application.WebviewWindowOptions) WindowHandle {
	o.opened++
	o.last = &fakeWindow{}
	return o.last
}

type emitted struct {
	name string
	data any
}

// newTestPage returns a page over a fake window, with what it emitted and what dirty was told.
func newTestPage() (*Page, *fakeOpener, *[]emitted, *[]bool) {
	o := &fakeOpener{}
	var emits []emitted
	var dirties []bool
	p := NewPage(NewWindow(o.open), func(name string, data any) {
		emits = append(emits, emitted{name, data})
	}, func(d bool) { dirties = append(dirties, d) })
	return p, o, &emits, &dirties
}

func TestOpenFocusesTheExistingWindow(t *testing.T) {
	p, o, _, _ := newTestPage()
	if err := p.Open(Payload{Kind: "file", Name: "a.png"}); err != nil {
		t.Fatal(err)
	}
	if err := p.Open(Payload{Kind: "file", Name: "b.png"}); !errors.Is(err, ErrBusy) {
		t.Fatalf("second Open err = %v, want ErrBusy while the first image is open", err)
	}
	if o.opened != 1 {
		t.Fatalf("windows opened = %d, want 1", o.opened)
	}
	if o.last.focuses < 2 {
		t.Fatalf("focuses = %d, want the second Open to focus the existing window", o.last.focuses)
	}
}

func TestFinishEmitsResultAndCloses(t *testing.T) {
	p, o, emits, _ := newTestPage()
	if err := p.Open(Payload{Kind: "file", Name: "a.png"}); err != nil {
		t.Fatal(err)
	}
	res := Result{Kind: "used", Edited: &FileOut{Name: "a.png", Mime: "image/png", Data: "AAAA"}}
	if err := p.Finish(res); err != nil {
		t.Fatalf("Finish: %v", err)
	}
	if len(*emits) != 1 || (*emits)[0].name != "image-editor-result" {
		t.Fatalf("emitted = %+v, want one image-editor-result", *emits)
	}
	if got, ok := (*emits)[0].data.(Result); !ok || got.Kind != "used" {
		t.Fatalf("emitted data = %+v", (*emits)[0].data)
	}
	if o.last.closes != 1 {
		t.Fatalf("closes = %d, want 1", o.last.closes)
	}
}

// Review Focus 2: a result that arrives after the editor is gone must not emit or save anything.
func TestFinishAfterCloseEmitsNothingAndErrors(t *testing.T) {
	p, _, emits, _ := newTestPage()
	if err := p.Open(Payload{Kind: "file", Name: "a.png"}); err != nil {
		t.Fatal(err)
	}
	p.Close()
	if err := p.Finish(Result{Kind: "saved"}); err == nil {
		t.Fatal("Finish after Close returned no error")
	}
	if len(*emits) != 0 {
		t.Fatalf("emitted after close: %+v", *emits)
	}
}

func TestTakeWithoutPayloadErrors(t *testing.T) {
	p, _, _, _ := newTestPage()
	if _, err := p.Take(); err == nil {
		t.Fatal("Take before Open returned no error")
	}
}

func TestTakeReturnsThePayloadWhileOpen(t *testing.T) {
	p, _, _, _ := newTestPage()
	want := Payload{Kind: "stored", SiteID: "s1", ItemID: "git:static/a.jpg", Name: "a.jpg"}
	if err := p.Open(want); err != nil {
		t.Fatal(err)
	}
	got, err := p.Take()
	if err != nil || got != want {
		t.Fatalf("Take = %+v, %v; want %+v", got, err, want)
	}
}

func TestDirtyIsForwarded(t *testing.T) {
	p, _, _, dirties := newTestPage()
	p.SetDirty(true)
	if len(*dirties) != 1 || (*dirties)[0] != true {
		t.Fatalf("dirty calls = %v, want [true]", *dirties)
	}
}

// Review Focus 3: a saved edit must not leave the app thinking the editor still has unsaved changes.
func TestFinishClearsTheDirtyFlag(t *testing.T) {
	p, _, _, dirties := newTestPage()
	if err := p.Open(Payload{Kind: "file", Name: "a.png"}); err != nil {
		t.Fatal(err)
	}
	p.SetDirty(true)
	if err := p.Finish(Result{Kind: "used"}); err != nil {
		t.Fatal(err)
	}
	if last := (*dirties)[len(*dirties)-1]; last {
		t.Fatalf("dirty after Finish = true, want false (calls %v)", *dirties)
	}
}

// Review Focus 1: a second image must not be taken on while the first is still being edited; the
// open edit stays, and the caller is told why the new image did not open.
func TestOpenWhileAnotherImageIsOpenKeepsTheFirst(t *testing.T) {
	p, _, _, _ := newTestPage()
	if err := p.Open(Payload{Kind: "file", Name: "first.png"}); err != nil {
		t.Fatal(err)
	}
	if err := p.Open(Payload{Kind: "file", Name: "second.png"}); err == nil {
		t.Fatal("second Open returned no error while the first image is open")
	}
	got, err := p.Take()
	if err != nil || got.Name != "first.png" {
		t.Fatalf("Take = %+v, %v; want the first image to stay", got, err)
	}
}

// The user can close the editor window with its own close button; the next edit must open a window.
func TestShowOpensAWindowAgainAfterTheUserClosedTheOne(t *testing.T) {
	o := &fakeOpener{}
	w := NewWindow(o.open)
	w.Show()
	if o.opened != 1 {
		t.Fatalf("first Show opened %d windows, want 1", o.opened)
	}
	o.last.visible = false // the user closed it
	w.Show()
	if o.opened != 2 {
		t.Fatalf("Show after a user close opened %d windows in total, want 2", o.opened)
	}
}
