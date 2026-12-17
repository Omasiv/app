package platform

import "testing"

func TestMemorySecretsRoundTrip(t *testing.T) {
	var s Secrets = &MemorySecrets{}
	if _, ok, _ := s.Get("github"); ok {
		t.Fatal("empty store reports a value")
	}
	if err := s.Set("github", "tok1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Set("github", "tok2"); err != nil {
		t.Fatal(err)
	}
	if v, ok, _ := s.Get("github"); !ok || v != "tok2" {
		t.Fatalf("Get = %q, %v; want tok2, true", v, ok)
	}
	if err := s.Delete("github"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete("github"); err != nil {
		t.Fatalf("second delete: %v", err)
	}
	if _, ok, _ := s.Get("github"); ok {
		t.Fatal("value still present after delete")
	}
}
