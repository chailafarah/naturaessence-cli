package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	styleOption        = lipgloss.NewStyle().Padding(0, 1)
	styleOptionChoisie = lipgloss.NewStyle().Foreground(Blanc).Background(Violet).Bold(true).Padding(0, 1)
)

// Liste d'options navigable aux flèches ou par numéro.
type Menu struct {
	Options []string
	curseur int
}

func NouveauMenu(options ...string) Menu {
	return Menu{Options: options}
}

// Renvoie l'option choisie, ou -1 tant que rien n'est validé.
func (m *Menu) Update(msg tea.KeyPressMsg) int {
	if len(m.Options) == 0 {
		return -1
	}
	switch msg.String() {
	case "up", "k":
		m.curseur = (m.curseur - 1 + len(m.Options)) % len(m.Options)
	case "down", "j", "tab":
		m.curseur = (m.curseur + 1) % len(m.Options)
	case "enter":
		return m.curseur
	default:
		// "1" choisit la première option, etc.
		if n, err := strconv.Atoi(msg.String()); err == nil && n >= 1 && n <= len(m.Options) {
			m.curseur = n - 1
			return m.curseur
		}
	}
	return -1
}

func (m Menu) View() string {
	var lignes []string
	for i, opt := range m.Options {
		texte := fmt.Sprintf("%d. %s", i+1, opt)
		if i == m.curseur {
			lignes = append(lignes, styleOptionChoisie.Render("▸ "+texte))
		} else {
			lignes = append(lignes, styleOption.Render("  "+texte))
		}
	}
	return StyleCadre.Render(strings.Join(lignes, "\n"))
}
