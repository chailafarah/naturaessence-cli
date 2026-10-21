// Package ref génère les identifiants métier (PDT-7D2K8N, BSK-1KH8E7,
// CMD-1F2S8B) et les codes aléatoires (confirmation, réinitialisation).
package ref

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

// Préfixes des identifiants métier.
const (
	PrefixeProduit  = "PDT"
	PrefixePanier   = "BSK"
	PrefixeCommande = "CMD"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// aleatoire retourne n caractères tirés au hasard dans chars.
// On utilise crypto/rand plutôt que math/rand : les codes doivent être imprévisibles.
func aleatoire(chars string, n int) (string, error) {
	b := make([]byte, n)
	taille := big.NewInt(int64(len(chars)))
	for i := range b {
		idx, err := rand.Int(rand.Reader, taille)
		if err != nil {
			return "", fmt.Errorf("tirage aléatoire : %w", err)
		}
		b[i] = chars[idx.Int64()]
	}
	return string(b), nil
}

// Nouvelle génère un identifiant métier du type "PDT-7D2K8N".
func Nouvelle(prefixe string) (string, error) {
	suffixe, err := aleatoire(alphabet, 6)
	if err != nil {
		return "", err
	}
	return prefixe + "-" + suffixe, nil
}

// Code génère un code numérique aléatoire à 6 chiffres (ex. "482913").
func Code() (string, error) {
	return aleatoire("0123456789", 6)
}
