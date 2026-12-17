# 0058: Image codecs without system libraries

- Status: accepted
- Date: 2026-12-17
- Supersedes: the codec decision in ADR 0056
- Related: ADR 0001 (the core is cgo-free and OS-free, reaches iOS through gomobile), ADR 0010 (bridge contract)

## Context

WebP and AVIF are written by `github.com/gen2brain/webp` and `github.com/gen2brain/avif`. Each has three back ends:

- a **system library**, `libwebp` or `libavif`, loaded at run time through `purego` (`dlopen`), used when the machine has it
- **wazero**, which runs the WebAssembly at run time and needs to generate native code
- **wasm2go**, which turns the WebAssembly into plain Go at build time

By default the packages try the system library first. That breaks the core's rules in three ways:

1. It is an OS dependency. The core must not depend on what the host has installed.
2. Output depends on the installed codec version, so the same edit can give different bytes on different machines.
3. Mobile cannot use it. An iOS app can only load libraries it ships itself, and Android has no guaranteed system copy.

wazero's default runtime generates native code at run time, and iOS restricts that for third-party apps. wasm2go needs no run-time code generation.

## Decision

1. **The core is built with `-tags nodynamic,wasm2go`.** That selects the wasm2go back end and excludes the system-library
   code, so `purego` is not compiled into the core. `go list -deps` under those tags shows no `purego` or `wazero`.
2. **A guard enforces the tags.** `core/media/codec_tags.go` is compiled only when the tags are absent, and it references an
   undefined name. A build without the tags fails with a message that names the tags.
3. **The repo's scripts pass the tags**: `core:build`, `core:vet`, `core:test`, `core:gen` and `core:gen:check` in
   `package.json`. Lint is run with `golangci-lint run --build-tags nodynamic,wasm2go`.
4. **No code in `core/` loads a system library.** A desktop shell that wants the system codec does that itself, outside the
   core.

## Consequences

- The core produces the same bytes on every platform, and mobile uses the same path as desktop.
- The iOS library is larger. Measured with `gomobile bind -target=ios` on the bridge: 105 MB for the device slice with
  wasm2go, against 51 MB for the same bridge with wazero (the device slice of the uncompressed framework). The
  simulator slice is 209 MB with wasm2go. The cost is the WebAssembly converted to Go, paid to avoid run-time code
  generation.
- Every Go command on `core/` needs the tags. A plain `go build ./...` now fails on purpose. Editor and language-server
  setups must set the same tags.
- `purego` stays in `go.mod` because the excluded files import it. It is not compiled into the core.

## Alternatives not taken

- **wazero's interpreter** (`wazero.NewRuntimeConfigInterpreter`) also avoids run-time code generation and would keep the
  WebAssembly as data (about the wazero size). It is slower to encode, and has not been measured here. It is the fallback
  if the wasm2go size is too large for the app.

## Verification

- `gomobile bind -target=ios -tags nodynamic,wasm2go ./bridge` succeeds (run in a scratch copy that adds
  `golang.org/x/mobile` as a tool, so the repo's `go.mod` is unchanged). The library has no system-codec loader; the
  `libwebp` and `libavif` strings are file names of the stub and generated code.

- `CGO_ENABLED=0 go build -tags nodynamic,wasm2go ./...` passes; `go list -deps` under the tags has no `purego` or `wazero`.
- `go build ./media` without the tags fails with the guard's message.
- `pnpm core:format:check`, `core:vet`, `core:test`, `core:gen:check` and `core:build` pass with the tags; `go mod tidy -diff` is clean;
  `golangci-lint run --build-tags nodynamic,wasm2go ./...` reports 0 issues; `swiftc -parse` accepts the regenerated models.
