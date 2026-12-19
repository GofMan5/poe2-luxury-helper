//go:build windows

package secrets

import "testing"

func TestDPAPIStoreRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore failed: %v", err)
	}
	if err := s.Set("poesessid", "0123456789abcdef0123456789abcdef"); err != nil {
		t.Fatalf("Set failed: %v", err)
	}
	got, err := s.Get("poesessid")
	if err != nil || got != "0123456789abcdef0123456789abcdef" {
		t.Fatalf("Get mismatch: got=%q err=%v", got, err)
	}
	if err := s.Delete("poesessid"); err != nil {
		t.Fatalf("Delete failed: %v", err)
	}
	after, _ := s.Get("poesessid")
	if after != "" {
		t.Fatalf("expected empty after delete, got %q", after)
	}
}
