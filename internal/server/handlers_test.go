package server

import "testing"

func TestValiderEmail(t *testing.T) {
	for _, email := range []string{"bob@test.fr", " Bob@Test.fr ", "a.b+c@sous.domaine.fr"} {
		if err := validerEmail(email); err != nil {
			t.Errorf("%q refusé : %v", email, err)
		}
	}
	// Le nom affiché est refusé : sinon un même email donnerait plusieurs comptes.
	for _, email := range []string{"", "bob", "bob@", "Bob <bob@test.fr>", "<bob@test.fr>", "a@test.fr, b@test.fr"} {
		if err := validerEmail(email); err == nil {
			t.Errorf("%q accepté", email)
		}
	}
}
