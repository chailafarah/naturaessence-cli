// Package paiement vérifie les informations de carte. Le paiement est simulé : aucune banque n'est contactée.
package paiement

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// CarteError indique quel champ de la carte est invalide.
type CarteError struct {
	Champ   string
	Message string
}

func (e CarteError) Error() string {
	return fmt.Sprintf("%s : %s", e.Champ, e.Message)
}

type Carte struct {
	Numero     string `json:"numero"`
	Expiration string `json:"expiration"` // format MM/AA
	CVC        string `json:"cvc"`
}

// Retire les espaces et les tirets : "4242 4242-4242" devient "424242424242".
func nettoyer(numero string) string {
	return strings.NewReplacer(" ", "", "-", "").Replace(numero)
}

func chiffresUniquement(s string) bool {
	if s == "" {
		return false
	}
	for _, r := range s {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

// Algorithme de Luhn : un calcul sur les chiffres qui détecte une faute de frappe.
func luhn(numero string) bool {
	somme := 0
	double := false
	for i := len(numero) - 1; i >= 0; i-- {
		chiffre := int(numero[i] - '0')
		if double {
			chiffre *= 2
			if chiffre > 9 {
				chiffre -= 9
			}
		}
		somme += chiffre
		double = !double
	}
	return somme%10 == 0
}

func ValiderNumero(numero string) error {
	n := nettoyer(numero)
	if !chiffresUniquement(n) || len(n) < 13 || len(n) > 19 {
		return CarteError{Champ: "numéro", Message: "doit contenir entre 13 et 19 chiffres"}
	}
	if !luhn(n) {
		return CarteError{Champ: "numéro", Message: "numéro de carte invalide"}
	}
	return nil
}

func ValiderExpiration(expiration string, maintenant time.Time) error {
	mm, aa, ok := strings.Cut(strings.TrimSpace(expiration), "/")
	mois, errM := strconv.Atoi(mm)
	annee, errA := strconv.Atoi(aa)
	if !ok || errM != nil || errA != nil || len(aa) != 2 || mois < 1 || mois > 12 {
		return CarteError{Champ: "expiration", Message: "format attendu MM/AA"}
	}
	annee += 2000
	// La carte est valable jusqu'à la fin du mois indiqué.
	finValidite := time.Date(annee, time.Month(mois)+1, 1, 0, 0, 0, 0, time.UTC)
	if !maintenant.Before(finValidite) {
		return CarteError{Champ: "expiration", Message: "carte expirée"}
	}
	return nil
}

func ValiderCVC(cvc string) error {
	if !chiffresUniquement(cvc) || len(cvc) < 3 || len(cvc) > 4 {
		return CarteError{Champ: "CVC", Message: "3 ou 4 chiffres attendus"}
	}
	return nil
}

func (c Carte) Valider(maintenant time.Time) error {
	if err := ValiderNumero(c.Numero); err != nil {
		return err
	}
	if err := ValiderExpiration(c.Expiration, maintenant); err != nil {
		return err
	}
	return ValiderCVC(c.CVC)
}

// Seule information de la carte enregistrée en base.
func (c Carte) QuatreDerniers() string {
	n := nettoyer(c.Numero)
	if len(n) < 4 {
		return n
	}
	return n[len(n)-4:]
}
