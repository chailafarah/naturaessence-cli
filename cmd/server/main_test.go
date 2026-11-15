package main

import (
	"net/url"
	"testing"
)

// Un mot de passe avec des caractères d'URL doit ressortir intact une fois l'adresse relue.
func TestAdresseBase(t *testing.T) {
	t.Setenv("DATABASE_URL", "")
	t.Setenv("DB_HOST", "db:5432")
	t.Setenv("DB_PASSWORD", "p@ss/w#rd")

	u, err := url.Parse(adresseBase())
	if err != nil {
		t.Fatal(err)
	}
	mdp, _ := u.User.Password()
	if mdp != "p@ss/w#rd" || u.Host != "db:5432" || u.Path != "/naturaessence" {
		t.Errorf("mot de passe %q, hôte %q, base %q", mdp, u.Host, u.Path)
	}

	t.Setenv("DATABASE_URL", "postgres://autre")
	if got := adresseBase(); got != "postgres://autre" {
		t.Errorf("DATABASE_URL ignorée : %q", got)
	}
}
