package auth

import (
	"errors"
	"testing"
)

func TestMotDePasse(t *testing.T) {
	hash, err := HacherMotDePasse("secret123")
	if err != nil {
		t.Fatal(err)
	}

	ok, err := VerifierMotDePasse("secret123", hash)
	if err != nil || !ok {
		t.Fatalf("le bon mot de passe doit être accepté (ok=%v, err=%v)", ok, err)
	}

	ok, err = VerifierMotDePasse("mauvais", hash)
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Fatal("un mauvais mot de passe ne doit pas être accepté")
	}

	autre, err := HacherMotDePasse("secret123")
	if err != nil {
		t.Fatal(err)
	}
	if autre == hash {
		t.Fatal("deux hash du même mot de passe doivent différer (sel aléatoire)")
	}
}

func TestHashMalForme(t *testing.T) {
	for _, stocke := range []string{"", "sans-separateur", "zz:abcd", "abcd:zz", "abcd:", ":abcd"} {
		_, err := VerifierMotDePasse("secret123", stocke)
		if !errors.Is(err, ErrFormatHash) {
			t.Errorf("hash %q : ErrFormatHash attendue, obtenu %v", stocke, err)
		}
	}
}
