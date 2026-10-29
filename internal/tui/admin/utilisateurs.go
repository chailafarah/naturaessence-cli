package admin

import (
	"errors"
	"fmt"
	"strconv"

	"charm.land/bubbles/v2/table"
	tea "charm.land/bubbletea/v2"
	"charm.land/huh/v2"

	"naturaessence-cli/internal/api"
	"naturaessence-cli/internal/model"
	"naturaessence-cli/internal/tui/ui"
)

var ErrPropreRole = errors.New("vous ne pouvez pas retirer votre propre rôle administrateur")

func (m *Model) chargerUtilisateurs() tea.Cmd {
	return m.lancer(appel(func() (tea.Msg, error) {
		u, err := m.api.Utilisateurs()
		return utilisateursMsg{liste: u}, err
	}))
}

func lignesUtilisateurs(utilisateurs []model.Utilisateur) []table.Row {
	lignes := make([]table.Row, 0, len(utilisateurs))
	for _, u := range utilisateurs {
		confirme := "non"
		if u.Confirme {
			confirme = "oui"
		}
		lignes = append(lignes, table.Row{
			strconv.FormatInt(u.ID, 10), u.Email, u.Role, confirme, u.CreeLe.Local().Format("02/01/2006"),
		})
	}
	return lignes
}

func (m *Model) utilisateurSelectionne() (model.Utilisateur, bool) {
	i := m.tableUtilisateurs.Cursor()
	if i < 0 || i >= len(m.utilisateurs) {
		return model.Utilisateur{}, false
	}
	return m.utilisateurs[i], true
}

func (m *Model) actionPuisRecharger(action func() error, succes string) tea.Cmd {
	return m.lancer(appel(func() (tea.Msg, error) {
		if err := action(); err != nil {
			return nil, err
		}
		liste, err := m.api.Utilisateurs()
		return utilisateursMsg{liste: liste, info: succes}, err
	}))
}

func (m *Model) toucheUtilisateurs(msg tea.KeyPressMsg) tea.Cmd {
	u, ok := m.utilisateurSelectionne()
	switch msg.String() {
	case "esc":
		m.ecran = ecranMenu
		return nil
	case "r":
		return m.chargerUtilisateurs()
	case "n":
		return m.formulaireUtilisateur(model.Utilisateur{Role: model.RoleClient})
	case "e", "enter":
		if ok {
			return m.formulaireUtilisateur(u)
		}
		return nil
	case "c":
		if ok {
			if u.Confirme {
				m.flash = ui.StyleDiscret.Render(u.Email + " est déjà confirmé.")
				return nil
			}
			return m.actionPuisRecharger(func() error { return m.api.ConfirmerUtilisateur(u.ID) }, u.Email+" confirmé")
		}
		return nil
	case "x", "delete":
		if ok {
			return m.formulaireSuppression(u)
		}
		return nil
	}
	var cmd tea.Cmd
	m.tableUtilisateurs, cmd = m.tableUtilisateurs.Update(msg)
	return cmd
}

// Sans cette vérification, l'admin perdrait l'accès à l'application dès l'enregistrement.
func verifierRole(admin, cible model.Utilisateur, role string) error {
	if cible.ID == admin.ID && role != model.RoleAdmin {
		return ErrPropreRole
	}
	return nil
}

// ID à 0 : création ; sinon modification.
func (m *Model) formulaireUtilisateur(u model.Utilisateur) tea.Cmd {
	creation := u.ID == 0
	email, role := u.Email, u.Role
	var mdp string

	descriptionMdp := "6 caractères minimum"
	if !creation {
		descriptionMdp = "laisser vide pour ne pas le changer"
	}

	form := ui.Formulaire(huh.NewGroup(
		huh.NewInput().Title("Email").Value(&email).Validate(ui.Obligatoire),
		huh.NewInput().Title("Mot de passe").Description(descriptionMdp).
			EchoMode(huh.EchoModePassword).Value(&mdp).Validate(func(s string) error {
			if (creation || s != "") && len(s) < 6 {
				return errors.New("6 caractères minimum")
			}
			return nil
		}),
		huh.NewSelect[string]().Title("Rôle").Options(
			huh.NewOption("Client", model.RoleClient),
			huh.NewOption("Administrateur", model.RoleAdmin),
		).Value(&role).Validate(func(r string) error { return verifierRole(m.admin, u, r) }),
	))

	titre := "Modifier " + u.Email
	if creation {
		titre = "Nouvel utilisateur"
	}
	return m.ouvrirFormulaire(titre, form, ecranUtilisateurs, func() tea.Cmd {
		donnees := api.UtilisateurAdmin{Email: email, MotDePasse: mdp, Role: role}
		if creation {
			return m.actionPuisRecharger(func() error {
				_, err := m.api.CreerUtilisateur(donnees)
				return err
			}, "Utilisateur "+email+" créé (déjà confirmé)")
		}
		return m.actionPuisRecharger(func() error {
			return m.api.ModifierUtilisateur(u.ID, donnees)
		}, "Utilisateur "+email+" modifié")
	})
}

func (m *Model) formulaireSuppression(u model.Utilisateur) tea.Cmd {
	var confirmer bool
	form := ui.Formulaire(huh.NewGroup(
		huh.NewConfirm().Title("Supprimer " + u.Email + " ?").
			Description("Son panier et ses commandes seront aussi supprimés.").
			Affirmative("Supprimer").Negative("Annuler").Value(&confirmer),
	))
	return m.ouvrirFormulaire("Supprimer un utilisateur", form, ecranUtilisateurs, func() tea.Cmd {
		if !confirmer {
			return nil
		}
		return m.actionPuisRecharger(func() error { return m.api.SupprimerUtilisateur(u.ID) }, u.Email+" supprimé")
	})
}

func (m *Model) vueUtilisateurs() (string, string, string) {
	aide := aideTouches("↑/↓ naviguer", "n nouveau", "e modifier", "c confirmer", "x supprimer", "r rafraîchir", "échap retour")
	return fmt.Sprintf("Utilisateurs (%d)", len(m.utilisateurs)), m.tableUtilisateurs.View(), aide
}
