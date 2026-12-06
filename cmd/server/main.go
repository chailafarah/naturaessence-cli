// Commande server : lance l'API HTTP.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"naturaessence-cli/internal/paiement"
	"naturaessence-cli/internal/server"
	"naturaessence-cli/internal/store"
)

func env(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

// Adresse de la base : DATABASE_URL si elle est fournie, sinon construite avec DB_HOST et DB_PASSWORD.
// net/url encode le mot de passe : il peut contenir @, / ou #, qui casseraient une URL écrite à la main.
func adresseBase() string {
	if v := os.Getenv("DATABASE_URL"); v != "" {
		return v
	}
	u := url.URL{
		Scheme:   "postgres",
		User:     url.UserPassword("naturaessence", env("DB_PASSWORD", "naturaessence")),
		Host:     env("DB_HOST", "localhost:5434"),
		Path:     "naturaessence",
		RawQuery: "sslmode=disable",
	}
	return u.String()
}

// Stripe si une clé de test est fournie, sinon paiement simulé.
func choisirPayeur(cle string) (paiement.Payeur, error) {
	if cle == "" {
		return paiement.PayeurSimule{}, nil
	}
	return paiement.NouveauPayeurStripe(cle)
}

func main() {
	dsn := adresseBase()
	addr := env("HTTP_ADDR", ":8080")

	cleStripe := os.Getenv("STRIPE_SECRET_KEY")
	payeur, err := choisirPayeur(cleStripe)
	if err != nil {
		log.Fatal(err)
	}
	if cleStripe == "" {
		log.Println("Paiement simulé (pas de clé Stripe)")
	} else {
		log.Println("Paiement avec Stripe en mode test")
	}

	// 10 s maximum pour se connecter et préparer la base.
	ctxDemarrage, annuler := context.WithTimeout(context.Background(), 10*time.Second)
	defer annuler()

	st, err := store.Ouvrir(ctxDemarrage, dsn)
	if err != nil {
		log.Fatalf("base de données : %v", err)
	}
	defer st.Fermer()

	if err := st.Migrer(ctxDemarrage); err != nil {
		log.Fatal(err)
	}
	if err := st.Initialiser(ctxDemarrage, env("ADMIN_EMAIL", "admin@naturaessence.local"), env("ADMIN_PASSWORD", "admin123")); err != nil {
		log.Fatal(err)
	}

	// Délais : une connexion bloquée ne reste pas ouverte indéfiniment.
	httpServer := &http.Server{
		Addr:              addr,
		Handler:           server.New(st, server.ExpediteurLog{}, payeur),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Port ouvert avant le message : « démarrée » ne s'affiche que si le port est libre.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("serveur HTTP : %v", err)
	}
	log.Printf("API HTTP démarrée sur %s", addr)
	go func() {
		if err := httpServer.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("serveur HTTP : %v", err)
		}
	}()

	// Arrêt propre sur Ctrl+C : les requêtes en cours se terminent.
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Arrêt du serveur...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		log.Printf("arrêt : %v", err)
	}
}
