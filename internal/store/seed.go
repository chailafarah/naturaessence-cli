package store

import (
	"context"
	"fmt"

	"naturaessence-cli/internal/model"
)

var produitsDemo = []model.Produit{
	{Nom: "Huile essentielle Lavande vraie", Description: "Apaisante, idéale pour le sommeil. Flacon 10 ml.", Categorie: "Huiles essentielles", PrixHT: 545},
	{Nom: "Huile essentielle Tea tree", Description: "Purifiante, pour les imperfections. Flacon 10 ml.", Categorie: "Huiles essentielles", PrixHT: 412},
	{Nom: "Huile essentielle Menthe poivrée", Description: "Fraîcheur et digestion. Flacon 10 ml.", Categorie: "Huiles essentielles", PrixHT: 475},
	{Nom: "Huile végétale Jojoba", Description: "Nourrit peau et cheveux. Flacon 100 ml.", Categorie: "Huiles végétales", PrixHT: 1083},
	{Nom: "Huile végétale Argan bio", Description: "Anti-âge et réparatrice. Flacon 50 ml.", Categorie: "Huiles végétales", PrixHT: 958},
	{Nom: "Hydrolat de Rose de Damas", Description: "Tonique doux pour le visage. 200 ml.", Categorie: "Hydrolats", PrixHT: 625},
	{Nom: "Hydrolat de Fleur d'oranger", Description: "Apaisant pour peaux sensibles. 200 ml.", Categorie: "Hydrolats", PrixHT: 541},
	{Nom: "Beurre de Karité brut", Description: "Hydratation intense. Pot 100 g.", Categorie: "Beurres", PrixHT: 475},
	{Nom: "Flacon pipette verre ambré", Description: "Contenant 30 ml avec pipette.", Categorie: "Contenants", PrixHT: 208},
	{Nom: "Pot cosmétique 50 ml", Description: "Pot en verre avec couvercle.", Categorie: "Contenants", PrixHT: 166},
}

// Ne crée rien si l'admin et les produits existent déjà : pas de doublons au redémarrage.
func (s *Store) Initialiser(ctx context.Context, emailAdmin, motDePasseAdmin string) error {
	var nb int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM utilisateurs WHERE role = $1`, model.RoleAdmin).Scan(&nb); err != nil {
		return fmt.Errorf("lecture admins : %w", err)
	}
	if nb == 0 {
		if _, _, err := s.CreerUtilisateur(ctx, emailAdmin, motDePasseAdmin, model.RoleAdmin, true); err != nil {
			return fmt.Errorf("création admin : %w", err)
		}
	}

	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM produits`).Scan(&nb); err != nil {
		return fmt.Errorf("lecture produits : %w", err)
	}
	if nb == 0 {
		for _, p := range produitsDemo {
			if _, err := s.CreerProduit(ctx, p); err != nil {
				return fmt.Errorf("produit de démo %q : %w", p.Nom, err)
			}
		}
	}
	return nil
}
