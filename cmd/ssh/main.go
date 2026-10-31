// Commande ssh : donne accès aux applications client et admin par SSH, avec Wish.
package main

import (
	"context"
	"errors"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"

	"naturaessence-cli/internal/apiclient"
	"naturaessence-cli/internal/tui/admin"
	"naturaessence-cli/internal/tui/client"
)

func env(nom, defaut string) string {
	if v := os.Getenv(nom); v != "" {
		return v
	}
	return defaut
}

func main() {
	addr := env("SSH_ADDR", ":2222")
	apiURL := env("API_URL", "http://localhost:8080")

	// Un client HTTP par connexion : deux personnes en SSH ne partagent pas la même session.
	application := func(s ssh.Session) (tea.Model, []tea.ProgramOption) {
		api := apiclient.New(apiURL)
		if s.User() == "admin" {
			return admin.New(api), nil
		}
		return client.New(api), nil
	}

	srv, err := wish.NewServer(
		// Clé du serveur créée au premier lancement (dossier .ssh/, ignoré par Git).
		wish.WithHostKeyPath(".ssh/id_ed25519"),
		// Accès SSH ouvert à tous : la vraie connexion (email et mot de passe) se fait dans l'application.
		wish.WithPublicKeyAuth(func(ssh.Context, ssh.PublicKey) bool { return true }),
		wish.WithPasswordAuth(func(ssh.Context, string) bool { return true }),
		wish.WithIdleTimeout(30*time.Minute),
		// Les middlewares s'exécutent du dernier au premier.
		wish.WithMiddleware(
			bubbletea.Middleware(application),
			activeterm.Middleware(), // refuse les connexions sans terminal
			logging.Middleware(),
		),
	)
	if err != nil {
		log.Fatalf("création du serveur SSH : %v", err)
	}

	// Port ouvert avant le message : « démarré » ne s'affiche que si le port est libre.
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatalf("serveur SSH : %v", err)
	}
	log.Printf("Serveur SSH démarré sur %s (API : %s)", addr, apiURL)
	go func() {
		if err := srv.Serve(ln); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Fatalf("serveur SSH : %v", err)
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	log.Println("Arrêt du serveur SSH...")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
		log.Printf("arrêt : %v", err)
	}
}
