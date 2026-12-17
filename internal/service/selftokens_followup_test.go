// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// A member minting a token under a name an admin rotates by cannot make the
// admin's rotation fail: the admin's own and their agents' tokens come first,
// then unowned agents', and a person's token only with --actor. Ambiguity
// within one of those tiers is still refused.
func TestRotationByNamePrefersTheCallersTokens(t *testing.T) {
	f := newSelfFixture(t)
	bossBot := f.agent(t, f.boss, "boss-bot")
	legacy := seedAgent(t, f.l, f.scope, "legacy")
	legacy2 := seedAgent(t, f.l, f.scope, "legacy2")
	boss := authContext(f.boss)
	f.mint(t, f.boss, core.CreateTokenInput{Name: "deploy", ActorID: bossBot.ID, Scopes: scopes(core.ScopeTaskRead)})
	f.mint(t, f.boss, core.CreateTokenInput{Name: "nightly", ActorID: legacy.ID, Scopes: scopes(core.ScopeTaskRead)})
	for _, name := range []string{"deploy", "nightly"} {
		f.mint(t, f.ada, core.CreateTokenInput{Name: name, Scopes: scopes(core.ScopeTaskRead)})
	}

	for name, want := range map[string]string{"deploy": bossBot.ID, "nightly": legacy.ID} {
		r, err := f.l.RotateToken(boss, name, core.RotateTokenInput{})
		if err != nil || r.ActorID != want {
			t.Errorf("the admin rotating %s past ada's squat = %+v, %v; want the token of %s", name, r, err, want)
		}
	}
	f.mint(t, f.ada, core.CreateTokenInput{Name: "solo", Scopes: scopes(core.ScopeTaskRead)})
	_, err := f.l.RotateToken(boss, "solo", core.RotateTokenInput{})
	wantRefused(t, "the admin naming ada's only token without --actor", err, core.KindNotFound, "")
	r, err := f.l.RotateToken(boss, "deploy", core.RotateTokenInput{ActorID: "ada"})
	if err != nil || r.ActorID != f.ada.ID {
		t.Errorf("the admin rotating ada's deploy with --actor = %+v, %v", r, err)
	}

	f.mint(t, f.boss, core.CreateTokenInput{Name: "shared", ActorID: legacy.ID, Scopes: scopes(core.ScopeTaskRead)})
	f.mint(t, f.boss, core.CreateTokenInput{Name: "shared", ActorID: legacy2.ID, Scopes: scopes(core.ScopeTaskRead)})
	_, err = f.l.RotateToken(boss, "shared", core.RotateTokenInput{})
	wantRefused(t, "two unowned agents named shared", err, core.KindConflict, "")
	twin := f.agent(t, f.boss, "boss-bot-2")
	f.mint(t, f.boss, core.CreateTokenInput{Name: "twin", ActorID: bossBot.ID, Scopes: scopes(core.ScopeTaskRead)})
	f.mint(t, f.boss, core.CreateTokenInput{Name: "twin", ActorID: twin.ID, Scopes: scopes(core.ScopeTaskRead)})
	_, err = f.l.RotateToken(boss, "twin", core.RotateTokenInput{})
	wantRefused(t, "two of the admin's agents named twin", err, core.KindConflict, "")
}
