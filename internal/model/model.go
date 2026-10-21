// Package model contient les types métier partagés entre le serveur
// et les clients (CLI et SSH). Ils sont sérialisés en JSON.
package model

import (
	"fmt"
	"time"
)

// TauxTVA est le taux de TVA appliqué à tous les produits, en pourcentage.
const TauxTVA = 20

// Les prix sont stockés en centimes (int64) pour éviter les erreurs
// d'arrondi des float64 : 1999 = 19,99 €.

// TTC calcule le prix TTC (en centimes) à partir d'un prix HT.
// Le calcul se fait uniquement en entiers : on ajoute 50 avant de diviser
// par 100 pour arrondir la TVA au centime le plus proche.
func TTC(prixHT int64) int64 {
	tva := (prixHT*TauxTVA + 50) / 100
	return prixHT + tva
}

// FormatPrix affiche un prix en centimes au format "19,99 €".
func FormatPrix(centimes int64) string {
	return fmt.Sprintf("%d,%02d €", centimes/100, centimes%100)
}

// Rôles possibles d'un utilisateur.
const (
	RoleClient = "client"
	RoleAdmin  = "admin"
)

// Utilisateur représente un compte de la plateforme.
type Utilisateur struct {
	ID       int64     `json:"id"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	Confirme bool      `json:"confirme"`
	CreeLe   time.Time `json:"cree_le"`
}

// Produit représente un article du catalogue.
type Produit struct {
	ID          int64  `json:"id"`
	Ref         string `json:"ref"` // identifiant métier : PDT-7D2K8N
	Nom         string `json:"nom"`
	Description string `json:"description"`
	Categorie   string `json:"categorie"`
	PrixHT      int64  `json:"prix_ht"`
}

// PrixTTC retourne le prix TTC du produit en centimes.
func (p Produit) PrixTTC() int64 {
	return TTC(p.PrixHT)
}

// LignePanier est un produit et sa quantité dans un panier ou une commande.
type LignePanier struct {
	Produit  Produit `json:"produit"`
	Quantite int     `json:"quantite"`
}

// TotalTTC retourne le total TTC de la ligne en centimes.
func (l LignePanier) TotalTTC() int64 {
	return l.Produit.PrixTTC() * int64(l.Quantite)
}

// Panier est toujours rattaché à un utilisateur.
type Panier struct {
	ID     int64         `json:"id"`
	Ref    string        `json:"ref"` // identifiant métier : BSK-1KH8E7
	Lignes []LignePanier `json:"lignes"`
}

// TotalTTC retourne le total TTC du panier (livraison toujours gratuite).
func (p Panier) TotalTTC() int64 {
	var total int64
	for _, l := range p.Lignes {
		total += l.TotalTTC()
	}
	return total
}

// Statuts possibles d'une commande.
const (
	StatutEnAttente   = "en_attente"
	StatutPaye        = "paye"
	StatutEnLivraison = "en_livraison"
	StatutLivre       = "livre"
	StatutAnnule      = "annule"
)

// Statuts liste tous les statuts dans l'ordre du cycle de vie.
var Statuts = []string{StatutEnAttente, StatutPaye, StatutEnLivraison, StatutLivre, StatutAnnule}

// LibelleStatut traduit un statut technique en texte lisible.
func LibelleStatut(statut string) string {
	switch statut {
	case StatutEnAttente:
		return "En attente"
	case StatutPaye:
		return "Payé"
	case StatutEnLivraison:
		return "En cours de livraison"
	case StatutLivre:
		return "Livré"
	case StatutAnnule:
		return "Annulé"
	default:
		return statut
	}
}

// StatutValide indique si le statut fait partie des statuts connus.
func StatutValide(statut string) bool {
	for _, s := range Statuts {
		if s == statut {
			return true
		}
	}
	return false
}

// Commande regroupe les produits commandés, sa date et son statut.
type Commande struct {
	ID            int64         `json:"id"`
	Ref           string        `json:"ref"` // identifiant métier : CMD-1F2S8B
	UtilisateurID int64         `json:"utilisateur_id"`
	Email         string        `json:"email"`
	Statut        string        `json:"statut"`
	RaisonAnnul   string        `json:"raison_annulation,omitempty"`
	Date          time.Time     `json:"date"`
	Lignes        []LignePanier `json:"lignes"`
}

// TotalTTC retourne le total TTC de la commande.
func (c Commande) TotalTTC() int64 {
	var total int64
	for _, l := range c.Lignes {
		total += l.TotalTTC()
	}
	return total
}

// FiltreProduit décrit une recherche de produits.
// Un champ vide (ou à 0 pour les prix) signifie "pas de filtre".
// Les prix sont en centimes.
type FiltreProduit struct {
	Nom         string `json:"nom"`
	Description string `json:"description"`
	Categorie   string `json:"categorie"`
	PrixMin     int64  `json:"prix_min"`
	PrixMax     int64  `json:"prix_max"`
	TTCMin      int64  `json:"ttc_min"`
	TTCMax      int64  `json:"ttc_max"`
}
