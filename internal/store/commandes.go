package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/ref"
)

func insererCommande(ctx context.Context, tx *sql.Tx, utilisateurID int64, statut string, lignes []model.LignePanier) (int64, error) {
	r, err := ref.Nouvelle(ref.PrefixeCommande)
	if err != nil {
		return 0, err
	}
	var id int64
	err = tx.QueryRowContext(ctx, `INSERT INTO commandes (ref, utilisateur_id, statut) VALUES ($1, $2, $3) RETURNING id`,
		r, utilisateurID, statut).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("création commande : %w", err)
	}
	for _, l := range lignes {
		// Prix figé à la commande : un changement de prix ne la modifie pas.
		_, err := tx.ExecContext(ctx, `INSERT INTO commande_lignes (commande_id, produit_id, quantite, prix_ht) VALUES ($1, $2, $3, $4)`,
			id, l.Produit.ID, l.Quantite, l.Produit.PrixHT)
		if err != nil {
			return 0, fmt.Errorf("ligne de commande : %w", err)
		}
	}
	return id, nil
}

// Débite le montant du panier et renvoie l'identifiant du paiement.
type Debit func(ctx context.Context, refPanier string, montant int64) (string, error)

// Une seule transaction : commande, paiement et vidage du panier, ou rien.
func (s *Store) PayerPanier(ctx context.Context, utilisateurID int64, carteFin string, debiter Debit) (model.Commande, error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Commande{}, fmt.Errorf("début transaction : %w", err)
	}
	defer tx.Rollback() // sans effet si Commit a réussi

	panierID, _, err := idPanier(ctx, tx, utilisateurID)
	if err != nil {
		return model.Commande{}, err
	}
	// FOR UPDATE verrouille le panier et ses lignes jusqu'à la fin de la transaction.
	// Un second paiement ou une modification du panier au même moment attend, puis trouve
	// le panier déjà vidé : pas de commande en double, pas de produit perdu.
	// La référence est lue après le verrou : elle change à chaque paiement.
	var refPanier string
	if err := tx.QueryRowContext(ctx, `SELECT ref FROM paniers WHERE id = $1 FOR UPDATE`, panierID).Scan(&refPanier); err != nil {
		return model.Commande{}, fmt.Errorf("verrou panier : %w", err)
	}
	if _, err := tx.ExecContext(ctx, `SELECT 1 FROM panier_lignes WHERE panier_id = $1 FOR UPDATE`, panierID); err != nil {
		return model.Commande{}, fmt.Errorf("verrou lignes : %w", err)
	}
	lignes, err := lignesPanier(ctx, tx, panierID)
	if err != nil {
		return model.Commande{}, err
	}
	if len(lignes) == 0 {
		return model.Commande{}, ErrPanierVide
	}
	panier := model.Panier{Lignes: lignes}

	commandeID, err := insererCommande(ctx, tx, utilisateurID, model.StatutPaye, lignes)
	if err != nil {
		return model.Commande{}, err
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM panier_lignes WHERE panier_id = $1`, panierID); err != nil {
		return model.Commande{}, fmt.Errorf("vidage panier : %w", err)
	}
	nouvelleRef, err := ref.Nouvelle(ref.PrefixePanier)
	if err != nil {
		return model.Commande{}, err
	}
	if _, err := tx.ExecContext(ctx, `UPDATE paniers SET ref = $1 WHERE id = $2`, nouvelleRef, panierID); err != nil {
		return model.Commande{}, fmt.Errorf("nouveau panier : %w", err)
	}

	// Débit en dernier : une erreur SQL avant ce point n'a rien débité.
	// Le panier reste verrouillé pendant ce temps, son montant ne peut pas changer.
	paiementID, err := debiter(ctx, refPanier, panier.TotalTTC())
	if err != nil {
		return model.Commande{}, err
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO paiements (commande_id, carte_fin, montant, stripe_id) VALUES ($1, $2, $3, $4)`,
		commandeID, carteFin, panier.TotalTTC(), paiementID); err != nil {
		return model.Commande{}, fmt.Errorf("enregistrement paiement : %w", err)
	}

	if err := tx.Commit(); err != nil {
		return model.Commande{}, fmt.Errorf("validation transaction : %w", err)
	}
	return s.CommandeParID(ctx, commandeID)
}

// Commande non payée, donc "en attente". quantites : id produit -> quantité.
func (s *Store) CreerCommandeAdmin(ctx context.Context, utilisateurID int64, quantites map[int64]int) (model.Commande, error) {
	if len(quantites) == 0 {
		return model.Commande{}, ErrPanierVide
	}
	lignes := make([]model.LignePanier, 0)
	for produitID, q := range quantites {
		if q < 1 || q > model.QuantiteMax {
			return model.Commande{}, fmt.Errorf("produit %d : %w", produitID, ErrQuantite)
		}
		p, err := s.ProduitParID(ctx, produitID)
		if err != nil {
			return model.Commande{}, fmt.Errorf("produit %d : %w", produitID, err)
		}
		lignes = append(lignes, model.LignePanier{Produit: p, Quantite: q})
	}

	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return model.Commande{}, fmt.Errorf("début transaction : %w", err)
	}
	defer tx.Rollback()

	var existe bool
	if err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM utilisateurs WHERE id = $1)`, utilisateurID).Scan(&existe); err != nil {
		return model.Commande{}, fmt.Errorf("lecture utilisateur : %w", err)
	}
	if !existe {
		return model.Commande{}, fmt.Errorf("utilisateur %d : %w", utilisateurID, ErrIntrouvable)
	}

	id, err := insererCommande(ctx, tx, utilisateurID, model.StatutEnAttente, lignes)
	if err != nil {
		return model.Commande{}, err
	}
	if err := tx.Commit(); err != nil {
		return model.Commande{}, fmt.Errorf("validation transaction : %w", err)
	}
	return s.CommandeParID(ctx, id)
}

const selectCommande = `SELECT c.id, c.ref, c.utilisateur_id, u.email, c.statut, c.raison_annulation, c.date
	FROM commandes c JOIN utilisateurs u ON u.id = c.utilisateur_id`

func (s *Store) listerCommandes(ctx context.Context, requete string, args ...any) ([]model.Commande, error) {
	rows, err := s.db.QueryContext(ctx, requete, args...)
	if err != nil {
		return nil, fmt.Errorf("liste commandes : %w", err)
	}
	commandes := make([]model.Commande, 0)
	for rows.Next() {
		var c model.Commande
		if err := rows.Scan(&c.ID, &c.Ref, &c.UtilisateurID, &c.Email, &c.Statut, &c.RaisonAnnul, &c.Date); err != nil {
			rows.Close()
			return nil, err
		}
		commandes = append(commandes, c)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for i := range commandes {
		lignes, err := s.lignesCommande(ctx, commandes[i].ID)
		if err != nil {
			return nil, err
		}
		commandes[i].Lignes = lignes
	}
	return commandes, nil
}

func (s *Store) lignesCommande(ctx context.Context, commandeID int64) ([]model.LignePanier, error) {
	rows, err := s.db.QueryContext(ctx,
		`SELECT p.id, p.ref, p.nom, p.description, p.categorie, l.prix_ht, l.quantite
		 FROM commande_lignes l JOIN produits p ON p.id = l.produit_id
		 WHERE l.commande_id = $1 ORDER BY p.nom`, commandeID)
	if err != nil {
		return nil, fmt.Errorf("lignes commande : %w", err)
	}
	defer rows.Close()

	lignes := make([]model.LignePanier, 0)
	for rows.Next() {
		var l model.LignePanier
		p := &l.Produit
		if err := rows.Scan(&p.ID, &p.Ref, &p.Nom, &p.Description, &p.Categorie, &p.PrixHT, &l.Quantite); err != nil {
			return nil, err
		}
		lignes = append(lignes, l)
	}
	return lignes, rows.Err()
}

func (s *Store) CommandesDe(ctx context.Context, utilisateurID int64) ([]model.Commande, error) {
	return s.listerCommandes(ctx, selectCommande+` WHERE c.utilisateur_id = $1 ORDER BY c.date DESC`, utilisateurID)
}

func (s *Store) ToutesCommandes(ctx context.Context) ([]model.Commande, error) {
	return s.listerCommandes(ctx, selectCommande+` ORDER BY c.date DESC`)
}

func (s *Store) CommandeParID(ctx context.Context, id int64) (model.Commande, error) {
	commandes, err := s.listerCommandes(ctx, selectCommande+` WHERE c.id = $1`, id)
	if err != nil {
		return model.Commande{}, err
	}
	if len(commandes) == 0 {
		return model.Commande{}, ErrIntrouvable
	}
	return commandes[0], nil
}

var ErrRaisonManquante = errors.New("une raison est obligatoire pour annuler")

func (s *Store) ChangerStatut(ctx context.Context, id int64, statut, raison string) error {
	if !model.StatutValide(statut) {
		return fmt.Errorf("statut inconnu : %q", statut)
	}
	if statut == model.StatutAnnule && raison == "" {
		return ErrRaisonManquante
	}
	if statut != model.StatutAnnule {
		raison = ""
	}
	res, err := s.db.ExecContext(ctx, `UPDATE commandes SET statut = $1, raison_annulation = $2 WHERE id = $3`, statut, raison, id)
	if err != nil {
		return fmt.Errorf("changement de statut : %w", err)
	}
	return verifierModification(res, ErrIntrouvable)
}
