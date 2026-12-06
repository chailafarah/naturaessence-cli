// Package admin : application terminal des administrateurs, séparée de celle des clients.
package admin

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
	ecranFormulaire ecran = iota // un formulaire huh est affiché
	ecranMenu
	ecranCommandes
	ecranUtilisateurs
	ecranProduits
)

// Réponses des appels HTTP ; info est un message de succès affiché avec la liste rechargée.
type (
	erreurMsg     struct{ err error }
	connecteMsg   model.Utilisateur
	deconnecteMsg struct{}
	commandesMsg  struct {
		liste []model.Commande
		info  string
	}
	utilisateursMsg struct {
		liste []model.Utilisateur
		info  string
	}
	produitsMsg struct {
		liste []model.Produit
		info  string
	}
	categoriesMsg      []string
	donneesCommandeMsg struct {
		commandes    []model.Commande
		utilisateurs []model.Utilisateur
		produits     []model.Produit
	}
)

var ErrPasAdmin = errors.New("ce compte n'est pas administrateur")

// Toujours utilisé par pointeur : les formulaires huh gardent l'adresse des variables saisies.
type Model struct {
	api   *apiclient.Client
	ecran ecran
	admin model.Utilisateur
	menu  ui.Menu

	// Formulaire en cours
	form        *huh.Form
	formTitre   string
	formRetour  ecran
	formValider func() tea.Cmd

	// Données
	commandes    []model.Commande
	utilisateurs []model.Utilisateur
	produits     []model.Produit

	// Composants
	tableCommandes    table.Model
	tableUtilisateurs table.Model
	tableProduits     table.Model
	spinner           spinner.Model

	chargement bool
	flash      string
	hauteurMax int // lignes visibles au plus dans un tableau
}

func New(api *apiclient.Client) *Model {
	return &Model{
		api:  api,
		menu: ui.NouveauMenu("Gérer les commandes", "Gérer les utilisateurs", "Gérer les produits", "Créer une commande pour un client", "Se déconnecter"),
		tableCommandes: ui.Tableau([]table.Column{
			{Title: "Réf", Width: 11}, {Title: "Client", Width: 24}, {Title: "Date", Width: 17},
			{Title: "Statut", Width: 22}, {Title: "Total TTC", Width: 11},
		}, 8),
		tableUtilisateurs: ui.Tableau([]table.Column{
			{Title: "ID", Width: 4}, {Title: "Email", Width: 30}, {Title: "Rôle", Width: 8},
			{Title: "Confirmé", Width: 9}, {Title: "Inscrit le", Width: 11},
		}, 10),
		tableProduits: ui.Tableau([]table.Column{
			{Title: "Réf", Width: 11}, {Title: "Produit", Width: 34}, {Title: "Catégorie", Width: 20},
			{Title: "Prix HT", Width: 10}, {Title: "Prix TTC", Width: 10},
		}, 10),
		spinner:    ui.NouveauSpinner(),
		hauteurMax: 10,
	}
}

// Pas d'écran d'accueil : l'application s'ouvre sur la connexion.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.spinner.Tick, m.formulaireConnexion())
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
		m.hauteurMax = max(3, msg.Height-24)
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
			// Pas encore connecté : il n'y a pas d'écran où revenir.
			if m.admin.ID == 0 {
				return m, tea.Quit
			}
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
			m.admin = model.Utilisateur{}
		}
		if m.admin.ID == 0 {
			// Connexion refusée ou session expirée : le formulaire revient, avec l'erreur en dessous.
			cmd := m.formulaireConnexion()
			m.flash = ui.Erreur(msg.err)
			return cmd, true
		}
		m.flash = ui.Erreur(msg.err)
	case connecteMsg:
		m.chargement = false
		m.admin = model.Utilisateur(msg)
		m.ecran = ecranMenu
		m.flash = ui.Succes("Connecté en tant que " + m.admin.Email)
	case deconnecteMsg:
		m.chargement = false
		m.admin = model.Utilisateur{}
		cmd := m.formulaireConnexion()
		m.flash = ui.Succes("Déconnecté.")
		return cmd, true
	case commandesMsg:
		m.chargement = false
		m.commandes = msg.liste
		ui.RemplirTableau(&m.tableCommandes, lignesCommandes(m.commandes))
		m.ajusterTableaux()
		m.afficherInfo(msg.info)
	case utilisateursMsg:
		m.chargement = false
		m.utilisateurs = msg.liste
		ui.RemplirTableau(&m.tableUtilisateurs, lignesUtilisateurs(m.utilisateurs))
		m.ajusterTableaux()
		m.afficherInfo(msg.info)
	case produitsMsg:
		m.chargement = false
		m.produits = msg.liste
		ui.RemplirTableau(&m.tableProduits, lignesProduits(m.produits))
		m.ajusterTableaux()
		m.afficherInfo(msg.info)
	case categoriesMsg:
		m.chargement = false
		return m.formulaireProduit(msg), true
	case donneesCommandeMsg:
		m.chargement = false
		m.commandes = msg.commandes
		ui.RemplirTableau(&m.tableCommandes, lignesCommandes(m.commandes))
		m.ajusterTableaux()
		return m.formulaireNouvelleCommande(msg.utilisateurs, msg.produits), true
	default:
		return nil, false
	}
	return nil, true
}

func (m *Model) toucheEcran(msg tea.KeyPressMsg) tea.Cmd {
	// Clavier ignoré tant que le serveur n'a pas confirmé la connexion.
	if m.admin.ID == 0 {
		return nil
	}
	switch m.ecran {
	case ecranMenu:
		switch m.menu.Update(msg) {
		case 0:
			m.ecran = ecranCommandes
			return m.chargerCommandes()
		case 1:
			m.ecran = ecranUtilisateurs
			return m.chargerUtilisateurs()
		case 2:
			m.ecran = ecranProduits
			return m.chargerProduits()
		case 3:
			return m.preparerNouvelleCommande()
		case 4:
			// L'erreur est ignorée : même si le serveur ne répond pas, le jeton est oublié
			// et on revient à la connexion (la session expire seule côté serveur).
			return m.lancer(func() tea.Msg {
				_ = m.api.Deconnecter()
				return deconnecteMsg{}
			})
		}
	case ecranCommandes:
		return m.toucheCommandes(msg)
	case ecranUtilisateurs:
		return m.toucheUtilisateurs(msg)
	case ecranProduits:
		return m.toucheProduits(msg)
	}
	return nil
}

func (m *Model) View() tea.View {
	var titre, contenu, aide string
	switch m.ecran {
	case ecranFormulaire:
		titre = m.formTitre
		contenu = m.form.View()
		aide = "échap retour • ctrl+c quitter"
	case ecranMenu:
		titre = "Tableau de bord"
		contenu = m.menu.View()
		aide = "↑/↓ naviguer • entrée valider • ctrl+c quitter"
	case ecranCommandes:
		titre, contenu, aide = m.vueCommandes()
	case ecranUtilisateurs:
		titre, contenu, aide = m.vueUtilisateurs()
	case ecranProduits:
		titre, contenu, aide = m.vueProduits()
	}

	flash := m.flash
	if m.chargement {
		flash = m.spinner.View() + " Chargement..."
	}
	return ui.Vue(ui.Page("Administration", titre, contenu, flash, aide, m.barreEtat()))
}

func (m *Model) barreEtat() string {
	if m.admin.Email == "" {
		return ""
	}
	return "Administrateur : " + m.admin.Email
}

func (m *Model) formulaireConnexion() tea.Cmd {
	var email, mdp string
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Email administrateur").Value(&email).Validate(ui.Obligatoire),
		huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&mdp).Validate(ui.Obligatoire),
	))
	return m.ouvrirFormulaire("Connexion administrateur", form, ecranMenu, func() tea.Cmd {
		return m.lancer(appel(func() (tea.Msg, error) {
			u, err := m.api.Connecter(email, mdp)
			if err != nil {
				return nil, err
			}
			// Le serveur bloque déjà les routes admin ; ce refus évite d'ouvrir un menu inutilisable.
			if u.Role != model.RoleAdmin {
				if err := m.api.Deconnecter(); err != nil {
					return nil, fmt.Errorf("%w (déconnexion : %v)", ErrPasAdmin, err)
				}
				return nil, ErrPasAdmin
			}
			return connecteMsg(u), nil
		}))
	})
}

func (m *Model) ajusterTableaux() {
	ui.AjusterHauteur(&m.tableCommandes, m.hauteurMax)
	ui.AjusterHauteur(&m.tableUtilisateurs, m.hauteurMax)
	ui.AjusterHauteur(&m.tableProduits, m.hauteurMax)
}

func (m *Model) afficherInfo(info string) {
	if info != "" {
		m.flash = ui.Succes(info)
	}
}

func aideTouches(touches ...string) string {
	return strings.Join(touches, " • ")
}
