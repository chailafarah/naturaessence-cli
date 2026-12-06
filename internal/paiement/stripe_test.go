package paiement

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCleStripe(t *testing.T) {
	for _, cle := range []string{"", "abc", "sk_live_123"} {
		if _, err := NouveauPayeurStripe(cle); !errors.Is(err, ErrCleStripe) {
			t.Errorf("clé %q : %v, attendu ErrCleStripe", cle, err)
		}
	}
}

// Un faux serveur remplace Stripe.
func TestPayerStripe(t *testing.T) {
	const reussi = `{"id":"pi_123","object":"payment_intent","status":"succeeded"}`
	tests := []struct {
		nom     string
		numero  string
		montant int64
		statut  int
		reponse string
		id      string
		err     error
	}{
		{"accepté", "4242 4242 4242 4242", 1308, http.StatusOK, reussi, "pi_123", nil},
		{"refusé", "4000000000000002", 1308, http.StatusPaymentRequired,
			`{"error":{"type":"card_error","code":"card_declined","message":"declined"}}`, "", ErrRefuse},
		{"non terminé", "4242424242424242", 1308, http.StatusOK,
			`{"id":"pi_123","object":"payment_intent","status":"requires_action"}`, "", ErrRefuse},
		{"panne", "4242424242424242", 1308, http.StatusInternalServerError,
			`{"error":{"type":"api_error","message":"panne"}}`, "", ErrIndisponible},
		{"montant trop petit", "4242424242424242", 49, http.StatusOK, reussi, "", ErrMontant},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			var montant, cle string
			faux := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				montant = r.FormValue("amount")
				cle = r.Header.Get("Idempotency-Key")
				w.WriteHeader(tt.statut)
				w.Write([]byte(tt.reponse))
			}))
			defer faux.Close()

			p, err := nouveauPayeurStripe("sk_test_123", faux.URL)
			if err != nil {
				t.Fatal(err)
			}
			id, err := p.Payer(context.Background(), "BSK-123456", tt.montant, Carte{Numero: tt.numero})
			if !errors.Is(err, tt.err) || id != tt.id {
				t.Errorf("obtenu %q, %v ; attendu %q, %v", id, err, tt.id, tt.err)
			}
			if tt.nom == "accepté" && (montant != "1308" || cle != "BSK-123456-1308-pm_card_visa") {
				t.Errorf("montant %q, clé %q", montant, cle)
			}
		})
	}
}

func TestCarteInconnueStripe(t *testing.T) {
	p, err := NouveauPayeurStripe("sk_test_123")
	if err != nil {
		t.Fatal(err)
	}
	// Refusée sans appeler Stripe.
	_, err = p.Payer(context.Background(), "BSK-123456", 1308, Carte{Numero: "4111111111111111"})
	var carteErr CarteError
	if !errors.As(err, &carteErr) {
		t.Errorf("obtenu %v, attendu CarteError", err)
	}
}
