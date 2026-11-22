package platform

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/webxsid/pressroom/core/api"
)

// PreviewOptions tunes the preview runner; the zero value is for real use.
type PreviewOptions struct {
	// StartTimeout is how long a generator gets to answer; 0 = 90 seconds.
	StartTimeout time.Duration
}

// NewPreviewRunner runs a site's generator as a child process for the live
// preview (ADR 0031). Servers are told to bind 127.0.0.1 on a free port.
func NewPreviewRunner(opts PreviewOptions) api.PreviewRunner {
	if opts.StartTimeout <= 0 {
		opts.StartTimeout = 90 * time.Second
	}
	return &previewRunner{opts: opts}
}

type previewRunner struct {
	opts PreviewOptions
	once sync.Once
	path string // the PATH programs are looked up and run with
}

// searchPath is the user's PATH. A desktop app is started with a minimal one
// (no Homebrew, no version managers), so the login shell is asked for the
// PATH the user's terminal has, and the usual tool folders are added.
func (r *previewRunner) searchPath() string {
	r.once.Do(func() {
		var dirs []string
		add := func(list string) {
			for _, d := range filepath.SplitList(list) {
				if d == "" {
					continue
				}
				dup := false
				for _, e := range dirs {
					dup = dup || e == d
				}
				if !dup {
					dirs = append(dirs, d)
				}
			}
		}
		if runtime.GOOS != "windows" {
			if sh := os.Getenv("SHELL"); sh != "" {
				ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
				out, err := exec.CommandContext(ctx, sh, "-l", "-c", `printf %s "$PATH"`).Output()
				cancel()
				if err == nil {
					add(string(bytes.TrimSpace(out)))
				}
			}
		}
		add(os.Getenv("PATH"))
		if home, err := os.UserHomeDir(); err == nil && runtime.GOOS != "windows" {
			add(
				strings.Join(
					[]string{
						"/opt/homebrew/bin",
						"/usr/local/bin",
						filepath.Join(home, ".local", "bin"),
						filepath.Join(home, ".cargo", "bin"),
					},
					string(os.PathListSeparator),
				),
			)
		}
		r.path = strings.Join(dirs, string(os.PathListSeparator))
	})
	return r.path
}

// look finds a program: a path is used as it is, a name is searched for.
func (r *previewRunner) look(name string) (string, error) {
	return r.lookIn(r.searchPath(), name)
}

func (r *previewRunner) lookIn(path, name string) (string, error) {
	if strings.ContainsAny(name, `/\`) {
		return exec.LookPath(name)
	}
	for _, d := range filepath.SplitList(path) {
		if p, err := exec.LookPath(filepath.Join(d, name)); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("%s is not installed (or not on your PATH)", name)
}

// pathFor is the PATH a preview in dir runs with: the user's, with the Node the site asks for first.
func (r *previewRunner) pathFor(dir string) string {
	home, _ := os.UserHomeDir()
	if b := nodeBin(dir, home); b != "" {
		return b + string(os.PathListSeparator) + r.searchPath()
	}
	return r.searchPath()
}

func (r *previewRunner) env(dir string) []string {
	env := os.Environ()
	out := env[:0:0]
	for _, kv := range env {
		if !strings.HasPrefix(strings.ToUpper(kv), "PATH=") {
			out = append(out, kv)
		}
	}
	return append(out, "PATH="+r.pathFor(dir))
}

// Missing implements api.PreviewRunner.
func (r *previewRunner) Missing(
	_ context.Context,
	dir string,
	needs []api.PreviewNeed,
) ([]api.PreviewNeed, error) {
	var out []api.PreviewNeed
	for _, n := range needs {
		switch {
		case n.Program != "":
			if _, err := r.look(n.Program); err != nil {
				out = append(out, n)
			}
		case n.Path != "":
			p := filepath.Join(dir, filepath.FromSlash(n.Path))
			if rel, err := filepath.Rel(dir, p); err != nil || rel == ".." ||
				strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				out = append(out, n) // never met by something outside the workspace
				continue
			}
			if _, err := os.Stat(p); err != nil {
				out = append(out, n)
			}
		}
	}
	return out, nil
}

// Start implements api.PreviewRunner.
func (r *previewRunner) Start(
	ctx context.Context,
	dir string,
	argv []string,
) (api.PreviewProcess, error) {
	if len(argv) == 0 {
		return nil, errors.New("preview: no command to run")
	}
	exe, err := r.lookIn(r.pathFor(dir), argv[0])
	if err != nil {
		return nil, err
	}
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	args := make([]string, len(argv)-1)
	for i, a := range argv[1:] {
		args[i] = strings.ReplaceAll(a, "{port}", strconv.Itoa(port))
	}
	cmd := exec.Command(exe, args...)
	cmd.Dir = dir
	cmd.Env = r.env(dir)
	logs := &tail{max: 8 << 10}
	cmd.Stdout, cmd.Stderr = logs, logs
	inOwnGroup(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	p := &process{
		cmd:  cmd,
		url:  "http://127.0.0.1:" + strconv.Itoa(port),
		done: make(chan struct{}),
		logs: logs,
	}
	go func() {
		p.err = cmd.Wait()
		close(p.done)
	}()

	fail := func(err error) (api.PreviewProcess, error) {
		_ = p.Stop()
		return nil, &api.PreviewStartError{Err: err, Log: logs.String()}
	}
	client := &http.Client{
		Timeout:       time.Second,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	timeout := time.NewTimer(r.opts.StartTimeout)
	defer timeout.Stop()
	tick := time.NewTicker(150 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-p.done:
			if p.err != nil {
				return nil, &api.PreviewStartError{Err: p.err, Log: logs.String()}
			}
			return nil, &api.PreviewStartError{
				Err: errors.New("the generator exited before it answered"),
				Log: logs.String(),
			}
		case <-ctx.Done():
			_ = p.Stop()
			return nil, ctx.Err()
		case <-timeout.C:
			return fail(fmt.Errorf("the generator did not answer within %s", r.opts.StartTimeout))
		case <-tick.C:
			if resp, err := client.Get(p.url); err == nil {
				resp.Body.Close()
				return p, nil // any answer means it is serving
			}
		}
	}
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

type process struct {
	cmd  *exec.Cmd
	url  string
	done chan struct{}
	err  error
	logs *tail
	once sync.Once
}

func (p *process) URL() string           { return p.url }
func (p *process) Done() <-chan struct{} { return p.done }
func (p *process) Err() error            { return p.err }
func (p *process) Log() string           { return p.logs.String() }

// Stop ends the process and its children: politely, then by force.
func (p *process) Stop() error {
	p.once.Do(func() {
		select {
		case <-p.done:
			return
		default:
		}
		terminate(p.cmd)
		select {
		case <-p.done:
		case <-time.After(3 * time.Second):
			kill(p.cmd)
			select {
			case <-p.done:
			case <-time.After(2 * time.Second):
			}
		}
	})
	return nil
}

// tail keeps the last max bytes written to it.
type tail struct {
	mu  sync.Mutex
	max int
	buf []byte
}

func (t *tail) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, b...)
	if len(t.buf) > t.max {
		t.buf = t.buf[len(t.buf)-t.max:]
	}
	return len(b), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}
