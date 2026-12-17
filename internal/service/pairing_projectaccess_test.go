// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// A token pairing applies the project rules a token mint applies: a project
// hidden from its creator is one it cannot name, whether by key or by ID, and
// a pinned creator cannot reach outside its pin. Each refusal is the one
// CreateToken gives, so pairing is no way around them.
func TestATokenPairingCannotReachAProjectHiddenFromItsCreator(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)
	keeper := seedTaskActor(t, f.l, f.scope, "keeper", "", core.ScopeTokenAdmin, core.ScopeTaskRead)
	pinned := seedTaskActor(t, f.l, f.scope, "pinned", "", core.ScopeTokenAdmin, core.ScopeTaskRead)
	pinned.ProjectID, pinned.TokenID = f.infra.ID, "pinned-token"

	for _, tc := range []struct {
		name    string
		by      *core.Actor
		project string
	}{
		{"hidden by key", keeper, "secret"},
		{"hidden by id", keeper, f.secret.ID},
		{"outside the pin", pinned, "secret"},
	} {
		ctx := taskContext(tc.by)
		_, pairErr := f.l.CreatePairing(ctx, core.CreatePairingInput{Name: "phone-" + tc.by.Handle,
			Scopes: []core.Scope{core.ScopeTaskRead}, ProjectID: tc.project})
		_, mintErr := f.l.CreateToken(ctx, core.CreateTokenInput{Name: "cli-" + tc.by.Handle,
			Scopes: []core.Scope{core.ScopeTaskRead}, ProjectID: tc.project})
		if pairErr == nil || mintErr == nil {
			t.Errorf("%s: pairing = %v, minting = %v; want both refused", tc.name, pairErr, mintErr)
			continue
		}
		if core.KindOf(pairErr) != core.KindOf(mintErr) {
			t.Errorf("%s: pairing refused as %v, minting as %v", tc.name, pairErr, mintErr)
		}
	}

	issued, err := f.l.CreatePairing(taskContext(keeper), core.CreatePairingInput{Name: "phone-open",
		Scopes: []core.Scope{core.ScopeTaskRead}, ProjectID: "infra"})
	if err != nil {
		t.Fatalf("pairing a token for a project the creator sees: %v", err)
	}
	if issued.ProjectID != f.infra.ID {
		t.Errorf("pairing pinned to %q, want infra", issued.ProjectID)
	}
}

// The token a pairing mints follows its owner's grants the way any token
// does: redeemed for a person kept out of a restricted project, it does not
// see that project.
func TestAPairedTokenFollowsItsOwnersGrants(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)
	issued, err := f.l.CreatePairing(f.admin, core.CreatePairingInput{ActorID: "mo", Name: "mo-phone",
		Scopes: []core.Scope{core.ScopeTaskRead, core.ScopeProjectRead}})
	if err != nil {
		t.Fatalf("pairing mo: %v", err)
	}
	got, err := f.l.RedeemPairing(loginContext(f.scope), core.RedeemPairingInput{Code: issued.Code})
	if err != nil {
		t.Fatalf("redeeming: %v", err)
	}
	if got.Token.ActorID != f.moA.ID {
		t.Fatalf("the paired token acts as %q, want mo", got.Token.ActorID)
	}
	tok := &core.Actor{ID: got.Token.ActorID, TenantID: f.scope.TenantID, Kind: core.ActorUser, Handle: "mo",
		Scopes: got.Token.Scopes, TokenID: got.Token.ID}
	if _, err := f.l.GetProject(taskContext(tok), "secret"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("mo's paired token reads a restricted project mo holds no grant on: %v", err)
	}
	if _, err := f.l.GetProject(taskContext(tok), "infra"); err != nil {
		t.Errorf("mo's paired token lost an open project: %v", err)
	}
}
