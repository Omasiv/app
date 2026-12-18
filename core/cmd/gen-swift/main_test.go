package main

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The checked-in Swift models must match the wire package. A change in core/wire that is not
// regenerated fails here, which is the CI check ADR 0010 asks for.
func TestCheckedInModelsAreCurrent(t *testing.T) {
	got, err := generate("../../wire")
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile("../../../apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("apple/Packages/OmasivKit/Sources/OmasivKit/Generated/Models.swift is out of date; run: cd core && go run ./cmd/gen-swift")
	}
}

func writePkg(t *testing.T, src string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "wire.go"), []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestRejectsSwiftKeywordField(t *testing.T) {
	dir := writePkg(t, `package wire
const CodeX = "x"
type Bad struct { V string `+"`json:\"default\"`"+` }
`)
	_, err := generate(dir)
	if err == nil || !strings.Contains(err.Error(), "Swift keyword") {
		t.Fatalf("err = %v, want a Swift keyword error", err)
	}
}

func TestRejectsUnknownGoType(t *testing.T) {
	dir := writePkg(t, `package wire
const CodeX = "x"
type Bad struct { V map[string]string `+"`json:\"v\"`"+` }
`)
	if _, err := generate(dir); err == nil {
		t.Fatal("a map field was accepted")
	}
}

func TestRunCheckFailsOnStaleFile(t *testing.T) {
	stale := filepath.Join(t.TempDir(), "Models.swift")
	if err := os.WriteFile(stale, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("go", "run", ".", "-src", "../../wire", "-out", stale, "-check")
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Fatalf("-check passed on a stale file:\n%s", out)
	}
}
