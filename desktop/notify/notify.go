// Package notify decides when omasiv sends a system notification, and remembers the person's
// choices. It sends only when the main window is not in front, the kind is switched on, and the
// OS allows notifications. The OS sending is behind Sender, so tests run without a desktop.
package notify

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
)

// Kind is one thing that can notify.
type Kind string

const (
	KindUpdate    Kind = "update"    // an update is downloaded and ready to restart into
	KindCrosspost Kind = "crosspost" // a cross-post run has drained its queue
	KindSync      Kind = "sync"      // a site's sync has started failing
)

// Message is what the person reads. Target names the screen a click opens ("" = the window only).
type Message struct {
	Title, Body, Target string
}

// Sender is the OS notification service.
type Sender interface {
	// Check reports whether the OS currently allows notifications from omasiv.
	Check() (bool, error)
	// Request asks the OS for permission, which may show a prompt.
	Request() (bool, error)
	// Send shows one notification; id names it for the OS.
	Send(id string, m Message) error
}

// Prefs says which kinds may notify. A missing file means every kind is on.
type Prefs struct {
	Update    bool `json:"update"`
	Crosspost bool `json:"crosspost"`
	Sync      bool `json:"sync"`
}

// DefaultPrefs is every kind on.
func DefaultPrefs() Prefs { return Prefs{Update: true, Crosspost: true, Sync: true} }

// On reports whether kind may notify.
func (p Prefs) On(k Kind) bool {
	switch k {
	case KindUpdate:
		return p.Update
	case KindCrosspost:
		return p.Crosspost
	case KindSync:
		return p.Sync
	}
	return false
}

// Set switches kind on or off.
func (p *Prefs) Set(k Kind, on bool) error {
	switch k {
	case KindUpdate:
		p.Update = on
	case KindCrosspost:
		p.Crosspost = on
	case KindSync:
		p.Sync = on
	default:
		return fmt.Errorf("notify: unknown kind %q", k)
	}
	return nil
}

const prefsFile = "notifications.json"

// LoadPrefs reads the choices in dir. A missing or unreadable file gives the defaults.
func LoadPrefs(dir string) Prefs {
	p := DefaultPrefs()
	b, err := os.ReadFile(filepath.Join(dir, prefsFile))
	if errors.Is(err, fs.ErrNotExist) || err != nil {
		return p
	}
	if json.Unmarshal(b, &p) != nil {
		return DefaultPrefs()
	}
	return p
}

// SavePrefs writes the choices in dir, owner-only.
func SavePrefs(dir string, p Prefs) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("notify: create config dir: %w", err)
	}
	b, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, prefsFile), b, 0o600)
}

// Notifier sends notifications that pass every gate. It is safe for concurrent use.
type Notifier struct {
	sender  Sender
	dir     string
	inFront func() bool // true while the main window is visible and focused

	mu      sync.Mutex
	asked   bool // permission has been requested once this run
	seq     int
	pending string // the target of a notification the person clicked, until the page takes it
}

// New returns a Notifier that keeps its choices in dir. inFront reports whether the main window
// is in front; nil means never.
func New(sender Sender, dir string, inFront func() bool) *Notifier {
	if inFront == nil {
		inFront = func() bool { return false }
	}
	return &Notifier{sender: sender, dir: dir, inFront: inFront}
}

// Outcomes say why a notification was sent, or why it was not.
const (
	OutcomeSent    = "sent"
	OutcomeOff     = "off"             // switched off in Settings
	OutcomeInFront = "window-in-front" // the main window is in front
	OutcomeDenied  = "not-allowed"     // the system does not allow omasiv to notify
)

// Notify sends m for kind k if every gate passes. It reports whether a notification was sent.
func (n *Notifier) Notify(k Kind, m Message) (bool, error) {
	out, err := n.Send(k, m, true)
	return out == OutcomeSent, err
}

// Send sends m for kind k and reports the outcome. The switch and the system permission always
// apply. gateFront false sends even while the main window is in front (the developer test does).
func (n *Notifier) Send(k Kind, m Message, gateFront bool) (string, error) {
	if !LoadPrefs(n.dir).On(k) {
		return OutcomeOff, nil
	}
	if gateFront && n.inFront() {
		return OutcomeInFront, nil
	}
	allowed, err := n.permitted()
	if err != nil {
		return "", err
	}
	if !allowed {
		return OutcomeDenied, nil
	}
	n.mu.Lock()
	n.seq++
	id := fmt.Sprintf("omasiv-%s-%d", k, n.seq)
	n.mu.Unlock()
	if err := n.sender.Send(id, m); err != nil {
		return "", fmt.Errorf("notify: send: %w", err)
	}
	return OutcomeSent, nil
}

// permitted asks the OS once, the first time a notification would be sent. After that it checks.
func (n *Notifier) permitted() (bool, error) {
	allowed, err := n.sender.Check()
	if err != nil || allowed {
		return allowed, err
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.asked {
		return false, nil
	}
	n.asked = true
	return n.sender.Request()
}

// Clicked records the target of a notification the person opened.
func (n *Notifier) Clicked(target string) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.pending = target
}

// TakePending returns the target of the last click and forgets it, so the page opens it once.
func (n *Notifier) TakePending() string {
	n.mu.Lock()
	defer n.mu.Unlock()
	t := n.pending
	n.pending = ""
	return t
}
