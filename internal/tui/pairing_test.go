// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/qr"
)

const testPairLink = "tix://pair?code=abcdefghijklmnopqrstuvwxyz0123456789ABCDEFG&server=https%3A%2F%2Ftix.example.com&tenant=acme&v=1"

// pairingFake records the pairings the account screen asks for.
type pairingFake struct {
	*accountFake
	paired []core.CreatePairingInput
}

func (f *pairingFake) CreatePairing(_ context.Context, in core.CreatePairingInput) (*core.IssuedPairing, error) {
	f.paired = append(f.paired, in)
	at := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	return &core.IssuedPairing{Pairing: core.Pairing{Kind: core.PairingSession, ActorHandle: "ada", TenantKey: "acme",
		CreatedAt: at, ExpiresAt: at.Add(core.PairingTTL)}, Code: "abc", Server: "https://tix.example.com",
		Link: testPairLink}, nil
}

func pairingModel(t *testing.T) (Model, *pairingFake) {
	t.Helper()
	m, acct := accountModel(t)
	svc := &pairingFake{accountFake: acct}
	m.svc = svc
	return m, svc
}

// The account screen pairs the reader's own sign-in from its add form, draws
// the link as text, and forgets the code when esc closes it.
func TestTheAccountScreenPairsTheMobileApp(t *testing.T) {
	m, svc := pairingModel(t)
	m.form = AccountAddForm(m.mayPerform, svc.totp)
	m, cmd := fill(t, m, map[string]string{"subject": addMobile})
	m = drainAccount(t, m, cmd)
	if len(svc.paired) != 1 || len(svc.paired[0].Scopes) != 0 || svc.paired[0].ActorID != "" {
		t.Fatalf("CreatePairing got %+v, want one sign-in pairing for the reader", svc.paired)
	}
	section := adminSection(t, m.Frame(), "connect the mobile app:")
	for _, want := range []string{testPairLink[:40], "works once", "@ada", "no colour"} {
		if !strings.Contains(section, want) {
			t.Errorf("the pairing does not draw %q:\n%s", want, section)
		}
	}
	if strings.Contains(m.status, "tix://pair") {
		t.Error("the link reached the status bar, where the next message replaces it")
	}

	m, _ = m.reduce(pressKey("esc"))
	if m.acct.pairing != nil || strings.Contains(m.Frame(), "tix://pair") {
		t.Error("esc left the pairing code on screen")
	}
}

// subjectsOf is what an account add form offers to add.
func subjectsOf(f Form) []string {
	for _, field := range f.Visible() {
		if field.Key == "subject" {
			return field.Options
		}
	}
	return nil
}

// A session running on an API token is not offered the mobile app, which the
// service would refuse it.
func TestTheAddFormOffersNoPairingToAToken(t *testing.T) {
	m, _ := pairingModel(t)
	m.actor.TokenID = "tok-ci"
	m, _ = m.reduce(pressKey("n"))
	if !m.form.Open() || slices.Contains(subjectsOf(m.form), addMobile) {
		t.Errorf("n over a token offered %v, want an add form without the mobile app", subjectsOf(m.form))
	}
}

// The add form offers the mobile app only to a reader who may pair.
func TestTheAddFormOffersTheMobileAppOnlyWhenPermitted(t *testing.T) {
	t.Parallel()
	may := func(method string) bool { return method != "CreatePairing" }
	if slices.Contains(subjectsOf(AccountAddForm(may, nil)), addMobile) {
		t.Error("the add form offers the mobile app to a reader who may not pair")
	}
	all := func(string) bool { return true }
	if !slices.Contains(subjectsOf(AccountAddForm(all, nil)), addMobile) {
		t.Error("the add form does not offer the mobile app")
	}
}

// The code drawn is exactly the half-block symbol qr renders for the link,
// indented, and only where colour is on and the whole symbol fits.
func TestPairingQRIsTheLinksSymbolWhereItFits(t *testing.T) {
	t.Parallel()
	symbol, err := qr.Encode(testPairLink)
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(symbol.Terminal(), "\n"), "\n")
	code, note := PairingQR(testPairLink, true, 200, 200)
	if note != "" || len(code) != len(want) {
		t.Fatalf("a roomy colour terminal drew %d lines, note %q; want %d", len(code), note, len(want))
	}
	for i := range want {
		if code[i] != "  "+want[i] {
			t.Fatalf("line %d = %q, want the symbol's %q", i, code[i], want[i])
		}
	}
	if code, note := PairingQR(testPairLink, true, 30, 200); code != nil || !strings.Contains(note, "at least") {
		t.Errorf("a narrow terminal got a code, note %q", note)
	}
	if code, note := PairingQR(testPairLink, false, 200, 200); code != nil || !strings.Contains(note, "no colour") {
		t.Errorf("a colourless terminal got a code, note %q", note)
	}
	if code, note := PairingQR("", true, 200, 200); code != nil || !strings.Contains(note, "--public-url") {
		t.Errorf("no link got a code, note %q", note)
	}
}

// The link is drawn as text whether or not a code could be.
func TestPairingViewAlwaysDrawsTheLink(t *testing.T) {
	t.Parallel()
	p := core.IssuedPairing{Pairing: core.Pairing{ActorHandle: "ada",
		ExpiresAt: time.Date(2026, 1, 1, 12, 10, 0, 0, time.UTC)}, Link: testPairLink}
	var text []string
	for _, l := range PairingView(p, nil, "no colour", output.TimeStyle{}) {
		text = append(text, l.Text)
	}
	joined := strings.Join(text, "\n")
	if !strings.Contains(joined, testPairLink) || !strings.Contains(joined, "no colour") {
		t.Errorf("the view without a code does not draw the link and the note:\n%s", joined)
	}
}
