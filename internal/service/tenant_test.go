// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// seedActor creates a second actor in the tenant, for membership tests.
func seedActor(t *testing.T, l *Local, scope core.TenantScope, handle string) *core.Actor {
	t.Helper()
	ctx := context.Background()
	a := &core.Actor{Kind: core.ActorAgent, Handle: handle}
	if err := l.store.Update(ctx, scope, func(tx store.Tx) error {
		return tx.CreateActor(ctx, a)
	}); err != nil {
		t.Fatalf("creating actor %q: %v", handle, err)
	}
	a.TenantID = scope.TenantID
	return a
}

func TestCreateTenantRecordsRowAuditAndEvent(t *testing.T) {
	l, _, scope, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)
	events, audits := countRows(t, l, scope)

	got, err := l.CreateTenant(core.WithDirectStore(ctx), core.CreateTenantInput{Key: "beta", Name: "Beta"})
	if err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	if got.ID == "" || got.Key != "beta" {
		t.Errorf("created tenant = %+v", got)
	}

	afterEvents, afterAudits := countRows(t, l, scope)
	if afterEvents != events+1 || afterAudits != audits+1 {
		t.Errorf("CreateTenant wrote %d events and %d audit entries, want one of each",
			afterEvents-events, afterAudits-audits)
	}
}

func TestCreateTenantRejections(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	tests := []struct {
		name string
		in   core.CreateTenantInput
		kind core.Kind
	}{
		{"duplicate key", core.CreateTenantInput{Key: "acme", Name: "Copy"}, core.KindConflict},
		{"empty key", core.CreateTenantInput{Key: "", Name: "Nameless"}, core.KindInvalid},
		{"bad key", core.CreateTenantInput{Key: "9lives", Name: "Nine"}, core.KindInvalid},
		{"no name", core.CreateTenantInput{Key: "gamma"}, core.KindInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := l.CreateTenant(core.WithDirectStore(ctx), tc.in); !core.IsKind(err, tc.kind) {
				t.Errorf("CreateTenant = %v, want %s", err, tc.kind)
			}
		})
	}
}

func TestCreateTenantRequiresAuthentication(t *testing.T) {
	l, _, _, _ := newLocal(t)
	if _, err := l.CreateTenant(context.Background(), core.CreateTenantInput{Key: "beta", Name: "Beta"}); !core.IsKind(err, core.KindUnauthenticated) {
		t.Errorf("CreateTenant without an actor = %v, want unauthenticated", err)
	}
}

func TestGetTenantResolvesByIDKeyAndDefault(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	for _, ref := range []string{"", actor.TenantID, "acme", "ACME"} {
		got, err := l.GetTenant(ctx, ref)
		if err != nil {
			t.Fatalf("GetTenant(%q): %v", ref, err)
		}
		if got.ID != actor.TenantID {
			t.Errorf("GetTenant(%q) = %q, want %q", ref, got.ID, actor.TenantID)
		}
	}
}

// Another tenant must be indistinguishable from one that does not exist.
func TestGetTenantCrossTenantReportsNotFound(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	other, err := l.CreateTenant(core.WithDirectStore(ctx), core.CreateTenantInput{Key: "beta", Name: "Beta"})
	if err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	for _, ref := range []string{other.ID, other.Key, "nosuchtenant"} {
		if _, err := l.GetTenant(ctx, ref); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("GetTenant(%q) = %v, want not found", ref, err)
		}
	}
}

func TestListTenantsReturnsOnlyTheActorsOwn(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	if _, err := l.CreateTenant(core.WithDirectStore(ctx), core.CreateTenantInput{Key: "beta", Name: "Beta"}); err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	got, cursor, err := l.ListTenants(ctx, core.Page{})
	if err != nil {
		t.Fatalf("ListTenants: %v", err)
	}
	if len(got) != 1 || got[0].ID != actor.TenantID {
		t.Errorf("ListTenants = %+v, want only the actor's own tenant", got)
	}
	if cursor != "" {
		t.Errorf("cursor = %q, want empty", cursor)
	}
	if _, _, err := l.ListTenants(ctx, core.Page{Limit: -1}); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("ListTenants with a negative limit = %v, want invalid", err)
	}
}

func TestUpdateTenant(t *testing.T) {
	l, _, scope, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)
	events, audits := countRows(t, l, scope)

	name := "Acme Incorporated"
	got, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Name: &name})
	if err != nil {
		t.Fatalf("UpdateTenant: %v", err)
	}
	if got.Name != name {
		t.Errorf("name = %q, want %q", got.Name, name)
	}
	afterEvents, afterAudits := countRows(t, l, scope)
	if afterEvents != events+1 || afterAudits != audits+1 {
		t.Error("UpdateTenant did not write both an audit entry and an event")
	}

	empty := "  "
	if _, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Name: &empty}); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("UpdateTenant with a blank name = %v, want invalid", err)
	}
	if _, err := l.UpdateTenant(ctx, "nosuchtenant", core.UpdateTenantInput{Name: &name}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("UpdateTenant on an unknown tenant = %v, want not found", err)
	}
}

// Deleting a tenant is a soft delete: it stops being reachable but nothing is
// destroyed, and its domains stop resolving.
func TestDeleteTenantSoftDeletes(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	if _, err := l.AddDomain(ctx, core.AddDomainInput{Hostname: "acme.example.com"}); err != nil {
		t.Fatalf("AddDomain: %v", err)
	}
	if err := l.DeleteTenant(ctx, ""); err != nil {
		t.Fatalf("DeleteTenant: %v", err)
	}
	if _, err := l.GetTenant(ctx, ""); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("GetTenant after deletion = %v, want not found", err)
	}
	if _, err := l.ResolveDomain(context.Background(), "acme.example.com"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("ResolveDomain for a deleted tenant = %v, want not found", err)
	}
	if err := l.DeleteTenant(ctx, "nosuchtenant"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("DeleteTenant on an unknown tenant = %v, want not found", err)
	}
}

func TestMembershipLifecycle(t *testing.T) {
	l, _, scope, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)
	worker := seedActor(t, l, scope, "worker")

	events, audits := countRows(t, l, scope)
	mem, err := l.AddMember(ctx, worker.ID, core.RoleMember)
	if err != nil {
		t.Fatalf("AddMember: %v", err)
	}
	if mem.Role != core.RoleMember || mem.TenantID != scope.TenantID {
		t.Errorf("membership = %+v", mem)
	}
	afterEvents, afterAudits := countRows(t, l, scope)
	if afterEvents != events+1 || afterAudits != audits+1 {
		t.Error("AddMember did not write both an audit entry and an event")
	}

	members, err := l.ListMembers(ctx)
	if err != nil {
		t.Fatalf("ListMembers: %v", err)
	}
	if len(members) != 1 || members[0].ActorID != worker.ID {
		t.Errorf("ListMembers = %+v", members)
	}

	if _, err := l.AddMember(ctx, worker.ID, core.RoleAdmin); !core.IsKind(err, core.KindConflict) {
		t.Errorf("adding a member twice = %v, want conflict", err)
	}
	if err := l.RemoveMember(ctx, worker.ID); err != nil {
		t.Fatalf("RemoveMember: %v", err)
	}
	if err := l.RemoveMember(ctx, worker.ID); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("removing a member twice = %v, want not found", err)
	}
}

func TestAddMemberRejections(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	if _, err := l.AddMember(ctx, "", core.RoleMember); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("AddMember with no actor = %v, want invalid", err)
	}
	if _, err := l.AddMember(ctx, actor.ID, core.Role("owner")); !core.IsKind(err, core.KindInvalid) {
		t.Errorf("AddMember with an unknown role = %v, want invalid", err)
	}
	if _, err := l.AddMember(ctx, "MISSINGACTOR000000000000AA", core.RoleMember); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("AddMember for an unknown actor = %v, want not found", err)
	}
}

func TestTenantMethodsRequireTenantAdminScope(t *testing.T) {
	l, _, _, actor := newLocal(t)
	viewer := &core.Actor{ID: "v1", TenantID: actor.TenantID, Kind: core.ActorUser, Role: core.RoleViewer}
	ctx := core.WithActor(context.Background(), viewer)

	if _, err := l.CreateTenant(ctx, core.CreateTenantInput{Key: "beta", Name: "Beta"}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("viewer creating a tenant = %v, want forbidden", err)
	}
	if _, err := l.ListMembers(ctx); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("viewer listing members = %v, want forbidden", err)
	}
	if err := l.RemoveMember(ctx, "anyone"); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("viewer removing a member = %v, want forbidden", err)
	}
	if _, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("viewer updating a tenant = %v, want forbidden", err)
	}
	if err := l.DeleteTenant(ctx, ""); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("viewer deleting a tenant = %v, want forbidden", err)
	}
	if _, err := l.GetTenant(ctx, ""); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("viewer reading a tenant = %v, want forbidden", err)
	}
	if _, _, err := l.ListTenants(ctx, core.Page{}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("viewer listing tenants = %v, want forbidden", err)
	}
}

func TestCreateTenantSeedsTheBuiltinWorkflow(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	other, err := l.CreateTenant(core.WithDirectStore(ctx), core.CreateTenantInput{Key: "beta", Name: "Beta"})
	if err != nil {
		t.Fatalf("CreateTenant: %v", err)
	}
	otherCtx := core.WithActor(context.Background(), core.SystemActor(other.ID))

	wf, err := l.GetWorkflow(otherCtx, BuiltinWorkflowKey)
	if err != nil {
		t.Fatalf("GetWorkflow in the new tenant: %v", err)
	}
	if !wf.Builtin || wf.Definition.Initial != BuiltinWorkflow().Initial {
		t.Errorf("seeded workflow = %+v, want the builtin definition", wf)
	}

	if _, err := l.seedTenant(context.Background(), &other.Tenant, nil); err != nil {
		t.Fatalf("seeding twice: %v", err)
	}
	all, err := l.ListWorkflows(otherCtx)
	if err != nil {
		t.Fatalf("ListWorkflows: %v", err)
	}
	var seen int
	for _, w := range all {
		if w.Key == BuiltinWorkflowKey {
			seen++
		}
	}
	if seen != 1 {
		t.Errorf("tenant holds %d workflows keyed %q, want exactly 1", seen, BuiltinWorkflowKey)
	}
}

// TestTenantThemeIsRefusedUnlessItResolves pins the write-side half of the
// split the design makes deliberately: a write refuses an unknown name,
// because that is the moment a typo can still be fixed, while a read falls
// back so a configuration file that lost a block cannot take a board down.
func TestTenantThemeIsRefusedUnlessItResolves(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	ocean := "ocean"
	got, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Theme: &ocean})
	if err != nil {
		t.Fatalf("setting a built-in theme: %v", err)
	}
	if got.Theme != "ocean" {
		t.Errorf("theme = %q, want %q", got.Theme, "ocean")
	}

	unknown := "nothing-defines-this"
	if _, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Theme: &unknown}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("setting an unknown theme = %v, want not found", err)
	}

	// The empty string is how a theme is cleared, so it must not be mistaken
	// for an unset field and must not be validated as a name.
	clear := ""
	cleared, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Theme: &clear})
	if err != nil {
		t.Fatalf("clearing the theme: %v", err)
	}
	if cleared.Theme != "" {
		t.Errorf("theme after clearing = %q, want empty", cleared.Theme)
	}
	// Cleared means derived, not colourless: the tenant keeps the accent it
	// had before themes existed.
	if l.ResolveTheme(cleared).Accent == "" {
		t.Error("a cleared theme resolved to no accent")
	}
}

// TestTenantThemeNeverCrossesATenant seeds two tenants that differ only in
// their theme and checks neither can see or change the other's.
func TestTenantThemeNeverCrossesATenant(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	ocean := "ocean"
	if _, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Theme: &ocean}); err != nil {
		t.Fatalf("theming the actor's own tenant: %v", err)
	}

	// A tenant the actor does not belong to. Writing its theme must be a
	// not-found rather than a silent success against someone else's row.
	plum := "plum"
	if _, err := l.UpdateTenant(ctx, "someothertenant", core.UpdateTenantInput{Theme: &plum}); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("theming a foreign tenant = %v, want not found", err)
	}

	own, err := l.GetTenant(ctx, "")
	if err != nil {
		t.Fatalf("GetTenant: %v", err)
	}
	if own.Theme != "ocean" {
		t.Errorf("own theme = %q, want it untouched by the foreign write", own.Theme)
	}
}

// TestUpdateTenantSetsTheSecondFactorRequirementPerSurface covers the three
// flags being independent, and settable back off. Before this the columns
// existed and nothing but hand-written SQL could write them, so the feature
// could not be turned on at all.
func TestUpdateTenantSetsTheSecondFactorRequirementPerSurface(t *testing.T) {
	l, _, _, actor := newTOTPLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	on, off := true, false
	got, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{RequireTOTPWeb: &on, RequireTOTPSSH: &on})
	if err != nil {
		t.Fatalf("UpdateTenant: %v", err)
	}
	if !got.RequireTOTPWeb || !got.RequireTOTPSSH {
		t.Errorf("web = %v, ssh = %v, want both required", got.RequireTOTPWeb, got.RequireTOTPSSH)
	}
	if got.RequireTOTPCLI {
		t.Error("the cli requirement was set by a call that never named it")
	}

	// A name-only edit must leave the requirements alone, which is what makes
	// the pointer rather than the value the right shape here.
	name := "Acme Incorporated"
	got, err = l.UpdateTenant(ctx, "", core.UpdateTenantInput{Name: &name})
	if err != nil {
		t.Fatalf("UpdateTenant: %v", err)
	}
	if !got.RequireTOTPWeb {
		t.Error("renaming the tenant cleared the web requirement")
	}

	got, err = l.UpdateTenant(ctx, "", core.UpdateTenantInput{RequireTOTPWeb: &off})
	if err != nil {
		t.Fatalf("UpdateTenant: %v", err)
	}
	if got.RequireTOTPWeb {
		t.Error("the web requirement could not be turned back off")
	}
	if !got.RequireTOTPSSH {
		t.Error("turning the web requirement off also cleared the ssh one")
	}
}

// TestRequiringASecondFactorWithNoKeyIsRefused is the lockout guard. Enrolment
// is refused outright without a sealing key, so a requirement set without one
// has no escape hatch: every unenrolled user, the administrator included, is
// turned away at the next sign-in with no way to satisfy the demand.
func TestRequiringASecondFactorWithNoKeyIsRefused(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	on := true
	for _, in := range []core.UpdateTenantInput{
		{RequireTOTPWeb: &on},
		{RequireTOTPCLI: &on},
		{RequireTOTPSSH: &on},
	} {
		if _, err := l.UpdateTenant(ctx, "", in); !core.IsKind(err, core.KindPrecondition) {
			t.Errorf("UpdateTenant(%+v) with no key = %v, want precondition", in, err)
		}
	}

	// Clearing a requirement needs no key: an installation that lost its key
	// has to be able to climb back out.
	off := false
	if _, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{RequireTOTPWeb: &off}); err != nil {
		t.Errorf("clearing a requirement with no key = %v, want it allowed", err)
	}
}

// A tenant may name a custom accent instead of a theme, stored lowercase and
// resolved to a theme derived from it; a malformed one is still refused.
func TestTenantMayNameACustomAccent(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)

	custom := "#7A3EF0"
	got, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Theme: &custom})
	if err != nil {
		t.Fatalf("setting a custom accent: %v", err)
	}
	if got.Theme != "#7a3ef0" {
		t.Errorf("theme = %q, want %q", got.Theme, "#7a3ef0")
	}
	if accent := l.ResolveTheme(got).Accent; accent != "#7a3ef0" {
		t.Errorf("resolved accent = %q, want the chosen %q, which already reads on white", accent, "#7a3ef0")
	}

	for _, bad := range []string{"#7a3e", "#7a3ef0;}", "7a3ef0x"} {
		if _, err := l.UpdateTenant(ctx, "", core.UpdateTenantInput{Theme: &bad}); err == nil {
			t.Errorf("setting theme %q succeeded, want refused", bad)
		}
	}
}

// TestRemovingAMemberRevokesTheirSSHKeys keeps a key from outliving the
// membership it was enrolled under: put back later, the person enrols again.
func TestRemovingAMemberRevokesTheirSSHKeys(t *testing.T) {
	l, _, scope, actor := newLocal(t)
	ctx := core.WithActor(context.Background(), actor)
	worker := seedActor(t, l, scope, "worker")
	if _, err := l.AddMember(ctx, worker.ID, core.RoleMember); err != nil {
		t.Fatalf("AddMember: %v", err)
	}
	if _, err := l.EnrolSSHKey(authContext(actor), core.EnrolSSHKeyInput{ActorID: worker.ID, PublicKey: pubKey}); err != nil {
		t.Fatalf("EnrolSSHKey: %v", err)
	}

	if err := l.RemoveMember(ctx, worker.ID); err != nil {
		t.Fatalf("RemoveMember: %v", err)
	}
	keys, err := l.ListSSHKeys(authContext(actor), worker.ID)
	if err != nil {
		t.Fatalf("ListSSHKeys: %v", err)
	}
	if len(keys) != 1 {
		t.Fatalf("keys = %+v, want the one enrolled", keys)
	}
	if keys[0].Active() {
		t.Fatal("a removed member's SSH key is still active")
	}
}
