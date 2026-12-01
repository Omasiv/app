package main

import "testing"

// Dev builds keep their own data folder and keychain entries, so they never touch the beta or
// stable app's sites or sign-ins.
func TestDataFolderNameSeparatesDevFromReleases(t *testing.T) {
	saved := version
	t.Cleanup(func() { version = saved })
	for _, tc := range []struct {
		version string
		want    string
	}{
		{"0.0.0-dev", "omasiv-dev"},
		{"0.0.1-beta.5", "omasiv"},
		{"0.0.1", "omasiv"},
	} {
		version = tc.version
		if got := dataFolderName(); got != tc.want {
			t.Errorf("dataFolderName() with version %q = %q, want %q", tc.version, got, tc.want)
		}
	}
}
