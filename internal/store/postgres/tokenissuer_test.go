// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// TestTheTokenIssuerRoundTripsOnPostgres reads api_tokens.issued_by back on
// this engine.
func TestTheTokenIssuerRoundTripsOnPostgres(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	boss := core.Actor{Kind: core.ActorAgent, Handle: "boss"}
	tok := core.APIToken{ActorID: f.actor.ID, Name: "bot", Scopes: []core.Scope{core.ScopeTaskRead}}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.CreateActor(ctx, &boss); err != nil {
			return err
		}
		tok.IssuedBy = boss.ID
		return tx.CreateToken(ctx, &tok, "hash-bot")
	}); err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		got, err := tx.GetTokenByHash(ctx, "hash-bot")
		if err != nil {
			return err
		}
		if got.IssuedBy != boss.ID {
			t.Errorf("issued_by read back %q, want %q", got.IssuedBy, boss.ID)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
