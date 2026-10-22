// Package ref : identifiants métier (PDT-, BSK-, CMD-) et codes aléatoires.
package ref

import (
	"crypto/rand"
	"fmt"
	"math/big"
)

const (
	PrefixeProduit  = "PDT"
	PrefixePanier   = "BSK"
	PrefixeCommande = "CMD"
)

const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"

// crypto/rand : codes imprévisibles, contrairement à math/rand.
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

func Nouvelle(prefixe string) (string, error) {
	suffixe, err := aleatoire(alphabet, 6)
	if err != nil {
		return "", err
	}
	return prefixe + "-" + suffixe, nil
}

func Code() (string, error) {
	return aleatoire("0123456789", 6)
}
