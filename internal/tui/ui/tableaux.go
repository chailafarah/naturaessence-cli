package ui

import (
	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"
)

func Tableau(colonnes []table.Column, hauteur int) table.Model {
	// Bubbles v2 exige une largeur : somme des colonnes + 2 de marge par cellule.
	largeur := 0
	for _, c := range colonnes {
		largeur += c.Width + 2
	}
	t := table.New(
		table.WithColumns(colonnes),
		table.WithFocused(true),
		table.WithHeight(hauteur),
		table.WithWidth(largeur),
	)
	s := table.DefaultStyles()
	s.Header = s.Header.Bold(true).Foreground(Terracotta).
		BorderStyle(lipgloss.NormalBorder()).BorderBottom(true).BorderForeground(Gris)
	s.Selected = s.Selected.Bold(true).Foreground(Blanc).Background(Sauge)
	t.SetStyles(s)
	return t
}

// Bubbles laisse le curseur à -1 après une liste vide : sans SetCursor, aucune ligne ne s'affiche ensuite.
func RemplirTableau(t *table.Model, lignes []table.Row) {
	t.SetRows(lignes)
	if t.Cursor() < 0 && len(lignes) > 0 {
		t.SetCursor(0)
	}
}

// Hauteur selon le nombre de lignes, limitée à hauteurMax.
func AjusterHauteur(t *table.Model, hauteurMax int) {
	lignes := max(1, min(len(t.Rows()), hauteurMax))
	t.SetHeight(lignes + 2) // + 2 : en-tête et sa bordure
}
