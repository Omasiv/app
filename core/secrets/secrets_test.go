package secrets_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/webxsid/pressroom/core/secrets"
)

func TestMemoryStore(t *testing.T) {
	s := secrets.NewMemory()
	if _, err := s.Get("a"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("Get of a missing key = %v, want ErrNotFound", err)
	}
	if err := s.Delete("a"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("Delete of a missing key = %v, want ErrNotFound", err)
	}
	if err := s.Set("a", "one"); err != nil {
		t.Fatal(err)
	}
	if got, err := s.Get("a"); err != nil || got != "one" {
		t.Fatalf("Get = %q, %v", got, err)
	}
	if err := s.Set("a", "two"); err != nil {
		t.Fatal(err)
	}
	if got, _ := s.Get("a"); got != "two" {
		t.Fatalf("Get after a second Set = %q, want two", got)
	}
	if _, err := secrets.NewMemory().Get("a"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("a second store shares values: %v", err)
	}
	if err := s.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get("a"); !errors.Is(err, secrets.ErrNotFound) {
		t.Fatalf("Get after Delete = %v, want ErrNotFound", err)
	}
}

func TestMemoryStoreConcurrent(t *testing.T) {
	s := secrets.NewMemory()
	var wg sync.WaitGroup
	for i := range 16 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			key := fmt.Sprintf("k%d", i%4)
			for range 100 {
				_ = s.Set(key, "v")
				_, _ = s.Get(key)
				_ = s.Delete(key)
			}
		}()
	}
	wg.Wait()
}
