package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/ref"
)

// Accepte la base (*sql.DB) ou une transaction (*sql.Tx) : idPanier et
// lignesPanier sont ainsi réutilisées dans PayerPanier.
type requeteur interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Panier créé à la première utilisation.
func idPanier(ctx context.Context, q requeteur, utilisateurID int64) (int64, string, error) {
	var id int64
	var r string
	err := q.QueryRowContext(ctx, `SELECT id, ref FROM paniers WHERE utilisateur_id = $1`, utilisateurID).Scan(&id, &r)
	if err == nil {
		return id, r, nil
	}
	if !errors.Is(err, sql.ErrNoRows) {
		return 0, "", fmt.Errorf("lecture panier : %w", err)
	}
	r, err = ref.Nouvelle(ref.PrefixePanier)
	if err != nil {
		return 0, "", err
	}
	err = q.QueryRowContext(ctx, `INSERT INTO paniers (ref, utilisateur_id) VALUES ($1, $2) RETURNING id`,
		r, utilisateurID).Scan(&id)
	if err != nil {
		return 0, "", fmt.Errorf("création panier : %w", err)
	}
	return id, r, nil
}

func lignesPanier(ctx context.Context, q requeteur, panierID int64) ([]model.LignePanier, error) {
	rows, err := q.QueryContext(ctx,
		`SELECT p.id, p.ref, p.nom, p.description, p.categorie, p.prix_ht, l.quantite
		 FROM panier_lignes l JOIN produits p ON p.id = l.produit_id
		 WHERE l.panier_id = $1 ORDER BY p.nom`, panierID)
	if err != nil {
		return nil, fmt.Errorf("lignes panier : %w", err)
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

func (s *Store) Panier(ctx context.Context, utilisateurID int64) (model.Panier, error) {
	id, r, err := idPanier(ctx, s.db, utilisateurID)
	if err != nil {
		return model.Panier{}, err
	}
	lignes, err := lignesPanier(ctx, s.db, id)
	if err != nil {
		return model.Panier{}, err
	}
	return model.Panier{ID: id, Ref: r, Lignes: lignes}, nil
}

func (s *Store) AjouterAuPanier(ctx context.Context, utilisateurID, produitID int64, quantite int) error {
	if quantite < 1 || quantite > model.QuantiteMax {
		return ErrQuantite
	}
	if _, err := s.ProduitParID(ctx, produitID); err != nil {
		return err
	}
	id, _, err := idPanier(ctx, s.db, utilisateurID)
	if err != nil {
		return err
	}
	// Produit déjà au panier : les quantités s'additionnent, sauf si le total dépasse le maximum.
	res, err := s.db.ExecContext(ctx,
		`INSERT INTO panier_lignes (panier_id, produit_id, quantite) VALUES ($1, $2, $3)
		 ON CONFLICT (panier_id, produit_id) DO UPDATE SET quantite = panier_lignes.quantite + EXCLUDED.quantite
		 WHERE panier_lignes.quantite + EXCLUDED.quantite <= $4`,
		id, produitID, quantite, model.QuantiteMax)
	if err != nil {
		return fmt.Errorf("ajout au panier : %w", err)
	}
	// Aucune ligne modifiée : le total aurait dépassé le maximum.
	return verifierModification(res, ErrQuantite)
}

// Quantité 0 : produit retiré du panier.
func (s *Store) ModifierQuantite(ctx context.Context, utilisateurID, produitID int64, quantite int) error {
	if quantite > model.QuantiteMax {
		return ErrQuantite
	}
	id, _, err := idPanier(ctx, s.db, utilisateurID)
	if err != nil {
		return err
	}
	var res sql.Result
	if quantite <= 0 {
		res, err = s.db.ExecContext(ctx, `DELETE FROM panier_lignes WHERE panier_id = $1 AND produit_id = $2`, id, produitID)
	} else {
		res, err = s.db.ExecContext(ctx, `UPDATE panier_lignes SET quantite = $1 WHERE panier_id = $2 AND produit_id = $3`,
			quantite, id, produitID)
	}
	if err != nil {
		return fmt.Errorf("modification panier : %w", err)
	}
	return verifierModification(res, ErrIntrouvable)
}
