package repo

import (
	"bytes"
	"io"
	"regexp"
	"strconv"

	"github.com/Omasiv/app/core/platform"
)

// Event is one step of a long operation, for the shell to show (ADR 0010). Done and Total are
// counts of the phase's objects; Total is 0 when the server did not say.
// Event and EventSink are defined by core/platform (ADR 0011); repo keeps the names.
type Event = platform.Event

// EventSink receives events from git operations.
type EventSink = platform.EventSink

// emit sends an event to the sink, if there is one.
func emit(s EventSink, ev Event) {
	if s != nil {
		s.OnEvent(ev)
	}
}

// progressRe matches git's percentage progress lines, for example
// "Receiving objects:  45% (9/20)" and "Counting objects: 100% (5/5), done.".
var progressRe = regexp.MustCompile(`^([A-Za-z ]+):\s+\d+% \((\d+)/(\d+)\)`)

// countRe matches git's count-only lines, for example "Enumerating objects: 5, done.".
var countRe = regexp.MustCompile(`^([A-Za-z ]+):\s+(\d+), done\.`)

// progressWriter turns the server's sideband text into Events. git writes progress with \r
// between updates and \n between phases, so both end a line.
type progressWriter struct {
	sink      EventSink
	operation string
	pending   []byte
}

func newProgressWriter(sink EventSink, operation string) io.Writer {
	if sink == nil {
		return nil
	}
	return &progressWriter{sink: sink, operation: operation}
}

func (w *progressWriter) Write(p []byte) (int, error) {
	w.pending = append(w.pending, p...)
	for {
		i := bytes.IndexAny(w.pending, "\r\n")
		if i < 0 {
			break
		}
		line := string(w.pending[:i])
		w.pending = w.pending[i+1:]
		w.parse(line)
	}
	return len(p), nil
}

func (w *progressWriter) parse(line string) {
	if m := progressRe.FindStringSubmatch(line); m != nil {
		done, _ := strconv.ParseInt(m[2], 10, 64)
		total, _ := strconv.ParseInt(m[3], 10, 64)
		emit(w.sink, Event{Operation: w.operation, Phase: m[1], Done: done, Total: total})
		return
	}
	if m := countRe.FindStringSubmatch(line); m != nil {
		done, _ := strconv.ParseInt(m[2], 10, 64)
		emit(w.sink, Event{Operation: w.operation, Phase: m[1], Done: done})
	}
}
