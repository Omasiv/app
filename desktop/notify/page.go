package notify

import (
	"errors"
	"fmt"
)

// Page is what the Settings screen can call. Wails binds every exported method of a bound type,
// so this facade exposes only the ones the page needs.
type Page struct {
	n   *Notifier
	dir string
	s   Sender
	dev bool
}

// NewPage wraps the notifier for the page. dev is true in a debug build, where Test works.
func NewPage(n *Notifier, dir string, s Sender, dev bool) *Page {
	return &Page{n: n, dir: dir, s: s, dev: dev}
}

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

// Test sends a sample of kind through the same path as a real notification. The window-in-front
// rule does not apply, since the developer tools are the window in front; the switches and the
// system permission do. It reports the outcome. Debug builds only.
func (p *Page) Test(kind string) (string, error) {
	if !p.dev {
		return "", errors.New("test notifications are only in debug builds")
	}
	k := Kind(kind)
	m, ok := Sample(k)
	if !ok {
		return "", fmt.Errorf("notify: unknown kind %q", kind)
	}
	return p.n.Send(k, m, false)
}
