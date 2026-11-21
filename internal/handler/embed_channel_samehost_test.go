package handler

import "testing"

// La bulle d'un site servi à la même adresse que l'appli : seule une adresse déclarée sur le canal est retenue.
func TestSameHostOrigin(t *testing.T) {
	allowed := []string{"https://ichivol.global-it-ss.com/", "https://autre.example"}
	if got := sameHostOrigin("ichivol.global-it-ss.com", allowed); got != "https://ichivol.global-it-ss.com" {
		t.Fatalf("même hôte refusé : %q", got)
	}
	if got := sameHostOrigin("pirate.example", allowed); got != "" {
		t.Fatalf("hôte non déclaré accepté : %q", got)
	}
	if got := sameHostOrigin("", allowed); got != "" {
		t.Fatalf("hôte vide accepté : %q", got)
	}
}
