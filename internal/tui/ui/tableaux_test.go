package ui

import (
	"strings"
	"testing"

	"charm.land/bubbles/v2/table"
)

func TestRemplirTableauApresListeVide(t *testing.T) {
	tab := Tableau([]table.Column{{Title: "Réf", Width: 11}}, 5)
	RemplirTableau(&tab, nil)
	RemplirTableau(&tab, []table.Row{{"CMD-123456"}})
	AjusterHauteur(&tab, 10)
	if tab.Cursor() != 0 {
		t.Errorf("curseur = %d, attendu 0", tab.Cursor())
	}
	if !strings.Contains(tab.View(), "CMD-123456") {
		t.Errorf("la ligne n'est pas affichée :\n%s", tab.View())
	}
}
