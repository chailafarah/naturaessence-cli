// Package ui : styles, menu, tableaux et formulaires communs aux deux CLI.
package ui

import (
	"image/color"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"ecommerce-cli/internal/model"
)

var (
	Violet = lipgloss.Color("#7D56F4")
	Rose   = lipgloss.Color("#F25D94")
	Vert   = lipgloss.Color("#04B575")
	Rouge  = lipgloss.Color("#FF5F5F")
	Jaune  = lipgloss.Color("#F5C542")
	Bleu   = lipgloss.Color("#5FAFFF")
	Gris   = lipgloss.Color("#767676")
	Blanc  = lipgloss.Color("#FAFAFA")
)

var (
	StyleBanniere = lipgloss.NewStyle().Bold(true).Foreground(Blanc).Background(Violet).Padding(0, 2)
	StyleTitre    = lipgloss.NewStyle().Bold(true).Foreground(Rose).MarginBottom(1)
	StyleAide     = lipgloss.NewStyle().Foreground(Gris).MarginTop(1)
	StyleErreur   = lipgloss.NewStyle().Foreground(Rouge).Bold(true)
	StyleSucces   = lipgloss.NewStyle().Foreground(Vert).Bold(true)
	StyleDiscret  = lipgloss.NewStyle().Foreground(Gris)
	StyleTotal    = lipgloss.NewStyle().Bold(true).Foreground(Vert)
	StyleCadre    = lipgloss.NewStyle().Border(lipgloss.RoundedBorder()).BorderForeground(Violet).Padding(0, 1)
	StylePage     = lipgloss.NewStyle().Padding(1, 2)
)

var couleursStatut = map[string]color.Color{
	model.StatutEnAttente:   Jaune,
	model.StatutPaye:        Bleu,
	model.StatutEnLivraison: Violet,
	model.StatutLivre:       Vert,
	model.StatutAnnule:      Rouge,
}

// Badge : statut de commande coloré.
func Badge(statut string) string {
	style := lipgloss.NewStyle().Bold(true)
	if c, ok := couleursStatut[statut]; ok {
		style = style.Foreground(c)
	}
	return style.Render(model.LibelleStatut(statut))
}

// Mise en page commune à tous les écrans.
func Page(application, titre, contenu, flash, aide string) string {
	var b strings.Builder
	b.WriteString(StyleBanniere.Render("ecommerce-cli · " + application))
	b.WriteString("\n\n")
	b.WriteString(StyleTitre.Render(titre))
	b.WriteString("\n")
	b.WriteString(contenu)
	if flash != "" {
		b.WriteString("\n\n" + flash)
	}
	if aide != "" {
		b.WriteString("\n" + StyleAide.Render(aide))
	}
	return StylePage.Render(b.String())
}

// Plein écran : l'application remplace le contenu du terminal le temps de son utilisation.
func Vue(contenu string) tea.View {
	v := tea.NewView(contenu)
	v.AltScreen = true
	return v
}

func Erreur(err error) string { return StyleErreur.Render("✗ " + err.Error()) }

func Succes(msg string) string { return StyleSucces.Render("✓ " + msg) }

func NouveauSpinner() spinner.Model {
	return spinner.New(
		spinner.WithSpinner(spinner.Dot),
		spinner.WithStyle(lipgloss.NewStyle().Foreground(Rose)),
	)
}
