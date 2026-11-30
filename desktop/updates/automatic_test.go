package updates

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAutomaticDefaultsOn(t *testing.T) {
	tests := []struct {
		name    string
		content *string
		want    bool
	}{
		{"no file is on", nil, true},
		{"on", ptr("on\n"), true},
		{"off", ptr("off\n"), false},
		{"off without newline", ptr("off"), false},
		{"surrounding spaces", ptr("  off  \n"), false},
		{"empty file is on", ptr(""), true},
		{"garbage is on", ptr("sometimes\n"), true},
		{"case differs is on", ptr("OFF\n"), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			if tt.content != nil {
				if err := os.WriteFile(filepath.Join(dir, automaticFileName), []byte(*tt.content), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			if got := loadAutomatic(dir); got != tt.want {
				t.Errorf("loadAutomatic = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSaveAutomaticRoundTrip(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "omasiv") // missing dir: saveAutomatic creates it
	for _, on := range []bool{false, true, false} {
		if err := saveAutomatic(dir, on); err != nil {
			t.Fatalf("saveAutomatic(%v): %v", on, err)
		}
		if got := loadAutomatic(dir); got != on {
			t.Errorf("after saving %v, loadAutomatic = %v", on, got)
		}
	}
}
