// Package store : requêtes SQL avec database/sql ; lib/pq est seulement le driver.
package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	_ "github.com/lib/pq" // driver PostgreSQL pour database/sql

	"naturaessence-cli/internal/model"
)

var (
	ErrIntrouvable  = errors.New("ressource introuvable")
	ErrEmailPris    = errors.New("cet email est déjà utilisé")
	ErrPanierVide   = errors.New("le panier est vide")
	ErrCodeInvalide = errors.New("code invalide ou expiré")
	ErrQuantite     = fmt.Errorf("la quantité d'un produit doit être comprise entre 1 et %d", model.QuantiteMax)
	ErrNonConfirme  = errors.New("compte non confirmé")
	ErrIdentifiants = errors.New("email ou mot de passe incorrect")
)

type Store struct {
	db *sql.DB
}

// sql.Open ne se connecte pas encore : Ping vérifie tout de suite que la base répond.
func Ouvrir(ctx context.Context, dsn string) (*Store, error) {
	db, err := sql.Open("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("ouverture de la base : %w", err)
	}
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("connexion à la base : %w", err)
	}
	return &Store{db: db}, nil
}

func (s *Store) Fermer() error {
	return s.db.Close()
}

// Accepte *sql.Row (une ligne) ou *sql.Rows (plusieurs lignes) : la même
// fonction de lecture sert pour les deux.
type scanneur interface {
	Scan(dest ...any) error
}

// Renvoie siAucune quand l'UPDATE ou le DELETE n'a modifié aucune ligne.
func verifierModification(res sql.Result, siAucune error) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("lignes modifiées : %w", err)
	}
	if n == 0 {
		return siAucune
	}
	return nil
}

// Tables créées par l'application au démarrage, pas par Docker.
const schema = `
CREATE TABLE IF NOT EXISTS utilisateurs (
	id                SERIAL PRIMARY KEY,
	email             TEXT NOT NULL UNIQUE,
	mot_de_passe      TEXT NOT NULL,
	role              TEXT NOT NULL DEFAULT 'client',
	confirme          BOOLEAN NOT NULL DEFAULT FALSE,
	code_confirmation TEXT NOT NULL DEFAULT '',
	code_reinit       TEXT NOT NULL DEFAULT '',
	cree_le           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Expiration et nombre d'essais des codes. ALTER et non CREATE : les bases déjà créées
-- reçoivent aussi ces colonnes. Un code créé avant cet ajout est considéré comme expiré.
ALTER TABLE utilisateurs ADD COLUMN IF NOT EXISTS code_confirmation_expire TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE utilisateurs ADD COLUMN IF NOT EXISTS essais_confirmation INTEGER NOT NULL DEFAULT 0;
ALTER TABLE utilisateurs ADD COLUMN IF NOT EXISTS code_reinit_expire TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE utilisateurs ADD COLUMN IF NOT EXISTS essais_reinit INTEGER NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS sessions (
	jeton          TEXT PRIMARY KEY,
	utilisateur_id INTEGER NOT NULL REFERENCES utilisateurs(id) ON DELETE CASCADE,
	cree_le        TIMESTAMPTZ NOT NULL DEFAULT NOW(),
	expire_le      TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS produits (
	id          SERIAL PRIMARY KEY,
	ref         TEXT NOT NULL UNIQUE,
	nom         TEXT NOT NULL,
	description TEXT NOT NULL DEFAULT '',
	categorie   TEXT NOT NULL DEFAULT '',
	prix_ht     BIGINT NOT NULL CHECK (prix_ht >= 0)
);

CREATE TABLE IF NOT EXISTS paniers (
	id             SERIAL PRIMARY KEY,
	ref            TEXT NOT NULL UNIQUE,
	utilisateur_id INTEGER NOT NULL UNIQUE REFERENCES utilisateurs(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS panier_lignes (
	panier_id  INTEGER NOT NULL REFERENCES paniers(id) ON DELETE CASCADE,
	produit_id INTEGER NOT NULL REFERENCES produits(id) ON DELETE CASCADE,
	quantite   INTEGER NOT NULL CHECK (quantite > 0),
	PRIMARY KEY (panier_id, produit_id)
);

CREATE TABLE IF NOT EXISTS commandes (
	id                SERIAL PRIMARY KEY,
	ref               TEXT NOT NULL UNIQUE,
	utilisateur_id    INTEGER NOT NULL REFERENCES utilisateurs(id) ON DELETE CASCADE,
	statut            TEXT NOT NULL,
	raison_annulation TEXT NOT NULL DEFAULT '',
	date              TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS commande_lignes (
	commande_id INTEGER NOT NULL REFERENCES commandes(id) ON DELETE CASCADE,
	produit_id  INTEGER NOT NULL REFERENCES produits(id),
	quantite    INTEGER NOT NULL CHECK (quantite > 0),
	prix_ht     BIGINT NOT NULL,
	PRIMARY KEY (commande_id, produit_id)
);

-- Seuls les 4 derniers chiffres de la carte sont conservés, jamais le CVC.
CREATE TABLE IF NOT EXISTS paiements (
	id          SERIAL PRIMARY KEY,
	commande_id INTEGER NOT NULL REFERENCES commandes(id) ON DELETE CASCADE,
	carte_fin   TEXT NOT NULL,
	montant     BIGINT NOT NULL,
	date        TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- Identifiant du paiement Stripe, vide si le paiement est simulé.
ALTER TABLE paiements ADD COLUMN IF NOT EXISTS stripe_id TEXT NOT NULL DEFAULT '';
`

func (s *Store) Migrer(ctx context.Context) error {
	if _, err := s.db.ExecContext(ctx, schema); err != nil {
		return fmt.Errorf("migration : %w", err)
	}
	return nil
}
