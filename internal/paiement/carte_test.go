package paiement

import (
	"errors"
	"testing"
	"time"
)

func TestValider(t *testing.T) {
	maintenant := time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)
	cas := []struct {
		nom    string
		carte  Carte
		valide bool
	}{
		{"carte de test valide", Carte{"4242 4242 4242 4242", "12/28", "123"}, true},
		{"luhn invalide", Carte{"4242 4242 4242 4241", "12/28", "123"}, false},
		{"trop court", Carte{"4242", "12/28", "123"}, false},
		{"expirée", Carte{"4242424242424242", "09/26", "123"}, false},
		{"valable jusqu'à fin du mois", Carte{"4242424242424242", "10/26", "123"}, true},
		{"mauvais format", Carte{"4242424242424242", "1228", "123"}, false},
		{"cvc lettres", Carte{"4242424242424242", "12/28", "12a"}, false},
		{"numéro avec tirets", Carte{"4242-4242-4242-4242", "12/28", "123"}, true},
		{"numéro avec lettres", Carte{"4242 4242 4242 42AB", "12/28", "123"}, false},
		{"numéro trop long", Carte{"42424242424242424242", "12/28", "123"}, false},
		{"numéro vide", Carte{"", "12/28", "123"}, false},
		{"mois 13", Carte{"4242424242424242", "13/28", "123"}, false},
		{"mois 00", Carte{"4242424242424242", "00/28", "123"}, false},
		{"année sur 4 chiffres", Carte{"4242424242424242", "12/2028", "123"}, false},
		{"expiration vide", Carte{"4242424242424242", "", "123"}, false},
		{"cvc 4 chiffres", Carte{"4242424242424242", "12/28", "1234"}, true},
		{"cvc 2 chiffres", Carte{"4242424242424242", "12/28", "12"}, false},
		{"cvc 5 chiffres", Carte{"4242424242424242", "12/28", "12345"}, false},
		{"cvc vide", Carte{"4242424242424242", "12/28", ""}, false},
	}
	for _, c := range cas {
		t.Run(c.nom, func(t *testing.T) {
			err := c.carte.Valider(maintenant)
			if c.valide && err != nil {
				t.Fatalf("erreur inattendue : %v", err)
			}
			if !c.valide {
				var carteErr CarteError
				if !errors.As(err, &carteErr) {
					t.Fatalf("CarteError attendue, obtenu %v", err)
				}
			}
		})
	}
}

func TestQuatreDerniers(t *testing.T) {
	c := Carte{Numero: "4242 4242 4242 1234"}
	if got := c.QuatreDerniers(); got != "1234" {
		t.Fatalf("obtenu %q, attendu 1234", got)
	}
}

func TestChampEnErreur(t *testing.T) {
	maintenant := time.Date(2026, 10, 18, 0, 0, 0, 0, time.UTC)
	tests := []struct {
		nom   string
		carte Carte
		champ string
	}{
		{"numéro faux", Carte{"1234", "12/28", "123"}, "numéro"},
		{"carte expirée", Carte{"4242424242424242", "01/26", "123"}, "expiration"},
		{"cvc faux", Carte{"4242424242424242", "12/28", "1"}, "CVC"},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			var carteErr CarteError
			if err := tt.carte.Valider(maintenant); !errors.As(err, &carteErr) {
				t.Fatalf("CarteError attendue, obtenu %v", err)
			}
			if carteErr.Champ != tt.champ {
				t.Errorf("champ %q, attendu %q", carteErr.Champ, tt.champ)
			}
		})
	}
}
