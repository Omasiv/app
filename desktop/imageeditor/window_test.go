package imageeditor

import (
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
	if err := p.Open(Payload{Kind: "file", Name: "b.png"}); err != nil {
		t.Fatal(err)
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
