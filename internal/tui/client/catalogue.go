package client

import (
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/tui/ui"
)

func (m *Model) ouvrirCatalogue() tea.Cmd {
	m.ecran = ecranCatalogue
	return m.chargerCatalogue()
}

func (m *Model) chargerCatalogue() tea.Cmd {
	filtre := m.filtre
	return m.lancer(appel(func() (tea.Msg, error) {
		produits, err := m.api.ChercherProduits(filtre)
		if err != nil {
			return nil, err
		}
		categories, err := m.api.Categories()
		return catalogueMsg{produits: produits, categories: categories}, err
	}))
}

func lignesCatalogue(produits []model.Produit) []table.Row {
	lignes := make([]table.Row, 0, len(produits))
	for _, p := range produits {
		lignes = append(lignes, table.Row{p.Ref, p.Nom, p.Categorie, model.FormatPrix(p.PrixHT), model.FormatPrix(p.PrixTTC())})
	}
	return lignes
}

func (m *Model) produitSelectionne() (model.Produit, bool) {
	i := m.tableCatalogue.Cursor()
	if i < 0 || i >= len(m.produits) {
		return model.Produit{}, false
	}
	return m.produits[i], true
}

func (m *Model) toucheCatalogue(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.ecran = ecranMenu
		return nil
	case "/", "f":
		return m.formulaireRecherche()
	case "r":
		m.filtre = model.FiltreProduit{}
		return m.chargerCatalogue()
	case "p":
		return m.ouvrirPanier()
	case "enter", "a":
		if p, ok := m.produitSelectionne(); ok {
			return m.formulaireAjout(p)
		}
		return nil
	}
	var cmd tea.Cmd
	m.tableCatalogue, cmd = m.tableCatalogue.Update(msg)
	return cmd
}

func descriptionFiltre(f model.FiltreProduit) string {
	var morceaux []string
	if f.Nom != "" {
		morceaux = append(morceaux, "nom~"+f.Nom)
	}
	if f.Description != "" {
		morceaux = append(morceaux, "description~"+f.Description)
	}
	if f.Categorie != "" {
		morceaux = append(morceaux, "catégorie="+f.Categorie)
	}
	if f.PrixMin > 0 || f.PrixMax > 0 {
		morceaux = append(morceaux, fmt.Sprintf("HT %s–%s", prixOuVide(f.PrixMin), prixOuVide(f.PrixMax)))
	}
	if f.TTCMin > 0 || f.TTCMax > 0 {
		morceaux = append(morceaux, fmt.Sprintf("TTC %s–%s", prixOuVide(f.TTCMin), prixOuVide(f.TTCMax)))
	}
	if len(morceaux) == 0 {
		return "aucun filtre"
	}
	return strings.Join(morceaux, " · ")
}

func prixOuVide(c int64) string {
	if c == 0 {
		return "…"
	}
	return model.FormatPrix(c)
}

func (m *Model) vueCatalogue() (string, string, string) {
	contenu := ui.StyleDiscret.Render(fmt.Sprintf("%d produit(s) · %s", len(m.produits), descriptionFiltre(m.filtre))) +
		"\n\n" + m.tableCatalogue.View()
	if p, ok := m.produitSelectionne(); ok {
		contenu += "\n\n" + ui.StyleCadre.Render(fmt.Sprintf("%s  %s\n%s\n%s HT · %s TTC",
			p.Nom, ui.StyleDiscret.Render(p.Ref), p.Description,
			model.FormatPrix(p.PrixHT), ui.StyleTotal.Render(model.FormatPrix(p.PrixTTC()))))
	}
	return "Catalogue", contenu, aideTouches("↑/↓ naviguer", "entrée ajouter au panier", "/ rechercher", "r effacer filtres", "p panier", "échap retour")
}

// Champs de prix vides : critère ignoré.
func filtreDepuisSaisie(nom, description, categorie, prixMin, prixMax, ttcMin, ttcMax string) (model.FiltreProduit, error) {
	f := model.FiltreProduit{Nom: strings.TrimSpace(nom), Description: strings.TrimSpace(description), Categorie: categorie}
	prix := []struct {
		saisie string
		champ  *int64
	}{
		{prixMin, &f.PrixMin}, {prixMax, &f.PrixMax}, {ttcMin, &f.TTCMin}, {ttcMax, &f.TTCMax},
	}
	for _, p := range prix {
		v, err := ui.ParsePrix(p.saisie)
		if err != nil {
			return f, err
		}
		*p.champ = v
	}
	return f, nil
}

// Inverse de ui.ParsePrix : 1250 -> "12,50" ; 0 (pas de filtre) -> champ vide.
func saisiePrix(centimes int64) string {
	if centimes == 0 {
		return ""
	}
	return fmt.Sprintf("%d,%02d", centimes/100, centimes%100)
}

// Le formulaire s'ouvre avec le filtre en cours : on peut modifier un critère sans ressaisir les autres.
func (m *Model) formulaireRecherche() tea.Cmd {
	nom, description, categorie := m.filtre.Nom, m.filtre.Description, m.filtre.Categorie
	prixMin, prixMax := saisiePrix(m.filtre.PrixMin), saisiePrix(m.filtre.PrixMax)
	ttcMin, ttcMax := saisiePrix(m.filtre.TTCMin), saisiePrix(m.filtre.TTCMax)

	options := []huh.Option[string]{huh.NewOption("Toutes", "")}
	for _, c := range m.categories {
		options = append(options, huh.NewOption(c, c))
	}

	form := ui.Formulaire(
		huh.NewGroup(
			huh.NewInput().Title("Nom contient").Value(&nom),
			huh.NewInput().Title("Description contient").Value(&description),
			huh.NewSelect[string]().Title("Catégorie").Options(options...).Value(&categorie),
		),
		huh.NewGroup(
			huh.NewInput().Title("Prix HT minimum (€)").Placeholder("ex. 4,50").Value(&prixMin).Validate(ui.ValiderPrix),
			huh.NewInput().Title("Prix HT maximum (€)").Value(&prixMax).Validate(ui.ValiderPrix),
			huh.NewInput().Title("Prix TTC minimum (€)").Value(&ttcMin).Validate(ui.ValiderPrix),
			huh.NewInput().Title("Prix TTC maximum (€)").Value(&ttcMax).Validate(ui.ValiderPrix),
		),
	)
	return m.ouvrirFormulaire("Rechercher un produit", form, ecranCatalogue, func() tea.Cmd {
		f, err := filtreDepuisSaisie(nom, description, categorie, prixMin, prixMax, ttcMin, ttcMax)
		if err != nil {
			m.flash = ui.Erreur(err)
			return nil
		}
		m.filtre = f
		return m.chargerCatalogue()
	})
}

func (m *Model) formulaireAjout(p model.Produit) tea.Cmd {
	quantite := "1"
	form := ui.Formulaire(huh.NewGroup(
		huh.NewNote().Title(p.Nom).Description(fmt.Sprintf("%s TTC l'unité", model.FormatPrix(p.PrixTTC()))),
		huh.NewInput().Title("Quantité").Value(&quantite).Validate(ui.ValiderQuantite),
	))
	return m.ouvrirFormulaire("Ajouter au panier", form, ecranCatalogue, func() tea.Cmd {
		q, err := strconv.Atoi(strings.TrimSpace(quantite))
		if err != nil {
			m.flash = ui.Erreur(err)
			return nil
		}
		return m.lancer(appel(func() (tea.Msg, error) {
			panier, err := m.api.AjouterAuPanier(p.ID, q)
			return ajouteMsg{panier, fmt.Sprintf("%d × %s ajouté(s) au panier", q, p.Nom)}, err
		}))
	})
}
