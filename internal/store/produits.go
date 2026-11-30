package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/ref"
)

// Même calcul que model.TTC, pour filtrer sur le prix TTC en SQL.
const exprTTC = `(prix_ht + (prix_ht * 20 + 50) / 100)`

const colonnesProduit = `id, ref, nom, description, categorie, prix_ht`

func scannerProduit(row scanneur) (model.Produit, error) {
	var p model.Produit
	err := row.Scan(&p.ID, &p.Ref, &p.Nom, &p.Description, &p.Categorie, &p.PrixHT)
	if errors.Is(err, sql.ErrNoRows) {
		return p, ErrIntrouvable
	}
	return p, err
}

func (s *Store) CreerProduit(ctx context.Context, p model.Produit) (model.Produit, error) {
	r, err := ref.Nouvelle(ref.PrefixeProduit)
	if err != nil {
		return p, err
	}
	row := s.db.QueryRowContext(ctx,
		`INSERT INTO produits (ref, nom, description, categorie, prix_ht)
		 VALUES ($1, $2, $3, $4, $5) RETURNING `+colonnesProduit,
		r, p.Nom, p.Description, p.Categorie, p.PrixHT)
	cree, err := scannerProduit(row)
	if err != nil {
		return cree, fmt.Errorf("création produit : %w", err)
	}
	return cree, nil
}

func (s *Store) ProduitParID(ctx context.Context, id int64) (model.Produit, error) {
	row := s.db.QueryRowContext(ctx, `SELECT `+colonnesProduit+` FROM produits WHERE id = $1`, id)
	return scannerProduit(row)
}

// Filtres combinés en AND ; valeurs passées en paramètres ($1, $2...) contre l'injection SQL.
func (s *Store) ChercherProduits(ctx context.Context, f model.FiltreProduit) ([]model.Produit, error) {
	var conditions []string
	var args []any

	// Remplace le ? de la condition par $1, $2... dans l'ordre des valeurs.
	ajouter := func(condition string, valeur any) {
		args = append(args, valeur)
		conditions = append(conditions, strings.ReplaceAll(condition, "?", "$"+strconv.Itoa(len(args))))
	}

	if f.Nom != "" {
		ajouter("nom ILIKE ?", "%"+f.Nom+"%")
	}
	if f.Description != "" {
		ajouter("description ILIKE ?", "%"+f.Description+"%")
	}
	if f.Categorie != "" {
		ajouter("categorie = ?", f.Categorie)
	}
	if f.PrixMin > 0 {
		ajouter("prix_ht >= ?", f.PrixMin)
	}
	if f.PrixMax > 0 {
		ajouter("prix_ht <= ?", f.PrixMax)
	}
	if f.TTCMin > 0 {
		ajouter(exprTTC+" >= ?", f.TTCMin)
	}
	if f.TTCMax > 0 {
		ajouter(exprTTC+" <= ?", f.TTCMax)
	}

	requete := `SELECT ` + colonnesProduit + ` FROM produits`
	if len(conditions) > 0 {
		requete += " WHERE " + strings.Join(conditions, " AND ")
	}
	requete += " ORDER BY categorie, nom"

	rows, err := s.db.QueryContext(ctx, requete, args...)
	if err != nil {
		return nil, fmt.Errorf("recherche produits : %w", err)
	}
	defer rows.Close()

	produits := make([]model.Produit, 0)
	for rows.Next() {
		p, err := scannerProduit(rows)
		if err != nil {
			return nil, err
		}
		produits = append(produits, p)
	}
	return produits, rows.Err()
}

func (s *Store) Categories(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT DISTINCT categorie FROM produits WHERE categorie <> '' ORDER BY categorie`)
	if err != nil {
		return nil, fmt.Errorf("catégories : %w", err)
	}
	defer rows.Close()

	var categories []string
	for rows.Next() {
		var c string
		if err := rows.Scan(&c); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}
