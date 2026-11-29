package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadChannel(t *testing.T) {
	tests := []struct {
		name    string
		content *string // nil: no file
		want    channel
	}{
		{"no file defaults to stable", nil, channelStable},
		{"stable", ptr("stable\n"), channelStable},
		{"beta", ptr("beta\n"), channelBeta},
		{"beta without newline", ptr("beta"), channelBeta},
		{"surrounding spaces", ptr("  beta  \n"), channelBeta},
		{"empty file is stable", ptr(""), channelStable},
		{"garbage is stable", ptr("nightly\n"), channelStable},
		{"binary garbage is stable", ptr("\x00\xff beta"), channelStable},
		{"case differs is stable", ptr("BETA\n"), channelStable},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.content != nil {
				if err := os.WriteFile(filepath.Join(dir, channelFileName), []byte(*tt.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := loadChannel(dir); got != tt.want {
				t.Errorf("loadChannel = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSaveChannelRoundTrip(t *testing.T) {
	tests := []struct {
		name string
		save channel
		want channel
	}{
		{"stable", channelStable, channelStable},
		{"beta", channelBeta, channelBeta},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "omasiv") // missing dir: saveChannel creates it
			if err := saveChannel(dir, tt.save); err != nil {
				t.Fatalf("saveChannel: %v", err)
			}
			if got := loadChannel(dir); got != tt.want {
				t.Errorf("round trip = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSaveChannelOverwrites(t *testing.T) {
	dir := t.TempDir()
	if err := saveChannel(dir, channelBeta); err != nil {
		t.Fatal(err)
	}
	if err := saveChannel(dir, channelStable); err != nil {
		t.Fatal(err)
	}
	if got := loadChannel(dir); got != channelStable {
		t.Errorf("after overwrite = %q, want %q", got, channelStable)
	}
}

func TestSaveChannelPermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "omasiv")
	if err := saveChannel(dir, channelBeta); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, channelFileName))
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o600 {
		t.Errorf("file perm = %o, want 600", perm)
	}
	dirInfo, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if perm := dirInfo.Mode().Perm(); perm&0o077 != 0 {
		t.Errorf("dir perm = %o, want no group or other access", perm)
	}
}

func TestIsDevBuild(t *testing.T) {
	tests := []struct {
		version string
		want    bool
	}{
		{"0.0.0-dev", true},
		{"1.2.3-dev.4", true},
		{"1.2.3", false},
		{"1.2.3-beta.1", false},
	}
	saved := version
	defer func() { version = saved }()
	for _, tt := range tests {
		t.Run(tt.version, func(t *testing.T) {
			version = tt.version
			if got := isDevBuild(); got != tt.want {
				t.Errorf("isDevBuild(%q) = %v, want %v", tt.version, got, tt.want)
			}
		})
	}
}

func ptr(s string) *string { return &s }
