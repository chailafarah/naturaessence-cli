package model

import "testing"

func TestTTC(t *testing.T) {
	cas := map[int64]int64{0: 0, 100: 120, 545: 654, 1083: 1300}
	for ht, attendu := range cas {
		if got := TTC(ht); got != attendu {
			t.Errorf("TTC(%d) = %d, attendu %d", ht, got, attendu)
		}
	}
}

func TestFormatPrix(t *testing.T) {
	if got := FormatPrix(1999); got != "19,99 €" {
		t.Errorf("obtenu %q", got)
	}
	if got := FormatPrix(5); got != "0,05 €" {
		t.Errorf("obtenu %q", got)
	}
}

func TestTotalPanier(t *testing.T) {
	p := Panier{Lignes: []LignePanier{
		{Produit: Produit{PrixHT: 100}, Quantite: 2}, // 2 × 1,20 €
		{Produit: Produit{PrixHT: 545}, Quantite: 1}, // 6,54 €
	}}
	if got := p.TotalTTC(); got != 894 {
		t.Errorf("total = %d, attendu 894", got)
	}
}

func TestStatuts(t *testing.T) {
	tests := []struct {
		statut  string
		valide  bool
		libelle string
	}{
		{StatutEnAttente, true, "En attente"},
		{StatutPaye, true, "Payé"},
		{StatutEnLivraison, true, "En cours de livraison"},
		{StatutLivre, true, "Livré"},
		{StatutAnnule, true, "Annulé"},
		{"expedie", false, "expedie"},
		{"", false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.statut, func(t *testing.T) {
			if got := StatutValide(tt.statut); got != tt.valide {
				t.Errorf("StatutValide(%q) = %v, attendu %v", tt.statut, got, tt.valide)
			}
			if got := LibelleStatut(tt.statut); got != tt.libelle {
				t.Errorf("LibelleStatut(%q) = %q, attendu %q", tt.statut, got, tt.libelle)
			}
		})
	}
}

func TestTotalCommandeVide(t *testing.T) {
	if got := (Commande{}).TotalTTC(); got != 0 {
		t.Errorf("total d'une commande sans ligne = %d, attendu 0", got)
	}
}
