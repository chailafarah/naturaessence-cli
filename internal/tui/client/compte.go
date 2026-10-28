package client

import (
	"errors"

	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"naturaessence-cli/internal/tui/ui"
)

func validerMotDePasse(s string) error {
	if len(s) < 6 {
		return errors.New("6 caractères minimum")
	}
	return nil
}

func (m *Model) formulaireConnexion() tea.Cmd {
	var email, mdp string
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email).Validate(ui.Obligatoire),
		huh.NewInput().Title("Mot de passe").EchoMode(huh.EchoModePassword).Value(&mdp).Validate(ui.Obligatoire),
	))
	return m.ouvrirFormulaire("Connexion", form, ecranAccueil, func() tea.Cmd {
		return m.lancer(appel(func() (tea.Msg, error) {
			u, err := m.api.Connecter(email, mdp)
			return connecteMsg(u), err
		}))
	})
}

func (m *Model) formulaireInscription() tea.Cmd {
	var email, mdp, mdp2 string
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email).Validate(ui.Obligatoire),
		huh.NewInput().Title("Mot de passe").Description("6 caractères minimum").
			EchoMode(huh.EchoModePassword).Value(&mdp).Validate(validerMotDePasse),
		huh.NewInput().Title("Confirmer le mot de passe").EchoMode(huh.EchoModePassword).Value(&mdp2).
			Validate(func(s string) error {
				if s != mdp {
					return errors.New("les mots de passe ne correspondent pas")
				}
				return nil
			}),
	))
	return m.ouvrirFormulaire("Créer un compte", form, ecranAccueil, func() tea.Cmd {
		return m.lancer(appel(func() (tea.Msg, error) {
			message, err := m.api.Inscrire(email, mdp)
			return inscritMsg{email: email, message: message}, err
		}))
	})
}

// email est prérempli après une inscription.
func (m *Model) formulaireConfirmation(email string) tea.Cmd {
	var code string
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email).Validate(ui.Obligatoire),
		huh.NewInput().Title("Code de confirmation").Description("Code à 6 chiffres reçu par email").
			CharLimit(6).Value(&code).Validate(ui.Obligatoire),
	))
	return m.ouvrirFormulaire("Confirmer mon inscription", form, ecranAccueil, func() tea.Cmd {
		return m.lancer(appel(func() (tea.Msg, error) {
			message, err := m.api.Confirmer(email, code)
			return infoMsg(message), err
		}))
	})
}

func (m *Model) formulaireOubli() tea.Cmd {
	var email string
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Email du compte").Value(&email).Validate(ui.Obligatoire),
	))
	return m.ouvrirFormulaire("Mot de passe oublié", form, ecranAccueil, func() tea.Cmd {
		return m.lancer(appel(func() (tea.Msg, error) {
			message, err := m.api.DemanderReinit(email)
			return codeEnvoyeMsg{email: email, message: message}, err
		}))
	})
}

func (m *Model) formulaireReinit(email string) tea.Cmd {
	var code, mdp string
	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email).Validate(ui.Obligatoire),
		huh.NewInput().Title("Code reçu par email").CharLimit(6).Value(&code).Validate(ui.Obligatoire),
		huh.NewInput().Title("Nouveau mot de passe").EchoMode(huh.EchoModePassword).Value(&mdp).
			Validate(validerMotDePasse),
	))
	return m.ouvrirFormulaire("Réinitialiser le mot de passe", form, ecranAccueil, func() tea.Cmd {
		return m.lancer(appel(func() (tea.Msg, error) {
			message, err := m.api.Reinitialiser(email, code, mdp)
			return infoMsg(message), err
		}))
	})
}
