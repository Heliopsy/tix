// SPDX-License-Identifier: AGPL-3.0-or-later

package server_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/server"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/store/sqlite"
	"github.com/heliopsy/tix/internal/store/sqlite/sqlitetest"
)

// A disabled account has sessions and tokens in every tenant it belongs to,
// and a transaction can revoke them in one tenant only, so the lookups behind
// every request read the disabled state themselves. Disabling the actor in
// its tenant alone has the same effect there.
func TestCredentialsOfADisabledPersonStopAtOnce(t *testing.T) {
	cases := []struct {
		name    string
		disable func(ctx context.Context, tx store.Tx, user *core.User, actor *core.Actor) error
	}{
		{"account disabled", func(ctx context.Context, tx store.Tx, user *core.User, _ *core.Actor) error {
			now := time.Now()
			user.DisabledAt = &now
			return tx.UpdateUser(ctx, user, "")
		}},
		{"actor disabled in its tenant", func(ctx context.Context, tx store.Tx, _ *core.User, actor *core.Actor) error {
			now := time.Now()
			actor.DisabledAt = &now
			return tx.UpdateActor(ctx, actor)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			st, err := sqlite.Open(sqlitetest.Path(t), clock.NewFakeAt())
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = st.Close() })
			if err := st.Migrate(ctx); err != nil {
				t.Fatal(err)
			}
			tenant := core.Tenant{Key: "acme", Name: "Acme"}
			if err := st.Unscoped(ctx, func(u store.UnscopedTx) error { return u.CreateTenant(ctx, &tenant) }); err != nil {
				t.Fatal(err)
			}
			scope := core.TenantScope{TenantID: tenant.ID}
			user := &core.User{Email: "pat@example.com"}
			actor := &core.Actor{Kind: core.ActorUser, Handle: "pat"}
			token := &core.APIToken{Name: "pat", Scopes: []core.Scope{core.ScopeTaskRead}}
			if err := st.Update(ctx, scope, func(tx store.Tx) error {
				if err := tx.CreateUser(ctx, user, ""); err != nil {
					return err
				}
				actor.UserID = user.ID
				if err := tx.CreateActor(ctx, actor); err != nil {
					return err
				}
				if err := tx.AddMember(ctx, &core.Membership{ActorID: actor.ID, Role: core.RoleMember}); err != nil {
					return err
				}
				if err := tx.CreateSession(ctx, actor.ID, "session-hash", time.Now().Add(time.Hour), core.SessionOrigin{}); err != nil {
					return err
				}
				token.ActorID = actor.ID
				return tx.CreateToken(ctx, token, "token-hash")
			}); err != nil {
				t.Fatal(err)
			}

			creds := server.NewStoreCredentials(st, core.SessionPolicy{})
			pinned := core.WithTenant(ctx, scope)
			if s, err := creds.SessionByHash(pinned, "session-hash"); err != nil || s == nil {
				t.Fatalf("session before disabling = %+v, %v; want it found", s, err)
			}
			if err := st.Update(ctx, scope, func(tx store.Tx) error { return tc.disable(ctx, tx, user, actor) }); err != nil {
				t.Fatal(err)
			}
			if s, err := creds.SessionByHash(pinned, "session-hash"); !auth.IsWithdrawn(err) || s != nil {
				t.Errorf("session after disabling = %+v, %v; want none, withdrawn", s, err)
			}
			if tok, err := creds.TokenByHash(pinned, "token-hash"); !auth.IsWithdrawn(err) || tok != nil {
				t.Errorf("token after disabling = %+v, %v; want none, withdrawn", tok, err)
			}
		})
	}
}

// A token is minted under its person's role, and the role can change or go
// afterwards. The lookup narrows the token to what the membership grants now,
// and refuses it once there is no membership, so offboarding or demoting
// somebody reaches every token they minted. A token acting as an agent holds
// what it was minted with.
func TestATokenFollowsItsPersonsMembership(t *testing.T) {
	ctx := context.Background()
	st, err := sqlite.Open(sqlitetest.Path(t), clock.NewFakeAt())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = st.Close() })
	if err := st.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	tenant := core.Tenant{Key: "acme", Name: "Acme"}
	if err := st.Unscoped(ctx, func(u store.UnscopedTx) error { return u.CreateTenant(ctx, &tenant) }); err != nil {
		t.Fatal(err)
	}
	scope := core.TenantScope{TenantID: tenant.ID}
	user := &core.User{Email: "pat@example.com"}
	person := &core.Actor{Kind: core.ActorUser, Handle: "pat"}
	agent := &core.Actor{Kind: core.ActorAgent, Handle: "bot"}
	all := []core.Scope{core.ScopeAll, core.ScopeAccountRead}
	if err := st.Update(ctx, scope, func(tx store.Tx) error {
		if err := tx.CreateUser(ctx, user, ""); err != nil {
			return err
		}
		person.UserID = user.ID
		if err := tx.CreateActor(ctx, person); err != nil {
			return err
		}
		if err := tx.CreateActor(ctx, agent); err != nil {
			return err
		}
		if err := tx.AddMember(ctx, &core.Membership{ActorID: person.ID, Role: core.RoleAdmin}); err != nil {
			return err
		}
		if err := tx.CreateToken(ctx, &core.APIToken{Name: "cli", ActorID: person.ID, Scopes: all}, "person-hash"); err != nil {
			return err
		}
		return tx.CreateToken(ctx, &core.APIToken{Name: "bot", ActorID: agent.ID,
			Scopes: []core.Scope{core.ScopeAll}}, "agent-hash")
	}); err != nil {
		t.Fatal(err)
	}
	creds := server.NewStoreCredentials(st, core.SessionPolicy{})
	pinned := core.WithTenant(ctx, scope)
	setRole := func(role core.Role) {
		t.Helper()
		if err := st.Update(ctx, scope, func(tx store.Tx) error {
			if err := tx.RemoveMember(ctx, person.ID); err != nil {
				return err
			}
			if role == "" {
				return nil
			}
			return tx.AddMember(ctx, &core.Membership{ActorID: person.ID, Role: role})
		}); err != nil {
			t.Fatal(err)
		}
	}
	scopesOf := func(hash string) []core.Scope {
		t.Helper()
		tok, err := creds.TokenByHash(pinned, hash)
		if err != nil || tok == nil {
			t.Fatalf("token %s = %+v, %v; want it found", hash, tok, err)
		}
		return tok.Scopes
	}
	same := func(got, want []core.Scope) bool {
		if len(got) != len(want) {
			return false
		}
		for _, s := range want {
			if !slices.Contains(got, s) {
				return false
			}
		}
		return true
	}

	if got := scopesOf("person-hash"); !same(got, all) {
		t.Errorf("an admin's token = %v, want %v", got, all)
	}
	for _, role := range []core.Role{core.RoleMember, core.RoleViewer} {
		setRole(role)
		want := append(role.Scopes(), core.ScopeAccountRead)
		if got := scopesOf("person-hash"); !same(got, want) {
			t.Errorf("the token after demotion to %s = %v, want %v", role, got, want)
		}
	}
	setRole("")
	if tok, err := creds.TokenByHash(pinned, "person-hash"); !auth.IsWithdrawn(err) || tok != nil {
		t.Errorf("the token after removal = %+v, %v; want none, withdrawn", tok, err)
	}
	if got := scopesOf("agent-hash"); !same(got, []core.Scope{core.ScopeAll}) {
		t.Errorf("an agent's token = %v, want what it was minted with", got)
	}
}
