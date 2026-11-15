// Package apiclient : appels à l'API HTTP, utilisés par les CLI et le serveur SSH.
package apiclient

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"naturaessence-cli/internal/api"
	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/paiement"
)

// Après Connecter, le jeton est envoyé avec chaque requête.
type Client struct {
	base  string
	http  *http.Client
	jeton string
}

func New(base string) *Client {
	return &Client{base: base, http: &http.Client{Timeout: 10 * time.Second}}
}

// Le serveur ne reconnaît plus le jeton : session de 24 h terminée, ou fermée après
// un changement de mot de passe. Les CLI reviennent alors à l'écran de connexion.
var ErrSessionExpiree = errors.New("session expirée, reconnectez-vous")

type APIError struct {
	Statut  int
	Message string
}

func (e APIError) Error() string {
	return e.Message
}

func (c *Client) requete(methode, chemin string, entree, sortie any) error {
	var corps io.Reader
	if entree != nil {
		b, err := json.Marshal(entree)
		if err != nil {
			return fmt.Errorf("encodage : %w", err)
		}
		corps = bytes.NewReader(b)
	}

	req, err := http.NewRequest(methode, c.base+chemin, corps)
	if err != nil {
		return fmt.Errorf("requête : %w", err)
	}
	req.Header.Set("Content-Type", "application/json")
	if c.jeton != "" {
		req.Header.Set("Authorization", "Bearer "+c.jeton)
	}

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("serveur injoignable : %w", err)
	}
	defer resp.Body.Close()

	// 401 alors qu'un jeton a été envoyé : ce jeton n'est plus valable, on l'oublie.
	if resp.StatusCode == http.StatusUnauthorized && c.jeton != "" {
		c.jeton = ""
		return ErrSessionExpiree
	}
	if resp.StatusCode >= 400 {
		var e api.ReponseErreur
		if err := json.NewDecoder(resp.Body).Decode(&e); err != nil || e.Erreur == "" {
			return APIError{Statut: resp.StatusCode, Message: resp.Status}
		}
		return APIError{Statut: resp.StatusCode, Message: e.Erreur}
	}
	if sortie == nil {
		return nil
	}
	if err := json.NewDecoder(resp.Body).Decode(sortie); err != nil {
		return fmt.Errorf("décodage de la réponse : %w", err)
	}
	return nil
}

// Authentification

func (c *Client) Inscrire(email, motDePasse string) (string, error) {
	var m api.Message
	err := c.requete(http.MethodPost, "/api/inscription", api.Identifiants{Email: email, MotDePasse: motDePasse}, &m)
	return m.Message, err
}

func (c *Client) Confirmer(email, code string) (string, error) {
	var m api.Message
	err := c.requete(http.MethodPost, "/api/confirmation", api.Confirmation{Email: email, Code: code}, &m)
	return m.Message, err
}

func (c *Client) Connecter(email, motDePasse string) (model.Utilisateur, error) {
	var s api.Session
	if err := c.requete(http.MethodPost, "/api/connexion", api.Identifiants{Email: email, MotDePasse: motDePasse}, &s); err != nil {
		return model.Utilisateur{}, err
	}
	c.jeton = s.Jeton
	return s.Utilisateur, nil
}

// Le jeton est oublié même si le serveur ne répond pas. Une session déjà expirée
// n'est pas une erreur : le résultat voulu, être déconnecté, est atteint.
func (c *Client) Deconnecter() error {
	err := c.requete(http.MethodPost, "/api/deconnexion", nil, nil)
	c.jeton = ""
	if errors.Is(err, ErrSessionExpiree) {
		return nil
	}
	return err
}

func (c *Client) DemanderReinit(email string) (string, error) {
	var m api.Message
	err := c.requete(http.MethodPost, "/api/mot-de-passe/oubli", api.DemandeReinit{Email: email}, &m)
	return m.Message, err
}

func (c *Client) Reinitialiser(email, code, nouveau string) (string, error) {
	var m api.Message
	err := c.requete(http.MethodPost, "/api/mot-de-passe/reinit", api.Reinit{Email: email, Code: code, Nouveau: nouveau}, &m)
	return m.Message, err
}

// Produits

// Seuls les critères remplis sont envoyés dans l'URL.
func (c *Client) ChercherProduits(f model.FiltreProduit) ([]model.Produit, error) {
	q := url.Values{}
	ajouterTexte := func(cle, v string) {
		if v != "" {
			q.Set(cle, v)
		}
	}
	ajouterPrix := func(cle string, v int64) {
		if v > 0 {
			q.Set(cle, strconv.FormatInt(v, 10))
		}
	}
	ajouterTexte("nom", f.Nom)
	ajouterTexte("description", f.Description)
	ajouterTexte("categorie", f.Categorie)
	ajouterPrix("prix_min", f.PrixMin)
	ajouterPrix("prix_max", f.PrixMax)
	ajouterPrix("ttc_min", f.TTCMin)
	ajouterPrix("ttc_max", f.TTCMax)

	var produits []model.Produit
	err := c.requete(http.MethodGet, "/api/produits?"+q.Encode(), nil, &produits)
	return produits, err
}

func (c *Client) Categories() ([]string, error) {
	var categories []string
	err := c.requete(http.MethodGet, "/api/categories", nil, &categories)
	return categories, err
}

func (c *Client) CreerProduit(p model.Produit) (model.Produit, error) {
	var cree model.Produit
	err := c.requete(http.MethodPost, "/api/admin/produits", p, &cree)
	return cree, err
}

// Panier

func (c *Client) Panier() (model.Panier, error) {
	var p model.Panier
	err := c.requete(http.MethodGet, "/api/panier", nil, &p)
	return p, err
}

func (c *Client) AjouterAuPanier(produitID int64, quantite int) (model.Panier, error) {
	var p model.Panier
	err := c.requete(http.MethodPost, "/api/panier/lignes", api.AjoutPanier{ProduitID: produitID, Quantite: quantite}, &p)
	return p, err
}

func (c *Client) ModifierQuantite(produitID int64, quantite int) (model.Panier, error) {
	var p model.Panier
	err := c.requete(http.MethodPut, fmt.Sprintf("/api/panier/lignes/%d", produitID), api.Quantite{Quantite: quantite}, &p)
	return p, err
}

func (c *Client) SupprimerDuPanier(produitID int64) (model.Panier, error) {
	var p model.Panier
	err := c.requete(http.MethodDelete, fmt.Sprintf("/api/panier/lignes/%d", produitID), nil, &p)
	return p, err
}

func (c *Client) Payer(carte paiement.Carte) (model.Commande, error) {
	var cmd model.Commande
	err := c.requete(http.MethodPost, "/api/panier/paiement", carte, &cmd)
	return cmd, err
}

// Commandes

func (c *Client) MesCommandes() ([]model.Commande, error) {
	var commandes []model.Commande
	err := c.requete(http.MethodGet, "/api/commandes", nil, &commandes)
	return commandes, err
}

func (c *Client) ToutesCommandes() ([]model.Commande, error) {
	var commandes []model.Commande
	err := c.requete(http.MethodGet, "/api/admin/commandes", nil, &commandes)
	return commandes, err
}

func (c *Client) CreerCommande(utilisateurID int64, lignes []api.AjoutPanier) (model.Commande, error) {
	var cmd model.Commande
	err := c.requete(http.MethodPost, "/api/admin/commandes", api.NouvelleCommande{UtilisateurID: utilisateurID, Lignes: lignes}, &cmd)
	return cmd, err
}

func (c *Client) ChangerStatut(commandeID int64, statut, raison string) (model.Commande, error) {
	var cmd model.Commande
	err := c.requete(http.MethodPut, fmt.Sprintf("/api/admin/commandes/%d/statut", commandeID), api.Statut{Statut: statut, Raison: raison}, &cmd)
	return cmd, err
}

// Utilisateurs (admin)

func (c *Client) Utilisateurs() ([]model.Utilisateur, error) {
	var liste []model.Utilisateur
	err := c.requete(http.MethodGet, "/api/admin/utilisateurs", nil, &liste)
	return liste, err
}

func (c *Client) CreerUtilisateur(u api.UtilisateurAdmin) (model.Utilisateur, error) {
	var cree model.Utilisateur
	err := c.requete(http.MethodPost, "/api/admin/utilisateurs", u, &cree)
	return cree, err
}

func (c *Client) ModifierUtilisateur(id int64, u api.UtilisateurAdmin) error {
	return c.requete(http.MethodPut, fmt.Sprintf("/api/admin/utilisateurs/%d", id), u, nil)
}

func (c *Client) SupprimerUtilisateur(id int64) error {
	return c.requete(http.MethodDelete, fmt.Sprintf("/api/admin/utilisateurs/%d", id), nil, nil)
}

func (c *Client) ConfirmerUtilisateur(id int64) error {
	return c.requete(http.MethodPost, fmt.Sprintf("/api/admin/utilisateurs/%d/confirmation", id), nil, nil)
}
