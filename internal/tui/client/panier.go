package client

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/paiement"
	"naturaessence-cli/internal/tui/ui"
)

func (m *Model) ouvrirPanier() tea.Cmd {
	m.ecran = ecranPanier
	return m.lancer(m.chargerPanier())
}

func (m *Model) chargerPanier() tea.Cmd {
	return appel(func() (tea.Msg, error) {
		p, err := m.api.Panier()
		return panierMsg(p), err
	})
}

func lignesPanier(p model.Panier) []table.Row {
	lignes := make([]table.Row, 0, len(p.Lignes))
	for _, l := range p.Lignes {
		lignes = append(lignes, table.Row{
			l.Produit.Nom, strconv.Itoa(l.Quantite),
			model.FormatPrix(l.Produit.PrixTTC()), model.FormatPrix(l.TotalTTC()),
		})
	}
	return lignes
}

// 0 retire le produit du panier.
func (m *Model) modifierQuantite(produitID int64, quantite int) tea.Cmd {
	if quantite > ui.QuantiteMax {
		m.flash = ui.Erreur(fmt.Errorf("%d exemplaires au maximum", ui.QuantiteMax))
		return nil
	}
	return m.lancer(appel(func() (tea.Msg, error) {
		p, err := m.api.ModifierQuantite(produitID, quantite)
		return panierMsg(p), err
	}))
}

func (m *Model) touchePanier(msg tea.KeyPressMsg) tea.Cmd {
	if msg.String() == "esc" {
		m.ecran = ecranMenu
		return nil
	}
	i := m.tablePanier.Cursor()
	var ligne *model.LignePanier
	if i >= 0 && i < len(m.panier.Lignes) {
		ligne = &m.panier.Lignes[i]
	}
	// Une modification à la fois : tant que le serveur n'a pas répondu, la quantité affichée
	// n'est plus à jour, et deux appuis rapides sur + enverraient deux fois la même valeur.
	modifiable := ligne != nil && !m.chargement

	switch msg.String() {
	case "+", "=":
		if modifiable {
			return m.modifierQuantite(ligne.Produit.ID, ligne.Quantite+1)
		}
	case "-":
		if modifiable {
			return m.modifierQuantite(ligne.Produit.ID, ligne.Quantite-1)
		}
	case "x", "delete", "backspace":
		if modifiable {
			id := ligne.Produit.ID
			return m.lancer(appel(func() (tea.Msg, error) {
				p, err := m.api.SupprimerDuPanier(id)
				return panierMsg(p), err
			}))
		}
	case "e":
		if ligne != nil {
			return m.formulaireQuantite(*ligne)
		}
	case "c":
		return m.ouvrirCatalogue()
	case "p":
		if len(m.panier.Lignes) == 0 {
			m.flash = ui.Erreur(errors.New("le panier est vide"))
			return nil
		}
		return m.formulairePaiement()
	default:
		var cmd tea.Cmd
		m.tablePanier, cmd = m.tablePanier.Update(msg)
		return cmd
	}
	return nil
}

func validerNouvelleQuantite(s string) error {
	if n, err := strconv.Atoi(strings.TrimSpace(s)); err != nil || n < 0 || n > ui.QuantiteMax {
		return fmt.Errorf("nombre entre 0 et %d attendu", ui.QuantiteMax)
	}
	return nil
}

func (m *Model) formulaireQuantite(l model.LignePanier) tea.Cmd {
	quantite := strconv.Itoa(l.Quantite)
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Nouvelle quantité pour " + l.Produit.Nom).Description("0 pour retirer le produit").
			Value(&quantite).Validate(validerNouvelleQuantite),
	))
	return m.ouvrirFormulaire("Modifier la quantité", form, ecranPanier, func() tea.Cmd {
		q, err := strconv.Atoi(strings.TrimSpace(quantite))
		if err != nil {
			m.flash = ui.Erreur(err)
			return nil
		}
		return m.modifierQuantite(l.Produit.ID, q)
	})
}

func (m *Model) vuePanier() (string, string, string) {
	if len(m.panier.Lignes) == 0 {
		contenu := ui.StyleDiscret.Render("Panier "+m.panier.Ref) + "\n\n" +
			"Votre panier est vide. Appuyez sur c pour parcourir le catalogue."
		return "Mon panier", contenu, aideTouches("c catalogue", "échap retour")
	}
	contenu := ui.StyleDiscret.Render("Panier "+m.panier.Ref) + "\n\n" + m.tablePanier.View() + "\n\n" +
		"Livraison : " + ui.StyleSucces.Render("offerte") + "\n" +
		"Total TTC : " + ui.StyleTotal.Render(model.FormatPrix(m.panier.TotalTTC()))
	return "Mon panier", contenu, aideTouches("+/- quantité", "e modifier", "x supprimer", "p payer", "c catalogue", "échap retour")
}

// Mêmes vérifications que le serveur : package paiement.
func (m *Model) formulairePaiement() tea.Cmd {
	var carte paiement.Carte
	var confirmer bool
	total := model.FormatPrix(m.panier.TotalTTC())

	form := ui.Formulaire(
		huh.NewGroup(
			huh.NewNote().Title("Paiement du panier "+m.panier.Ref).
				Description("Montant : "+total+"\nCarte de test : 4242 4242 4242 4242"),
			huh.NewInput().Title("Numéro de carte").Placeholder("4242 4242 4242 4242").
				CharLimit(23).Value(&carte.Numero).Validate(paiement.ValiderNumero),
			huh.NewInput().Title("Date d'expiration").Placeholder("MM/AA").CharLimit(5).
				Value(&carte.Expiration).Validate(func(s string) error {
				return paiement.ValiderExpiration(s, time.Now())
			}),
			huh.NewInput().Title("CVC").Placeholder("123").CharLimit(4).
				EchoMode(huh.EchoModePassword).Value(&carte.CVC).Validate(paiement.ValiderCVC),
		),
		huh.NewGroup(
			huh.NewConfirm().Title("Confirmer le paiement de "+total+" ?").
				Affirmative("Payer").Negative("Annuler").Value(&confirmer),
		),
	)
	return m.ouvrirFormulaire("Paiement", form, ecranPanier, func() tea.Cmd {
		if !confirmer {
			m.flash = ui.StyleDiscret.Render("Paiement annulé.")
			return nil
		}
		return m.lancer(appel(func() (tea.Msg, error) {
			c, err := m.api.Payer(carte)
			return payeMsg(c), err
		}))
	})
}
