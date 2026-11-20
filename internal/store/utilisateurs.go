package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/lib/pq"

	"naturaessence-cli/internal/auth"
	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/ref"
)

const DureeSession = 24 * time.Hour

// Un code à 6 chiffres se devine en 1 000 000 d'essais au plus. Deux limites l'empêchent :
// un code ne vaut que DureeCode et EssaisCode essais, et un nouveau code n'est créé
// qu'une fois l'ancien expiré (en redemander un ne donne donc pas de nouveaux essais).
const (
	DureeCode  = 15 * time.Minute
	EssaisCode = 5
)

// 23505 : code d'erreur PostgreSQL quand une valeur UNIQUE existe déjà (ici l'email).
func estDoublon(err error) bool {
	var pqErr *pq.Error
	return errors.As(err, &pqErr) && pqErr.Code == "23505"
}

func normaliserEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

const colonnesUtilisateur = `id, email, role, confirme, cree_le`

func scannerUtilisateur(row scanneur) (model.Utilisateur, error) {
	var u model.Utilisateur
	err := row.Scan(&u.ID, &u.Email, &u.Role, &u.Confirme, &u.CreeLe)
	if errors.Is(err, sql.ErrNoRows) {
		return u, ErrIntrouvable
	}
	return u, err
}

// Retourne aussi le code de confirmation à envoyer par email (vide si confirme).
func (s *Store) CreerUtilisateur(ctx context.Context, email, motDePasse, role string, confirme bool) (model.Utilisateur, string, error) {
	hash, err := auth.HacherMotDePasse(motDePasse)
	if err != nil {
		return model.Utilisateur{}, "", err
	}
	code := ""
	if !confirme {
		code, err = ref.Code()
		if err != nil {
			return model.Utilisateur{}, "", err
		}
	}
	row := s.db.QueryRowContext(ctx,
		`INSERT INTO utilisateurs (email, mot_de_passe, role, confirme, code_confirmation, code_confirmation_expire)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING `+colonnesUtilisateur,
		normaliserEmail(email), hash, role, confirme, code, time.Now().Add(DureeCode))
	u, err := scannerUtilisateur(row)
	if estDoublon(err) {
		return u, "", ErrEmailPris
	}
	if err != nil {
		return u, "", fmt.Errorf("création utilisateur : %w", err)
	}
	return u, code, nil
}

// L'essai est compté avant la vérification : même avec des requêtes envoyées en même temps,
// un code ne peut pas être essayé plus de EssaisCode fois.
func (s *Store) ConfirmerCompte(ctx context.Context, email, code string) error {
	email = normaliserEmail(email)
	if _, err := s.db.ExecContext(ctx,
		`UPDATE utilisateurs SET essais_confirmation = essais_confirmation + 1
		 WHERE email = $1 AND code_confirmation <> '' AND essais_confirmation <= $2`,
		email, EssaisCode); err != nil {
		return fmt.Errorf("essai de confirmation : %w", err)
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE utilisateurs SET confirme = TRUE, code_confirmation = ''
		 WHERE email = $1 AND code_confirmation = $2 AND code_confirmation <> ''
		   AND code_confirmation_expire > NOW() AND essais_confirmation <= $3`,
		email, strings.TrimSpace(code), EssaisCode)
	if err != nil {
		return fmt.Errorf("confirmation : %w", err)
	}
	return verifierModification(res, ErrCodeInvalide)
}

// Appelée quand un compte non confirmé se connecte avec le bon mot de passe.
// Renvoie un nouveau code si l'ancien a expiré, ou "" s'il est encore valable (rien à renvoyer).
func (s *Store) RenouvelerCodeConfirmation(ctx context.Context, email string) (string, error) {
	code, err := ref.Code()
	if err != nil {
		return "", err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE utilisateurs SET code_confirmation = $1, code_confirmation_expire = $2, essais_confirmation = 0
		 WHERE email = $3 AND confirme = FALSE AND code_confirmation_expire <= NOW()`,
		code, time.Now().Add(DureeCode), normaliserEmail(email))
	if err != nil {
		return "", fmt.Errorf("nouveau code de confirmation : %w", err)
	}
	return codeSiModifie(res, code)
}

// Renvoie le code seulement si la requête l'a vraiment enregistré.
func codeSiModifie(res sql.Result, code string) (string, error) {
	n, err := res.RowsAffected()
	if err != nil {
		return "", fmt.Errorf("lignes modifiées : %w", err)
	}
	if n == 0 {
		return "", nil
	}
	return code, nil
}

func (s *Store) Connecter(ctx context.Context, email, motDePasse string) (string, model.Utilisateur, error) {
	var u model.Utilisateur
	var hash string
	err := s.db.QueryRowContext(ctx,
		`SELECT `+colonnesUtilisateur+`, mot_de_passe FROM utilisateurs WHERE email = $1`,
		normaliserEmail(email)).Scan(&u.ID, &u.Email, &u.Role, &u.Confirme, &u.CreeLe, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", u, ErrIdentifiants
	}
	if err != nil {
		return "", u, fmt.Errorf("connexion : %w", err)
	}
	ok, err := auth.VerifierMotDePasse(motDePasse, hash)
	if err != nil {
		return "", u, fmt.Errorf("vérification du mot de passe : %w", err)
	}
	if !ok {
		return "", u, ErrIdentifiants
	}
	if !u.Confirme {
		return "", u, ErrNonConfirme
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE expire_le <= NOW()`); err != nil {
		return "", u, fmt.Errorf("nettoyage des sessions : %w", err)
	}
	jeton := auth.NouveauJeton()
	expiration := time.Now().Add(DureeSession)
	if _, err := s.db.ExecContext(ctx, `INSERT INTO sessions (jeton, utilisateur_id, expire_le) VALUES ($1, $2, $3)`,
		jeton, u.ID, expiration); err != nil {
		return "", u, fmt.Errorf("création session : %w", err)
	}
	return jeton, u, nil
}

func (s *Store) UtilisateurParJeton(ctx context.Context, jeton string) (model.Utilisateur, error) {
	row := s.db.QueryRowContext(ctx,
		`SELECT u.id, u.email, u.role, u.confirme, u.cree_le
		 FROM sessions s JOIN utilisateurs u ON u.id = s.utilisateur_id
		 WHERE s.jeton = $1 AND s.expire_le > NOW()`, jeton)
	return scannerUtilisateur(row)
}

func (s *Store) Deconnecter(ctx context.Context, jeton string) error {
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE jeton = $1`, jeton); err != nil {
		return fmt.Errorf("déconnexion : %w", err)
	}
	return nil
}

// Renvoie le code à envoyer, ou "" s'il n'y a rien à envoyer : email inconnu,
// ou code précédent encore valable (un seul code par période de DureeCode).
func (s *Store) DemanderReinitialisation(ctx context.Context, email string) (string, error) {
	code, err := ref.Code()
	if err != nil {
		return "", err
	}
	res, err := s.db.ExecContext(ctx,
		`UPDATE utilisateurs SET code_reinit = $1, code_reinit_expire = $2, essais_reinit = 0
		 WHERE email = $3 AND (code_reinit = '' OR code_reinit_expire <= NOW())`,
		code, time.Now().Add(DureeCode), normaliserEmail(email))
	if err != nil {
		return "", fmt.Errorf("demande de réinitialisation : %w", err)
	}
	return codeSiModifie(res, code)
}

// Comme pour la confirmation, l'essai est compté avant la vérification.
func (s *Store) Reinitialiser(ctx context.Context, email, code, nouveau string) error {
	email = normaliserEmail(email)
	if _, err := s.db.ExecContext(ctx,
		`UPDATE utilisateurs SET essais_reinit = essais_reinit + 1
		 WHERE email = $1 AND code_reinit <> '' AND essais_reinit <= $2`,
		email, EssaisCode); err != nil {
		return fmt.Errorf("essai de réinitialisation : %w", err)
	}
	// Le code est vérifié et effacé avant le hachage du mot de passe, qui est un calcul long :
	// un mauvais code ne fait pas travailler le serveur.
	var id int64
	err := s.db.QueryRowContext(ctx,
		`UPDATE utilisateurs SET code_reinit = ''
		 WHERE email = $1 AND code_reinit = $2 AND code_reinit <> ''
		   AND code_reinit_expire > NOW() AND essais_reinit <= $3
		 RETURNING id`,
		email, strings.TrimSpace(code), EssaisCode).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCodeInvalide
	}
	if err != nil {
		return fmt.Errorf("réinitialisation : %w", err)
	}
	hash, err := auth.HacherMotDePasse(nouveau)
	if err != nil {
		return err
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE utilisateurs SET mot_de_passe = $1 WHERE id = $2`, hash, id); err != nil {
		return fmt.Errorf("nouveau mot de passe : %w", err)
	}
	if _, err := s.db.ExecContext(ctx, `DELETE FROM sessions WHERE utilisateur_id = $1`, id); err != nil {
		return fmt.Errorf("fermeture des sessions : %w", err)
	}
	return nil
}

func (s *Store) ListerUtilisateurs(ctx context.Context) ([]model.Utilisateur, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+colonnesUtilisateur+` FROM utilisateurs ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("liste utilisateurs : %w", err)
	}
	defer rows.Close()

	liste := make([]model.Utilisateur, 0)
	for rows.Next() {
		u, err := scannerUtilisateur(rows)
		if err != nil {
			return nil, err
		}
		liste = append(liste, u)
	}
	return liste, rows.Err()
}

// Mot de passe vide : ancien mot de passe conservé.
func (s *Store) ModifierUtilisateur(ctx context.Context, id int64, email, role, motDePasse string) error {
	var res sql.Result
	var err error
	if motDePasse != "" {
		var hash string
		hash, err = auth.HacherMotDePasse(motDePasse)
		if err != nil {
			return err
		}
		res, err = s.db.ExecContext(ctx, `UPDATE utilisateurs SET email = $1, role = $2, mot_de_passe = $3 WHERE id = $4`,
			normaliserEmail(email), role, hash, id)
	} else {
		res, err = s.db.ExecContext(ctx, `UPDATE utilisateurs SET email = $1, role = $2 WHERE id = $3`,
			normaliserEmail(email), role, id)
	}
	if estDoublon(err) {
		return ErrEmailPris
	}
	if err != nil {
		return fmt.Errorf("modification utilisateur : %w", err)
	}
	return verifierModification(res, ErrIntrouvable)
}

func (s *Store) ConfirmerParAdmin(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `UPDATE utilisateurs SET confirme = TRUE, code_confirmation = '' WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("confirmation admin : %w", err)
	}
	return verifierModification(res, ErrIntrouvable)
}

// ON DELETE CASCADE : sessions, panier et commandes supprimés avec le compte.
func (s *Store) SupprimerUtilisateur(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM utilisateurs WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("suppression utilisateur : %w", err)
	}
	return verifierModification(res, ErrIntrouvable)
}
