// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// issuerPerson adds a person actor to the fixture's tenant.
func issuerPerson(t *testing.T, s *Store, f fixture) core.Actor {
	t.Helper()
	ctx := context.Background()
	u := core.User{Email: "boss@example.com"}
	a := core.Actor{Kind: core.ActorUser, Handle: "boss"}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.CreateUser(ctx, &u, ""); err != nil {
			return err
		}
		a.UserID = u.ID
		return tx.CreateActor(ctx, &a)
	}); err != nil {
		t.Fatal(err)
	}
	return a
}

func TestTheTokenIssuerRoundTrips(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	boss := issuerPerson(t, s, f)
	tok := core.APIToken{ActorID: f.actor.ID, Name: "bot", Scopes: []core.Scope{core.ScopeTaskRead}, IssuedBy: boss.ID}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error { return tx.CreateToken(ctx, &tok, "hash-bot") }); err != nil {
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

// TestTheIssuerOfAnOldTokenComesFromItsAuditEntry is the upgrade path: a
// token minted for an agent before the column existed answers to the person
// its audit entry names, and one the system or its own actor minted, or the
// tenant's SCIM token, to nobody.
func TestTheIssuerOfAnOldTokenComesFromItsAuditEntry(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	boss := issuerPerson(t, s, f)

	rewindTo(t, s, migrationNamed(t, "token_issuer")-1)
	audit := func(actorID, action, subject string) {
		t.Helper()
		if _, err := s.writer.ExecContext(ctx,
			`INSERT INTO audit_entries (tenant_id, actor_id, action, subject_type, subject_id, source, occurred_at)
			 VALUES (?, ?, ?, 'api_token', ?, 'cli', '2026-01-01T00:00:00Z')`,
			f.tenant.ID, actorID, action, subject); err != nil {
			t.Fatal(err)
		}
	}
	insertToken(t, s, f, "01ISAAAAAAAAAAAAAAAAAAAAAA", "by-boss")
	audit(boss.ID, "token.create", "01ISAAAAAAAAAAAAAAAAAAAAAA")
	insertToken(t, s, f, "01ISBBBBBBBBBBBBBBBBBBBBBB", "by-system")
	audit("system", "token.create", "01ISBBBBBBBBBBBBBBBBBBBBBB")
	insertToken(t, s, f, "01ISCCCCCCCCCCCCCCCCCCCCCC", "by-itself")
	audit(f.actor.ID, "token.create", "01ISCCCCCCCCCCCCCCCCCCCCCC")
	scim := core.Actor{Kind: core.ActorAgent, Handle: "scim"}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error { return tx.CreateActor(ctx, &scim) }); err != nil {
		t.Fatal(err)
	}
	if _, err := s.writer.ExecContext(ctx,
		`INSERT INTO scim_config (tenant_id, enabled, agent_id, updated_at) VALUES (?, 1, ?, '2026-01-01T00:00:00Z')`,
		f.tenant.ID, scim.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.writer.ExecContext(ctx,
		`INSERT INTO api_tokens (id, tenant_id, actor_id, name, token_hash, scopes, created_at)
		 VALUES ('01ISDDDDDDDDDDDDDDDDDDDDDD', ?, ?, 'scim', 'hash-scim', '["scim:provision"]', '2026-01-01T00:00:00Z')`,
		f.tenant.ID, scim.ID); err != nil {
		t.Fatal(err)
	}
	audit(boss.ID, "token.create", "01ISDDDDDDDDDDDDDDDDDDDDDD")
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migrating: %v", err)
	}

	want := map[string]string{
		"01ISAAAAAAAAAAAAAAAAAAAAAA": boss.ID,
		"01ISBBBBBBBBBBBBBBBBBBBBBB": "",
		"01ISCCCCCCCCCCCCCCCCCCCCCC": "",
		"01ISDDDDDDDDDDDDDDDDDDDDDD": "",
	}
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		for id, issuer := range want {
			tok, err := tx.GetToken(ctx, id)
			if err != nil {
				return err
			}
			if tok.IssuedBy != issuer {
				t.Errorf("token %s issued_by = %q, want %q", id, tok.IssuedBy, issuer)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
