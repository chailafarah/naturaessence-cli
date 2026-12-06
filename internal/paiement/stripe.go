package paiement

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/stripe/stripe-go/v87"
)

var ErrCleStripe = errors.New("clé Stripe refusée : une clé de test (sk_test_...) est attendue")

// Stripe refuse les numéros de carte envoyés directement par un programme.
// En mode test, chaque carte de test a un identifiant à envoyer à la place.
var cartesTest = map[string]string{
	"4242424242424242": "pm_card_visa",
	"5555555555554444": "pm_card_mastercard",
	"4000000000000002": "pm_card_visa_chargeDeclined",
	"4000000000009995": "pm_card_visa_chargeDeclinedInsufficientFunds",
}

// PayeurStripe paie avec Stripe en mode test : aucun argent réel n'est débité.
type PayeurStripe struct {
	client *stripe.Client
}

func NouveauPayeurStripe(cle string) (*PayeurStripe, error) {
	return nouveauPayeurStripe(cle, stripe.APIURL)
}

// url permet aux tests de remplacer Stripe par un faux serveur.
func nouveauPayeurStripe(cle, url string) (*PayeurStripe, error) {
	if !strings.HasPrefix(cle, "sk_test_") {
		return nil, ErrCleStripe
	}
	// 6 s : la réponse doit arriver avant la fin du délai de 10 s des applications.
	backends := stripe.NewBackendsWithConfig(&stripe.BackendConfig{
		URL:               stripe.String(url),
		HTTPClient:        &http.Client{Timeout: 6 * time.Second},
		MaxNetworkRetries: stripe.Int64(0),
		LeveledLogger:     &stripe.LeveledLogger{Level: stripe.LevelNull},
	})
	return &PayeurStripe{client: stripe.NewClient(cle, stripe.WithBackends(backends))}, nil
}

func (p *PayeurStripe) Payer(ctx context.Context, refPanier string, montant int64, c Carte) (string, error) {
	moyen, ok := cartesTest[nettoyer(c.Numero)]
	if !ok {
		return "", CarteError{Champ: "numéro", Message: "utilisez une carte de test Stripe, par exemple 4242 4242 4242 4242"}
	}
	if montant < 50 {
		return "", ErrMontant
	}

	params := &stripe.PaymentIntentCreateParams{
		Amount:        stripe.Int64(montant), // en centimes, comme nos prix
		Currency:      stripe.String("eur"),
		PaymentMethod: stripe.String(moyen),
		Confirm:       stripe.Bool(true),
		Description:   stripe.String("Panier " + refPanier),
		// Pas de page web à ouvrir : tout se passe dans le terminal.
		AutomaticPaymentMethods: &stripe.PaymentIntentCreateAutomaticPaymentMethodsParams{
			Enabled:        stripe.Bool(true),
			AllowRedirects: stripe.String(string(stripe.PaymentIntentAutomaticPaymentMethodsAllowRedirectsNever)),
		},
	}
	// Même clé : Stripe renvoie le premier paiement au lieu d'en créer un deuxième.
	params.SetIdempotencyKey(fmt.Sprintf("%s-%d-%s", refPanier, montant, moyen))

	intent, err := p.client.V1PaymentIntents.Create(ctx, params)
	if err != nil {
		var stripeErr *stripe.Error
		if errors.As(err, &stripeErr) && stripeErr.Type == stripe.ErrorTypeCard {
			return "", ErrRefuse
		}
		return "", fmt.Errorf("%w : %w", ErrIndisponible, err)
	}
	if intent.Status != stripe.PaymentIntentStatusSucceeded {
		return "", ErrRefuse
	}
	return intent.ID, nil
}
