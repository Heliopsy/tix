// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import "testing"

func TestSignUpPolicyAcceptsOnlyListedDomainsInDomainsMode(t *testing.T) {
	domains := SignUpPolicy{Mode: SignUpDomains, Domains: []string{"example.org"}}
	open := SignUpPolicy{Mode: SignUpOpen}
	cases := []struct {
		policy SignUpPolicy
		email  string
		want   bool
	}{
		{domains, "ada@example.org", true},
		{domains, "Ada@EXAMPLE.org", true},
		{domains, "ada@elsewhere.org", false},
		{domains, "ada@sub.example.org", false},
		{domains, "ada@example.org.evil", false},
		{domains, "no-at-sign", false},
		{open, "ada@elsewhere.org", true},
	}
	for _, c := range cases {
		if got := c.policy.Accepts(c.email); got != c.want {
			t.Errorf("%s under %s: Accepts = %v, want %v", c.email, c.policy.Mode, got, c.want)
		}
	}
}
