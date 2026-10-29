package admin

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/tui/ui"
)

func (m *Model) chargerProduits() tea.Cmd {
	return m.lancer(appel(func() (tea.Msg, error) {
		p, err := m.api.ChercherProduits(model.FiltreProduit{})
		return produitsMsg{liste: p}, err
	}))
}

func lignesProduits(produits []model.Produit) []table.Row {
	lignes := make([]table.Row, 0, len(produits))
	for _, p := range produits {
		lignes = append(lignes, table.Row{p.Ref, p.Nom, p.Categorie, model.FormatPrix(p.PrixHT), model.FormatPrix(p.PrixTTC())})
	}
	return lignes
}

func (m *Model) toucheProduits(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.ecran = ecranMenu
		return nil
	case "n", "a":
		return m.formulaireProduit()
	case "r":
		return m.chargerProduits()
	}
	var cmd tea.Cmd
	m.tableProduits, cmd = m.tableProduits.Update(msg)
	return cmd
}

func validerPrixHT(s string) error {
	c, err := ui.ParsePrix(s)
	if err != nil {
		return err
	}
	if c <= 0 {
		return errors.New("le prix doit être positif")
	}
	return nil
}

func (m *Model) formulaireProduit() tea.Cmd {
	var nom, description, categorie, prix string
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Nom").Value(&nom).Validate(ui.Obligatoire),
		huh.NewText().Title("Description").Value(&description),
		huh.NewInput().Title("Catégorie").Placeholder("ex. Huiles essentielles").Value(&categorie).Validate(ui.Obligatoire),
		huh.NewInput().Title("Prix HT (€)").Placeholder("ex. 5,45").Value(&prix).Validate(validerPrixHT),
	))
	return m.ouvrirFormulaire("Ajouter un produit", form, ecranProduits, func() tea.Cmd {
		prixHT, err := ui.ParsePrix(prix)
		if err != nil {
			m.flash = ui.Erreur(err)
			return nil
		}
		p := model.Produit{Nom: strings.TrimSpace(nom), Description: strings.TrimSpace(description),
			Categorie: strings.TrimSpace(categorie), PrixHT: prixHT}
		return m.lancer(appel(func() (tea.Msg, error) {
			cree, err := m.api.CreerProduit(p)
			if err != nil {
				return nil, err
			}
			produits, err := m.api.ChercherProduits(model.FiltreProduit{})
			info := fmt.Sprintf("Produit %s créé (%s TTC)", cree.Ref, model.FormatPrix(cree.PrixTTC()))
			return produitsMsg{liste: produits, info: info}, err
		}))
	})
}

func (m *Model) vueProduits() (string, string, string) {
	aide := aideTouches("↑/↓ naviguer", "n ajouter un produit", "r rafraîchir", "échap retour")
	return fmt.Sprintf("Produits (%d)", len(m.produits)), m.tableProduits.View(), aide
}
