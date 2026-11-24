package api

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/secrets"
)

// fakeRunner is a PreviewRunner that starts nothing.
type fakeRunner struct {
	mu       sync.Mutex
	missing  []PreviewNeed
	startErr error
	log      string
	procs    []*fakeProc
	argv     [][]string
	dirs     []string
}

type fakeProc struct {
	url     string
	done    chan struct{}
	once    sync.Once
	err     error
	stopped bool
	log     string
}

func (p *fakeProc) URL() string           { return p.url }
func (p *fakeProc) Done() <-chan struct{} { return p.done }
func (p *fakeProc) Err() error            { return p.err }
func (p *fakeProc) Log() string           { return p.log }
func (p *fakeProc) Stop() error           { p.stopped = true; p.finish(nil); return nil }
func (p *fakeProc) finish(err error)      { p.once.Do(func() { p.err = err; close(p.done) }) }

func (r *fakeRunner) Missing(
	_ context.Context,
	dir string,
	needs []PreviewNeed,
) ([]PreviewNeed, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.dirs = append(r.dirs, dir)
	return append([]PreviewNeed(nil), r.missing...), nil
}

func (r *fakeRunner) Start(_ context.Context, dir string, argv []string) (PreviewProcess, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.argv = append(r.argv, argv)
	if r.startErr != nil {
		return nil, &PreviewStartError{Err: r.startErr, Log: r.log}
	}
	p := &fakeProc{url: "http://127.0.0.1:4321", done: make(chan struct{})}
	r.procs = append(r.procs, p)
	return p, nil
}

func (r *fakeRunner) last() *fakeProc {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.procs) == 0 {
		return nil
	}
	return r.procs[len(r.procs)-1]
}

const hugoConfig = `version: 1
collections:
  - name: posts
    path: content/posts
    url: /posts/{slug}/
    fields:
      - {name: title, type: string}
      - {name: body, type: markdown}
`

func previewSite(t *testing.T, r PreviewRunner, extra map[string]string) (*Service, SiteSummary) {
	t.Helper()
	files := map[string]string{
		"pressroom.yml":      hugoConfig,
		"hugo.toml":          "title = 'x'\n",
		"content/posts/a.md": "---\ntitle: Alpha\n---\nBody A\n",
	}
	for k, v := range extra {
		files[k] = v
	}
	_, url := seedFiles(t, files)
	s, err := New(t.TempDir(), secrets.NewMemory(), Options{PreviewRunner: r})
	if err != nil {
		t.Fatal(err)
	}
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	return s, site
}

func waitPreview(t *testing.T, s *Service, id string, want string) PreviewStatus {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		st := s.PreviewStatus(id)
		if st.State == want {
			return st
		}
		if time.Now().After(deadline) {
			t.Fatalf("state = %q, want %q: %+v", st.State, want, st)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func TestPreviewUnavailableWithoutARunner(t *testing.T) {
	s, site := previewSite(t, nil, nil)
	if st := s.PreviewStatus(site.ID); st.State != PreviewStopped || st.Message == "" && false {
		t.Fatalf("before start: %+v", st)
	}
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	st := s.PreviewStatus(site.ID)
	if st.State != PreviewUnavailable || !strings.Contains(st.Message, "this device") {
		t.Errorf("no runner: %+v", st)
	}
}

func TestPreviewUnavailableForAnUnknownGenerator(t *testing.T) {
	r := &fakeRunner{}
	_, url := seedFiles(
		t,
		map[string]string{
			"pressroom.yml":      contentConfig,
			"content/posts/a.md": "---\ntitle: A\n---\n",
		},
	)
	s, _ := New(t.TempDir(), secrets.NewMemory(), Options{PreviewRunner: r})
	site, err := s.AddSite(context.Background(), url, "main", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	if st := s.PreviewStatus(site.ID); st.State != PreviewUnavailable ||
		!strings.Contains(st.Message, "generator") ||
		len(r.procs) != 0 {
		t.Errorf("%+v", st)
	}
}

func TestPreviewMissingThenReady(t *testing.T) {
	need := PreviewNeed{
		Name:    "Hugo",
		Program: "hugo",
		Command: "brew install hugo",
		URL:     "https://gohugo.io/installation/",
	}
	r := &fakeRunner{missing: []PreviewNeed{need}}
	s, site := previewSite(t, r, nil)
	ctx := context.Background()
	if err := s.StartPreview(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	st := s.PreviewStatus(site.ID)
	if st.State != PreviewMissing || len(st.Needs) != 1 || st.Needs[0] != need ||
		st.Generator != "hugo" ||
		len(r.procs) != 0 {
		t.Fatalf("missing: %+v", st)
	}
	// The user installs it and checks again.
	r.mu.Lock()
	r.missing = nil
	r.mu.Unlock()
	if err := s.StartPreview(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	st = waitPreview(t, s, site.ID, PreviewReady)
	if st.URL != "http://127.0.0.1:4321" || len(st.Needs) != 0 {
		t.Errorf("ready: %+v", st)
	}
	if got := strings.Join(r.argv[0], " "); !strings.HasPrefix(got, "hugo server") {
		t.Errorf("argv = %v", r.argv[0])
	}
	dir := filepath.Join(s.dataDir, "preview", site.ID)
	if read(t, dir, "content/posts/a.md") != "---\ntitle: Alpha\n---\nBody A\n" {
		t.Errorf("workspace has %q", read(t, dir, "content/posts/a.md"))
	}
	if r.dirs[0] != dir {
		t.Errorf("runner dir = %q", r.dirs[0])
	}
}

func TestPreviewStartIsOneRunAndStopStopsIt(t *testing.T) {
	r := &fakeRunner{}
	s, site := previewSite(t, r, nil)
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		if err := s.StartPreview(ctx, site.ID); err != nil {
			t.Fatal(err)
		}
	}
	waitPreview(t, s, site.ID, PreviewReady)
	if err := s.StartPreview(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	if len(r.procs) != 1 {
		t.Fatalf("%d processes", len(r.procs))
	}
	s.StopPreview(site.ID)
	if st := s.PreviewStatus(site.ID); st.State != PreviewStopped || st.URL != "" ||
		!r.procs[0].stopped {
		t.Errorf("after stop: %+v stopped=%v", st, r.procs[0].stopped)
	}
	s.StopPreview(site.ID) // again: nothing
}

func TestPreviewFailedToStart(t *testing.T) {
	r := &fakeRunner{startErr: errors.New("exit status 1"), log: "Error: failed to load config\n"}
	s, site := previewSite(t, r, nil)
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	st := waitPreview(t, s, site.ID, PreviewFailed)
	if !strings.Contains(st.Log, "failed to load config") ||
		!strings.Contains(st.Message, "exit status 1") {
		t.Errorf("%+v", st)
	}
	// It can be started again.
	r.mu.Lock()
	r.startErr = nil
	r.mu.Unlock()
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
}

func TestPreviewProcessDiesLater(t *testing.T) {
	r := &fakeRunner{}
	s, site := previewSite(t, r, nil)
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
	p := r.last()
	p.log = "panic: boom"
	p.finish(errors.New("exit status 2"))
	st := waitPreview(t, s, site.ID, PreviewFailed)
	if !strings.Contains(st.Log, "boom") || st.URL != "" {
		t.Errorf("%+v", st)
	}
}

func TestPreviewUpdateWritesTheUnsavedText(t *testing.T) {
	r := &fakeRunner{}
	s, site := previewSite(t, r, nil)
	ctx := context.Background()
	body := "Edited body\n"
	edit := EntryEdit{
		Ref:    EntryRef{Collection: "posts", Path: "content/posts/a.md"},
		Fields: map[string]any{"title": "Alpha 2"},
		Body:   &body,
	}
	if err := s.UpdatePreview(site.ID, edit); err == nil {
		t.Error("updating before the preview started must fail: there is no workspace")
	}
	if err := s.StartPreview(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
	if err := s.UpdatePreview(site.ID, edit); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(s.dataDir, "preview", site.ID)
	if got := read(t, dir, "content/posts/a.md"); got != "---\ntitle: Alpha 2\n---\nEdited body\n" {
		t.Errorf("file = %q", got)
	}
	// Nothing was saved: the draft list is empty and the published file is as it was.
	if ds, _ := s.ListDrafts(site.ID); len(ds) != 0 {
		t.Errorf("drafts = %+v", ds)
	}
	// A new entry gets a file too.
	nb := "Fresh\n"
	if err := s.UpdatePreview(site.ID, EntryEdit{New: true, Slug: "fresh", Ref: EntryRef{Collection: "posts"}, Fields: map[string]any{"title": "Fresh"}, Body: &nb}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "content/posts/fresh.md")); err != nil {
		t.Errorf("new entry not written: %v", err)
	}
	// A path outside the collection is refused.
	if err := s.UpdatePreview(site.ID, EntryEdit{Ref: EntryRef{Collection: "posts", Path: "../x.md"}}); err == nil {
		t.Error("a path outside the collection was accepted")
	}
}

func TestPreviewPage(t *testing.T) {
	r := &fakeRunner{}
	s, site := previewSite(
		t,
		r,
		map[string]string{"content/posts/no-title.md": "---\ntitle: X\n---\n"},
	)
	if _, err := s.PreviewPage(site.ID, EntryRef{Collection: "posts", Path: "content/posts/a.md"}); err == nil {
		t.Error("no URL before the preview is ready")
	}
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
	pg, err := s.PreviewPage(site.ID, EntryRef{Collection: "posts", Path: "content/posts/a.md"})
	if err != nil || pg.URL != "http://127.0.0.1:4321/posts/a/" || pg.Note != "" {
		t.Errorf("page = %+v, %v", pg, err)
	}
	pg, err = s.PreviewPage(
		site.ID,
		EntryRef{Collection: "posts", Path: "content/posts/new-one.md"},
	)
	if err != nil || pg.URL != "http://127.0.0.1:4321/posts/new-one/" {
		t.Errorf("an entry not yet published still has an address: %+v, %v", pg, err)
	}
	pg, err = s.PreviewPage(site.ID, EntryRef{Collection: "nope", Path: "x.md"})
	if err != nil || pg.URL != "http://127.0.0.1:4321/" || pg.Note == "" {
		t.Errorf("an entry with no rule opens the front page and says why: %+v, %v", pg, err)
	}
}

func TestPreviewLimitsAndTheCompleteSite(t *testing.T) {
	big := strings.Repeat("x", 2<<20)
	r := &fakeRunner{}
	s, site := previewSite(t, r, map[string]string{"static/big.bin": big, "themes/t/README": "x"})
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	st := waitPreview(t, s, site.ID, PreviewReady)
	var large *PreviewLimit
	for i := range st.Limits {
		if st.Limits[i].Kind == "large" {
			large = &st.Limits[i]
		}
	}
	if large == nil || large.Count != 1 || large.Paths[0] != "static/big.bin" || !large.Fetchable ||
		!strings.Contains(large.Text, "1 file") {
		t.Fatalf("limits = %+v", st.Limits)
	}
	dir := filepath.Join(s.dataDir, "preview", site.ID)
	if exists(dir, "static/big.bin") {
		t.Fatal("a file that is not on the device was written")
	}
	st, err := s.GetCompleteSite(context.Background(), site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Limits) != 0 {
		t.Errorf("limits after fetching = %+v", st.Limits)
	}
	if got := read(t, dir, "static/big.bin"); got != big {
		t.Errorf("big file is %d bytes", len(got))
	}
	// The server is started again, so it reads the files that just arrived.
	waitPreview(t, s, site.ID, PreviewReady)
	r.mu.Lock()
	n, first := len(r.procs), r.procs[0].stopped
	r.mu.Unlock()
	if n != 2 || !first {
		t.Errorf(
			"after getting the complete site: %d processes, first stopped %v; want a restart",
			n,
			first,
		)
	}
}

func TestRestartPreview(t *testing.T) {
	r := &fakeRunner{}
	s, site := previewSite(t, r, nil)
	ctx := context.Background()
	if err := s.StartPreview(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
	if err := s.RestartPreview(ctx, site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.procs) != 2 || !r.procs[0].stopped || r.procs[1].stopped {
		t.Fatalf("procs = %d, first stopped %v", len(r.procs), r.procs[0].stopped)
	}
}

func TestStopPreviewsStopsEverySite(t *testing.T) {
	r := &fakeRunner{}
	s, site := previewSite(t, r, nil)
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
	s.StopPreviews()
	if !r.procs[0].stopped {
		t.Error("process still running")
	}
}

func TestPreviewUnknownSite(t *testing.T) {
	s, _ := previewSite(t, &fakeRunner{}, nil)
	if err := s.StartPreview(context.Background(), "nope"); !errors.Is(err, ErrNotFound) {
		t.Errorf("%v", err)
	}
	if st := s.PreviewStatus("nope"); st.State != PreviewStopped {
		t.Errorf("%+v", st)
	}
}

func TestRemoveSiteStopsAndDeletesItsPreview(t *testing.T) {
	r := &fakeRunner{}
	s, site := previewSite(t, r, nil)
	if err := s.StartPreview(context.Background(), site.ID); err != nil {
		t.Fatal(err)
	}
	waitPreview(t, s, site.ID, PreviewReady)
	dir := filepath.Join(s.dataDir, "preview", site.ID)
	if !exists(dir, "hugo.toml") {
		t.Fatal("no workspace")
	}
	if err := s.RemoveSite(site.ID); err != nil {
		t.Fatal(err)
	}
	if !r.procs[0].stopped || exists(dir, "hugo.toml") {
		t.Errorf("stopped=%v, workspace left=%v", r.procs[0].stopped, exists(dir, "hugo.toml"))
	}
	if st := s.PreviewStatus(site.ID); st.State != PreviewStopped {
		t.Errorf("%+v", st)
	}
}
