package admin

import (
	"errors"
	"testing"

	tea "charm.land/bubbletea/v2"

	"naturaessence-cli/internal/apiclient"
	"naturaessence-cli/internal/model"
)

func nouveau() *Model {
	m := New(apiclient.New("http://localhost:0"))
	m.Init()
	return m
}

func TestConnexionAuDemarrage(t *testing.T) {
	m := nouveau()
	if m.ecran != ecranFormulaire || m.formTitre != "Connexion administrateur" {
		t.Fatalf("démarrage : écran %d « %s », attendu la connexion", m.ecran, m.formTitre)
	}
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if cmd == nil {
		t.Fatal("échap avant connexion doit quitter")
	}
	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("échap avant connexion doit quitter")
	}
}

func TestConnexionRefusee(t *testing.T) {
	m := nouveau()
	m.Update(erreurMsg{ErrPasAdmin})
	if m.ecran != ecranFormulaire || m.flash == "" {
		t.Fatalf("après refus : écran %d, flash « %s », attendu le formulaire avec l'erreur", m.ecran, m.flash)
	}
}

func TestNavigationMenu(t *testing.T) {
	m := nouveau()
	m.Update(connecteMsg(model.Utilisateur{ID: 1, Email: "admin@test.fr", Role: model.RoleAdmin}))
	if m.ecran != ecranMenu {
		t.Fatalf("après connexion : écran %d, attendu le menu", m.ecran)
	}
	attendus := map[string]ecran{"1": ecranCommandes, "2": ecranUtilisateurs, "3": ecranProduits}
	for touche, voulu := range attendus {
		m.ecran = ecranMenu
		m.Update(tea.KeyPressMsg{Code: []rune(touche)[0], Text: touche})
		if m.ecran != voulu {
			t.Errorf("touche %s : écran %d, attendu %d", touche, m.ecran, voulu)
		}
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.ecran != ecranMenu {
		t.Errorf("échap : écran %d, attendu le menu", m.ecran)
	}
}

func TestVerifierRole(t *testing.T) {
	admin := model.Utilisateur{ID: 1, Role: model.RoleAdmin}
	autre := model.Utilisateur{ID: 2, Role: model.RoleAdmin}
	if err := verifierRole(admin, admin, model.RoleClient); !errors.Is(err, ErrPropreRole) {
		t.Errorf("retirer son propre rôle : %v, attendu ErrPropreRole", err)
	}
	if err := verifierRole(admin, admin, model.RoleAdmin); err != nil {
		t.Errorf("garder son rôle : %v", err)
	}
	if err := verifierRole(admin, autre, model.RoleClient); err != nil {
		t.Errorf("rétrograder un autre admin : %v", err)
	}
}

func TestLignesSaisies(t *testing.T) {
	lignes, err := lignesSaisies([]int64{4, 7}, []string{" 2 ", "1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(lignes) != 2 || lignes[0].ProduitID != 4 || lignes[0].Quantite != 2 || lignes[1].Quantite != 1 {
		t.Errorf("lignes = %+v", lignes)
	}
	if _, err := lignesSaisies([]int64{4}, []string{"deux"}); err == nil {
		t.Error("quantité « deux » acceptée")
	}
}

func TestValiderPrixHT(t *testing.T) {
	for _, s := range []string{"5,45", "12", "0.5"} {
		if err := validerPrixHT(s); err != nil {
			t.Errorf("%q refusé : %v", s, err)
		}
	}
	for _, s := range []string{"", "0", "abc", "-3"} {
		if err := validerPrixHT(s); err == nil {
			t.Errorf("%q accepté", s)
		}
	}
}

func TestLignesUtilisateurs(t *testing.T) {
	lignes := lignesUtilisateurs([]model.Utilisateur{
		{ID: 3, Email: "a@test.fr", Role: model.RoleClient, Confirme: true},
		{ID: 4, Email: "b@test.fr", Role: model.RoleClient},
	})
	if lignes[0][0] != "3" || lignes[0][3] != "oui" || lignes[1][3] != "non" {
		t.Errorf("lignes = %v", lignes)
	}
}
