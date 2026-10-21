// Package auth gère le hachage des mots de passe et les jetons de session.
// Uniquement la bibliothèque standard (crypto/pbkdf2, crypto/rand).
package auth

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
)

const iterations = 100_000

// ErrFormatHash est renvoyée si un hash stocké en base est mal formé.
var ErrFormatHash = errors.New("format de hash invalide")

// HacherMotDePasse retourne "sel:hash" en hexadécimal.
// Le sel aléatoire garantit que deux mots de passe identiques n'ont pas le même hash.
func HacherMotDePasse(motDePasse string) (string, error) {
	sel := make([]byte, 16)
	if _, err := rand.Read(sel); err != nil {
		return "", fmt.Errorf("génération du sel : %w", err)
	}
	hash, err := pbkdf2.Key(sha256.New, motDePasse, sel, iterations, 32)
	if err != nil {
		return "", fmt.Errorf("hachage : %w", err)
	}
	return hex.EncodeToString(sel) + ":" + hex.EncodeToString(hash), nil
}

// VerifierMotDePasse compare un mot de passe avec le hash stocké.
func VerifierMotDePasse(motDePasse, stocke string) (bool, error) {
	selHex, hashHex, ok := strings.Cut(stocke, ":")
	if !ok {
		return false, ErrFormatHash
	}
	sel, err := hex.DecodeString(selHex)
	if err != nil {
		return false, ErrFormatHash
	}
	attendu, err := hex.DecodeString(hashHex)
	if err != nil {
		return false, ErrFormatHash
	}
	calcule, err := pbkdf2.Key(sha256.New, motDePasse, sel, iterations, len(attendu))
	if err != nil {
		return false, fmt.Errorf("hachage : %w", err)
	}
	// Comparaison en temps constant pour éviter les attaques temporelles.
	return subtle.ConstantTimeCompare(calcule, attendu) == 1, nil
}

// NouveauJeton génère un jeton de session aléatoire.
func NouveauJeton() string {
	return rand.Text()
}
