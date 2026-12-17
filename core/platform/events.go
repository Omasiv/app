package platform

// Event reports progress of one long operation (ADR 0010). Done and Total are counts when the
// server gives them, zero otherwise.
type Event struct {
	Operation string // "clone", "fetch", "fetchObject" or "push"
	Phase     string // "started", "finished", or the server's phase name
	Done      int64
	Total     int64
}

// EventSink receives events. It is called from the goroutine running the operation and must not
// block for long. A nil sink receives nothing.
type EventSink interface {
	OnEvent(Event)
}
