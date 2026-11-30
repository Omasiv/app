package main

import (
	"bytes"
	"crypto/ed25519"
	"encoding/base64"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// newKey makes a key pair and returns the private seed as base64 (the form keygen writes) and the
// public key.
func newKey(t *testing.T) (privText string, pub ed25519.PublicKey) {
	t.Helper()
	p, seed, err := ed25519.GenerateKey(nil)
	if err != nil {
		t.Fatal(err)
	}
	return base64.StdEncoding.EncodeToString(seed.Seed()), p
}

func writeFile(t *testing.T, name, body string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestKeygenWritesUsableKey(t *testing.T) {
	dir := t.TempDir()
	priv := filepath.Join(dir, "key.txt")
	var out bytes.Buffer
	if err := runKeygen([]string{"-private", priv}, &out); err != nil {
		t.Fatalf("keygen: %v", err)
	}
	pubText := strings.TrimSpace(out.String())
	pub, err := parsePublicKey(pubText)
	if err != nil {
		t.Fatalf("printed public key does not parse: %v", err)
	}
	privText, err := os.ReadFile(priv)
	if err != nil {
		t.Fatal(err)
	}
	seed, err := parsePrivateKey(string(privText))
	if err != nil {
		t.Fatalf("written private key does not parse: %v", err)
	}
	if !bytes.Equal(seed.Public().(ed25519.PublicKey), pub) {
		t.Errorf("private key does not match the printed public key")
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(priv)
		if err != nil {
			t.Fatal(err)
		}
		if mode := info.Mode().Perm(); mode != 0o600 {
			t.Errorf("private key mode = %o, want 600", mode)
		}
	}
}

func TestKeygenRefusesToOverwrite(t *testing.T) {
	priv := writeFile(t, "key.txt", "keep me\n")
	if err := runKeygen([]string{"-private", priv}, &bytes.Buffer{}); err == nil {
		t.Fatal("keygen over an existing file succeeded")
	}
	got, _ := os.ReadFile(priv)
	if string(got) != "keep me\n" {
		t.Errorf("existing file was changed to %q", got)
	}
}

func TestKeygenNeedsPath(t *testing.T) {
	if err := runKeygen(nil, &bytes.Buffer{}); err == nil {
		t.Fatal("keygen without -private succeeded")
	}
}

func TestSignThenVerify(t *testing.T) {
	privText, pub := newKey(t)
	artifact := writeFile(t, "omasiv_0.0.2_darwin_arm64-amd64.zip", "payload bytes")
	t.Setenv("TEST_RELEASE_KEY", privText)

	var out bytes.Buffer
	if err := runSign([]string{"-key-env", "TEST_RELEASE_KEY", artifact}, &out); err != nil {
		t.Fatalf("sign: %v", err)
	}
	sigPath := artifact + ".sig"
	if !strings.Contains(out.String(), sigPath) {
		t.Errorf("sign printed %q, want the .sig path", out.String())
	}
	sig, err := os.ReadFile(sigPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(sig) != ed25519.SignatureSize {
		t.Fatalf("signature is %d bytes, want %d", len(sig), ed25519.SignatureSize)
	}

	pubText := base64.StdEncoding.EncodeToString(pub)
	if err := runVerify([]string{"-public", pubText, artifact, sigPath}, &bytes.Buffer{}); err != nil {
		t.Errorf("verify of a fresh signature failed: %v", err)
	}
}

func TestVerifyRejects(t *testing.T) {
	privText, pub := newKey(t)
	otherPub := func() string {
		_, p := newKey(t)
		return base64.StdEncoding.EncodeToString(p)
	}()
	artifact := writeFile(t, "app.zip", "original")
	t.Setenv("TEST_RELEASE_KEY", privText)
	if err := runSign([]string{"-key-env", "TEST_RELEASE_KEY", artifact}, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	sigPath := artifact + ".sig"
	pubText := base64.StdEncoding.EncodeToString(pub)

	t.Run("tampered file", func(t *testing.T) {
		if err := os.WriteFile(artifact, []byte("tampered"), 0o644); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.WriteFile(artifact, []byte("original"), 0o644) })
		if err := runVerify([]string{"-public", pubText, artifact, sigPath}, &bytes.Buffer{}); err == nil {
			t.Error("verify accepted a changed file")
		}
	})
	t.Run("wrong public key", func(t *testing.T) {
		if err := runVerify([]string{"-public", otherPub, artifact, sigPath}, &bytes.Buffer{}); err == nil {
			t.Error("verify accepted a signature from another key")
		}
	})
	t.Run("truncated signature", func(t *testing.T) {
		short := writeFile(t, "short.sig", "too short")
		if err := runVerify([]string{"-public", pubText, artifact, short}, &bytes.Buffer{}); err == nil {
			t.Error("verify accepted a short signature")
		}
	})
}

func TestSignRejectsBadKeys(t *testing.T) {
	artifact := writeFile(t, "app.zip", "x")
	tests := []struct {
		name string
		key  string
	}{
		{"unset", ""},
		{"not base64", "%%%not base64%%%"},
		{"wrong length", base64.StdEncoding.EncodeToString([]byte("short"))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("TEST_RELEASE_KEY", tt.key)
			if err := runSign([]string{"-key-env", "TEST_RELEASE_KEY", artifact}, &bytes.Buffer{}); err == nil {
				t.Fatal("sign with a bad key succeeded")
			}
			if _, err := os.Stat(artifact + ".sig"); err == nil {
				t.Error("a signature was written with a bad key")
			}
		})
	}
}

func TestSignNeedsFiles(t *testing.T) {
	privText, _ := newKey(t)
	t.Setenv("TEST_RELEASE_KEY", privText)
	if err := runSign([]string{"-key-env", "TEST_RELEASE_KEY"}, &bytes.Buffer{}); err == nil {
		t.Fatal("sign with no files succeeded")
	}
}

func TestSignMissingFile(t *testing.T) {
	privText, _ := newKey(t)
	t.Setenv("TEST_RELEASE_KEY", privText)
	missing := filepath.Join(t.TempDir(), "absent.zip")
	if err := runSign([]string{"-key-env", "TEST_RELEASE_KEY", missing}, &bytes.Buffer{}); err == nil {
		t.Fatal("sign of a missing file succeeded")
	}
}
