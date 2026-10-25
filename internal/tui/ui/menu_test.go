package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func TestMenuVide(t *testing.T) {
	var m Menu
	if choix := m.Update(tea.KeyPressMsg{Code: tea.KeyDown}); choix != -1 {
		t.Fatalf("menu vide : %d, attendu -1", choix)
	}
}
