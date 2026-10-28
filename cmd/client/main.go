// Commande client : application terminal des clients.
package main

import (
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"

	"naturaessence-cli/internal/apiclient"
	"naturaessence-cli/internal/tui/client"
)

func main() {
	defaut := "http://localhost:8080"
	if v := os.Getenv("API_URL"); v != "" {
		defaut = v
	}
	url := flag.String("api", defaut, "adresse de l'API HTTP")
	flag.Parse()

	app := client.New(apiclient.New(*url))
	if _, err := tea.NewProgram(app).Run(); err != nil {
		fmt.Fprintln(os.Stderr, "erreur :", err)
		os.Exit(1)
	}
}
