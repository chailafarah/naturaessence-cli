// Package client : application terminal des clients (Bubble Tea), utilisée en local et via SSH.
package client

import (
	"errors"
	"fmt"
	"strings"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"naturaessence-cli/internal/apiclient"
	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/tui/ui"
)

type ecran int

const (
	ecranAccueil    ecran = iota // menu avant connexion
	ecranFormulaire              // un formulaire huh est affiché
	ecranMenu                    // menu une fois connecté
	ecranCatalogue
	ecranPanier
	ecranCommandes
)

// Réponses des appels HTTP, reçues par Update sous forme de messages.
type (
	erreurMsg     struct{ err error }
	infoMsg       string
	connecteMsg   model.Utilisateur
	deconnecteMsg struct{}
	catalogueMsg  struct {
		produits   []model.Produit
		categories []string
	}
	panierMsg model.Panier
	ajouteMsg struct {
		panier  model.Panier
		message string
	}
	commandesMsg  []model.Commande
	payeMsg       model.Commande
	inscritMsg    struct{ email, message string }
	codeEnvoyeMsg struct{ email, message string }
)

// Toujours utilisé par pointeur : les formulaires huh gardent l'adresse des variables saisies.
type Model struct {
	api         *apiclient.Client
	ecran       ecran
	utilisateur model.Utilisateur

	accueil ui.Menu // avant connexion
	menu    ui.Menu // une fois connecté

	// Formulaire en cours
	form        *huh.Form
	formTitre   string
	formRetour  ecran
	formValider func() tea.Cmd

	// Données
	produits   []model.Produit
	categories []string
	filtre     model.FiltreProduit
	panier     model.Panier
	commandes  []model.Commande

	// Composants
	tableCatalogue table.Model
	tablePanier    table.Model
	tableCommandes table.Model
	spinner        spinner.Model

	chargement bool
	flash      string
	hauteurMax int // lignes visibles au plus dans un tableau
}

func New(api *apiclient.Client) *Model {
	return &Model{
		api:     api,
		accueil: ui.NouveauMenu("Se connecter", "Créer un compte", "Confirmer mon inscription", "Mot de passe oublié", "Quitter"),
		menu:    ui.NouveauMenu("Catalogue et recherche", "Mon panier", "Mes commandes", "Se déconnecter"),
		tableCatalogue: ui.Tableau([]table.Column{
			{Title: "Réf", Width: 11}, {Title: "Produit", Width: 34}, {Title: "Catégorie", Width: 20},
			{Title: "Prix HT", Width: 10}, {Title: "Prix TTC", Width: 10},
		}, 10),
		tablePanier: ui.Tableau([]table.Column{
			{Title: "Produit", Width: 34}, {Title: "Qté", Width: 5}, {Title: "PU TTC", Width: 10}, {Title: "Total TTC", Width: 11},
		}, 8),
		tableCommandes: ui.Tableau([]table.Column{
			{Title: "Réf", Width: 11}, {Title: "Date", Width: 17}, {Title: "Statut", Width: 22}, {Title: "Total TTC", Width: 11},
		}, 8),
		spinner:    ui.NouveauSpinner(),
		hauteurMax: 10,
	}
}

func (m *Model) Init() tea.Cmd {
	return m.spinner.Tick
}

// Exécute f en arrière-plan ; son résultat ou son erreur revient comme message.
func appel(f func() (tea.Msg, error)) tea.Cmd {
	return func() tea.Msg {
		msg, err := f()
		if err != nil {
			return erreurMsg{err}
		}
		return msg
	}
}

// Affiche le chargement et efface le message précédent.
func (m *Model) lancer(cmd tea.Cmd) tea.Cmd {
	m.chargement = true
	m.flash = ""
	return cmd
}

// valider est appelée quand le formulaire est rempli.
func (m *Model) ouvrirFormulaire(titre string, form *huh.Form, retour ecran, valider func() tea.Cmd) tea.Cmd {
	m.form = form
	m.formTitre = titre
	m.formRetour = retour
	m.formValider = valider
	m.ecran = ecranFormulaire
	m.flash = ""
	return form.Init()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.hauteurMax = max(3, msg.Height-22)
		m.ajusterTableaux()
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd

	case tea.KeyPressMsg:
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		if m.ecran == ecranFormulaire && msg.String() == "esc" {
			m.ecran = m.formRetour
			return m, nil
		}
		if m.ecran != ecranFormulaire {
			return m, m.toucheEcran(msg)
		}
	}

	// Les réponses du serveur sont traitées quel que soit l'écran.
	if cmd, traite := m.reponse(msg); traite {
		return m, cmd
	}

	// Sinon, le message est transmis au formulaire en cours.
	if m.ecran == ecranFormulaire && m.form != nil {
		f, cmd := m.form.Update(msg)
		if form, ok := f.(*huh.Form); ok {
			m.form = form
		}
		switch m.form.State {
		case huh.StateCompleted:
			m.ecran = m.formRetour
			return m, tea.Batch(cmd, m.formValider())
		case huh.StateAborted:
			m.ecran = m.formRetour
		}
		return m, cmd
	}
	return m, nil
}

func (m *Model) reponse(msg tea.Msg) (tea.Cmd, bool) {
	switch msg := msg.(type) {
	case erreurMsg:
		m.chargement = false
		if errors.Is(msg.err, apiclient.ErrSessionExpiree) {
			m.oublierCompte() // retour à l'accueil pour se reconnecter
		}
		m.flash = ui.Erreur(msg.err)
	case infoMsg:
		m.chargement = false
		m.flash = ui.Succes(string(msg))
	case connecteMsg:
		m.chargement = false
		m.oublierCompte() // au cas où une réponse du compte précédent serait arrivée après sa déconnexion
		m.utilisateur = model.Utilisateur(msg)
		m.ecran = ecranMenu
		m.flash = ui.Succes("Bienvenue " + m.utilisateur.Email + " !")
		return m.chargerPanier(), true
	case deconnecteMsg:
		m.chargement = false
		m.oublierCompte()
		m.flash = ui.Succes("À bientôt !")
	case inscritMsg:
		m.chargement = false
		cmd := m.formulaireConfirmation(msg.email)
		m.flash = ui.Succes(msg.message)
		return cmd, true
	case codeEnvoyeMsg:
		m.chargement = false
		cmd := m.formulaireReinit(msg.email)
		m.flash = ui.Succes(msg.message)
		return cmd, true
	case catalogueMsg:
		m.chargement = false
		m.produits = msg.produits
		m.categories = msg.categories
		ui.RemplirTableau(&m.tableCatalogue, lignesCatalogue(m.produits))
		m.tableCatalogue.SetCursor(0)
		m.ajusterTableaux()
	case panierMsg:
		m.chargement = false
		m.majPanier(model.Panier(msg))
	case ajouteMsg:
		m.chargement = false
		m.majPanier(msg.panier)
		m.flash = ui.Succes(msg.message)
	case commandesMsg:
		m.chargement = false
		m.commandes = msg
		ui.RemplirTableau(&m.tableCommandes, lignesCommandes(m.commandes))
		m.ajusterTableaux()
	case payeMsg:
		m.majPanier(model.Panier{})
		m.ecran = ecranCommandes
		cmd := m.chargerCommandes() // lancer efface le flash : le message est donc défini après
		m.flash = ui.Succes(fmt.Sprintf("Paiement accepté ! Commande %s créée.", msg.Ref))
		return cmd, true
	default:
		return nil, false
	}
	return nil, true
}

// Efface tout ce qui appartient au compte et revient à l'accueil : la personne suivante
// sur la même application ne voit ni les commandes ni la recherche de la précédente.
func (m *Model) oublierCompte() {
	m.utilisateur = model.Utilisateur{}
	m.filtre = model.FiltreProduit{}
	m.produits = nil
	m.commandes = nil
	ui.RemplirTableau(&m.tableCatalogue, nil)
	ui.RemplirTableau(&m.tableCommandes, nil)
	m.majPanier(model.Panier{})
	m.ecran = ecranAccueil
}

func (m *Model) majPanier(p model.Panier) {
	m.panier = p
	ui.RemplirTableau(&m.tablePanier, lignesPanier(p))
	m.ajusterTableaux()
}

func (m *Model) ajusterTableaux() {
	ui.AjusterHauteur(&m.tableCatalogue, m.hauteurMax)
	ui.AjusterHauteur(&m.tablePanier, m.hauteurMax)
	ui.AjusterHauteur(&m.tableCommandes, m.hauteurMax)
}

func (m *Model) toucheEcran(msg tea.KeyPressMsg) tea.Cmd {
	switch m.ecran {
	case ecranAccueil:
		if msg.String() == "q" {
			return tea.Quit
		}
		switch m.accueil.Update(msg) {
		case 0:
			return m.formulaireConnexion()
		case 1:
			return m.formulaireInscription()
		case 2:
			return m.formulaireConfirmation("")
		case 3:
			return m.formulaireOubli()
		case 4:
			return tea.Quit
		}

	case ecranMenu:
		switch m.menu.Update(msg) {
		case 0:
			return m.ouvrirCatalogue()
		case 1:
			return m.ouvrirPanier()
		case 2:
			m.ecran = ecranCommandes
			return m.chargerCommandes()
		case 3:
			// L'erreur est ignorée : même si le serveur ne répond pas, le jeton est oublié
			// et on revient à l'accueil (la session expire seule côté serveur).
			return m.lancer(func() tea.Msg {
				_ = m.api.Deconnecter()
				return deconnecteMsg{}
			})
		}

	case ecranCatalogue:
		return m.toucheCatalogue(msg)
	case ecranPanier:
		return m.touchePanier(msg)
	case ecranCommandes:
		return m.toucheCommandes(msg)
	}
	return nil
}

func (m *Model) View() tea.View {
	var titre, contenu, aide string
	switch m.ecran {
	case ecranAccueil:
		titre = "Bienvenue chez " + ui.NomBoutique
		contenu = ui.Logo() + "\n\n" + m.accueil.View()
		aide = "↑/↓ naviguer • entrée valider • q quitter"
	case ecranFormulaire:
		titre = m.formTitre
		contenu = m.form.View()
		aide = "échap retour • ctrl+c quitter"
	case ecranMenu:
		titre = "Menu principal"
		contenu = m.menu.View()
		aide = "↑/↓ naviguer • entrée valider • ctrl+c quitter"
	case ecranCatalogue:
		titre, contenu, aide = m.vueCatalogue()
	case ecranPanier:
		titre, contenu, aide = m.vuePanier()
	case ecranCommandes:
		titre, contenu, aide = m.vueCommandes()
	}

	flash := m.flash
	if m.chargement {
		flash = m.spinner.View() + " Chargement..."
	}
	return ui.Vue(ui.Page("Client", titre, contenu, flash, aide, m.barreEtat()))
}

func (m *Model) barreEtat() string {
	if m.utilisateur.Email == "" {
		return ""
	}
	articles := 0
	for _, l := range m.panier.Lignes {
		articles += l.Quantite
	}
	return fmt.Sprintf("%s  •  Panier : %d article(s), %s TTC",
		m.utilisateur.Email, articles, model.FormatPrix(m.panier.TotalTTC()))
}

func aideTouches(touches ...string) string {
	return strings.Join(touches, " • ")
}
