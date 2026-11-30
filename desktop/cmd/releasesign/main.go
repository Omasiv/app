// Command releasesign makes and checks the Ed25519 signatures the in-app updater verifies (ADR
// 0073). A signature signs the SHA-256 digest of a release file, and is published next to it as
// "<file>.sig" (64 raw bytes).
//
//	releasesign keygen -private <file>         write a new private key (base64) to <file>, print the public key
//	releasesign sign   [-key-env NAME] <file>...   write <file>.sig for each file (key from the env var)
//	releasesign verify -public <base64> <file> <file.sig>
//
// The private key never goes in the repository. The public key goes in
// desktop/updates/publickey.txt.
package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// defaultKeyEnv is the environment variable sign reads the private key from. CI sets it from a
// repository secret of the same name.
const defaultKeyEnv = "OMASIV_UPDATE_PRIVATE_KEY"

func main() {
	if len(os.Args) < 2 {
		usage(os.Stderr)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "keygen":
		err = runKeygen(os.Args[2:], os.Stdout)
	case "sign":
		err = runSign(os.Args[2:], os.Stdout)
	case "verify":
		err = runVerify(os.Args[2:], os.Stdout)
	default:
		usage(os.Stderr)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "releasesign:", err)
		os.Exit(1)
	}
}

func usage(w io.Writer) {
	fmt.Fprintln(
		w,
		"usage: releasesign keygen -private <file> | sign [-key-env NAME] <file>... | verify -public <base64> <file> <file.sig>",
	)
}

// runKeygen writes a new private key to -private (mode 0600, refusing to overwrite) and prints
// the public key, which is the line for desktop/updates/publickey.txt.
func runKeygen(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("keygen", flag.ContinueOnError)
	private := fs.String("private", "", "file to write the private key to")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *private == "" {
		return errors.New("keygen: -private is required")
	}
	pub, seed, err := ed25519.GenerateKey(nil)
	if err != nil {
		return fmt.Errorf("keygen: %w", err)
	}
	f, err := os.OpenFile(*private, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("keygen: %w", err)
	}
	_, werr := f.WriteString(base64.StdEncoding.EncodeToString(seed.Seed()) + "\n")
	if cerr := f.Close(); werr == nil {
		werr = cerr
	}
	if werr != nil {
		return fmt.Errorf("keygen: write private key: %w", werr)
	}
	fmt.Fprintln(out, base64.StdEncoding.EncodeToString(pub))
	return nil
}

// runSign writes <file>.sig next to each file, signed with the private key in the env var.
func runSign(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("sign", flag.ContinueOnError)
	keyEnv := fs.String(
		"key-env",
		defaultKeyEnv,
		"environment variable holding the base64 private key",
	)
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() == 0 {
		return errors.New("sign: no files given")
	}
	priv, err := parsePrivateKey(os.Getenv(*keyEnv))
	if err != nil {
		return fmt.Errorf("sign: %s: %w", *keyEnv, err)
	}
	for _, path := range fs.Args() {
		if err := signFile(priv, path); err != nil {
			return fmt.Errorf("sign: %w", err)
		}
		fmt.Fprintln(out, path+".sig")
	}
	return nil
}

// runVerify checks a signature file against a public key and exits non-zero when it does not hold.
func runVerify(args []string, out io.Writer) error {
	fs := flag.NewFlagSet("verify", flag.ContinueOnError)
	public := fs.String("public", "", "base64 public key")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() != 2 {
		return errors.New("verify: want <file> <file.sig>")
	}
	pub, err := parsePublicKey(*public)
	if err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	if err := verifyFile(pub, fs.Arg(0), fs.Arg(1)); err != nil {
		return fmt.Errorf("verify: %w", err)
	}
	fmt.Fprintln(out, "signature ok")
	return nil
}

// parsePrivateKey decodes the base64 Ed25519 seed (32 bytes) that keygen wrote.
func parsePrivateKey(text string) (ed25519.PrivateKey, error) {
	s := strings.TrimSpace(text)
	if s == "" {
		return nil, errors.New("not set")
	}
	seed, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, fmt.Errorf("not base64: %w", err)
	}
	if len(seed) != ed25519.SeedSize {
		return nil, fmt.Errorf("private key has %d bytes, want %d", len(seed), ed25519.SeedSize)
	}
	return ed25519.NewKeyFromSeed(seed), nil
}

// parsePublicKey decodes the base64 Ed25519 public key (32 bytes).
func parsePublicKey(text string) (ed25519.PublicKey, error) {
	raw, err := base64.StdEncoding.DecodeString(strings.TrimSpace(text))
	if err != nil {
		return nil, fmt.Errorf("public key is not base64: %w", err)
	}
	if len(raw) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("public key has %d bytes, want %d", len(raw), ed25519.PublicKeySize)
	}
	return raw, nil
}

// digestOf returns the SHA-256 of the file at path. The signature covers this digest, which is
// what the updater computes while it downloads.
func digestOf(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return nil, err
	}
	return h.Sum(nil), nil
}

// signFile writes <path>.sig, replacing any earlier one.
func signFile(priv ed25519.PrivateKey, path string) error {
	digest, err := digestOf(path)
	if err != nil {
		return err
	}
	sig := ed25519.Sign(priv, digest)
	return os.WriteFile(path+".sig", sig, 0o644)
}

// verifyFile reports whether sigPath is a valid signature of path under pub.
func verifyFile(pub ed25519.PublicKey, path, sigPath string) error {
	digest, err := digestOf(path)
	if err != nil {
		return err
	}
	sig, err := os.ReadFile(sigPath)
	if err != nil {
		return err
	}
	if len(sig) != ed25519.SignatureSize {
		return fmt.Errorf("signature has %d bytes, want %d", len(sig), ed25519.SignatureSize)
	}
	if !ed25519.Verify(pub, digest, sig) {
		return errors.New("signature does not match")
	}
	return nil
}
