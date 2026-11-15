package client

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"naturaessence-cli/internal/apiclient"
	"naturaessence-cli/internal/model"
)

func touche(m *Model, s string) tea.Cmd {
	_, cmd := m.Update(tea.KeyPressMsg{Code: []rune(s)[0], Text: s})
	return cmd
}

func TestNavigationAccueil(t *testing.T) {
	m := New(apiclient.New("http://localhost:0"))
	touche(m, "2")
	if m.ecran != ecranFormulaire || m.formTitre != "Créer un compte" {
		t.Fatalf("touche 2 : écran %d « %s », attendu le formulaire d'inscription", m.ecran, m.formTitre)
	}
	m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.ecran != ecranAccueil {
		t.Fatalf("échap : écran %d, attendu l'accueil", m.ecran)
	}
	if cmd := touche(m, "q"); cmd == nil {
		t.Fatal("q sur l'accueil doit quitter")
	} else if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("q sur l'accueil doit renvoyer tea.Quit")
	}
}

func TestFiltreDepuisSaisie(t *testing.T) {
	f, err := filtreDepuisSaisie(" huile ", "", "Hydrolats", "", "10,50", "", "7")
	if err != nil {
		t.Fatal(err)
	}
	if f.Nom != "huile" || f.Categorie != "Hydrolats" || f.PrixMax != 1050 || f.TTCMax != 700 || f.PrixMin != 0 {
		t.Fatalf("filtre inattendu : %+v", f)
	}
	if _, err := filtreDepuisSaisie("", "", "", "abc", "", "", ""); err == nil {
		t.Fatal("un prix invalide doit être refusé")
	}
}

// Rouvrir la recherche puis valider sans rien toucher doit garder le même filtre.
func TestSaisiePrixConserveLeFiltre(t *testing.T) {
	for centimes, attendu := range map[int64]string{0: "", 5: "0,05", 700: "7,00", 1050: "10,50"} {
		if got := saisiePrix(centimes); got != attendu {
			t.Errorf("saisiePrix(%d) = %q ; attendu %q", centimes, got, attendu)
		}
	}
	avant := model.FiltreProduit{Nom: "huile", PrixMin: 450, PrixMax: 1050, TTCMin: 5, TTCMax: 700}
	apres, err := filtreDepuisSaisie(avant.Nom, avant.Description, avant.Categorie,
		saisiePrix(avant.PrixMin), saisiePrix(avant.PrixMax), saisiePrix(avant.TTCMin), saisiePrix(avant.TTCMax))
	if err != nil {
		t.Fatal(err)
	}
	if apres != avant {
		t.Fatalf("filtre modifié : %+v ; attendu %+v", apres, avant)
	}
}

func TestDescriptionFiltre(t *testing.T) {
	if got := descriptionFiltre(model.FiltreProduit{}); got != "aucun filtre" {
		t.Fatalf("obtenu %q", got)
	}
	got := descriptionFiltre(model.FiltreProduit{Nom: "huile", TTCMax: 700})
	if !strings.Contains(got, "nom~huile") || !strings.Contains(got, "TTC …–7,00 €") {
		t.Fatalf("obtenu %q", got)
	}
}

func TestQuantitePanier(t *testing.T) {
	for _, s := range []string{"0", "5", "999"} {
		if err := validerNouvelleQuantite(s); err != nil {
			t.Errorf("%q : %v", s, err)
		}
	}
	for _, s := range []string{"-1", "1000", "abc"} {
		if validerNouvelleQuantite(s) == nil {
			t.Errorf("%q devrait être refusé", s)
		}
	}
	m := New(apiclient.New("http://localhost:0"))
	if cmd := m.modifierQuantite(1, 1000); cmd != nil || m.flash == "" {
		t.Fatal("au-delà du maximum : aucun appel au serveur et un message d'erreur attendu")
	}
}

func TestLignesPanier(t *testing.T) {
	p := model.Panier{Lignes: []model.LignePanier{{Produit: model.Produit{Nom: "Lavande", PrixHT: 545}, Quantite: 2}}}
	lignes := lignesPanier(p)
	if len(lignes) != 1 || lignes[0][1] != "2" || lignes[0][2] != "6,54 €" || lignes[0][3] != "13,08 €" {
		t.Fatalf("ligne inattendue : %v", lignes)
	}
}

func connecte() *Model {
	m := New(apiclient.New("http://localhost:0"))
	m.Update(connecteMsg(model.Utilisateur{ID: 1, Email: "a@test.fr"}))
	return m
}

// Après une déconnexion, rien du compte précédent ne reste dans l'application.
func TestDeconnexionOublieLeCompte(t *testing.T) {
	m := connecte()
	m.filtre = model.FiltreProduit{Nom: "huile"}
	m.Update(commandesMsg{{Ref: "CMD-AAAAAA"}})
	m.Update(panierMsg(model.Panier{Lignes: []model.LignePanier{{Quantite: 2}}}))

	m.Update(deconnecteMsg{})
	if m.ecran != ecranAccueil || m.utilisateur.ID != 0 {
		t.Fatalf("écran %d, utilisateur %d : attendu l'accueil sans utilisateur", m.ecran, m.utilisateur.ID)
	}
	if len(m.commandes) != 0 || len(m.tableCommandes.Rows()) != 0 || len(m.panier.Lignes) != 0 {
		t.Errorf("il reste %d commandes, %d lignes affichées, %d lignes de panier",
			len(m.commandes), len(m.tableCommandes.Rows()), len(m.panier.Lignes))
	}
	if m.filtre != (model.FiltreProduit{}) {
		t.Errorf("filtre conservé : %+v", m.filtre)
	}
}

func TestSessionExpireeRetourAccueil(t *testing.T) {
	m := connecte()
	m.ecran = ecranPanier
	m.Update(erreurMsg{apiclient.ErrSessionExpiree})
	if m.ecran != ecranAccueil || m.utilisateur.ID != 0 || m.flash == "" {
		t.Fatalf("écran %d, utilisateur %d, flash « %s » : attendu l'accueil avec le message", m.ecran, m.utilisateur.ID, m.flash)
	}
}

// Tant que le serveur n'a pas répondu, + et - sont ignorés : pas de quantité envoyée deux fois.
func TestPanierUneModificationALaFois(t *testing.T) {
	m := connecte()
	m.Update(panierMsg(model.Panier{Lignes: []model.LignePanier{{Produit: model.Produit{ID: 3}, Quantite: 1}}}))
	m.ecran = ecranPanier

	if cmd := touche(m, "+"); cmd == nil {
		t.Fatal("+ doit lancer une modification")
	}
	if !m.chargement {
		t.Fatal("la modification doit afficher le chargement")
	}
	for _, s := range []string{"+", "-", "x"} {
		if cmd := touche(m, s); cmd != nil {
			t.Errorf("%s pendant le chargement doit être ignoré", s)
		}
	}
}
