package platform

import "context"

// PreviewRunner starts and checks a site generator's development server. The core never starts a
// process itself: the shell implements this (ADR 0011). macOS only; iOS has no runner.
type PreviewRunner interface {
	// Missing returns the needs that are not met in dir: a program not on the PATH, or a file or
	// folder not in dir.
	Missing(ctx context.Context, dir string, needs []PreviewNeed) ([]PreviewNeed, error)
	// Start runs argv in dir, replacing "{port}" with a free port, and returns once the server
	// answers. If it exits or does not answer in time, the error is a *PreviewStartError carrying
	// the end of its output. ctx cancels a start in progress; the process outlives ctx once
	// started.
	Start(ctx context.Context, dir string, argv []string) (PreviewProcess, error)
}

// PreviewProcess is a running generator server.
type PreviewProcess interface {
	URL() string           // http://127.0.0.1:PORT
	Done() <-chan struct{} // closed when the process has ended
	Err() error            // why it ended; valid after Done is closed
	Stop() error           // ends it and its children
	Log() string           // the tail of its output
}

// PreviewNeed is something a preview needs that is not met yet.
type PreviewNeed struct {
	Name    string // "Hugo", "Site packages"
	Detail  string // why it is needed for this site, in plain words
	Program string // a program that must be on the PATH
	Path    string // a file or folder that must exist in the workspace
	Command string // what to run to get it, to copy
	URL     string // the install page
}

// PreviewStartError is a start that failed, with what the generator printed.
type PreviewStartError struct {
	Err error
	Log string
}

func (e *PreviewStartError) Error() string { return e.Err.Error() }
func (e *PreviewStartError) Unwrap() error { return e.Err }
