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
