package ui

import (
	"charm.land/huh/v2"
	"charm.land/lipgloss/v2"
)

// Thème Charm de huh, recoloré avec les couleurs de la boutique.
func themeBoutique(isDark bool) *huh.Styles {
	t := huh.ThemeCharm(isDark)

	t.Focused.Title = t.Focused.Title.Foreground(Sauge)
	t.Focused.NoteTitle = t.Focused.NoteTitle.Foreground(Sauge)
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(Rouge)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(Rouge)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(Terracotta)
	t.Focused.NextIndicator = t.Focused.NextIndicator.Foreground(Terracotta)
	t.Focused.PrevIndicator = t.Focused.PrevIndicator.Foreground(Terracotta)
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(Terracotta)
	t.Focused.SelectedOption = t.Focused.SelectedOption.Foreground(Vert)
	t.Focused.FocusedButton = t.Focused.FocusedButton.Foreground(Blanc).Background(Sauge)
	t.Focused.Next = t.Focused.FocusedButton
	t.Focused.TextInput.Cursor = t.Focused.TextInput.Cursor.Foreground(Terracotta)
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(Terracotta)

	// ThemeCharm construit Blurred à partir de Focused : à refaire après nos changements.
	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.Card = t.Blurred.Base
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()
	t.Group.Title = t.Focused.Title
	return t
}
