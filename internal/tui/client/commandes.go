package client

import (
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"

	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/tui/ui"
)

func (m *Model) chargerCommandes() tea.Cmd {
	return m.lancer(appel(func() (tea.Msg, error) {
		c, err := m.api.MesCommandes()
		return commandesMsg(c), err
	}))
}

func lignesCommandes(commandes []model.Commande) []table.Row {
	lignes := make([]table.Row, 0, len(commandes))
	for _, c := range commandes {
		lignes = append(lignes, table.Row{
			c.Ref, c.Date.Local().Format("02/01/2006 15:04"),
			model.LibelleStatut(c.Statut), model.FormatPrix(c.TotalTTC()),
		})
	}
	return lignes
}

func (m *Model) toucheCommandes(msg tea.KeyPressMsg) tea.Cmd {
	if msg.String() == "esc" {
		m.ecran = ecranMenu
		return nil
	}
	var cmd tea.Cmd
	m.tableCommandes, cmd = m.tableCommandes.Update(msg)
	return cmd
}

func (m *Model) vueCommandes() (string, string, string) {
	aide := aideTouches("↑/↓ naviguer", "échap retour")
	if len(m.commandes) == 0 {
		return "Mes commandes", "Vous n'avez pas encore passé de commande.", aide
	}
	contenu := m.tableCommandes.View()
	if i := m.tableCommandes.Cursor(); i >= 0 && i < len(m.commandes) {
		contenu += "\n\n" + ui.DetailCommande(m.commandes[i])
	}
	return "Mes commandes", contenu, aide
}
