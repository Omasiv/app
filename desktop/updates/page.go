package updates

// Page is the part of the update service the page may call. Wails binds exactly the exported
// methods of a type, so the schedule (Start, Stop) stays out of it: the page can read the status,
// ask for a check, restart into a ready update, pick a channel and set automatic checks, and
// nothing else.
type Page struct {
	s *Service
}

// NewPage returns the page's view of s.
func NewPage(s *Service) *Page {
	return &Page{s: s}
}

// Status returns the current state of updates.
func (p *Page) Status() Status { return p.s.Status() }

// CheckNow checks for an update in the background.
func (p *Page) CheckNow() { p.s.CheckNow() }

// Restart quits and starts the new version. It fails unless an update is ready.
func (p *Page) Restart() error { return p.s.Restart() }

// SetChannel switches between "stable" and "beta".
func (p *Page) SetChannel(channel string) error { return p.s.SetChannel(channel) }

// SetAutomatic turns checks on start and daily on or off.
func (p *Page) SetAutomatic(on bool) error { return p.s.SetAutomatic(on) }
