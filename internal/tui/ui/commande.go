package ui

import (
	"fmt"
	"strings"

	"naturaessence-cli/internal/model"
)

func DetailCommande(c model.Commande) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s · %s · %s\n", c.Ref, c.Date.Local().Format("02/01/2006 15:04"), Badge(c.Statut))
	if c.Statut == model.StatutAnnule && c.RaisonAnnul != "" {
		b.WriteString(StyleErreur.Render("Raison : "+c.RaisonAnnul) + "\n")
	}
	for _, l := range c.Lignes {
		fmt.Fprintf(&b, "  • %d × %s  %s\n", l.Quantite, l.Produit.Nom, StyleDiscret.Render(model.FormatPrix(l.TotalTTC())))
	}
	b.WriteString("Total TTC : " + StyleTotal.Render(model.FormatPrix(c.TotalTTC())))
	return StyleCadre.Render(b.String())
}
