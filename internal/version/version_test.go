package version

import "testing"

func TestIsDev(t *testing.T) {
	orig := Version
	defer func() { Version = orig }()
	Version = "dev"
	if !IsDev() {
		t.Fatal("expected IsDev true for dev")
	}
	Version = "0.0.3"
	if IsDev() {
		t.Fatal("expected IsDev false for release version")
	}
}
