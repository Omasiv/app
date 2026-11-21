package platform_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/webxsid/pressroom/core/api"
	"github.com/webxsid/pressroom/desktop/platform"
)

// The test binary doubles as the generator: with PRESSROOM_PREVIEW_HELPER set
// it behaves as a development server would.
func TestMain(m *testing.M) {
	switch os.Getenv("PRESSROOM_PREVIEW_HELPER") {
	case "":
		os.Exit(m.Run())
	case "serve", "serve-child":
		port := os.Args[len(os.Args)-1]
		if os.Getenv("PRESSROOM_PREVIEW_HELPER") == "serve-child" {
			child := exec.Command("sleep", "60")
			_ = child.Start()
			_ = os.WriteFile(
				os.Getenv("PRESSROOM_PREVIEW_CHILD_PID"),
				[]byte(strconv.Itoa(child.Process.Pid)),
				0o644,
			)
		}
		fmt.Println("listening on", port)
		_ = http.ListenAndServe(
			"127.0.0.1:"+port,
			http.HandlerFunc(
				func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, "hello") },
			),
		)
	case "exit":
		fmt.Fprintln(os.Stderr, "Error: could not read config.toml")
		os.Exit(3)
	case "hang":
		fmt.Println("starting up…")
		time.Sleep(time.Minute)
	}
}

func helper(mode string) []string {
	return []string{os.Args[0], "{port}"}
}

func runner(t *testing.T, mode string) api.PreviewRunner {
	t.Helper()
	t.Setenv("PRESSROOM_PREVIEW_HELPER", mode)
	return platform.NewPreviewRunner(platform.PreviewOptions{StartTimeout: 3 * time.Second})
}

func TestPreviewMissing(t *testing.T) {
	r := platform.NewPreviewRunner(platform.PreviewOptions{})
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "node_modules"), 0o755); err != nil {
		t.Fatal(err)
	}
	needs := []api.PreviewNeed{
		{Name: "Shell", Program: "sh", Command: "x", URL: "u"},
		{Name: "Nothing", Program: "definitely-not-a-program-xyz", Command: "install it", URL: "u"},
		{Name: "Packages", Path: "node_modules", Command: "x", URL: "u"},
		{Name: "Lockfile", Path: "Gemfile.lock", Command: "bundle install", URL: "u"},
		{Name: "Escape", Path: "../elsewhere", Command: "x", URL: "u"},
	}
	if runtime.GOOS == "windows" {
		needs = needs[1:]
	}
	got, err := r.Missing(context.Background(), dir, needs)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, n := range got {
		names = append(names, n.Name)
	}
	want := "Nothing,Lockfile,Escape" // a path outside the workspace never counts as met
	if runtime.GOOS == "windows" {
		want = "Nothing,Lockfile,Escape"
	}
	if strings.Join(names, ",") != want {
		t.Errorf("missing = %v, want %s", names, want)
	}
}

func TestPreviewStartServesAndStops(t *testing.T) {
	r := runner(t, "serve")
	p, err := r.Start(context.Background(), t.TempDir(), helper("serve"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(p.URL(), "http://127.0.0.1:") {
		t.Fatalf("url = %q", p.URL())
	}
	resp, err := http.Get(p.URL())
	if err != nil || resp.StatusCode != 200 {
		t.Fatalf("GET: %v %v", resp, err)
	}
	resp.Body.Close()
	if !strings.Contains(p.Log(), "listening on") {
		t.Errorf("log = %q", p.Log())
	}
	if err := p.Stop(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-p.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("process did not end")
	}
	if _, err := http.Get(p.URL()); err == nil {
		t.Error("still answering after Stop")
	}
	if err := p.Stop(); err != nil {
		t.Errorf("a second Stop: %v", err)
	}
}

func TestPreviewStartReportsAProcessThatExits(t *testing.T) {
	r := runner(t, "exit")
	_, err := r.Start(context.Background(), t.TempDir(), helper("exit"))
	var se *api.PreviewStartError
	if !errors.As(err, &se) || !strings.Contains(se.Log, "could not read config.toml") ||
		!strings.Contains(err.Error(), "exit status 3") {
		t.Fatalf("err = %v (%+v)", err, se)
	}
}

func TestPreviewStartTimesOutAndKills(t *testing.T) {
	t.Setenv("PRESSROOM_PREVIEW_HELPER", "hang")
	r := platform.NewPreviewRunner(platform.PreviewOptions{StartTimeout: 500 * time.Millisecond})
	started := time.Now()
	_, err := r.Start(context.Background(), t.TempDir(), helper("hang"))
	var se *api.PreviewStartError
	if !errors.As(err, &se) || !strings.Contains(err.Error(), "did not answer") ||
		!strings.Contains(se.Log, "starting up") {
		t.Fatalf("err = %v (%+v)", err, se)
	}
	if time.Since(started) > 10*time.Second {
		t.Error("took too long")
	}
}

func TestPreviewStartIsCancelled(t *testing.T) {
	r := runner(t, "hang")
	ctx, cancel := context.WithCancel(context.Background())
	go func() { time.Sleep(200 * time.Millisecond); cancel() }()
	if _, err := r.Start(ctx, t.TempDir(), helper("hang")); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v", err)
	}
}

func TestPreviewStartRefusesAnEmptyCommand(t *testing.T) {
	r := platform.NewPreviewRunner(platform.PreviewOptions{})
	if _, err := r.Start(context.Background(), t.TempDir(), nil); err == nil {
		t.Error("no command accepted")
	}
	if _, err := r.Start(context.Background(), t.TempDir(), []string{"definitely-not-a-program-xyz"}); err == nil {
		t.Error("a program that is not there was accepted")
	}
}

func TestPreviewStopEndsChildren(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("process groups")
	}
	pidFile := filepath.Join(t.TempDir(), "child.pid")
	t.Setenv("PRESSROOM_PREVIEW_CHILD_PID", pidFile)
	r := runner(t, "serve-child")
	p, err := r.Start(context.Background(), t.TempDir(), helper("serve-child"))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(string(b))
	if err := p.Stop(); err != nil {
		t.Fatal(err)
	}
	deadline := time.Now().Add(5 * time.Second)
	for {
		if exec.Command("kill", "-0", strconv.Itoa(pid)).Run() != nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("child %d is still running after Stop", pid)
		}
		time.Sleep(50 * time.Millisecond)
	}
}
