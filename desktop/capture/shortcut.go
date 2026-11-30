// Package capture is the desktop side of the capture hotkey: a system-wide shortcut that opens a
// small window for a quick note to the Library Scratchpad (ADR 0076). It is macOS-first and
// touches no core code.
package capture

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// shortcutFileName holds the persisted shortcut, one line. A missing file means no shortcut: there
// is no default key, the user records one.
const shortcutFileName = "capture-shortcut"

// modifiers are the accelerator words Wails accepts before the key (lower case).
var modifiers = map[string]bool{
	"cmd": true, "command": true, "ctrl": true, "control": true,
	"alt": true, "option": true, "shift": true, "cmdorctrl": true,
}

// keyPattern matches the one key a shortcut ends with: a letter, a digit, a function key or Space.
var keyPattern = regexp.MustCompile(`^(?i:[a-z0-9]|f([1-9]|1[0-9]|20)|space)$`)

// validShortcut reports whether accel is a shortcut the app can register: one or more modifiers and
// one key, joined with "+".
func validShortcut(accel string) error {
	parts := strings.Split(accel, "+")
	if len(parts) < 2 {
		return fmt.Errorf("shortcut %q needs a modifier and a key", accel)
	}
	key := parts[len(parts)-1]
	if !keyPattern.MatchString(key) {
		return fmt.Errorf("shortcut %q: %q is not a supported key", accel, key)
	}
	for _, m := range parts[:len(parts)-1] {
		if !modifiers[strings.ToLower(m)] {
			return fmt.Errorf("shortcut %q: %q is not a modifier", accel, m)
		}
	}
	return nil
}

// loadShortcut returns the persisted shortcut, or "" when none is set. A stored value that does not
// parse is an error, so the caller can say so and treat it as unset.
func loadShortcut(dir string) (string, error) {
	data, err := os.ReadFile(filepath.Join(dir, shortcutFileName))
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("read capture shortcut: %w", err)
	}
	accel := strings.TrimSpace(string(data))
	if accel == "" {
		return "", nil
	}
	if err := validShortcut(accel); err != nil {
		return "", fmt.Errorf("stored capture shortcut: %w", err)
	}
	return accel, nil
}

// saveShortcut persists accel in dir, creating the directory if needed.
func saveShortcut(dir, accel string) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	if err := os.WriteFile(filepath.Join(dir, shortcutFileName), []byte(accel+"\n"), 0o600); err != nil {
		return fmt.Errorf("write capture shortcut: %w", err)
	}
	return nil
}

// clearShortcut removes the persisted shortcut. A missing file is not an error.
func clearShortcut(dir string) error {
	err := os.Remove(filepath.Join(dir, shortcutFileName))
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove capture shortcut: %w", err)
	}
	return nil
}
