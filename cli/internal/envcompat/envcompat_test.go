package envcompat

import "testing"

func TestGetenvPrefersNewPrefix(t *testing.T) {
	t.Setenv("GSKNORA_FORMAT", "text")
	t.Setenv("WEKNORA_FORMAT", "json")
	if got := Getenv("FORMAT"); got != "text" {
		t.Fatalf("Getenv = %q, want text", got)
	}
}

func TestGetenvFallsBackToLegacyPrefix(t *testing.T) {
	t.Setenv("WEKNORA_PROFILE", "prod")
	if got := Getenv("GSKNORA_PROFILE"); got != "prod" {
		t.Fatalf("Getenv = %q, want prod", got)
	}
	if _, ok := Lookup("HOST"); ok {
		t.Fatal("Lookup(HOST) reported a value that is not set")
	}
}
