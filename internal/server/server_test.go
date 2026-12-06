package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"naturaessence-cli/internal/api"
	"naturaessence-cli/internal/paiement"
	"naturaessence-cli/internal/store"
)

// Ces requêtes sont refusées avant d'arriver à la base : le serveur peut tourner sans store.
func TestRequetesRefusees(t *testing.T) {
	srv := New(nil, ExpediteurLog{}, paiement.PayeurSimule{})
	tests := []struct {
		nom     string
		methode string
		chemin  string
		corps   string
		jeton   string
		statut  int
		message string
	}{
		{"panier sans connexion", http.MethodGet, "/api/panier", "", "", http.StatusUnauthorized, "connexion requise"},
		{"route admin sans connexion", http.MethodGet, "/api/admin/commandes", "", "", http.StatusUnauthorized, "connexion requise"},
		{"en-tête sans Bearer", http.MethodGet, "/api/commandes", "", "abc", http.StatusUnauthorized, "connexion requise"},
		{"JSON mal formé", http.MethodPost, "/api/inscription", `{"email":`, "", http.StatusBadRequest, "JSON invalide"},
		{"champ inconnu", http.MethodPost, "/api/inscription", `{"mail":"a@test.fr"}`, "", http.StatusBadRequest, "JSON invalide"},
		{"email invalide", http.MethodPost, "/api/inscription", `{"email":"pas-un-email","mot_de_passe":"secret123"}`, "", http.StatusBadRequest, "email invalide"},
		{"mot de passe trop court", http.MethodPost, "/api/inscription", `{"email":"a@test.fr","mot_de_passe":"123"}`, "", http.StatusBadRequest, "6 caractères"},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			req := httptest.NewRequest(tt.methode, tt.chemin, strings.NewReader(tt.corps))
			if tt.jeton != "" {
				req.Header.Set("Authorization", tt.jeton)
			}
			rec := httptest.NewRecorder()
			srv.ServeHTTP(rec, req)

			if rec.Code != tt.statut {
				t.Fatalf("statut %d, attendu %d", rec.Code, tt.statut)
			}
			if ct := rec.Header().Get("Content-Type"); ct != "application/json" {
				t.Errorf("Content-Type %q, attendu application/json", ct)
			}
			var e api.ReponseErreur
			if err := json.NewDecoder(rec.Body).Decode(&e); err != nil {
				t.Fatalf("réponse illisible : %v", err)
			}
			if !strings.Contains(e.Erreur, tt.message) {
				t.Errorf("message %q, attendu qu'il contienne %q", e.Erreur, tt.message)
			}
		})
	}
}

func TestMauvaiseMethode(t *testing.T) {
	rec := httptest.NewRecorder()
	New(nil, ExpediteurLog{}, paiement.PayeurSimule{}).ServeHTTP(rec, httptest.NewRequest(http.MethodDelete, "/api/produits", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("statut %d, attendu 405", rec.Code)
	}
}

// Chaque erreur métier devient le bon code HTTP, même enveloppée avec %w.
func TestCodesErreur(t *testing.T) {
	tests := []struct {
		nom    string
		err    error
		statut int
	}{
		{"introuvable", store.ErrIntrouvable, http.StatusNotFound},
		{"email déjà pris", store.ErrEmailPris, http.StatusConflict},
		{"mauvais identifiants", store.ErrIdentifiants, http.StatusUnauthorized},
		{"compte non confirmé", store.ErrNonConfirme, http.StatusUnauthorized},
		{"code invalide", store.ErrCodeInvalide, http.StatusBadRequest},
		{"panier vide", store.ErrPanierVide, http.StatusBadRequest},
		{"quantité", store.ErrQuantite, http.StatusBadRequest},
		{"raison manquante", store.ErrRaisonManquante, http.StatusBadRequest},
		{"carte refusée", paiement.CarteError{Champ: "CVC", Message: "3 ou 4 chiffres attendus"}, http.StatusBadRequest},
		{"paiement refusé", paiement.ErrRefuse, http.StatusPaymentRequired},
		{"montant trop petit", paiement.ErrMontant, http.StatusBadRequest},
		{"Stripe indisponible", fmt.Errorf("%w : délai dépassé", paiement.ErrIndisponible), http.StatusBadGateway},
		{"erreur enveloppée", fmt.Errorf("produit 4 : %w", store.ErrIntrouvable), http.StatusNotFound},
		{"erreur imprévue", errors.New("connexion perdue"), http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			rec := httptest.NewRecorder()
			gererErreur(rec, tt.err)
			if rec.Code != tt.statut {
				t.Errorf("statut %d, attendu %d", rec.Code, tt.statut)
			}
		})
	}
}

// Une erreur imprévue ne doit pas montrer son détail au client.
func TestErreurInterneSansDetail(t *testing.T) {
	rec := httptest.NewRecorder()
	gererErreur(rec, errors.New("mot de passe de la base refusé"))
	if strings.Contains(rec.Body.String(), "mot de passe") {
		t.Errorf("détail envoyé au client : %s", rec.Body.String())
	}
}
