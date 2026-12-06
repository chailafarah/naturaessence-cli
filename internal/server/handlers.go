package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"naturaessence-cli/internal/api"
	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/paiement"
	"naturaessence-cli/internal/store"
)

// mail.ParseAddress accepte aussi "Bob <bob@x.com>" : on exige l'adresse seule,
// sinon un même email pourrait créer plusieurs comptes sous des écritures différentes.
func validerEmail(email string) error {
	adresse, err := mail.ParseAddress(email)
	if err != nil || adresse.Address != strings.TrimSpace(email) {
		return errors.New("email invalide")
	}
	return nil
}

func validerIdentifiants(email, motDePasse string) error {
	if err := validerEmail(email); err != nil {
		return err
	}
	if len(motDePasse) < 6 {
		return errors.New("le mot de passe doit faire au moins 6 caractères")
	}
	return nil
}

// Authentification

func (s *Server) inscription(w http.ResponseWriter, r *http.Request) {
	var req api.Identifiants
	if !lireJSON(w, r, &req) {
		return
	}
	if err := validerIdentifiants(req.Email, req.MotDePasse); err != nil {
		ecrireErreur(w, http.StatusBadRequest, err.Error())
		return
	}
	u, code, err := s.store.CreerUtilisateur(r.Context(), req.Email, req.MotDePasse, model.RoleClient, false)
	if err != nil {
		gererErreur(w, err)
		return
	}
	if err := s.mail.Envoyer(u.Email, "Confirmez votre inscription", "Votre code de confirmation : "+code); err != nil {
		gererErreur(w, fmt.Errorf("envoi email : %w", err))
		return
	}
	ecrireJSON(w, http.StatusCreated, api.Message{Message: "Compte créé. Un code de confirmation, valable 15 minutes, a été envoyé à " + u.Email})
}

func (s *Server) confirmation(w http.ResponseWriter, r *http.Request) {
	var req api.Confirmation
	if !lireJSON(w, r, &req) {
		return
	}
	if err := s.store.ConfirmerCompte(r.Context(), req.Email, req.Code); err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, api.Message{Message: "Compte confirmé, vous pouvez vous connecter."})
}

func (s *Server) connexion(w http.ResponseWriter, r *http.Request) {
	var req api.Identifiants
	if !lireJSON(w, r, &req) {
		return
	}
	jeton, u, err := s.store.Connecter(r.Context(), req.Email, req.MotDePasse)
	if errors.Is(err, store.ErrNonConfirme) {
		// Bon mot de passe, compte non confirmé : si le code a expiré, un nouveau est envoyé.
		code, errCode := s.store.RenouvelerCodeConfirmation(r.Context(), req.Email)
		if errCode != nil {
			gererErreur(w, errCode)
			return
		}
		if code != "" {
			if err := s.mail.Envoyer(u.Email, "Confirmez votre inscription", "Votre code de confirmation : "+code); err != nil {
				gererErreur(w, fmt.Errorf("envoi email : %w", err))
				return
			}
			ecrireErreur(w, http.StatusUnauthorized, "compte non confirmé : un nouveau code vous a été envoyé par email")
			return
		}
	}
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, api.Session{Jeton: jeton, Utilisateur: u})
}

func (s *Server) deconnexion(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	jeton := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
	if err := s.store.Deconnecter(r.Context(), jeton); err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, api.Message{Message: "Déconnecté."})
}

func (s *Server) motDePasseOubli(w http.ResponseWriter, r *http.Request) {
	var req api.DemandeReinit
	if !lireJSON(w, r, &req) {
		return
	}
	code, err := s.store.DemanderReinitialisation(r.Context(), req.Email)
	if err != nil {
		gererErreur(w, err)
		return
	}
	// Code vide : email inconnu ou code précédent encore valable. La réponse reste la même,
	// pour ne pas révéler quels comptes existent.
	if code != "" {
		if err := s.mail.Envoyer(req.Email, "Réinitialisation du mot de passe", "Votre code : "+code); err != nil {
			gererErreur(w, fmt.Errorf("envoi email : %w", err))
			return
		}
	}
	ecrireJSON(w, http.StatusOK, api.Message{Message: "Si ce compte existe, un code valable 15 minutes a été envoyé par email."})
}

func (s *Server) motDePasseReinit(w http.ResponseWriter, r *http.Request) {
	var req api.Reinit
	if !lireJSON(w, r, &req) {
		return
	}
	if len(req.Nouveau) < 6 {
		ecrireErreur(w, http.StatusBadRequest, "le mot de passe doit faire au moins 6 caractères")
		return
	}
	if err := s.store.Reinitialiser(r.Context(), req.Email, req.Code, req.Nouveau); err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, api.Message{Message: "Mot de passe modifié."})
}

// Produits

// Absent : 0, donc pas de filtre.
func entierParam(r *http.Request, nom string) (int64, error) {
	v := r.URL.Query().Get(nom)
	if v == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("paramètre %s invalide", nom)
	}
	return n, nil
}

func (s *Server) chercherProduits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := model.FiltreProduit{
		Nom:         q.Get("nom"),
		Description: q.Get("description"),
		Categorie:   q.Get("categorie"),
	}
	prix := map[string]*int64{
		"prix_min": &f.PrixMin, "prix_max": &f.PrixMax,
		"ttc_min": &f.TTCMin, "ttc_max": &f.TTCMax,
	}
	for nom, champ := range prix {
		v, err := entierParam(r, nom)
		if err != nil {
			ecrireErreur(w, http.StatusBadRequest, err.Error())
			return
		}
		*champ = v
	}

	produits, err := s.store.ChercherProduits(r.Context(), f)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, produits)
}

func (s *Server) categories(w http.ResponseWriter, r *http.Request) {
	categories, err := s.store.Categories(r.Context())
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, categories)
}

func (s *Server) creerProduit(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	var p model.Produit
	if !lireJSON(w, r, &p) {
		return
	}
	if strings.TrimSpace(p.Nom) == "" || p.PrixHT <= 0 {
		ecrireErreur(w, http.StatusBadRequest, "nom et prix HT positif obligatoires")
		return
	}
	cree, err := s.store.CreerProduit(r.Context(), p)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusCreated, cree)
}

// Panier et paiement

func (s *Server) voirPanier(w http.ResponseWriter, r *http.Request, u model.Utilisateur) {
	panier, err := s.store.Panier(r.Context(), u.ID)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, panier)
}

func (s *Server) ajouterAuPanier(w http.ResponseWriter, r *http.Request, u model.Utilisateur) {
	var req api.AjoutPanier
	if !lireJSON(w, r, &req) {
		return
	}
	if req.Quantite <= 0 {
		ecrireErreur(w, http.StatusBadRequest, "la quantité doit être positive")
		return
	}
	if err := s.store.AjouterAuPanier(r.Context(), u.ID, req.ProduitID, req.Quantite); err != nil {
		gererErreur(w, err)
		return
	}
	s.voirPanier(w, r, u)
}

func (s *Server) modifierLigne(w http.ResponseWriter, r *http.Request, u model.Utilisateur) {
	produitID, ok := idDepuisChemin(w, r, "produitID")
	if !ok {
		return
	}
	var req api.Quantite
	if !lireJSON(w, r, &req) {
		return
	}
	if err := s.store.ModifierQuantite(r.Context(), u.ID, produitID, req.Quantite); err != nil {
		gererErreur(w, err)
		return
	}
	s.voirPanier(w, r, u)
}

func (s *Server) supprimerLigne(w http.ResponseWriter, r *http.Request, u model.Utilisateur) {
	produitID, ok := idDepuisChemin(w, r, "produitID")
	if !ok {
		return
	}
	if err := s.store.ModifierQuantite(r.Context(), u.ID, produitID, 0); err != nil {
		gererErreur(w, err)
		return
	}
	s.voirPanier(w, r, u)
}

func (s *Server) payer(w http.ResponseWriter, r *http.Request, u model.Utilisateur) {
	var carte paiement.Carte
	if !lireJSON(w, r, &carte) {
		return
	}
	// Revalidée ici : une requête peut venir d'ailleurs que la CLI.
	if err := carte.Valider(time.Now()); err != nil {
		gererErreur(w, err)
		return
	}
	debiter := func(ctx context.Context, refPanier string, montant int64) (string, error) {
		return s.payeur.Payer(ctx, refPanier, montant, carte)
	}
	commande, err := s.store.PayerPanier(r.Context(), u.ID, carte.QuatreDerniers(), debiter)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusCreated, commande)
}

// Commandes

func (s *Server) mesCommandes(w http.ResponseWriter, r *http.Request, u model.Utilisateur) {
	commandes, err := s.store.CommandesDe(r.Context(), u.ID)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, commandes)
}

func (s *Server) toutesCommandes(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	commandes, err := s.store.ToutesCommandes(r.Context())
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, commandes)
}

func (s *Server) creerCommande(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	var req api.NouvelleCommande
	if !lireJSON(w, r, &req) {
		return
	}
	quantites := make(map[int64]int)
	for _, l := range req.Lignes {
		quantites[l.ProduitID] += l.Quantite
	}
	commande, err := s.store.CreerCommandeAdmin(r.Context(), req.UtilisateurID, quantites)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusCreated, commande)
}

func (s *Server) changerStatut(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	id, ok := idDepuisChemin(w, r, "id")
	if !ok {
		return
	}
	var req api.Statut
	if !lireJSON(w, r, &req) {
		return
	}
	if !model.StatutValide(req.Statut) {
		ecrireErreur(w, http.StatusBadRequest, "statut inconnu")
		return
	}
	if err := s.store.ChangerStatut(r.Context(), id, req.Statut, strings.TrimSpace(req.Raison)); err != nil {
		gererErreur(w, err)
		return
	}
	commande, err := s.store.CommandeParID(r.Context(), id)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, commande)
}

// Utilisateurs (admin)

func (s *Server) listerUtilisateurs(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	liste, err := s.store.ListerUtilisateurs(r.Context())
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, liste)
}

func validerRole(role string) bool {
	return role == model.RoleClient || role == model.RoleAdmin
}

func (s *Server) creerUtilisateur(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	var req api.UtilisateurAdmin
	if !lireJSON(w, r, &req) {
		return
	}
	if err := validerIdentifiants(req.Email, req.MotDePasse); err != nil {
		ecrireErreur(w, http.StatusBadRequest, err.Error())
		return
	}
	if !validerRole(req.Role) {
		ecrireErreur(w, http.StatusBadRequest, "rôle invalide")
		return
	}
	// Compte créé par un admin : déjà confirmé.
	u, _, err := s.store.CreerUtilisateur(r.Context(), req.Email, req.MotDePasse, req.Role, true)
	if err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusCreated, u)
}

func (s *Server) modifierUtilisateur(w http.ResponseWriter, r *http.Request, admin model.Utilisateur) {
	id, ok := idDepuisChemin(w, r, "id")
	if !ok {
		return
	}
	var req api.UtilisateurAdmin
	if !lireJSON(w, r, &req) {
		return
	}
	if err := validerEmail(req.Email); err != nil {
		ecrireErreur(w, http.StatusBadRequest, err.Error())
		return
	}
	if req.MotDePasse != "" && len(req.MotDePasse) < 6 {
		ecrireErreur(w, http.StatusBadRequest, "le mot de passe doit faire au moins 6 caractères")
		return
	}
	if !validerRole(req.Role) {
		ecrireErreur(w, http.StatusBadRequest, "rôle invalide")
		return
	}
	// Vérifié ici et pas seulement dans la CLI : sans administrateur, plus personne ne peut gérer la boutique.
	if id == admin.ID && req.Role != model.RoleAdmin {
		ecrireErreur(w, http.StatusBadRequest, "vous ne pouvez pas retirer votre propre rôle administrateur")
		return
	}
	if err := s.store.ModifierUtilisateur(r.Context(), id, req.Email, req.Role, req.MotDePasse); err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, api.Message{Message: "Utilisateur modifié."})
}

func (s *Server) supprimerUtilisateur(w http.ResponseWriter, r *http.Request, admin model.Utilisateur) {
	id, ok := idDepuisChemin(w, r, "id")
	if !ok {
		return
	}
	if id == admin.ID {
		ecrireErreur(w, http.StatusBadRequest, "vous ne pouvez pas supprimer votre propre compte")
		return
	}
	if err := s.store.SupprimerUtilisateur(r.Context(), id); err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, api.Message{Message: "Utilisateur supprimé."})
}

func (s *Server) confirmerUtilisateur(w http.ResponseWriter, r *http.Request, _ model.Utilisateur) {
	id, ok := idDepuisChemin(w, r, "id")
	if !ok {
		return
	}
	if err := s.store.ConfirmerParAdmin(r.Context(), id); err != nil {
		gererErreur(w, err)
		return
	}
	ecrireJSON(w, http.StatusOK, api.Message{Message: "Compte confirmé."})
}
