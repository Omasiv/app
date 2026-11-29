package main

import (
	"os"
	"path/filepath"
)

// appDataDirName is the folder the desktop app keeps its data in (desktop/main.go joins it onto
// os.UserConfigDir). It still carries the old working name, so it is not appName.
const appDataDirName = "pressroom"

// resolveDataDir is the --data-dir value when given, else the app's default data directory.
func resolveDataDir(flagValue string) string {
	if flagValue != "" {
		return flagValue
	}
	return defaultDataDir()
}

// defaultDataDir mirrors the desktop app: <user config dir>/<app data folder>, which is
// ~/Library/Application Support on macOS, $XDG_CONFIG_HOME or ~/.config on Linux and %AppData%
// on Windows. It returns "" when the OS has no config dir.
func defaultDataDir() string {
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, appDataDirName)
}
