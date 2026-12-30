// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

func TestTaskListingsFilterByLevel(t *testing.T) {
	f := seedLevels(t)
	ctx := context.Background()
	titles := func(filter core.TaskFilter) []string {
		var out []string
		if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
			tasks, err := tx.ListTasks(ctx, filter)
			for _, task := range tasks {
				out = append(out, task.Title)
			}
			return err
		}); err != nil {
			t.Fatal(err)
		}
		slices.Sort(out)
		return out
	}
	page := core.Page{Limit: 50, Sort: core.SortSeq, Direction: core.Ascending}
	if got := titles(core.TaskFilter{Levels: []core.AccessLevel{core.LevelConfidential}, Page: page}); !slices.Equal(got, []string{"beta high", "high"}) {
		t.Errorf("level confidential lists %v", got)
	}
	got := titles(core.TaskFilter{Exclude: core.TaskExclude{Levels: []core.AccessLevel{core.LevelConfidential}}, Page: page})
	if !slices.Equal(got, []string{"low", "sub"}) {
		t.Errorf("not level confidential lists %v", got)
	}
}

func TestLevelSettingsReadBackWhereTheyAreListed(t *testing.T) {
	f := seedLevels(t)
	ctx := context.Background()
	tok := core.APIToken{ActorID: f.actor.ID, Name: "capped", Scopes: []core.Scope{core.ScopeTaskRead},
		Ceiling: core.LevelInternal}
	if err := f.store.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.AddMember(ctx, &core.Membership{ActorID: f.actor.ID, Role: core.RoleMember,
			Ceiling: core.LevelPublic}); err != nil {
			return err
		}
		if err := tx.CreateToken(ctx, &tok, "hash-of-capped"); err != nil {
			return err
		}
		if err := tx.PutSCIMGroupRole(ctx, core.SCIMGroupRole{Group: "Eng", Role: core.RoleMember,
			Ceiling: core.LevelConfidential, CreatedAt: f.clock.Now()}); err != nil {
			return err
		}
		p, err := tx.GetProject(ctx, f.project.ID)
		if err != nil {
			return err
		}
		p.DefaultLevel = core.LevelRestricted
		return tx.UpdateProject(ctx, p)
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.store.View(ctx, f.scope, func(tx store.Tx) error {
		members, err := tx.ListMembers(ctx)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(members, func(m core.Membership) bool { return m.ActorID == f.actor.ID }); i < 0 ||
			members[i].Ceiling != core.LevelPublic {
			t.Errorf("listed members %+v", members)
		}
		if m, err := tx.GetMember(ctx, f.actor.ID); err != nil || m.Ceiling != core.LevelPublic {
			t.Errorf("GetMember: %v, %+v", err, m)
		}
		tokens, err := tx.ListTokens(ctx, f.actor.ID)
		if err != nil {
			return err
		}
		if i := slices.IndexFunc(tokens, func(k core.APIToken) bool { return k.ID == tok.ID }); i < 0 ||
			tokens[i].Ceiling != core.LevelInternal {
			t.Errorf("listed tokens %+v", tokens)
		}
		roles, err := tx.SCIMGroupRoles(ctx)
		if err != nil {
			return err
		}
		if len(roles) != 1 || roles[0].Ceiling != core.LevelConfidential {
			t.Errorf("SCIM group roles %+v", roles)
		}
		p, err := tx.GetProject(ctx, f.project.ID)
		if err != nil {
			return err
		}
		if p.DefaultLevel != core.LevelRestricted {
			t.Errorf("project default level %q, want restricted", p.DefaultLevel)
		}
		if p, err = tx.GetProject(ctx, f.beta.ID); err == nil && p.DefaultLevel != core.LevelInternal {
			t.Errorf("a new project's default level is %q, want internal", p.DefaultLevel)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAnSSOProviderKeepsItsCeilingMapping(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	p := core.SSOProvider{Key: "kc", Kind: core.SSOKindOIDC, DisplayName: "Keycloak", Enabled: true,
		DefaultRole: core.RoleViewer, Issuer: "https://id.example.com", ClientID: "tix",
		RoleMapping:    map[string]core.Role{"eng": core.RoleMember},
		CeilingMapping: map[string]core.AccessLevel{"eng": core.LevelInternal}}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error { return tx.CreateSSOProvider(ctx, &p) }); err != nil {
		t.Fatal(err)
	}
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		got, err := tx.GetSSOProvider(ctx, "kc")
		if err == nil && got.CeilingMapping["eng"] != core.LevelInternal {
			t.Errorf("ceiling mapping read back as %v", got.CeilingMapping)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAWebhookOwnerIsUpdated(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	hook := core.WebhookEndpoint{URL: "https://hooks.example.com/a", Secret: "s", EventTypes: []string{"*"}, Active: true}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		if err := tx.PutWebhook(ctx, &hook); err != nil {
			return err
		}
		hook.CreatedBy = f.actor.ID
		return tx.PutWebhook(ctx, &hook)
	}); err != nil {
		t.Fatal(err)
	}
	if err := s.View(ctx, f.scope, func(tx store.Tx) error {
		got, err := tx.GetWebhook(ctx, hook.ID)
		if err == nil && got.CreatedBy != f.actor.ID {
			t.Errorf("owner after the update is %q", got.CreatedBy)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}
