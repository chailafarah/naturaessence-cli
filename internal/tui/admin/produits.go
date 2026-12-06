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
		if m.chargement {
			return nil
		}
		return m.preparerProduit()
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

// Charge les catégories proposées dans le formulaire.
func (m *Model) preparerProduit() tea.Cmd {
	return m.lancer(appel(func() (tea.Msg, error) {
		c, err := m.api.Categories()
		return categoriesMsg(c), err
	}))
}

// Choix de la liste qui affiche un champ pour saisir une nouvelle catégorie.
const nouvelleCategorie = ""

func optionsCategories(categories []string) []huh.Option[string] {
	options := make([]huh.Option[string], 0, len(categories)+1)
	for _, c := range categories {
		options = append(options, huh.NewOption(c, c))
	}
	return append(options, huh.NewOption("+ Nouvelle catégorie", nouvelleCategorie))
}

// Nouvelle catégorie déjà dans la liste, aux majuscules près : on garde celle qui existe.
func categorieChoisie(choix, saisie string, categories []string) string {
	if choix != nouvelleCategorie {
		return choix
	}
	saisie = strings.TrimSpace(saisie)
	for _, c := range categories {
		if strings.EqualFold(c, saisie) {
			return c
		}
	}
	return saisie
}

func (m *Model) formulaireProduit(categories []string) tea.Cmd {
	var nom, description, choix, saisie, prix string
	if len(categories) > 0 {
		choix = categories[0]
	}
	form := ui.Formulaire(
		huh.NewGroup(
			huh.NewInput().Title("Nom").Value(&nom).Validate(ui.Obligatoire),
			huh.NewText().Title("Description").Value(&description),
		),
		huh.NewGroup(
			huh.NewSelect[string]().Title("Catégorie").Options(optionsCategories(categories)...).Value(&choix),
		),
		huh.NewGroup(
			huh.NewInput().Title("Nouvelle catégorie").Value(&saisie).Validate(ui.Obligatoire),
		).WithHideFunc(func() bool { return choix != nouvelleCategorie }),
		huh.NewGroup(
			huh.NewInput().Title("Prix HT (€)").Placeholder("ex. 5,45").Value(&prix).Validate(validerPrixHT),
		),
	)
	return m.ouvrirFormulaire("Ajouter un produit", form, ecranProduits, func() tea.Cmd {
		prixHT, err := ui.ParsePrix(prix)
		if err != nil {
			m.flash = ui.Erreur(err)
			return nil
		}
		p := model.Produit{Nom: strings.TrimSpace(nom), Description: strings.TrimSpace(description),
			Categorie: categorieChoisie(choix, saisie, categories), PrixHT: prixHT}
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
