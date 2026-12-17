package platform

import "testing"

func TestMemorySecretsRoundTrip(t *testing.T) {
	var s Secrets = &MemorySecrets{}
	if v, err := s.Get("github"); err != nil || v != "" {
		t.Fatalf("empty store: Get = %q, %v; want \"\", nil", v, err)
	}
	if err := s.Set("github", "tok1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("github", "tok2"); err != nil {
		t.Fatal(err)
	}
	if v, _ := s.Get("github"); v != "tok2" {
		t.Fatalf("Get = %q, want tok2", v)
	}
	if err := s.Delete("github"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("github"); err != nil {
		t.Fatalf("second delete: %v", err)
	}
	if v, _ := s.Get("github"); v != "" {
		t.Fatal("value still present after delete")
	}
}
