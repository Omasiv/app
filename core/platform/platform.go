// Package platform holds the OS capabilities the core needs (ADR 0011). The core defines each
// interface and imports no platform code; the shell implements it (Keychain, PDFKit, a subprocess
// runner on macOS). A capability the platform cannot provide is nil: the core reports the feature
// as unavailable through Capabilities and does not fail.
package platform

// Platform is the set of optional capabilities a shell gives the core. Any field may be nil.
type Platform struct {
	Secrets Secrets
	PDF     PDFRenderer
	Preview PreviewRunner
	Events  EventSink
}

// Capabilities says which features this platform can offer. The UI hides the rest.
type Capabilities struct {
	Secrets bool
	PDF     bool
	Preview bool
	Events  bool
}

// Capabilities reports which of the optional implementations are present.
func (p Platform) Capabilities() Capabilities {
	return Capabilities{
		Secrets: p.Secrets != nil,
		PDF:     p.PDF != nil,
		Preview: p.Preview != nil,
		Events:  p.Events != nil,
	}
}
