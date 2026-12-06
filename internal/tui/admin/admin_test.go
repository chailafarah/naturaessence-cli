package admin

import (
	"errors"
	"testing"
	"time"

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

func TestCategories(t *testing.T) {
	existantes := []string{"Beurres", "Hydrolats"}
	options := optionsCategories(existantes)
	if len(options) != 3 || options[0].Value != "Beurres" || options[2].Value != nouvelleCategorie {
		t.Errorf("options = %v", options)
	}
	tests := []struct {
		nom, choix, saisie, attendu string
	}{
		{"choisie dans la liste", "Hydrolats", "", "Hydrolats"},
		{"choix gardé malgré une ancienne saisie", "Hydrolats", "Savons", "Hydrolats"},
		{"nouvelle", nouvelleCategorie, " Savons ", "Savons"},
		{"nouvelle déjà existante", nouvelleCategorie, "beurres", "Beurres"},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			if got := categorieChoisie(tt.choix, tt.saisie, existantes); got != tt.attendu {
				t.Errorf("obtenu %q, attendu %q", got, tt.attendu)
			}
		})
	}
}

func TestFormulaireProduit(t *testing.T) {
	m := nouveau()
	m.Update(connecteMsg(model.Utilisateur{ID: 1, Email: "admin@test.fr", Role: model.RoleAdmin}))
	m.ecran = ecranProduits
	m.Update(categoriesMsg{"Beurres"})
	if m.ecran != ecranFormulaire || m.formTitre != "Ajouter un produit" {
		t.Fatalf("écran %d « %s », attendu le formulaire du produit", m.ecran, m.formTitre)
	}
}

func TestLignesProduits(t *testing.T) {
	tests := []struct {
		nom     string
		produit model.Produit
		attendu []string
	}{
		{"prix avec centimes", model.Produit{Ref: "PDT-A1B2C3", Nom: "Huile de lavande", Categorie: "Huiles", PrixHT: 545},
			[]string{"PDT-A1B2C3", "Huile de lavande", "Huiles", "5,45 €", "6,54 €"}},
		{"prix rond", model.Produit{Ref: "PDT-D4E5F6", Nom: "Savon", Categorie: "Savons", PrixHT: 100},
			[]string{"PDT-D4E5F6", "Savon", "Savons", "1,00 €", "1,20 €"}},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			lignes := lignesProduits([]model.Produit{tt.produit})
			if len(lignes) != 1 || len(lignes[0]) != len(tt.attendu) {
				t.Fatalf("lignes = %v", lignes)
			}
			for i, v := range tt.attendu {
				if lignes[0][i] != v {
					t.Errorf("colonne %d = %q, attendu %q", i, lignes[0][i], v)
				}
			}
		})
	}
	if lignes := lignesProduits(nil); len(lignes) != 0 {
		t.Errorf("liste vide : %d lignes", len(lignes))
	}
}

func TestLignesCommandes(t *testing.T) {
	date := time.Date(2026, 11, 3, 14, 30, 0, 0, time.Local)
	lavande := model.Produit{PrixHT: 545}
	tests := []struct {
		nom      string
		commande model.Commande
		statut   string
		total    string
	}{
		{"payée, deux articles", model.Commande{Ref: "CMD-123456", Email: "a@test.fr", Date: date, Statut: model.StatutPaye,
			Lignes: []model.LignePanier{{Produit: lavande, Quantite: 2}}}, "Payé", "13,08 €"},
		{"annulée, sans ligne", model.Commande{Ref: "CMD-654321", Email: "b@test.fr", Date: date, Statut: model.StatutAnnule},
			"Annulé", "0,00 €"},
	}
	for _, tt := range tests {
		t.Run(tt.nom, func(t *testing.T) {
			lignes := lignesCommandes([]model.Commande{tt.commande})
			l := lignes[0]
			if l[0] != tt.commande.Ref || l[1] != tt.commande.Email || l[2] != "03/11/2026 14:30" {
				t.Errorf("début de ligne = %v", l[:3])
			}
			if l[3] != tt.statut || l[4] != tt.total {
				t.Errorf("statut %q total %q, attendu %q %q", l[3], l[4], tt.statut, tt.total)
			}
		})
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

func TestSessionExpiree(t *testing.T) {
	m := nouveau()
	m.Update(connecteMsg(model.Utilisateur{ID: 1, Email: "admin@test.fr", Role: model.RoleAdmin}))
	m.ecran = ecranCommandes
	m.Update(erreurMsg{apiclient.ErrSessionExpiree})
	if m.admin.ID != 0 || m.ecran != ecranFormulaire || m.formTitre != "Connexion administrateur" || m.flash == "" {
		t.Fatalf("admin %d, écran %d « %s », flash « %s » : attendu la connexion avec le message",
			m.admin.ID, m.ecran, m.formTitre, m.flash)
	}
}
