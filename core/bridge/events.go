package bridge

import "github.com/Omasiv/app/core/platform"

// EventCallback receives progress of a long operation (ADR 0010). It is called from the Go
// goroutine running the operation, so the shell must return quickly and hop to its UI thread
// itself. done and total are object counts; total is 0 when the server did not say.
type EventCallback interface {
	OnEvent(operation, phase string, done, total int64)
}

// eventSink adapts a shell callback to the core's event sink. A nil callback gives a nil sink.
func eventSink(cb EventCallback) platform.EventSink {
	if cb == nil {
		return nil
	}
	return callbackSink{cb}
}

type callbackSink struct{ cb EventCallback }

func (s callbackSink) OnEvent(ev platform.Event) {
	s.cb.OnEvent(ev.Operation, ev.Phase, ev.Done, ev.Total)
}
