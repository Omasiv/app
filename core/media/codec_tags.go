//go:build !(nodynamic && wasm2go)

package media

// The image codecs (WebP, AVIF) must be built with -tags nodynamic,wasm2go (ADR 0058). Without them the codec packages
// would load a system library through purego, which the core must not do on any platform. This file makes a build
// without the tags fail to compile, and the name says what to pass.
var _ = undefinedBuildCoreWithTagsNodynamicWasm2goSeeADR0058
