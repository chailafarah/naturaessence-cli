package paiement

import (
	"context"
	"errors"
)

var (
	ErrRefuse       = errors.New("paiement refusé par la banque")
	ErrMontant      = errors.New("le montant minimum d'un paiement est de 0,50 €")
	ErrIndisponible = errors.New("service de paiement indisponible, réessayez")
)

// Payeur débite la carte et renvoie l'identifiant du paiement.
// refPanier évite de payer deux fois le même panier.
type Payeur interface {
	Payer(ctx context.Context, refPanier string, montant int64, c Carte) (string, error)
}

// PayeurSimule accepte toute carte valide : utilisé sans clé Stripe.
type PayeurSimule struct{}

func (PayeurSimule) Payer(context.Context, string, int64, Carte) (string, error) {
	return "", nil
}
