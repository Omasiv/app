package notify

// Page is what the Settings screen can call. Wails binds every exported method of a bound type,
// so this facade exposes only the ones the page needs.
type Page struct {
	n   *Notifier
	dir string
	s   Sender
}

// NewPage wraps the notifier for the page.
func NewPage(n *Notifier, dir string, s Sender) *Page { return &Page{n: n, dir: dir, s: s} }

// Status is the Notifications part of Settings.
type Status struct {
	Prefs
	// Allowed is whether the OS currently lets omasiv notify. A failed check reads as not allowed.
	Allowed bool `json:"allowed"`
}

// Status returns the choices and the OS permission.
func (p *Page) Status() Status {
	allowed, _ := p.s.Check()
	return Status{Prefs: LoadPrefs(p.dir), Allowed: allowed}
}

// SetPref switches one kind on or off and keeps the choice.
func (p *Page) SetPref(kind string, on bool) error {
	prefs := LoadPrefs(p.dir)
	if err := prefs.Set(Kind(kind), on); err != nil {
		return err
	}
	return SavePrefs(p.dir, prefs)
}

// Allow asks the OS for permission, which may show a prompt, and reports the answer.
func (p *Page) Allow() (bool, error) { return p.s.Request() }

// TakeOpened returns the screen a clicked notification named, once.
func (p *Page) TakeOpened() string { return p.n.TakePending() }
