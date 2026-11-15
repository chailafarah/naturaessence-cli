package ui

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"charm.land/huh/v2"

	"naturaessence-cli/internal/model"
)

const QuantiteMax = model.QuantiteMax

func Formulaire(groupes ...*huh.Group) *huh.Form {
	return huh.NewForm(groupes...).
		WithTheme(huh.ThemeFunc(themeBoutique)).
		WithWidth(60).
		WithShowHelp(true)
}

func Obligatoire(s string) error {
	if strings.TrimSpace(s) == "" {
		return errors.New("champ obligatoire")
	}
	return nil
}

// "12,50" ou "12.5" -> 1250 centimes ; vide -> 0. Calcul en entiers, sans float64.
func ParsePrix(s string) (int64, error) {
	s = strings.TrimSpace(strings.ReplaceAll(s, ",", "."))
	if s == "" {
		return 0, nil
	}
	euros, centimes, _ := strings.Cut(s, ".")
	// 9 chiffres d'euros au plus : le résultat ne peut pas dépasser un int64.
	if !chiffres(euros) || len(euros) > 9 || len(centimes) > 2 || (centimes != "" && !chiffres(centimes)) {
		return 0, fmt.Errorf("prix invalide : %q", s)
	}
	centimes += strings.Repeat("0", 2-len(centimes))
	e, errEuros := strconv.ParseInt(euros, 10, 64)
	c, errCentimes := strconv.ParseInt(centimes, 10, 64)
	if errEuros != nil || errCentimes != nil {
		return 0, fmt.Errorf("prix invalide : %q", s)
	}
	return e*100 + c, nil
}

func chiffres(s string) bool {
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

func ValiderPrix(s string) error {
	_, err := ParsePrix(s)
	return err
}

func ValiderQuantite(s string) error {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil || n < 1 || n > QuantiteMax {
		return fmt.Errorf("nombre entre 1 et %d attendu", QuantiteMax)
	}
	return nil
}
