package platform

import (
	"context"
	"errors"
	"sync"
)

// The fakes below are for tests. They are not for use in the app (ADR 0011).

// MemorySecrets is an in-memory Secrets.
type MemorySecrets struct {
	mu sync.Mutex
	m  map[string]string
}

var _ Secrets = (*MemorySecrets)(nil)

func (s *MemorySecrets) Get(key string) (string, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[key]
	return v, ok, nil
}

func (s *MemorySecrets) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.m == nil {
		s.m = map[string]string{}
	}
	s.m[key] = value
	return nil
}

func (s *MemorySecrets) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.m, key)
	return nil
}

// FakePDF returns Out for every render, or Err if it is set.
type FakePDF struct {
	Out   []byte
	Err   error
	mu    sync.Mutex
	calls int
}

var _ PDFRenderer = (*FakePDF)(nil)

func (f *FakePDF) RenderFirstPage(_ context.Context, _ []byte) ([]byte, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls++
	if f.Err != nil {
		return nil, f.Err
	}
	return f.Out, nil
}

// Calls reports how many renders were asked for.
func (f *FakePDF) Calls() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.calls
}

// ErrFakeProcessStopped is returned by a fake process's Err after Stop.
var ErrFakeProcessStopped = errors.New("fake process stopped")

// FakePreview is a PreviewRunner that has the programs in Programs and the paths in Paths. Start
// returns a process whose URL is URL, or StartErr if it is set.
type FakePreview struct {
	Programs map[string]bool
	Paths    map[string]bool
	URL      string
	StartErr error
	mu       sync.Mutex
	started  [][]string
}

var _ PreviewRunner = (*FakePreview)(nil)

func (f *FakePreview) Missing(_ context.Context, _ string, needs []PreviewNeed) ([]PreviewNeed, error) {
	var out []PreviewNeed
	for _, n := range needs {
		if (n.Program != "" && !f.Programs[n.Program]) || (n.Path != "" && !f.Paths[n.Path]) {
			out = append(out, n)
		}
	}
	return out, nil
}

func (f *FakePreview) Start(ctx context.Context, _ string, argv []string) (PreviewProcess, error) {
	f.mu.Lock()
	f.started = append(f.started, argv)
	f.mu.Unlock()
	if f.StartErr != nil {
		return nil, &PreviewStartError{Err: f.StartErr, Log: "fake start failed"}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	p := &fakeProcess{url: f.URL, done: make(chan struct{})}
	return p, nil
}

// Started returns the argv of each Start call, in order.
func (f *FakePreview) Started() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([][]string(nil), f.started...)
}

type fakeProcess struct {
	url  string
	done chan struct{}
	once sync.Once
}

func (p *fakeProcess) URL() string           { return p.url }
func (p *fakeProcess) Done() <-chan struct{} { return p.done }
func (p *fakeProcess) Err() error {
	select {
	case <-p.done:
		return ErrFakeProcessStopped
	default:
		return nil
	}
}
func (p *fakeProcess) Stop() error {
	p.once.Do(func() { close(p.done) })
	return nil
}
func (p *fakeProcess) Log() string { return "" }

// MemoryEvents is an EventSink that keeps every event in order.
type MemoryEvents struct {
	mu     sync.Mutex
	events []Event
}

var _ EventSink = (*MemoryEvents)(nil)

func (m *MemoryEvents) OnEvent(ev Event) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.events = append(m.events, ev)
}

// Events returns the events received so far.
func (m *MemoryEvents) Events() []Event {
	m.mu.Lock()
	defer m.mu.Unlock()
	return append([]Event(nil), m.events...)
}
