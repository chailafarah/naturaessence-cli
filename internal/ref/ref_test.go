package ref

import (
	"regexp"
	"testing"
)

func TestNouvelle(t *testing.T) {
	format := regexp.MustCompile(`^PDT-[0-9A-Z]{6}$`)
	vues := make(map[string]bool)
	for range 100 {
		r, err := Nouvelle(PrefixeProduit)
		if err != nil {
			t.Fatal(err)
		}
		if !format.MatchString(r) {
			t.Fatalf("format invalide : %q", r)
		}
		vues[r] = true
	}
	if len(vues) < 99 {
		t.Fatal("les identifiants devraient être quasiment tous différents")
	}
}

func TestCode(t *testing.T) {
	c, err := Code()
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(`^[0-9]{6}$`).MatchString(c) {
		t.Fatalf("code invalide : %q", c)
	}
}
