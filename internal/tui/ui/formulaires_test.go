package ui

import "testing"

func TestParsePrix(t *testing.T) {
	valides := map[string]int64{
		"":             0,
		"3":            300,
		"12,50":        1250,
		"12.5":         1250,
		"0,05":         5,
		" 4,99 ":       499,
		"10.":          1000,
		"999999999,99": 99999999999,
	}
	for saisie, attendu := range valides {
		got, err := ParsePrix(saisie)
		if err != nil || got != attendu {
			t.Errorf("ParsePrix(%q) = %d, %v ; attendu %d", saisie, got, err, attendu)
		}
	}
	refuses := []string{"abc", "-1", "+5", "1,234", "1,-5", "1,+5", ",5", "1.2.3", "1 000", "1234567890"}
	for _, saisie := range refuses {
		if _, err := ParsePrix(saisie); err == nil {
			t.Errorf("ParsePrix(%q) devrait être refusé", saisie)
		}
	}
}

func TestValiderQuantite(t *testing.T) {
	for _, s := range []string{"1", "12", "999"} {
		if err := ValiderQuantite(s); err != nil {
			t.Errorf("ValiderQuantite(%q) : %v", s, err)
		}
	}
	for _, s := range []string{"0", "-3", "1000", "abc", ""} {
		if ValiderQuantite(s) == nil {
			t.Errorf("ValiderQuantite(%q) devrait être refusé", s)
		}
	}
}
