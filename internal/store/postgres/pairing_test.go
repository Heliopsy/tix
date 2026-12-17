// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// TestPairingsRoundTripAndAreTakenOnceOnPostgres pins every column of a pairing
// on this engine, that a take hands it back once, and that an expired one is
// neither read nor taken.
func TestPairingsRoundTripAndAreTakenOnceOnPostgres(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	other := seed(t, s, clk, "other")
	now := clk.Now().UTC().Truncate(time.Second)
	tokenExpires := now.Add(30 * 24 * time.Hour)
	pairing := func(hash string) *store.Pairing {
		return &store.Pairing{Pairing: core.Pairing{Kind: core.PairingToken, ActorID: f.actor.ID,
			CreatedBy: f.actor.ID, TokenName: "phone", Scopes: []core.Scope{core.ScopeTaskRead, core.ScopeTaskClaim},
			ProjectID: f.project.ID, TokenExpiresAt: &tokenExpires, RequireClaim: true,
			CreatedAt: now, ExpiresAt: now.Add(core.PairingTTL)},
			CodeHash: hash, Method: core.LoginMethodPair, IssuedBy: f.actor.ID}
	}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.CreatePairing(ctx, pairing("taken"), now); err != nil {
			return err
		}
		return tx.CreatePairing(ctx, pairing("expires"), now)
	}); err != nil {
		t.Fatalf("writing: %v", err)
	}
	take := func(scope core.TenantScope, hash string, at time.Time) (*store.Pairing, error) {
		var out *store.Pairing
		err := s.Update(ctx, scope, func(tx store.Tx) error {
			var err error
			out, err = tx.TakePairing(ctx, hash, at)
			if core.IsKind(err, core.KindNotFound) {
				return nil
			}
			return err
		})
		return out, err
	}
	if got, err := take(other.scope, "taken", now); err != nil || got != nil {
		t.Fatalf("another tenant's take = %+v, %v; want not found", got, err)
	}
	got, err := take(f.scope, "taken", now.Add(time.Minute))
	if err != nil || got == nil {
		t.Fatalf("take = %+v, %v; want the pairing", got, err)
	}
	if got.Kind != core.PairingToken || got.ActorID != f.actor.ID || got.CreatedBy != f.actor.ID ||
		got.TokenName != "phone" || !slices.Equal(got.Scopes, []core.Scope{core.ScopeTaskRead, core.ScopeTaskClaim}) ||
		got.ProjectID != f.project.ID || got.TokenExpiresAt == nil || !got.TokenExpiresAt.Equal(tokenExpires) ||
		!got.RequireClaim || !got.CreatedAt.Equal(now) || !got.ExpiresAt.Equal(now.Add(core.PairingTTL)) ||
		got.CodeHash != "taken" || got.Method != core.LoginMethodPair || got.IssuedBy != f.actor.ID ||
		got.TenantID != f.tenant.ID || got.ID == "" {
		t.Errorf("take = %+v, want the pairing as written", got)
	}
	if again, err := take(f.scope, "taken", now.Add(time.Minute)); err != nil || again != nil {
		t.Errorf("a second take = %+v, %v; want not found", again, err)
	}
	at := now.Add(core.PairingTTL)
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		if _, err := tx.GetPairing(ctx, "expires", at); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("reading a pairing at its expiry = %v, want not found", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if late, err := take(f.scope, "expires", at); err != nil || late != nil {
		t.Errorf("a take at expiry = %+v, %v; want not found", late, err)
	}
}
