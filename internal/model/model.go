// Package model : types métier échangés en JSON entre le serveur et les CLI.
package model

import (
	"fmt"
	"time"
)

// TVA en pourcentage, identique pour tout le catalogue.
const TauxTVA = 20

// Quantité maximale d'un même produit dans un panier ou une commande.
// Vérifiée par le serveur : la limite des formulaires seule peut être contournée.
const QuantiteMax = 999

// Ajouter 50 avant de diviser par 100 arrondit la TVA au centime le plus proche.
func TTC(prixHT int64) int64 {
	tva := (prixHT*TauxTVA + 50) / 100
	return prixHT + tva
}

func FormatPrix(centimes int64) string {
	return fmt.Sprintf("%d,%02d €", centimes/100, centimes%100)
}

const (
	RoleClient = "client"
	RoleAdmin  = "admin"
)

type Utilisateur struct {
	ID       int64     `json:"id"`
	Email    string    `json:"email"`
	Role     string    `json:"role"`
	Confirme bool      `json:"confirme"`
	CreeLe   time.Time `json:"cree_le"`
}

type Produit struct {
	ID          int64  `json:"id"`
	Ref         string `json:"ref"`
	Nom         string `json:"nom"`
	Description string `json:"description"`
	Categorie   string `json:"categorie"`
	PrixHT      int64  `json:"prix_ht"` // centimes (pas de float64) : 1999 = 19,99 €
}

func (p Produit) PrixTTC() int64 {
	return TTC(p.PrixHT)
}

type LignePanier struct {
	Produit  Produit `json:"produit"`
	Quantite int     `json:"quantite"`
}

func (l LignePanier) TotalTTC() int64 {
	return l.Produit.PrixTTC() * int64(l.Quantite)
}

type Panier struct {
	ID     int64         `json:"id"`
	Ref    string        `json:"ref"`
	Lignes []LignePanier `json:"lignes"`
}

func (p Panier) TotalTTC() int64 {
	return totalTTC(p.Lignes)
}

func totalTTC(lignes []LignePanier) int64 {
	var total int64
	for _, l := range lignes {
		total += l.TotalTTC()
	}
	return total
}

const (
	StatutEnAttente   = "en_attente"
	StatutPaye        = "paye"
	StatutEnLivraison = "en_livraison"
	StatutLivre       = "livre"
	StatutAnnule      = "annule"
)

var Statuts = []string{StatutEnAttente, StatutPaye, StatutEnLivraison, StatutLivre, StatutAnnule}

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

func StatutValide(statut string) bool {
	for _, s := range Statuts {
		if s == statut {
			return true
		}
	}
	return false
}

type Commande struct {
	ID            int64         `json:"id"`
	Ref           string        `json:"ref"`
	UtilisateurID int64         `json:"utilisateur_id"`
	Email         string        `json:"email"`
	Statut        string        `json:"statut"`
	RaisonAnnul   string        `json:"raison_annulation,omitempty"`
	Date          time.Time     `json:"date"`
	Lignes        []LignePanier `json:"lignes"`
}

func (c Commande) TotalTTC() int64 {
	return totalTTC(c.Lignes)
}

// Champ vide ou prix à 0 : critère ignoré. Prix en centimes.
type FiltreProduit struct {
	Nom         string `json:"nom"`
	Description string `json:"description"`
	Categorie   string `json:"categorie"`
	PrixMin     int64  `json:"prix_min"`
	PrixMax     int64  `json:"prix_max"`
	TTCMin      int64  `json:"ttc_min"`
	TTCMax      int64  `json:"ttc_max"`
}
