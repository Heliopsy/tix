// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"strings"
	"testing"
	"time"
)

func TestAPairingLinkReadsBackWhatItCarries(t *testing.T) {
	const code = "Zm9vYmFyLWJhei1xdXV4LTAxMjM0NTY3ODktYWJjZGVm_-"
	link := PairingLink("https://tix.example.com/team one", "acme", code)
	if !strings.HasPrefix(link, "tix://pair?") || !strings.Contains(link, "v=1") {
		t.Fatalf("link = %q, want a version 1 tix://pair link", link)
	}
	got, err := ParsePairingLink(link)
	if err != nil {
		t.Fatalf("reading %q back: %v", link, err)
	}
	want := PairingLinkParts{Server: "https://tix.example.com/team one", Tenant: "acme", Code: code}
	if got != want {
		t.Errorf("read back %+v, want %+v", got, want)
	}
}

func TestAPairingLinkNeedsAServerAndACode(t *testing.T) {
	if got := PairingLink("", "acme", "code"); got != "" {
		t.Errorf("a link without a server = %q, want none", got)
	}
	if got := PairingLink("https://tix.example.com", "acme", ""); got != "" {
		t.Errorf("a link without a code = %q, want none", got)
	}
}

func TestOnlyAVersionOnePairLinkIsRead(t *testing.T) {
	for name, link := range map[string]string{
		"later version": "tix://pair?v=2&server=https%3A%2F%2Ftix.example.com&tenant=acme&code=abc",
		"no version":    "tix://pair?server=https%3A%2F%2Ftix.example.com&tenant=acme&code=abc",
		"other host":    "tix://task?v=1&server=https%3A%2F%2Ftix.example.com&tenant=acme&code=abc",
		"other scheme":  "https://pair?v=1&server=https%3A%2F%2Ftix.example.com&tenant=acme&code=abc",
		"no code":       "tix://pair?v=1&server=https%3A%2F%2Ftix.example.com&tenant=acme",
		"no server":     "tix://pair?v=1&tenant=acme&code=abc",
		"script server": "tix://pair?v=1&server=javascript%3Aalert(1)&tenant=acme&code=abc",
		"ftp server":    "tix://pair?v=1&server=ftp%3A%2F%2Ftix.example.com&tenant=acme&code=abc",
	} {
		if _, err := ParsePairingLink(link); !IsKind(err, KindInvalid) {
			t.Errorf("%s: reading %q = %v, want invalid", name, link, err)
		}
	}
}

func TestIssuedPairingAtBuildsTheLinkOnTheServerRoot(t *testing.T) {
	p := IssuedPairing{Pairing: Pairing{TenantKey: "acme"}, Code: "abc"}
	p.At(" https://tix.example.com/ ")
	if p.Server != "https://tix.example.com" {
		t.Errorf("server = %q, want the root without a trailing slash", p.Server)
	}
	got, err := ParsePairingLink(p.Link)
	if err != nil || got.Server != p.Server || got.Code != "abc" || got.Tenant != "acme" {
		t.Errorf("link %q reads back %+v, %v", p.Link, got, err)
	}
}

func TestASignInPairingRefusesTokenFields(t *testing.T) {
	at := time.Now()
	for name, in := range map[string]CreatePairingInput{
		"name":          {Name: "phone"},
		"project":       {ProjectID: "ops"},
		"expiry":        {ExpiresAt: &at},
		"require claim": {RequireClaim: true},
	} {
		if in.Kind() != PairingSession {
			t.Fatalf("%s: kind = %q, want session without scopes", name, in.Kind())
		}
		if err := in.Validate(); !IsKind(err, KindInvalid) {
			t.Errorf("%s on a sign-in pairing = %v, want invalid", name, err)
		}
	}
	in := CreatePairingInput{Scopes: []Scope{ScopeTaskRead}, Name: "phone", ProjectID: "ops", RequireClaim: true}
	if in.Kind() != PairingToken || in.Validate() != nil {
		t.Errorf("a token pairing = %q, %v; want token, valid", in.Kind(), in.Validate())
	}
	if tok := in.Token("fallback"); tok.Name != "phone" || tok.ProjectID != "ops" || !tok.RequireClaim {
		t.Errorf("token input = %+v, want the pairing's fields", tok)
	}
}
