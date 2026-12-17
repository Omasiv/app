package platform

import (
	"context"
	"errors"
	"testing"
)

func TestCapabilitiesReportNilAsUnavailable(t *testing.T) {
	if got := (Platform{}).Capabilities(); got != (Capabilities{}) {
		t.Fatalf("empty platform = %+v, want all false", got)
	}
	p := Platform{Secrets: &MemorySecrets{}, PDF: &FakePDF{}, Events: &MemoryEvents{}}
	want := Capabilities{Secrets: true, PDF: true, Events: true}
	if got := p.Capabilities(); got != want {
		t.Fatalf("Capabilities = %+v, want %+v", got, want)
	}
}

func TestFakePDF(t *testing.T) {
	ok := &FakePDF{Out: []byte("png")}
	got, err := ok.RenderFirstPage(context.Background(), []byte("pdf"))
	if err != nil || string(got) != "png" || ok.Calls() != 1 {
		t.Fatalf("render = %q, %v, calls %d", got, err, ok.Calls())
	}
	bad := &FakePDF{Err: errors.New("corrupt")}
	if _, err := bad.RenderFirstPage(context.Background(), nil); err == nil {
		t.Fatal("error not returned")
	}
}

func TestFakePreviewMissingAndStart(t *testing.T) {
	f := &FakePreview{
		Programs: map[string]bool{"node": true},
		Paths:    map[string]bool{"package.json": true},
		URL:      "http://127.0.0.1:4321",
	}
	needs := []PreviewNeed{
		{Name: "Node", Program: "node"},
		{Name: "Hugo", Program: "hugo"},
		{Name: "Config", Path: "config.yml"},
	}
	missing, err := f.Missing(context.Background(), "/site", needs)
	if err != nil {
		t.Fatal(err)
	}
	if len(missing) != 2 || missing[0].Name != "Hugo" || missing[1].Name != "Config" {
		t.Fatalf("missing = %+v", missing)
	}

	p, err := f.Start(context.Background(), "/site", []string{"node", "dev", "{port}"})
	if err != nil {
		t.Fatal(err)
	}
	if p.URL() != "http://127.0.0.1:4321" {
		t.Fatalf("URL = %q", p.URL())
	}
	if err := p.Stop(); err != nil {
		t.Fatal(err)
	}
	<-p.Done()
	if p.Err() == nil {
		t.Fatal("Err is nil after Stop")
	}
	if len(f.Started()) != 1 {
		t.Fatalf("started = %v", f.Started())
	}
}

func TestFakePreviewStartFailureCarriesLog(t *testing.T) {
	f := &FakePreview{StartErr: errors.New("exit 1")}
	_, err := f.Start(context.Background(), "/site", []string{"x"})
	var se *PreviewStartError
	if !errors.As(err, &se) || se.Log == "" {
		t.Fatalf("err = %v, want *PreviewStartError with a log", err)
	}
}

func TestMemoryEventsKeepsOrder(t *testing.T) {
	var m EventSink = &MemoryEvents{}
	m.OnEvent(Event{Operation: "clone", Phase: "started"})
	m.OnEvent(Event{Operation: "clone", Phase: "finished"})
	got := m.(*MemoryEvents).Events()
	if len(got) != 2 || got[0].Phase != "started" || got[1].Phase != "finished" {
		t.Fatalf("events = %+v", got)
	}
}
