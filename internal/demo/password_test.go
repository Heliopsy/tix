// SPDX-License-Identifier: AGPL-3.0-or-later

package demo

import "testing"

// TestEachSeedMakesItsOwnPassword: a password printed in the documentation
// opens every demo store anybody leaves reachable, so a seed given none makes
// one up, reports it, and the next seed makes another.
func TestEachSeedMakesItsOwnPassword(t *testing.T) {
	first := newTarget(t).seed(t, MinDays)
	second := newTarget(t).seed(t, MinDays)
	a, b := first.Credentials[0].Password, second.Credentials[0].Password
	if a == "tix-demo-password" || b == "tix-demo-password" {
		t.Fatal("a seed given no password used the published one")
	}
	if a == b {
		t.Fatalf("two seeds both made the password %q", a)
	}
	for _, c := range first.Credentials {
		if c.Password != a {
			t.Errorf("%s was given %q, want the one password the seed reports, %q", c.Email, c.Password, a)
		}
	}
}
