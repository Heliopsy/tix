// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// instanceSeed is two tenants and one instance provider, the first tenant
// opted in to it beside a provider of its own.
type instanceSeed struct {
	a, b     fixture
	instance core.InstanceSSOProvider
	optIn    core.SSOProvider
	own      core.SSOProvider
}

func seedInstanceSSO(t *testing.T) instanceSeed {
	t.Helper()
	s, clk := newStore(t)
	f := instanceSeed{a: seed(t, s, clk, "acme"), b: seed(t, s, clk, "beta")}
	ctx := context.Background()
	f.instance = core.InstanceSSOProvider{Key: "corp", Kind: core.SSOKindOIDC, DisplayName: "Corp", Enabled: true,
		Issuer: "https://id.example.com", ClientID: "tix", SealedSecret: "sealed", SecretNonce: "nonce",
		AllowedDomains: []string{"example.com"}}
	if err := s.Update(ctx, f.a.scope, func(tx store.Tx) error {
		if err := tx.CreateInstanceSSOProvider(ctx, &f.instance); err != nil {
			return err
		}
		f.optIn = core.SSOProvider{Key: "corp", Kind: core.SSOKindOIDC, DisplayName: "Corp", Enabled: true,
			DefaultRole: core.RoleMember, RoleMapping: map[string]core.Role{"eng": core.RoleAdmin},
			ProjectMapping: []core.SSOProjectMapping{{Group: "eng", Project: "alpha", ProjectID: f.a.project.ID,
				Role: core.ProjectRoleMember}},
			Instance: &core.SSOInstanceLink{ID: f.instance.ID}, Issuer: "https://leak.example", SealedSecret: "leak"}
		if err := tx.CreateSSOProvider(ctx, &f.optIn); err != nil {
			return err
		}
		f.own = core.SSOProvider{Key: "kc", Kind: core.SSOKindOIDC, DisplayName: "KC", Enabled: true,
			DefaultRole: core.RoleMember, Issuer: "https://kc.example.com", ClientID: "own"}
		return tx.CreateSSOProvider(ctx, &f.own)
	}); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestAnOptInIsFilledFromItsInstanceProvider(t *testing.T) {
	f := seedInstanceSSO(t)
	ctx := context.Background()
	if err := f.a.store.View(ctx, f.a.scope, func(tx store.Tx) error {
		got, err := tx.GetSSOProvider(ctx, "corp")
		if err != nil {
			return err
		}
		if got.Instance == nil || got.Instance.ID != f.instance.ID || got.Issuer != f.instance.Issuer ||
			got.ClientID != "tix" || got.SealedSecret != "sealed" || !got.Enabled ||
			len(got.Instance.AllowedDomains) != 1 {
			t.Errorf("opt-in = %+v, want the instance provider's settings", got)
		}
		if got.RoleMapping["eng"] != core.RoleAdmin || len(got.ProjectMapping) != 1 ||
			got.ProjectMapping[0].ProjectID != f.a.project.ID {
			t.Errorf("opt-in mapping = %v %v, want the tenant's own", got.RoleMapping, got.ProjectMapping)
		}
		byInstance, err := tx.GetSSOOptIn(ctx, f.instance.ID)
		if err != nil || byInstance.ID != f.optIn.ID {
			t.Errorf("GetSSOOptIn = %+v, %v; want the opt-in row", byInstance, err)
		}
		all, err := tx.ListSSOProviders(ctx)
		if err != nil || len(all) != 2 {
			t.Fatalf("ListSSOProviders = %d, %v; want the opt-in and the tenant's own", len(all), err)
		}
		for _, p := range all {
			if p.Key == "kc" && p.Instance != nil {
				t.Errorf("the tenant's own provider reads as an opt-in")
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	f.instance.Enabled = false
	if err := f.a.store.Update(ctx, f.a.scope, func(tx store.Tx) error {
		if err := tx.UpdateInstanceSSOProvider(ctx, &f.instance); err != nil {
			return err
		}
		got, err := tx.GetSSOProvider(ctx, "corp")
		if err != nil {
			return err
		}
		if got.Enabled || !got.Instance.TenantEnabled {
			t.Errorf("opt-in with the operator's switch off = enabled %v, tenant %v; want off, tenant on",
				got.Enabled, got.Instance.TenantEnabled)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAnOptInIsNotVisibleFromAnotherTenant(t *testing.T) {
	f := seedInstanceSSO(t)
	ctx := context.Background()
	if err := f.b.store.View(ctx, f.b.scope, func(tx store.Tx) error {
		if _, err := tx.GetSSOOptIn(ctx, f.instance.ID); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("GetSSOOptIn from beta = %v, want not found", err)
		}
		if _, err := tx.GetSSOProvider(ctx, f.optIn.ID); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("GetSSOProvider of acme's opt-in from beta = %v, want not found", err)
		}
		all, err := tx.ListSSOProviders(ctx)
		if err != nil || len(all) != 0 {
			t.Errorf("beta's providers = %+v, %v; want none", all, err)
		}
		instances, err := tx.ListInstanceSSOProviders(ctx)
		if err != nil || len(instances) != 1 {
			t.Errorf("beta's view of the instance providers = %d, %v; want the one", len(instances), err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestSourcedGrantsAndRolesStayInTheirTenant(t *testing.T) {
	f := seedInstanceSSO(t)
	ctx := context.Background()
	source := "sso:" + f.optIn.ID
	other := core.Project{Key: "beta2", Name: "Other", WorkflowID: f.a.workflow.ID}
	for _, fx := range []fixture{f.a, f.b} {
		if err := fx.store.Update(ctx, fx.scope, func(tx store.Tx) error {
			if err := tx.AddMember(ctx, &core.Membership{ActorID: fx.actor.ID, Role: core.RoleAdmin}); err != nil {
				return err
			}
			if err := tx.SetMemberRoleSource(ctx, fx.actor.ID, source, core.RoleMember); err != nil {
				return err
			}
			if err := tx.SetMappedCeiling(ctx, fx.actor.ID, core.LevelInternal, source); err != nil {
				return err
			}
			return tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: fx.project.ID, ActorID: fx.actor.ID,
				Role: core.ProjectRoleMember, Source: source})
		}); err != nil {
			t.Fatal(err)
		}
	}
	if err := f.a.store.Update(ctx, f.a.scope, func(tx store.Tx) error {
		other.WorkflowID = f.a.workflow.ID
		if err := tx.CreateProject(ctx, &other); err != nil {
			return err
		}
		if err := tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: other.ID, ActorID: f.a.actor.ID,
			Role: core.ProjectRoleManager}); err != nil {
			return err
		}
		got, base, err := tx.MemberRoleSource(ctx, f.a.actor.ID)
		if err != nil || got != source || base != core.RoleMember {
			t.Errorf("MemberRoleSource = %q %q %v, want %q member", got, base, err, source)
		}
		members, err := tx.SourcedMembers(ctx, source)
		if err != nil || len(members) != 1 || members[0].RoleBase != core.RoleMember ||
			members[0].CeilingSource != source || members[0].Role != core.RoleAdmin {
			t.Errorf("SourcedMembers = %+v, %v; want acme's worker", members, err)
		}
		grants, err := tx.ActorGrantsFrom(ctx, f.a.actor.ID, source)
		if err != nil || len(grants) != 1 || grants[0].ProjectID != f.a.project.ID || grants[0].Source != source {
			t.Errorf("ActorGrantsFrom = %+v, %v; want the mapped grant only", grants, err)
		}
		n, err := tx.DeleteGrantsFrom(ctx, source)
		if err != nil || n != 1 {
			t.Errorf("DeleteGrantsFrom = %d, %v; want 1", n, err)
		}
		if _, err := tx.GetProjectGrant(ctx, other.ID, store.GrantSubject{Kind: store.GrantActor,
			Key: f.a.actor.ID}); err != nil {
			t.Errorf("the hand-set grant went with the mapped one: %v", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.b.store.View(ctx, f.b.scope, func(tx store.Tx) error {
		grants, err := tx.ActorGrantsFrom(ctx, f.b.actor.ID, source)
		if err != nil || len(grants) != 1 {
			t.Errorf("beta's grants after acme's delete = %+v, %v; want beta's own one", grants, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestInstanceGroupsCanBeLeftOut(t *testing.T) {
	f := seedInstanceSSO(t)
	ctx := context.Background()
	beta := f.a.secondProject(t, "gamma", "done")
	if err := f.a.store.Update(ctx, f.a.scope, func(tx store.Tx) error {
		for _, g := range []core.ProjectGrant{
			{ProjectID: f.a.project.ID, Group: "eng", Role: core.ProjectRoleManager},
			{ProjectID: beta.ID, Group: "ops", Role: core.ProjectRoleViewer},
		} {
			if err := tx.PutProjectGrant(ctx, &g); err != nil {
				return err
			}
		}
		if err := tx.SetSSOGroups(ctx, f.a.actor.ID, f.optIn.ID, []string{"eng"}); err != nil {
			return err
		}
		return tx.SetSSOGroups(ctx, f.a.actor.ID, f.own.ID, []string{"ops"})
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.a.store.View(ctx, f.a.scope, func(tx store.Tx) error {
		all, err := tx.ProjectStanding(ctx, f.a.actor.ID)
		if err != nil {
			return err
		}
		if all.Groups[f.a.project.ID] != core.ProjectRoleManager || all.Groups[beta.ID] != core.ProjectRoleViewer {
			t.Errorf("standing = %v, want both groups' grants", all.Groups)
		}
		without, err := tx.ProjectStanding(store.WithoutInstanceGroups(ctx), f.a.actor.ID)
		if err != nil {
			return err
		}
		if _, ok := without.Groups[f.a.project.ID]; ok || without.Groups[beta.ID] != core.ProjectRoleViewer {
			t.Errorf("standing without instance groups = %v, want the tenant provider's group only", without.Groups)
		}
		origins, err := tx.GroupOrigins(store.WithoutInstanceGroups(ctx), f.a.actor.ID)
		if err != nil || len(origins) != 1 || origins[0].Key != "ops" {
			t.Errorf("origins without instance groups = %+v, %v; want ops", origins, err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

func TestAnInstanceProviderIsRemovedByIdentifier(t *testing.T) {
	f := seedInstanceSSO(t)
	ctx := context.Background()
	spare := core.InstanceSSOProvider{Key: "spare", Kind: core.SSOKindGitHub, DisplayName: "Spare", ClientID: "gh"}
	if err := f.a.store.Update(ctx, f.a.scope, func(tx store.Tx) error {
		if err := tx.CreateInstanceSSOProvider(ctx, &spare); err != nil {
			return err
		}
		all, err := tx.ListInstanceSSOProviders(ctx)
		if err != nil || len(all) != 2 || all[0].Key != "corp" || all[1].Key != "spare" {
			t.Errorf("ListInstanceSSOProviders = %+v, %v; want corp then spare", all, err)
		}
		if err := tx.DeleteInstanceSSOProvider(ctx, spare.ID); err != nil {
			return err
		}
		if _, err := tx.GetInstanceSSOProvider(ctx, "spare"); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("GetInstanceSSOProvider after removal = %v, want not found", err)
		}
		if err := tx.DeleteInstanceSSOProvider(ctx, spare.ID); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("a second removal = %v, want not found", err)
		}
		missing := core.InstanceSSOProvider{ID: "nope", Key: "nope"}
		if err := tx.UpdateInstanceSSOProvider(ctx, &missing); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("updating a missing provider = %v, want not found", err)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
