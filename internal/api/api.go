// Package api contient les corps JSON des requêtes et réponses, partagés par les CLI et le serveur.
package api

import "naturaessence-cli/internal/model"

type Identifiants struct {
	Email      string `json:"email"`
	MotDePasse string `json:"mot_de_passe"`
}

type Confirmation struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

type DemandeReinit struct {
	Email string `json:"email"`
}

type Reinit struct {
	Email   string `json:"email"`
	Code    string `json:"code"`
	Nouveau string `json:"nouveau"`
}

// Le jeton est ensuite envoyé dans l'en-tête "Authorization: Bearer <jeton>".
type Session struct {
	Jeton       string            `json:"jeton"`
	Utilisateur model.Utilisateur `json:"utilisateur"`
}

type Message struct {
	Message string `json:"message"`
}

// Sert aussi pour les lignes d'une commande créée par un admin.
type AjoutPanier struct {
	ProduitID int64 `json:"produit_id"`
	Quantite  int   `json:"quantite"`
}

type Quantite struct {
	Quantite int `json:"quantite"` // 0 retire le produit du panier
}

type UtilisateurAdmin struct {
	Email      string `json:"email"`
	MotDePasse string `json:"mot_de_passe"` // vide : mot de passe inchangé
	Role       string `json:"role"`
}

// Commande créée par un admin pour un client.
type NouvelleCommande struct {
	UtilisateurID int64         `json:"utilisateur_id"`
	Lignes        []AjoutPanier `json:"lignes"`
}

type Statut struct {
	Statut string `json:"statut"`
	Raison string `json:"raison"` // obligatoire pour une annulation
}

// Corps renvoyé par le serveur pour toute réponse en erreur (code HTTP 400 ou plus).
type ReponseErreur struct {
	Erreur string `json:"erreur"`
}
