// Package server : API HTTP de la boutique.
package server

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"

	"naturaessence-cli/internal/api"
	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/paiement"
	"naturaessence-cli/internal/store"
)

// Implémentée par ExpediteurLog, qui affiche les emails dans la console.
type Expediteur interface {
	Envoyer(destinataire, sujet, corps string) error
}

type ExpediteurLog struct{}

func (ExpediteurLog) Envoyer(destinataire, sujet, corps string) error {
	log.Printf("[email] à %s | %s | %s", destinataire, sujet, corps)
	return nil
}

type Server struct {
	store  *store.Store
	mail   Expediteur
	payeur paiement.Payeur
	mux    *http.ServeMux
}

func New(s *store.Store, mail Expediteur, payeur paiement.Payeur) *Server {
	srv := &Server{store: s, mail: mail, payeur: payeur, mux: http.NewServeMux()}
	srv.routes()
	return srv
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	log.Printf("%s %s", r.Method, r.URL.Path)
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	// Public
	s.mux.HandleFunc("POST /api/inscription", s.inscription)
	s.mux.HandleFunc("POST /api/confirmation", s.confirmation)
	s.mux.HandleFunc("POST /api/connexion", s.connexion)
	s.mux.HandleFunc("POST /api/mot-de-passe/oubli", s.motDePasseOubli)
	s.mux.HandleFunc("POST /api/mot-de-passe/reinit", s.motDePasseReinit)
	s.mux.HandleFunc("GET /api/produits", s.chercherProduits)
	s.mux.HandleFunc("GET /api/categories", s.categories)

	// Utilisateur connecté
	s.mux.HandleFunc("POST /api/deconnexion", s.connecte(s.deconnexion))
	s.mux.HandleFunc("GET /api/panier", s.connecte(s.voirPanier))
	s.mux.HandleFunc("POST /api/panier/lignes", s.connecte(s.ajouterAuPanier))
	s.mux.HandleFunc("PUT /api/panier/lignes/{produitID}", s.connecte(s.modifierLigne))
	s.mux.HandleFunc("DELETE /api/panier/lignes/{produitID}", s.connecte(s.supprimerLigne))
	s.mux.HandleFunc("POST /api/panier/paiement", s.connecte(s.payer))
	s.mux.HandleFunc("GET /api/commandes", s.connecte(s.mesCommandes))

	// Administrateur
	s.mux.HandleFunc("GET /api/admin/utilisateurs", s.admin(s.listerUtilisateurs))
	s.mux.HandleFunc("POST /api/admin/utilisateurs", s.admin(s.creerUtilisateur))
	s.mux.HandleFunc("PUT /api/admin/utilisateurs/{id}", s.admin(s.modifierUtilisateur))
	s.mux.HandleFunc("DELETE /api/admin/utilisateurs/{id}", s.admin(s.supprimerUtilisateur))
	s.mux.HandleFunc("POST /api/admin/utilisateurs/{id}/confirmation", s.admin(s.confirmerUtilisateur))
	s.mux.HandleFunc("POST /api/admin/produits", s.admin(s.creerProduit))
	s.mux.HandleFunc("GET /api/admin/commandes", s.admin(s.toutesCommandes))
	s.mux.HandleFunc("POST /api/admin/commandes", s.admin(s.creerCommande))
	s.mux.HandleFunc("PUT /api/admin/commandes/{id}/statut", s.admin(s.changerStatut))
}

type handlerConnecte func(w http.ResponseWriter, r *http.Request, u model.Utilisateur)

// Attend l'en-tête "Authorization: Bearer <jeton>".
func (s *Server) connecte(next handlerConnecte) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		jeton, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || jeton == "" {
			ecrireErreur(w, http.StatusUnauthorized, "connexion requise")
			return
		}
		u, err := s.store.UtilisateurParJeton(r.Context(), jeton)
		if err != nil {
			ecrireErreur(w, http.StatusUnauthorized, "session invalide")
			return
		}
		next(w, r, u)
	}
}

func (s *Server) admin(next handlerConnecte) http.HandlerFunc {
	return s.connecte(func(w http.ResponseWriter, r *http.Request, u model.Utilisateur) {
		if u.Role != model.RoleAdmin {
			ecrireErreur(w, http.StatusForbidden, "réservé aux administrateurs")
			return
		}
		next(w, r, u)
	})
}

func ecrireJSON(w http.ResponseWriter, statut int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statut)
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("encodage JSON : %v", err)
	}
}

func ecrireErreur(w http.ResponseWriter, statut int, message string) {
	ecrireJSON(w, statut, api.ReponseErreur{Erreur: message})
}

// Une erreur non prévue devient un 500, sans détail envoyé au client.
func gererErreur(w http.ResponseWriter, err error) {
	var carteErr paiement.CarteError
	switch {
	case errors.Is(err, store.ErrIntrouvable):
		ecrireErreur(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrEmailPris):
		ecrireErreur(w, http.StatusConflict, err.Error())
	case errors.Is(err, store.ErrIdentifiants), errors.Is(err, store.ErrNonConfirme):
		ecrireErreur(w, http.StatusUnauthorized, err.Error())
	case errors.Is(err, store.ErrCodeInvalide),
		errors.Is(err, store.ErrPanierVide),
		errors.Is(err, store.ErrQuantite),
		errors.Is(err, store.ErrRaisonManquante),
		errors.Is(err, paiement.ErrMontant),
		errors.As(err, &carteErr):
		ecrireErreur(w, http.StatusBadRequest, err.Error())
	case errors.Is(err, paiement.ErrRefuse):
		ecrireErreur(w, http.StatusPaymentRequired, err.Error())
	case errors.Is(err, paiement.ErrIndisponible):
		log.Printf("paiement : %v", err)
		ecrireErreur(w, http.StatusBadGateway, paiement.ErrIndisponible.Error())
	default:
		log.Printf("erreur interne : %v", err)
		ecrireErreur(w, http.StatusInternalServerError, "erreur interne du serveur")
	}
}

// Refuse les champs inconnus pour signaler les fautes de frappe dans le JSON.
func lireJSON(w http.ResponseWriter, r *http.Request, v any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		ecrireErreur(w, http.StatusBadRequest, "JSON invalide : "+err.Error())
		return false
	}
	return true
}

func idDepuisChemin(w http.ResponseWriter, r *http.Request, nom string) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue(nom), 10, 64)
	if err != nil || id <= 0 {
		ecrireErreur(w, http.StatusBadRequest, "identifiant invalide")
		return 0, false
	}
	return id, true
}
