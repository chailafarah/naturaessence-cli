package admin

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"naturaessence-cli/internal/api"
	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/tui/ui"
)

func (m *Model) chargerCommandes() tea.Cmd {
	return m.lancer(appel(func() (tea.Msg, error) {
		c, err := m.api.ToutesCommandes()
		return commandesMsg{liste: c}, err
	}))
}

func lignesCommandes(commandes []model.Commande) []table.Row {
	lignes := make([]table.Row, 0, len(commandes))
	for _, c := range commandes {
		lignes = append(lignes, table.Row{
			c.Ref, c.Email, c.Date.Local().Format("02/01/2006 15:04"),
			model.LibelleStatut(c.Statut), model.FormatPrix(c.TotalTTC()),
		})
	}
	return lignes
}

func (m *Model) commandeSelectionnee() (model.Commande, bool) {
	i := m.tableCommandes.Cursor()
	if i < 0 || i >= len(m.commandes) {
		return model.Commande{}, false
	}
	return m.commandes[i], true
}

func (m *Model) toucheCommandes(msg tea.KeyPressMsg) tea.Cmd {
	switch msg.String() {
	case "esc":
		m.ecran = ecranMenu
		return nil
	case "r":
		return m.chargerCommandes()
	case "n":
		return m.preparerNouvelleCommande()
	case "s", "enter":
		if c, ok := m.commandeSelectionnee(); ok {
			return m.formulaireStatut(c)
		}
		return nil
	}
	var cmd tea.Cmd
	m.tableCommandes, cmd = m.tableCommandes.Update(msg)
	return cmd
}

func (m *Model) vueCommandes() (string, string, string) {
	aide := aideTouches("↑/↓ naviguer", "s changer le statut", "n nouvelle commande", "r rafraîchir", "échap retour")
	if len(m.commandes) == 0 {
		return "Commandes", "Aucune commande pour le moment.", aide
	}
	contenu := m.tableCommandes.View()
	if c, ok := m.commandeSelectionnee(); ok {
		contenu += "\n\n" + ui.StyleDiscret.Render("Client : "+c.Email) + "\n" + ui.DetailCommande(c)
	}
	return fmt.Sprintf("Commandes (%d)", len(m.commandes)), contenu, aide
}

// La raison n'est demandée que pour une annulation.
func (m *Model) formulaireStatut(c model.Commande) tea.Cmd {
	statut := c.Statut
	raison := c.RaisonAnnul

	options := make([]huh.Option[string], 0, len(model.Statuts))
	for _, s := range model.Statuts {
		options = append(options, huh.NewOption(model.LibelleStatut(s), s))
	}

	form := ui.Formulaire(
		huh.NewGroup(
			huh.NewSelect[string]().Title("Nouveau statut pour "+c.Ref).Options(options...).Value(&statut),
		),
		huh.NewGroup(
			huh.NewInput().Title("Raison de l'annulation").Value(&raison).Validate(ui.Obligatoire),
		).WithHideFunc(func() bool { return statut != model.StatutAnnule }),
	)
	return m.ouvrirFormulaire("Changer le statut", form, ecranCommandes, func() tea.Cmd {
		return m.lancer(appel(func() (tea.Msg, error) {
			if _, err := m.api.ChangerStatut(c.ID, statut, raison); err != nil {
				return nil, err
			}
			commandes, err := m.api.ToutesCommandes()
			return commandesMsg{liste: commandes, info: "Statut de " + c.Ref + " mis à jour"}, err
		}))
	})
}

// Charge les clients et les produits du formulaire, et les commandes de l'écran où il revient.
func (m *Model) preparerNouvelleCommande() tea.Cmd {
	m.ecran = ecranCommandes
	return m.lancer(appel(func() (tea.Msg, error) {
		var d donneesCommandeMsg
		var err error
		if d.commandes, err = m.api.ToutesCommandes(); err != nil {
			return nil, err
		}
		if d.utilisateurs, err = m.api.Utilisateurs(); err != nil {
			return nil, err
		}
		d.produits, err = m.api.ChercherProduits(model.FiltreProduit{})
		return d, err
	}))
}

// Étape 1 : le client et les produits. Étape 2 (formulaireQuantites) : la quantité de chaque produit.
func (m *Model) formulaireNouvelleCommande(utilisateurs []model.Utilisateur, produits []model.Produit) tea.Cmd {
	if len(utilisateurs) == 0 || len(produits) == 0 {
		m.flash = ui.Erreur(errors.New("il faut au moins un utilisateur et un produit"))
		return nil
	}
	var clientID int64
	var choisis []int64

	optionsClients := make([]huh.Option[int64], 0, len(utilisateurs))
	for _, u := range utilisateurs {
		optionsClients = append(optionsClients, huh.NewOption(fmt.Sprintf("%s (%s)", u.Email, u.Role), u.ID))
	}
	optionsProduits := make([]huh.Option[int64], 0, len(produits))
	parID := make(map[int64]model.Produit, len(produits))
	for _, p := range produits {
		optionsProduits = append(optionsProduits, huh.NewOption(fmt.Sprintf("%s · %s TTC", p.Nom, model.FormatPrix(p.PrixTTC())), p.ID))
		parID[p.ID] = p
	}

	form := ui.Formulaire(huh.NewGroup(
		huh.NewSelect[int64]().Title("Client").Options(optionsClients...).Value(&clientID),
		huh.NewMultiSelect[int64]().Title("Produits").Description("espace pour cocher").
			Options(optionsProduits...).Height(10).Value(&choisis).
			Validate(func(v []int64) error {
				if len(v) == 0 {
					return errors.New("choisissez au moins un produit")
				}
				return nil
			}),
	))
	return m.ouvrirFormulaire("Nouvelle commande (1/2)", form, ecranCommandes, func() tea.Cmd {
		return m.formulaireQuantites(clientID, choisis, parID)
	})
}

func (m *Model) formulaireQuantites(clientID int64, choisis []int64, parID map[int64]model.Produit) tea.Cmd {
	// Slice allouée une seule fois : les pointeurs donnés aux champs restent valides.
	quantites := make([]string, len(choisis))
	champs := make([]huh.Field, 0, len(choisis))
	for i, id := range choisis {
		quantites[i] = "1"
		champs = append(champs, huh.NewInput().Title("Quantité · "+parID[id].Nom).
			Value(&quantites[i]).Validate(ui.ValiderQuantite))
	}

	form := ui.Formulaire(huh.NewGroup(champs...))
	return m.ouvrirFormulaire("Nouvelle commande (2/2)", form, ecranCommandes, func() tea.Cmd {
		lignes, err := lignesSaisies(choisis, quantites)
		if err != nil {
			m.flash = ui.Erreur(err)
			return nil
		}
		return m.lancer(appel(func() (tea.Msg, error) {
			c, err := m.api.CreerCommande(clientID, lignes)
			if err != nil {
				return nil, err
			}
			commandes, err := m.api.ToutesCommandes()
			return commandesMsg{liste: commandes, info: "Commande " + c.Ref + " créée pour " + c.Email}, err
		}))
	})
}

func lignesSaisies(produits []int64, quantites []string) ([]api.AjoutPanier, error) {
	lignes := make([]api.AjoutPanier, 0, len(produits))
	for i, id := range produits {
		q, err := strconv.Atoi(strings.TrimSpace(quantites[i]))
		if err != nil {
			return nil, err
		}
		lignes = append(lignes, api.AjoutPanier{ProduitID: id, Quantite: q})
	}
	return lignes, nil
}
