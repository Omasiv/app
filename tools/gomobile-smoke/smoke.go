// Package smoke is a tiny gomobile bind target. CI builds it to prove core stays mobile-safe
// (no cgo, no OS-specific code). Exposes only basic types, as gomobile requires.
package smoke

import (
	"github.com/webxsid/pressroom/core/api"
	"github.com/webxsid/pressroom/core/secrets"
)

// Version returns the core version string.
func Version() string {
	s, err := api.New("", secrets.NewMemory(), api.Options{})
	if err != nil {
		return ""
	}
	return s.Version()
}
