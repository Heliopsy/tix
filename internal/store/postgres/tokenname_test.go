// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// nameInUse asks one tenant's transaction whether a token name is taken.
func nameInUse(t *testing.T, s *Store, scope core.TenantScope, actorID, name string) bool {
	t.Helper()
	ctx := context.Background()
	var taken bool
	if err := s.View(ctx, scope, func(tx store.Tx) error {
		var err error
		taken, err = tx.TokenNameInUse(ctx, actorID, name)
		return err
	}); err != nil {
		t.Fatalf("TokenNameInUse: %v", err)
	}
	return taken
}

// putToken creates a token through the store, which is the only path that
// writes the hash.
func putToken(t *testing.T, s *Store, scope core.TenantScope, actorID, id, name string) {
	t.Helper()
	ctx := context.Background()
	tok := core.APIToken{ID: id, ActorID: actorID, Name: name,
		Scopes: []core.Scope{core.ScopeTaskRead}}
	if err := s.Update(ctx, scope, func(tx store.Tx) error {
		return tx.CreateToken(ctx, &tok, "hash-"+id)
	}); err != nil {
		t.Fatalf("creating token %q: %v", name, err)
	}
}

// TestTokenNameInUseOnPostgres is the same rule the SQLite suite pins, run
// against the other engine: the predicate and the partial index are written
// once in portable SQL, and this is what says the translation produced them.
func TestTokenNameInUseOnPostgres(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	mine := seed(t, s, clk, "acme")
	theirs := seed(t, s, clk, "beta")

	// Worth knowing what this half proves on this engine and what it does not.
	// Replacing the tenant-scoped builder with a hand-written query leaves it
	// passing, because row-level security filters the read anyway; the SQLite
	// suite is where dropping the scope is observable. Here it says the two
	// engines agree on the answer, not that the predicate carries the tenant.
	putToken(t, s, theirs.scope, theirs.actor.ID, "01PGAAAAAAAAAAAAAAAAAAAAAA", "ci")
	if nameInUse(t, s, mine.scope, mine.actor.ID, "ci") {
		t.Error("another tenant's token name reads as taken here")
	}

	putToken(t, s, mine.scope, mine.actor.ID, "01PGBBBBBBBBBBBBBBBBBBBBBB", "ci")
	if !nameInUse(t, s, mine.scope, mine.actor.ID, "ci") {
		t.Error("this tenant's own token name does not read as taken")
	}

	if err := s.Update(ctx, mine.scope, func(tx store.Tx) error {
		return tx.RevokeToken(ctx, "01PGBBBBBBBBBBBBBBBBBBBBBB", clk.Now())
	}); err != nil {
		t.Fatalf("RevokeToken: %v", err)
	}
	if nameInUse(t, s, mine.scope, mine.actor.ID, "ci") {
		t.Error("a revoked token still holds its name")
	}

	// The index has to agree with the predicate, or the service would refuse a
	// reissue the database would have accepted, or the other way round.
	putToken(t, s, mine.scope, mine.actor.ID, "01PGCCCCCCCCCCCCCCCCCCCCCC", "ci")
	err := s.Update(ctx, mine.scope, func(tx store.Tx) error {
		tok := core.APIToken{ID: "01PGDDDDDDDDDDDDDDDDDDDDDD", ActorID: mine.actor.ID,
			Name: "ci", Scopes: []core.Scope{core.ScopeTaskRead}}
		return tx.CreateToken(ctx, &tok, "hash-d")
	})
	if err == nil {
		t.Error("the database accepted a second live token named ci")
	}

	// Another actor of the same tenant may use the name: names are unique per
	// actor, so a name somebody else holds is neither refused nor disclosed.
	other := core.Actor{Kind: core.ActorAgent, Handle: "other-bot"}
	if err := s.Update(ctx, mine.scope, func(tx store.Tx) error { return tx.CreateActor(ctx, &other) }); err != nil {
		t.Fatal(err)
	}
	if nameInUse(t, s, mine.scope, other.ID, "ci") {
		t.Error("another actor's token name reads as taken")
	}
	putToken(t, s, mine.scope, other.ID, "01PGEEEEEEEEEEEEEEEEEEEEEE", "ci")
}
