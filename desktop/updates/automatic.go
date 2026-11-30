package updates

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// automaticFileName holds the persisted choice to check on start and daily. A missing file means on.
const automaticFileName = "update-automatic"

// loadAutomatic reads whether automatic checks are on. Only "off" turns them off; a missing or
// unreadable file leaves them on, as they are by default.
func loadAutomatic(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, automaticFileName))
	if err != nil {
		return true
	}
	return strings.TrimSpace(string(data)) != "off"
}

// saveAutomatic persists the choice in dir, creating the directory if needed.
func saveAutomatic(dir string, on bool) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	word := "on"
	if !on {
		word = "off"
	}
	if err := os.WriteFile(filepath.Join(dir, automaticFileName), []byte(word+"\n"), 0o600); err != nil {
		return fmt.Errorf("write automatic update setting: %w", err)
	}
	return nil
}
