package updates

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Channel is the release channel the updater follows.
type Channel string

const (
	// ChannelStable offers only published, non-prerelease releases.
	ChannelStable Channel = "stable"
	// ChannelBeta also offers prereleases, and newer stable releases.
	ChannelBeta Channel = "beta"
)

// channelFileName holds the persisted channel choice, inside the app's config directory.
const channelFileName = "update-channel"

// loadChannel reads the persisted channel from dir. A missing or unknown value is stable.
func loadChannel(dir string) Channel {
	data, err := os.ReadFile(filepath.Join(dir, channelFileName))
	if err != nil {
		return ChannelStable
	}
	switch Channel(strings.TrimSpace(string(data))) {
	case ChannelBeta:
		return ChannelBeta
	default:
		return ChannelStable
	}
}

// saveChannel persists c in dir, creating the directory if needed.
func saveChannel(dir string, c Channel) error {
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return fmt.Errorf("create config dir: %w", err)
	}
	path := filepath.Join(dir, channelFileName)
	if err := os.WriteFile(path, []byte(string(c)+"\n"), 0o600); err != nil {
		return fmt.Errorf("write update channel: %w", err)
	}
	return nil
}
