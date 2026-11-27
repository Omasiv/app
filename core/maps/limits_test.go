package maps

import (
	"errors"
	"strings"
	"testing"
)

func TestParsersRejectOversizedFiles(t *testing.T) {
	big := []byte("version: 1\n# " + strings.Repeat("x", maxFileBytes) + "\n")
	tests := map[string]func([]byte) error{
		"map":        func(b []byte) error { _, err := ParseMap(b); return err },
		"discovered": func(b []byte) error { _, err := ParseDiscovered(b); return err },
		"layout":     func(b []byte) error { _, err := ParseLayout(b); return err },
	}
	for name, parse := range tests {
		t.Run(name, func(t *testing.T) {
			if err := parse(big); !errors.Is(err, ErrInvalidMap) {
				t.Fatalf("err = %v, want ErrInvalidMap", err)
			}
		})
	}
}
