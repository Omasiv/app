package updates

import (
	"crypto/ed25519"
	_ "embed"
	"encoding/base64"
	"fmt"
	"strings"
)

// EmbeddedPublicKey is the release signing public key: the standard base64 of its 32 raw bytes,
// one line. It is empty until the key is generated (see ADR 0073). Empty means updates are checked
// by SHA-256 only, which proves the download matches the release but not who published it.
//
//go:embed publickey.txt
var EmbeddedPublicKey string

// signatureSuffix names the signature file published next to an artifact: "<artifact>.sig".
const signatureSuffix = ".sig"

// signatureAlgo is the algorithm name the Wails updater expects for a raw Ed25519 signature.
const signatureAlgo = "ed25519"

// ParsePublicKey decodes the text of publickey.txt. Blank text means no key (nil, nil).
func ParsePublicKey(text string) ([]byte, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil, nil
	}
	raw, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("public key is not base64: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key has %d bytes, want %d", len(raw), ed25519.PublicKeySize)
	}
	return raw, nil
}

// maxSignatureBytes bounds a signature file. A raw Ed25519 signature is 64 bytes.
const maxSignatureBytes = 128
