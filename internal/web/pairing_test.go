// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// pairCode returns the pairing card of a page, the one element that carries
// the code, so an assertion reads it rather than the page around it.
func pairCode(t *testing.T, page string) string {
	t.Helper()
	return between(t, page, `<section class="card pair-code"`, "</section>")
}

// The settings screen offers to connect the app, and its answer is the one
// response that draws the code: as a QR code and as the link it holds.
func TestSettingsPairsTheReadersOwnSignIn(t *testing.T) {
	f := newFixture(t)
	b := f.as("alice")
	settings := b.page("/settings")
	if !strings.Contains(settings, `action="/settings/pair"`) {
		t.Fatal("settings offers no way to connect the mobile app")
	}
	if strings.Contains(settings, "tix://pair") {
		t.Fatal("settings draws a pairing code nobody asked for")
	}
	resp := b.post("/settings/pair", url.Values{})
	if resp.Header.Get("Referrer-Policy") != "no-referrer" {
		t.Errorf("Referrer-Policy = %q, want no-referrer on a page holding a code", resp.Header.Get("Referrer-Policy"))
	}
	wantStatus(t, resp, http.StatusOK)
	card := pairCode(t, body(t, resp))
	if !strings.Contains(card, "<svg") || !strings.Contains(card, "tix://pair?") {
		t.Fatalf("the pairing card draws no QR code or no link:\n%s", card)
	}
	if again := b.page("/settings"); strings.Contains(again, "tix://pair") {
		t.Error("settings draws the code again after it was shown")
	}
}

// A browser signed in with a token cannot pair a person's sign-in, and the
// settings screen says so instead of offering a button the service refuses.
func TestSettingsOffersNoSignInPairingToAToken(t *testing.T) {
	f := newFixture(t)
	page := f.as("token").page("/settings")
	section := between(t, page, `id="mobile"`, "</section>")
	if strings.Contains(section, `action="/settings/pair"`) || !strings.Contains(section, "Sign in to pair the app") {
		t.Errorf("settings over a token offers the pairing or does not say why not:\n%s", section)
	}
}

// The actor screen pairs a token for a service account, behind the same
// right as minting one, and only its creator sees the code.
func TestTheActorScreenPairsAServiceAccount(t *testing.T) {
	f := newFixture(t)
	agent := seedAgent(t, f, f.tenantA.ID, "ci")
	path := "/actors/" + agent.ID

	if page := f.as("alice").page(path); !strings.Contains(page, `action="`+path+`/pair"`) {
		t.Fatal("an admin's actor screen for an agent offers no pairing")
	}
	if page := f.as("viewer").page(path); strings.Contains(page, `action="`+path+`/pair"`) {
		t.Error("a viewer's actor screen offers a pairing the service would refuse")
	}

	form := url.Values{"name": {"ci-phone"}, "scopes": {"task:read"}, "expires": {"30d"}}
	refused := f.as("viewer").post(path+"/pair", form)
	if strings.Contains(body(t, refused), "tix://pair") {
		t.Fatal("a viewer was shown a pairing code for the agent")
	}

	resp := f.as("alice").post(path+"/pair", url.Values{"name": {"ci-phone"}, "scopes": {"task:read"},
		"expires": {"30d"}})
	wantStatus(t, resp, http.StatusOK)
	page := body(t, resp)
	card := pairCode(t, page)
	if !strings.Contains(card, "tix://pair?") || !strings.Contains(page, "ci-phone") {
		t.Fatalf("pairing ci drew no code naming the token:\n%s", card)
	}
	if again := f.as("alice").page(path); strings.Contains(again, "tix://pair") {
		t.Error("the actor screen draws the code again after it was shown")
	}
}

// The token form's second button pairs the token it describes instead of
// showing its value.
func TestTheTokenFormPairsTheTokenItDescribes(t *testing.T) {
	f := newFixture(t)
	b := f.as("alice")
	b.page("/admin/tokens")
	resp := b.post("/admin/tokens/pair", url.Values{"name": {"phone"}, "scopes": {"task:read"}, "expires": {"30d"}})
	wantStatus(t, resp, http.StatusOK)
	page := body(t, resp)
	if card := pairCode(t, page); !strings.Contains(card, "tix://pair?") {
		t.Fatalf("pairing from the token form drew no code:\n%s", card)
	}
	if strings.Contains(page, "tix_") && strings.Contains(page, `class="secret"`) {
		t.Error("pairing from the token form also showed a token value")
	}
}
