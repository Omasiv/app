package secrets

import "sync"

type memory struct {
	mu sync.Mutex
	m  map[string]string
}

// NewMemory returns a Store that keeps values in memory. It is safe for
// concurrent use. It is for tests and for shells with no keychain yet.
func NewMemory() Store { return &memory{m: map[string]string{}} }

func (s *memory) Get(key string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, ok := s.m[key]
	if !ok {
		return "", ErrNotFound
	}
	return v, nil
}

func (s *memory) Set(key, value string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.m[key] = value
	return nil
}

func (s *memory) Delete(key string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.m[key]; !ok {
		return ErrNotFound
	}
	delete(s.m, key)
	return nil
}
