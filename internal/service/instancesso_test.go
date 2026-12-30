// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/egress"
	"github.com/heliopsy/tix/internal/sso/ssotest"
	"github.com/heliopsy/tix/internal/store"
)

// instanceTenants is pat in home and other, an instance provider corp on a
// fake identity provider, and the instance-sso flag on in both tenants.
type instanceTenants struct {
	ssoTwoTenants
	web, ops core.Project
}

func newInstanceTenants(t *testing.T) instanceTenants {
	t.Helper()
	f := newTwoTenants(t, WithTOTPKey(totpTestKey), WithEgress(egress.Permissive()))
	idp := ssotest.NewOIDC(t, f.clk.Now)
	if _, err := f.l.CreateInstanceSSOProvider(f.global, core.CreateInstanceSSOProviderInput{Key: "corp",
		Kind: core.SSOKindOIDC, DisplayName: "Corp", Issuer: idp.Issuer(), ClientID: idp.ClientID,
		ClientSecret: idp.ClientSecret}); err != nil {
		t.Fatalf("CreateInstanceSSOProvider: %v", err)
	}
	for _, admin := range []*core.Actor{f.homeAdmin, f.otherAdmin} {
		setFlag(t, f.l, admin, core.FeatureInstanceSSO, true)
	}
	out := instanceTenants{ssoTwoTenants: ssoTwoTenants{twoTenants: f, idp: idp}}
	ctx := authContext(f.homeAdmin)
	for _, key := range []string{"web", "ops"} {
		p, err := f.l.CreateProject(ctx, core.CreateProjectInput{Key: key, Name: key, WorkflowTemplate: "tix-sales"})
		if err != nil {
			t.Fatalf("CreateProject(%s): %v", key, err)
		}
		if key == "web" {
			out.web = *p
		} else {
			out.ops = *p
		}
	}
	return out
}

func setFlag(t *testing.T, l *Local, admin *core.Actor, name core.Feature, on bool) {
	t.Helper()
	if _, err := l.SetTenantFeature(authContext(admin), "", name, core.SetTenantFeatureInput{Enabled: on}); err != nil {
		t.Fatalf("SetTenantFeature(%s, %v): %v", name, on, err)
	}
}

// signInVia signs pat in to a tenant through a provider, with groups.
func (f instanceTenants) signInVia(t *testing.T, scope core.TenantScope, key string, groups ...string,
) (*core.LoginResult, error) {
	t.Helper()
	claims := patClaims()
	claims["groups"] = groups
	f.idp.SetClaims(claims)
	ctx := loginContext(scope)
	begin, err := f.l.BeginSSOLogin(ctx, core.BeginSSOInput{Provider: key, RedirectURI: ssoCallback})
	if err != nil {
		return nil, err
	}
	return f.l.CompleteSSOLogin(ctx, core.CompleteSSOInput{Flow: begin.Flow, Code: f.idp.Grant(begin.AuthURL),
		State: begin.State})
}

// standing is pat's role, ceiling source, role source and direct grants in
// a tenant.
type patStanding struct {
	actorID       string
	handle        string
	role          core.Role
	roleSource    string
	ceiling       core.AccessLevel
	ceilingSource string
	grants        map[string]core.ProjectGrant
}

func (f instanceTenants) standing(t *testing.T, scope core.TenantScope) patStanding {
	t.Helper()
	ctx := context.Background()
	var out patStanding
	if err := f.l.store.View(ctx, scope, func(tx store.Tx) error {
		actor, err := tx.GetActorByUser(ctx, f.homePat.ID)
		if err != nil {
			return err
		}
		out.actorID, out.handle = actor.ID, actor.Handle
		if out.role, err = userRole(ctx, tx, actor.ID); err != nil {
			return err
		}
		if out.roleSource, _, err = tx.MemberRoleSource(ctx, actor.ID); err != nil {
			return err
		}
		if out.ceiling, out.ceilingSource, err = tx.MemberCeilingSource(ctx, actor.ID); err != nil {
			return err
		}
		out.grants = map[string]core.ProjectGrant{}
		projects, err := tx.ListProjects(ctx, core.ProjectFilter{Page: core.Page{Limit: 100}})
		if err != nil {
			return err
		}
		for _, p := range projects {
			g, err := tx.GetProjectGrant(ctx, p.ID, store.GrantSubject{Kind: store.GrantActor, Key: actor.ID})
			if err == nil {
				out.grants[p.Key] = *g
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	return out
}

func TestOnlyAGlobalAdminManagesInstanceProviders(t *testing.T) {
	f := newInstanceTenants(t)
	admin := authContext(f.homeAdmin)
	if _, err := f.l.CreateInstanceSSOProvider(admin, core.CreateInstanceSSOProviderInput{Key: "x",
		Kind: core.SSOKindOIDC, Issuer: f.idp.Issuer(), ClientID: "x"}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a tenant admin creating an instance provider = %v, want forbidden", err)
	}
	if _, err := f.l.ListInstanceSSOProviders(admin); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a tenant admin listing instance providers = %v, want forbidden", err)
	}
	if err := f.l.DeleteInstanceSSOProvider(admin, "corp"); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a tenant admin removing an instance provider = %v, want forbidden", err)
	}
	if _, err := f.l.CreateInstanceSSOProvider(f.global, core.CreateInstanceSSOProviderInput{Key: "okta",
		Kind: core.SSOKindSAML}); core.FieldOf(err) != "kind" {
		t.Errorf("a saml instance provider = %v, want refused on kind", err)
	}
	all, err := f.l.ListInstanceSSOProviders(f.global)
	if err != nil || len(all) != 1 || !all[0].SecretSet {
		t.Fatalf("ListInstanceSSOProviders = %+v, %v; want corp with a secret set", all, err)
	}
	raw, _ := json.Marshal(all)
	if strings.Contains(string(raw), f.idp.ClientSecret) || strings.Contains(string(raw), "sealed") {
		t.Errorf("the listing carries the secret: %s", raw)
	}
	if got := f.audits(t, f.homeAdmin, auditSSOInstanceCreate); len(got) != 1 {
		t.Errorf("sso.instance.create entries in the operator's tenant = %d, want 1", len(got))
	}
}

// audits lists one action's audit entries in an admin's tenant.
func (f instanceTenants) audits(t *testing.T, admin *core.Actor, action string) []core.AuditEntry {
	t.Helper()
	var out []core.AuditEntry
	for _, e := range auditEntries(t, f.l, admin) {
		if e.Action == action {
			out = append(out, e)
		}
	}
	return out
}

func TestEachTenantAppliesOnlyItsOwnMapping(t *testing.T) {
	f := newInstanceTenants(t)
	admin, viewer := core.RoleAdmin, core.RoleViewer
	if _, err := f.l.SetSSOOptIn(authContext(f.homeAdmin), "corp", core.SetSSOOptInInput{
		RoleMapping:    &map[string]core.Role{"eng": admin},
		ProjectMapping: &[]core.SSOProjectMapping{{Group: "eng", Project: "web", Role: core.ProjectRoleMember}},
	}); err != nil {
		t.Fatalf("home opts in: %v", err)
	}
	if _, err := f.l.SetSSOOptIn(authContext(f.otherAdmin), "corp", core.SetSSOOptInInput{
		RoleMapping: &map[string]core.Role{"eng": viewer},
	}); err != nil {
		t.Fatalf("other opts in: %v", err)
	}
	if _, err := f.signInVia(t, f.home, "corp", "eng"); err != nil {
		t.Fatalf("signing in to home: %v", err)
	}
	home, other := f.standing(t, f.home), f.standing(t, f.other)
	if home.role != core.RoleAdmin || !strings.HasPrefix(home.roleSource, "sso:") {
		t.Errorf("pat in home = %s from %q, want admin from the opt-in", home.role, home.roleSource)
	}
	if g, ok := home.grants["web"]; !ok || g.Role != core.ProjectRoleMember || g.Source != home.roleSource {
		t.Errorf("pat's grants in home = %+v, want a mapped member grant on web", home.grants)
	}
	if other.role != core.RoleMember || other.roleSource != "" || len(other.grants) != 0 {
		t.Errorf("pat in other = %+v, want untouched by home's sign-in", other)
	}
	list, err := f.l.ListSSOOptIns(authContext(f.homeAdmin))
	if err != nil || len(list) != 1 || !list[0].OptedIn || list[0].RoleMapping["eng"] != core.RoleAdmin {
		t.Fatalf("home's catalog = %+v, %v; want corp with home's mapping", list, err)
	}
	raw, _ := json.Marshal(list)
	if strings.Contains(string(raw), string(core.RoleViewer)) || strings.Contains(string(raw), f.other.TenantID) {
		t.Errorf("home's catalog carries other's mapping or tenant: %s", raw)
	}
	if _, err := f.signInVia(t, f.other, "corp", "eng"); err != nil {
		t.Fatalf("signing in to other: %v", err)
	}
	if got := f.standing(t, f.other); got.role != core.RoleViewer {
		t.Errorf("pat in other after signing in there = %s, want viewer from other's mapping", got.role)
	}
	if got := f.standing(t, f.home); got.role != core.RoleAdmin {
		t.Errorf("pat in home after signing in to other = %s, want still admin", got.role)
	}
}

func TestOptingOutClearsWhatTheMappingWroteAndKeepsTheRest(t *testing.T) {
	f := newInstanceTenants(t)
	setFlag(t, f.l, f.homeAdmin, core.FeatureTaskAccessLevels, true)
	home := authContext(f.homeAdmin)
	if _, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{
		RoleMapping:    &map[string]core.Role{"eng": core.RoleAdmin},
		CeilingMapping: &map[string]core.AccessLevel{"eng": core.LevelInternal},
		ProjectMapping: &[]core.SSOProjectMapping{{Group: "eng", Project: "web", Role: core.ProjectRoleMember}},
	}); err != nil {
		t.Fatalf("home opts in: %v", err)
	}
	if _, err := f.l.SetSSOOptIn(authContext(f.otherAdmin), "corp", core.SetSSOOptInInput{
		RoleMapping: &map[string]core.Role{"eng": core.RoleAdmin},
	}); err != nil {
		t.Fatalf("other opts in: %v", err)
	}
	for _, scope := range []core.TenantScope{f.home, f.other} {
		if _, err := f.signInVia(t, scope, "corp", "eng"); err != nil {
			t.Fatalf("signing in: %v", err)
		}
	}
	if _, err := f.l.PutProjectGrant(home, "ops", core.ProjectGrantInput{Subject: f.standing(t, f.home).actorID,
		Role: core.ProjectRoleManager}); err != nil {
		t.Fatalf("a hand-set grant: %v", err)
	}
	before := f.standing(t, f.home)
	if before.ceiling != core.LevelInternal || before.ceilingSource != before.roleSource {
		t.Fatalf("before the opt-out pat's ceiling = %s from %q, want internal from the opt-in", before.ceiling,
			before.ceilingSource)
	}
	out, err := f.l.DeleteSSOOptIn(home, "corp")
	if err != nil {
		t.Fatalf("DeleteSSOOptIn: %v", err)
	}
	if out.RolesRestored != 1 || out.CeilingsCleared != 1 || out.GrantsRemoved != 1 {
		t.Errorf("opt-out = %+v, want one of each cleared", out)
	}
	after := f.standing(t, f.home)
	if after.role != core.RoleMember || after.roleSource != "" || after.ceiling != "" {
		t.Errorf("pat after the opt-out = %+v, want member, no source, no ceiling", after)
	}
	if _, ok := after.grants["web"]; ok {
		t.Errorf("the mapped grant on web survived the opt-out")
	}
	if g, ok := after.grants["ops"]; !ok || g.Role != core.ProjectRoleManager {
		t.Errorf("the hand-set grant on ops = %+v, want kept", after.grants)
	}
	if got := f.audits(t, f.homeAdmin, auditSSOOptOut); len(got) != 1 {
		t.Errorf("sso.instance.opt_out entries = %d, want 1", len(got))
	}
	if _, err := f.signInVia(t, f.home, "corp", "eng"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("signing in to home after the opt-out = %v, want no such provider", err)
	}
	if other := f.standing(t, f.other); other.role != core.RoleAdmin {
		t.Errorf("pat in other after home opted out = %s, want still admin", other.role)
	}
	if _, err := f.signInVia(t, f.other, "corp", "eng"); err != nil {
		t.Errorf("signing in to other after home opted out: %v", err)
	}
}

func TestTheFlagOffIgnoresInstanceProviders(t *testing.T) {
	f := newInstanceTenants(t)
	home := authContext(f.homeAdmin)
	if _, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{}); err != nil {
		t.Fatalf("home opts in: %v", err)
	}
	if _, err := f.l.SetProjectRestricted(home, "web", core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.l.PutProjectGrant(home, "web", core.ProjectGrantInput{Subject: "group:eng",
		Role: core.ProjectRoleMember}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.signInVia(t, f.home, "corp", "eng"); err != nil {
		t.Fatalf("signing in: %v", err)
	}
	pat := authContext(&core.Actor{ID: f.standing(t, f.home).actorID, TenantID: f.home.TenantID,
		Kind: core.ActorUser, Role: core.RoleMember})
	offered := func() bool {
		opts, err := f.l.SignInOptions(loginContext(f.home))
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range opts.Providers {
			if p.Key == "corp" {
				return true
			}
		}
		return false
	}
	if !offered() {
		t.Fatal("corp is not offered while the flag is on")
	}
	if _, err := f.l.GetProject(pat, "web"); err != nil {
		t.Fatalf("pat reading web through the corp group while on: %v", err)
	}
	setFlag(t, f.l, f.homeAdmin, core.FeatureInstanceSSO, false)
	if offered() {
		t.Error("corp is offered while the flag is off")
	}
	if _, err := f.signInVia(t, f.home, "corp", "eng"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("signing in through corp while off = %v, want not found", err)
	}
	if _, err := f.l.GetProject(pat, "web"); !core.IsKind(err, core.KindNotFound) && !core.IsKind(err, core.KindForbidden) {
		t.Errorf("pat reading web through the corp group while off = %v, want it hidden", err)
	}
	if _, err := f.l.ListSSOOptIns(home); !core.IsKind(err, core.KindPrecondition) {
		t.Errorf("listing the catalog while off = %v, want refused", err)
	}
	if _, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{}); !core.IsKind(err, core.KindPrecondition) {
		t.Errorf("changing the opt-in while off = %v, want refused", err)
	}
	if _, err := f.l.DeleteSSOOptIn(home, "corp"); err != nil {
		t.Errorf("opting out while off = %v, want allowed", err)
	}
}

func TestOptingInRefusesAKeyTheTenantsOwnProviderHolds(t *testing.T) {
	f := newInstanceTenants(t)
	own := f.sameIdP()
	f.addProvider(t, f.home, own)
	if _, err := f.l.SetSSOOptIn(authContext(f.homeAdmin), "corp", core.SetSSOOptInInput{}); !core.IsKind(err,
		core.KindConflict) {
		t.Errorf("opting in over the tenant's own corp = %v, want a conflict", err)
	}
	if _, err := f.l.SetSSOOptIn(authContext(f.otherAdmin), "corp", core.SetSSOOptInInput{}); err != nil {
		t.Fatalf("other opts in: %v", err)
	}
	if _, err := f.l.CreateSSOProvider(authContext(f.otherAdmin), core.CreateSSOProviderInput{Key: "corp",
		Kind: core.SSOKindOIDC, Issuer: f.idp.Issuer(), ClientID: "x"}); !core.IsKind(err, core.KindConflict) {
		t.Errorf("adding a tenant provider over the opt-in = %v, want a conflict", err)
	}
	if _, err := f.l.GetSSOProvider(authContext(f.otherAdmin), "corp"); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("reading the opt-in as a tenant provider = %v, want not found", err)
	}
}

func TestASessionSwitchesBetweenTwoOptInsOfOneProvider(t *testing.T) {
	f := newInstanceTenants(t)
	for _, admin := range []*core.Actor{f.homeAdmin, f.otherAdmin} {
		if _, err := f.l.SetSSOOptIn(authContext(admin), "corp", core.SetSSOOptInInput{}); err != nil {
			t.Fatalf("opting in: %v", err)
		}
	}
	result, err := f.signInVia(t, f.home, "corp")
	if err != nil || result.Session == nil {
		t.Fatalf("signing in = %+v, %v", result, err)
	}
	switched, err := f.switchToOther(t, result.Session)
	if err != nil || switched.Session == nil {
		t.Fatalf("switching to other = %+v, %v; want a session there", switched, err)
	}
	if got := f.origin(t, switched.Session).Method; got != core.LoginMethodSSO("corp") {
		t.Errorf("the switched session's method = %q, want sso:corp", got)
	}
	if _, err := f.l.DeleteSSOOptIn(authContext(f.otherAdmin), "corp"); err != nil {
		t.Fatal(err)
	}
	again, err := f.signInVia(t, f.home, "corp")
	if err != nil || again.Session == nil {
		t.Fatalf("signing in again = %+v, %v", again, err)
	}
	if _, err := f.switchToOther(t, again.Session); !refusedFor(err, ReasonSSOSessionConfined) {
		t.Errorf("switching after other opted out = %v, want confined", err)
	}
}

func TestRemovingAnInstanceProviderOptsEveryTenantOut(t *testing.T) {
	f := newInstanceTenants(t)
	for _, admin := range []*core.Actor{f.homeAdmin, f.otherAdmin} {
		if _, err := f.l.SetSSOOptIn(authContext(admin), "corp", core.SetSSOOptInInput{
			RoleMapping: &map[string]core.Role{"eng": core.RoleAdmin}}); err != nil {
			t.Fatalf("opting in: %v", err)
		}
	}
	if _, err := f.signInVia(t, f.other, "corp", "eng"); err != nil {
		t.Fatal(err)
	}
	if err := f.l.DeleteInstanceSSOProvider(f.global, "corp"); err != nil {
		t.Fatalf("DeleteInstanceSSOProvider: %v", err)
	}
	if got := f.standing(t, f.other); got.role != core.RoleMember || got.roleSource != "" {
		t.Errorf("pat in other after the removal = %+v, want member again", got)
	}
	for _, admin := range []*core.Actor{f.homeAdmin, f.otherAdmin} {
		if got := f.audits(t, admin, auditSSOOptOut); len(got) != 1 {
			t.Errorf("opt-out entries in %s = %d, want 1", admin.TenantID, len(got))
		}
	}
	if got := f.audits(t, f.homeAdmin, auditSSOInstanceDelete); len(got) != 1 {
		t.Errorf("sso.instance.delete entries = %d, want 1", len(got))
	}
}

func TestExplainNamesTheInstanceProvider(t *testing.T) {
	f := newInstanceTenants(t)
	setFlag(t, f.l, f.homeAdmin, core.FeatureTaskAccessLevels, true)
	home := authContext(f.homeAdmin)
	if _, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{
		CeilingMapping: &map[string]core.AccessLevel{"eng": core.LevelInternal},
		ProjectMapping: &[]core.SSOProjectMapping{{Group: "eng", Project: "web", Role: core.ProjectRoleMember}},
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.signInVia(t, f.home, "corp", "eng"); err != nil {
		t.Fatal(err)
	}
	out, err := f.l.ExplainAccess(home, core.AccessExplainInput{Subject: f.standing(t, f.home).handle, Target: "web"})
	if err != nil {
		t.Fatalf("ExplainAccess: %v", err)
	}
	var grant, ceiling string
	for _, factor := range out.Factors {
		switch factor.Factor {
		case "grant":
			grant += factor.Source
		case "ceiling":
			ceiling += factor.Source
		}
	}
	if !strings.Contains(grant, "instance provider corp") {
		t.Errorf("grant source = %q, want it to name instance provider corp", grant)
	}
	if !strings.Contains(ceiling, "instance provider corp") {
		t.Errorf("ceiling source = %q, want it to name instance provider corp", ceiling)
	}
}

func TestInstanceSSORefusals(t *testing.T) {
	f := newInstanceTenants(t)
	home := authContext(f.homeAdmin)
	off := false
	disabled := core.CreateInstanceSSOProviderInput{Key: "dormant", Kind: core.SSOKindOIDC, Issuer: f.idp.Issuer(),
		ClientID: "dormant", Disabled: true}
	if _, err := f.l.CreateInstanceSSOProvider(f.global, disabled); err != nil {
		t.Fatal(err)
	}
	secret := "a-replacement-secret-of-some-length"
	updated, err := f.l.UpdateInstanceSSOProvider(f.global, "corp", core.UpdateInstanceSSOProviderInput{
		ClientSecret: &secret})
	if err != nil || !updated.SecretSet || updated.SecretHint != "ngth" {
		t.Errorf("replacing the secret = %+v, %v", updated, err)
	}
	if got, err := f.l.GetInstanceSSOProvider(f.global, "CORP"); err != nil || got.Key != "corp" {
		t.Errorf("GetInstanceSSOProvider(CORP) = %+v, %v", got, err)
	}
	cases := []struct {
		name string
		err  error
		kind core.Kind
	}{
		{"a second instance corp", func() error {
			_, err := f.l.CreateInstanceSSOProvider(f.global, core.CreateInstanceSSOProviderInput{Key: "corp",
				Kind: core.SSOKindOIDC, Issuer: f.idp.Issuer(), ClientID: "x"})
			return err
		}(), core.KindConflict},
		{"a GitHub instance provider without a secret", func() error {
			_, err := f.l.CreateInstanceSSOProvider(f.global, core.CreateInstanceSSOProviderInput{Key: "gh",
				Kind: core.SSOKindGitHub, ClientID: "x"})
			return err
		}(), core.KindInvalid},
		{"opting in to no such provider", func() error {
			_, err := f.l.SetSSOOptIn(home, "nope", core.SetSSOOptInInput{})
			return err
		}(), core.KindNotFound},
		{"opting in to a provider the operator switched off", func() error {
			_, err := f.l.SetSSOOptIn(home, "dormant", core.SetSSOOptInInput{})
			return err
		}(), core.KindPrecondition},
		{"mapping a project that does not exist", func() error {
			_, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{ProjectMapping: &[]core.SSOProjectMapping{
				{Group: "eng", Project: "nowhere", Role: core.ProjectRoleMember}}})
			return err
		}(), core.KindNotFound},
		{"a project ceiling while levels are off", func() error {
			_, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{ProjectMapping: &[]core.SSOProjectMapping{
				{Group: "eng", Project: "web", Role: core.ProjectRoleMember, Ceiling: core.LevelInternal}}})
			return err
		}(), core.KindInvalid},
		{"a project role of none", func() error {
			_, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{ProjectMapping: &[]core.SSOProjectMapping{
				{Group: "eng", Project: "web", Role: core.ProjectRoleNone}}})
			return err
		}(), core.KindInvalid},
		{"opting out while not opted in", func() error {
			_, err := f.l.DeleteSSOOptIn(home, "corp")
			return err
		}(), core.KindNotFound},
		{"a member opting the tenant in", func() error {
			member := authContext(&core.Actor{ID: f.homePat.ID, TenantID: f.home.TenantID, Kind: core.ActorUser,
				Role: core.RoleMember})
			_, err := f.l.SetSSOOptIn(member, "corp", core.SetSSOOptInInput{})
			return err
		}(), core.KindForbidden},
	}
	for _, tc := range cases {
		if !core.IsKind(tc.err, tc.kind) {
			t.Errorf("%s = %v, want %s", tc.name, tc.err, tc.kind)
		}
	}
	list, err := f.l.ListSSOOptIns(home)
	if err != nil || len(list) != 1 || list[0].Key != "corp" {
		t.Errorf("the catalog = %+v, %v; want corp only, the switched-off provider left out", list, err)
	}
	if _, err := f.l.SetSSOOptIn(home, "corp", core.SetSSOOptInInput{Enabled: &off}); err != nil {
		t.Fatalf("opting in switched off: %v", err)
	}
	opts, err := f.l.SignInOptions(loginContext(f.home))
	if err != nil || len(opts.Providers) != 0 {
		t.Errorf("sign-in options with the opt-in off = %+v, %v; want none", opts, err)
	}
	if _, err := f.l.UpdateInstanceSSOProvider(home, "corp", core.UpdateInstanceSSOProviderInput{}); !core.IsKind(err,
		core.KindForbidden) {
		t.Errorf("a tenant admin editing the instance provider = %v, want forbidden", err)
	}
}
