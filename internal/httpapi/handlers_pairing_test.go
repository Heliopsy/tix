// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// A pairing is created by a signed-in caller and redeemed by nobody in
// particular: the redeem route takes no credential, answers the token once,
// and refuses a used code exactly as it refuses one that never existed.
func TestAPairingIsRedeemedOnceWithoutACredential(t *testing.T) {
	f := newFixture(t)
	resp := f.do(http.MethodPost, wire.RoutePairings, f.hostA, f.tokenA,
		core.CreatePairingInput{Scopes: []core.Scope{core.ScopeTaskRead}})
	if resp.StatusCode != http.StatusCreated || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("creating a pairing answered %d, Cache-Control %q; want 201, no-store: %s",
			resp.StatusCode, resp.Header.Get("Cache-Control"), readBody(t, resp))
	}
	var issued core.IssuedPairing
	decodeBody(t, resp, &issued)
	link, err := core.ParsePairingLink(issued.Link)
	if err != nil {
		t.Fatalf("the answered link %q does not read back: %v", issued.Link, err)
	}
	if link.Server != "http://"+f.hostA || link.Tenant != "acme" || link.Code != issued.Code {
		t.Errorf("link = %+v, want the request's origin, tenant acme and the code", link)
	}

	resp = f.do(http.MethodPost, wire.RoutePairRedeem, f.hostA, "", core.RedeemPairingInput{Code: link.Code})
	if resp.StatusCode != http.StatusOK || resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("redeeming answered %d, Cache-Control %q: %s", resp.StatusCode,
			resp.Header.Get("Cache-Control"), readBody(t, resp))
	}
	if len(resp.Cookies()) != 0 {
		t.Errorf("redeeming set cookies %v; the app keeps what the body says", resp.Cookies())
	}
	var got core.PairingResult
	decodeBody(t, resp, &got)
	if got.Kind != core.PairingToken || got.Token == nil || got.Token.Token == "" ||
		got.Token.ActorID != f.actorA.ID || got.TenantKey != "acme" {
		t.Fatalf("redeemed %+v, want a token for alice in acme", got)
	}

	used := f.do(http.MethodPost, wire.RoutePairRedeem, f.hostA, "", core.RedeemPairingInput{Code: link.Code})
	usedText := bodyText(t, used)
	unknown := f.do(http.MethodPost, wire.RoutePairRedeem, f.hostA, "",
		core.RedeemPairingInput{Code: strings.Repeat("x", len(link.Code))})
	unknownText := bodyText(t, unknown)
	if used.StatusCode != http.StatusUnauthorized || unknown.StatusCode != http.StatusUnauthorized {
		t.Fatalf("a used code answered %d and an unknown one %d, want 401 for both",
			used.StatusCode, unknown.StatusCode)
	}
	if usedText != unknownText {
		t.Errorf("a used code answered %q and an unknown one %q; they must not be told apart", usedText, unknownText)
	}
}

// Creating a pairing needs a credential, as every other write does.
func TestCreatingAPairingNeedsACredential(t *testing.T) {
	f := newFixture(t)
	resp := f.do(http.MethodPost, wire.RoutePairings, f.hostA, "", nil)
	_ = resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Errorf("an anonymous pairing answered %d, want 401", resp.StatusCode)
	}
}
