package updates

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestLoadChannel(t *testing.T) {
	tests := []struct {
		name    string
		content *string // nil: no file
		want    Channel
	}{
		{"no file defaults to stable", nil, ChannelStable},
		{"stable", ptr("stable\n"), ChannelStable},
		{"beta", ptr("beta\n"), ChannelBeta},
		{"beta without newline", ptr("beta"), ChannelBeta},
		{"surrounding spaces", ptr("  beta  \n"), ChannelBeta},
		{"empty file is stable", ptr(""), ChannelStable},
		{"garbage is stable", ptr("nightly\n"), ChannelStable},
		{"binary garbage is stable", ptr("\x00\xff beta"), ChannelStable},
		{"case differs is stable", ptr("BETA\n"), ChannelStable},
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
		save Channel
	}{
		{"stable", ChannelStable},
		{"beta", ChannelBeta},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := filepath.Join(t.TempDir(), "omasiv") // missing dir: saveChannel creates it
			if err := saveChannel(dir, tt.save); err != nil {
				t.Fatalf("saveChannel: %v", err)
			}
			if got := loadChannel(dir); got != tt.save {
				t.Errorf("round trip = %q, want %q", got, tt.save)
			}
		})
	}
}

func TestSaveChannelOverwrites(t *testing.T) {
	dir := t.TempDir()
	if err := saveChannel(dir, ChannelBeta); err != nil {
		t.Fatal(err)
	}
	if err := saveChannel(dir, ChannelStable); err != nil {
		t.Fatal(err)
	}
	if got := loadChannel(dir); got != ChannelStable {
		t.Errorf("after overwrite = %q, want %q", got, ChannelStable)
	}
}

func TestSaveChannelPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not enforced on Windows")
	}
	dir := filepath.Join(t.TempDir(), "omasiv")
	if err := saveChannel(dir, ChannelBeta); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(filepath.Join(dir, channelFileName))
	if err != nil {
		t.Fatal(err)
	}
	if mode := info.Mode().Perm(); mode != 0o600 {
		t.Errorf("channel file mode = %o, want 600", mode)
	}
}

func ptr(s string) *string { return &s }
