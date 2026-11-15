package apiclient

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"naturaessence-cli/internal/api"
	"naturaessence-cli/internal/model"
)

func TestErreurServeur(t *testing.T) {
	tests := []struct {
		nom     string
		statut  int
		corps   string
		message string
	}{
		{"message json", http.StatusBadRequest, `{"erreur":"le panier est vide"}`, "le panier est vide"},
		{"sans message", http.StatusNotFound, ``, "404 Not Found"},
		{"json sans erreur", http.StatusInternalServerError, `{}`, "500 Internal Server Error"},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tt.statut)
				w.Write([]byte(tt.corps))
			}))
			defer srv.Close()

			_, err := New(srv.URL).Panier()
			var apiErr APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("erreur = %v, attendu une APIError", err)
			}
			if apiErr.Statut != tt.statut || apiErr.Message != tt.message {
				t.Errorf("reçu %d %q, attendu %d %q", apiErr.Statut, apiErr.Message, tt.statut, tt.message)
			}
		})
	}
}

func TestServeurInjoignable(t *testing.T) {
	srv := httptest.NewServer(http.NotFoundHandler())
	url := srv.URL
	srv.Close()

	_, err := New(url).Panier()
	if err == nil {
		t.Fatal("aucune erreur alors que le serveur est arrêté")
	}
	var apiErr APIError
	if errors.As(err, &apiErr) {
		t.Errorf("serveur arrêté : APIError %v, attendu une erreur réseau", apiErr)
	}
}

func TestJetonApresConnexion(t *testing.T) {
	var recu string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/connexion":
			json.NewEncoder(w).Encode(api.Session{Jeton: "abc123", Utilisateur: model.Utilisateur{ID: 7}})
		case "/api/panier":
			recu = r.Header.Get("Authorization")
			json.NewEncoder(w).Encode(model.Panier{})
		}
	}))
	defer srv.Close()

	c := New(srv.URL)
	u, err := c.Connecter("client@test.fr", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if u.ID != 7 {
		t.Errorf("utilisateur %d, attendu 7", u.ID)
	}
	if _, err := c.Panier(); err != nil {
		t.Fatal(err)
	}
	if recu != "Bearer abc123" {
		t.Errorf("Authorization = %q, attendu \"Bearer abc123\"", recu)
	}
}

func TestFiltresDansURL(t *testing.T) {
	tests := []struct {
		nom    string
		filtre model.FiltreProduit
		query  string
	}{
		{"aucun filtre", model.FiltreProduit{}, ""},
		{"nom", model.FiltreProduit{Nom: "lavande"}, "nom=lavande"},
		{"catégorie et prix", model.FiltreProduit{Categorie: "Huiles", PrixMax: 1500}, "categorie=Huiles&prix_max=1500"},
		{"prix à zéro ignoré", model.FiltreProduit{Nom: "rose", PrixMin: 0}, "nom=rose"},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			var recue string
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				recue = r.URL.RawQuery
				w.Write([]byte(`[]`))
			}))
			defer srv.Close()

			if _, err := New(srv.URL).ChercherProduits(tt.filtre); err != nil {
				t.Fatal(err)
			}
			if recue != tt.query {
				t.Errorf("query = %q, attendu %q", recue, tt.query)
			}
		})
	}
}

// Le serveur refuse le jeton (401) : l'erreur est ErrSessionExpiree et le jeton n'est plus envoyé.
func TestSessionExpiree(t *testing.T) {
	var autorisations []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/connexion" {
			json.NewEncoder(w).Encode(api.Session{Jeton: "abc123"})
			return
		}
		autorisations = append(autorisations, r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"erreur":"session invalide"}`))
	}))
	defer srv.Close()

	c := New(srv.URL)
	if _, err := c.Connecter("client@test.fr", "secret"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Panier(); !errors.Is(err, ErrSessionExpiree) {
		t.Fatalf("erreur = %v, attendu ErrSessionExpiree", err)
	}
	// Sans jeton, un 401 est une erreur ordinaire (« connexion requise »).
	_, err := c.Panier()
	var apiErr APIError
	if !errors.As(err, &apiErr) || apiErr.Statut != http.StatusUnauthorized {
		t.Fatalf("erreur = %v, attendu une APIError 401", err)
	}
	if len(autorisations) != 2 || autorisations[0] != "Bearer abc123" || autorisations[1] != "" {
		t.Errorf("en-têtes Authorization = %q, attendu le jeton puis rien", autorisations)
	}
}

// Se déconnecter avec une session déjà expirée n'est pas une erreur.
func TestDeconnexionSessionExpiree(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/connexion" {
			json.NewEncoder(w).Encode(api.Session{Jeton: "abc123"})
			return
		}
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	c := New(srv.URL)
	if _, err := c.Connecter("client@test.fr", "secret"); err != nil {
		t.Fatal(err)
	}
	if err := c.Deconnecter(); err != nil {
		t.Fatalf("déconnexion : %v, attendu aucune erreur", err)
	}
}
