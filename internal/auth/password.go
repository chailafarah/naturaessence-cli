// Package auth gère le hachage des mots de passe et les jetons de session.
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

// Coût volontairement élevé pour ralentir les attaques par force brute.
const iterations = 100_000

var ErrFormatHash = errors.New("format de hash invalide")

// Format stocké : "sel:hash" en hexadécimal, avec un sel aléatoire de 16 octets.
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
	if err != nil || len(sel) == 0 || len(attendu) == 0 {
		return false, ErrFormatHash
	}
	calcule, err := pbkdf2.Key(sha256.New, motDePasse, sel, iterations, len(attendu))
	if err != nil {
		return false, fmt.Errorf("hachage : %w", err)
	}
	// Comparaison en temps constant : la durée ne révèle pas où les hash diffèrent.
	return subtle.ConstantTimeCompare(calcule, attendu) == 1, nil
}

func NouveauJeton() string {
	return rand.Text()
}
