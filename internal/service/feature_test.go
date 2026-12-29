// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// testFeatures stands in for the product's flags, which ship empty.
var testFeatures = core.MustFeatureRegistry(
	core.FeatureFlag{Name: "off-thing", Description: "Off until turned on.", Stage: core.FeatureExperimental},
	core.FeatureFlag{Name: "on-thing", Description: "On until turned off.", Default: true, Stage: core.FeatureBeta},
	core.FeatureFlag{Name: "fleet-thing", Description: "Off, but the instance turns it on.", Stage: core.FeatureStable},
)

func newFeatureTenants(t *testing.T) twoTenants {
	t.Helper()
	return newTwoTenants(t, WithFeatureRegistry(testFeatures),
		WithFeatureDefaults([]core.Feature{"fleet-thing"}, nil))
}

func featureByName(t *testing.T, all []core.TenantFeature, name core.Feature) core.TenantFeature {
	t.Helper()
	for _, f := range all {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("no %s in %+v", name, all)
	return core.TenantFeature{}
}

func featureAuditLog(t *testing.T, l *Local, ctx context.Context) []string {
	t.Helper()
	entries, _, err := l.ListAudit(ctx, core.AuditFilter{SubjectTypes: []string{"feature_flag"}})
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		out = append(out, e.Action+" "+e.SubjectID)
	}
	return out
}

func TestTenantFeaturesLayerDefaultInstanceAndTenant(t *testing.T) {
	f := newFeatureTenants(t)
	ctx := authContext(f.homeAdmin)
	all, err := f.l.ListTenantFeatures(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("listed %d flags, want every declared one: %+v", len(all), all)
	}
	for _, want := range []struct {
		name    core.Feature
		enabled bool
		source  core.FeatureSource
	}{
		{"off-thing", false, core.FeatureFromDefault},
		{"on-thing", true, core.FeatureFromDefault},
		{"fleet-thing", true, core.FeatureFromInstance},
	} {
		got := featureByName(t, all, want.name)
		if got.Enabled != want.enabled || got.Source != want.source || got.Override != nil {
			t.Errorf("%s = %+v, want enabled=%v from %s with no override", want.name, got, want.enabled, want.source)
		}
	}

	set, err := f.l.SetTenantFeature(ctx, "", "fleet-thing", core.SetTenantFeatureInput{Enabled: false})
	if err != nil {
		t.Fatal(err)
	}
	if set.Enabled || set.Source != core.FeatureFromTenant || set.Override == nil || *set.Override ||
		!set.InstanceDefault || set.UpdatedBy != f.homeAdmin.ID {
		t.Errorf("after turning fleet-thing off = %+v", set)
	}
	if _, err := f.l.SetTenantFeature(ctx, "", "off-thing", core.SetTenantFeatureInput{Enabled: true}); err != nil {
		t.Fatal(err)
	}
	who, err := f.l.WhoAmI(patIn(f.home, f.homePat.ID))
	if err != nil {
		t.Fatal(err)
	}
	if want := []core.Feature{"off-thing", "on-thing"}; !slices.Equal(who.Features, want) {
		t.Errorf("a member's whoami features = %v, want %v", who.Features, want)
	}
	other, err := f.l.WhoAmI(authContext(f.otherAdmin))
	if err != nil {
		t.Fatal(err)
	}
	if want := []core.Feature{"fleet-thing", "on-thing"}; !slices.Equal(other.Features, want) {
		t.Errorf("the other tenant's features = %v, want %v untouched", other.Features, want)
	}

	if err := f.l.UnsetTenantFeature(ctx, "", "fleet-thing"); err != nil {
		t.Fatal(err)
	}
	if err := f.l.UnsetTenantFeature(ctx, "", "fleet-thing"); err != nil {
		t.Errorf("clearing a flag with no override = %v, want nothing to do", err)
	}
	all, err = f.l.ListTenantFeatures(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	if got := featureByName(t, all, "fleet-thing"); !got.Enabled || got.Source != core.FeatureFromInstance || got.Override != nil {
		t.Errorf("after clearing, fleet-thing = %+v, want the instance default back", got)
	}

	want := []string{"feature_flag.unset fleet-thing", "feature_flag.set off-thing", "feature_flag.set fleet-thing"}
	got := featureAuditLog(t, f.l, ctx)
	slices.Sort(want)
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Errorf("audit = %v, want %v", got, want)
	}
}

func TestFeatureOnAnswersInsideATransaction(t *testing.T) {
	f := newFeatureTenants(t)
	ctx := authContext(f.homeAdmin)
	if _, err := f.l.SetTenantFeature(ctx, "", "on-thing", core.SetTenantFeatureInput{Enabled: false}); err != nil {
		t.Fatal(err)
	}
	for name, want := range map[core.Feature]bool{"on-thing": false, "fleet-thing": true, "off-thing": false, "not-declared": false} {
		var got bool
		if err := f.l.read(ctx, f.homeAdmin, func(tx store.Tx) error {
			var err error
			got, err = f.l.featureOn(ctx, tx, name)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if got != want {
			t.Errorf("featureOn(%s) = %v, want %v", name, got, want)
		}
	}
}

func TestTenantFeatureRefusals(t *testing.T) {
	f := newFeatureTenants(t)
	admin := authContext(f.homeAdmin)
	member := patIn(f.home, f.homePat.ID)
	pinned := authContext(&core.Actor{ID: f.homeAdmin.ID, TenantID: f.home.TenantID, Kind: core.ActorUser,
		TokenID: "tok", Scopes: []core.Scope{core.ScopeAll}, ProjectID: "some-project"})
	on := core.SetTenantFeatureInput{Enabled: true}
	for _, r := range []struct {
		name string
		err  error
		kind core.Kind
	}{
		{"an undeclared flag", func() error { _, err := f.l.SetTenantFeature(admin, "", "no-such-flag", on); return err }(), core.KindInvalid},
		{"unsetting an undeclared flag", f.l.UnsetTenantFeature(admin, "", "no-such-flag"), core.KindInvalid},
		{"a member setting", func() error { _, err := f.l.SetTenantFeature(member, "", "off-thing", on); return err }(), core.KindForbidden},
		{"a member listing", func() error { _, err := f.l.ListTenantFeatures(member, ""); return err }(), core.KindForbidden},
		{"a pinned token", func() error { _, err := f.l.ListTenantFeatures(pinned, ""); return err }(), core.KindForbidden},
		{"a tenant admin naming another tenant", func() error {
			_, err := f.l.SetTenantFeature(admin, f.otherKey, "off-thing", on)
			return err
		}(), core.KindForbidden},
	} {
		if !core.IsKind(r.err, r.kind) {
			t.Errorf("%s = %v, want %s", r.name, r.err, r.kind)
		}
	}
	if got := featureAuditLog(t, f.l, admin); len(got) != 0 {
		t.Errorf("refusals were audited: %v", got)
	}
	all, err := f.l.ListTenantFeatures(authContext(f.otherAdmin), "")
	if err != nil {
		t.Fatal(err)
	}
	if got := featureByName(t, all, "off-thing"); got.Enabled {
		t.Errorf("a refused call changed the other tenant: %+v", got)
	}
}

func TestAGlobalAdminSetsAnotherTenantsFeature(t *testing.T) {
	f := newFeatureTenants(t)
	got, err := f.l.SetTenantFeature(f.global, f.otherKey, "off-thing", core.SetTenantFeatureInput{Enabled: true})
	if err != nil {
		t.Fatal(err)
	}
	if !got.Enabled || got.Source != core.FeatureFromTenant {
		t.Fatalf("set = %+v", got)
	}
	listed, err := f.l.ListTenantFeatures(f.global, f.otherKey)
	if err != nil || !featureByName(t, listed, "off-thing").Enabled {
		t.Fatalf("listing the other tenant as global admin = %+v, %v", listed, err)
	}
	otherCtx := authContext(f.otherAdmin)
	if actions := featureAuditLog(t, f.l, otherCtx); !slices.Equal(actions, []string{"feature_flag.set off-thing"}) {
		t.Errorf("the other tenant's audit = %v, want the global admin's change", actions)
	}
	if actions := featureAuditLog(t, f.l, authContext(f.homeAdmin)); len(actions) != 0 {
		t.Errorf("the global admin's own tenant recorded %v", actions)
	}
	home, err := f.l.ListTenantFeatures(authContext(f.homeAdmin), "")
	if err != nil || featureByName(t, home, "off-thing").Enabled {
		t.Errorf("the global admin's own tenant changed: %+v, %v", home, err)
	}
	if err := f.l.UnsetTenantFeature(f.global, f.otherKey, "off-thing"); err != nil {
		t.Fatal(err)
	}
}

func TestProductFeaturesAreWellFormed(t *testing.T) {
	if _, err := core.NewFeatureRegistry(core.Features.All()...); err != nil {
		t.Fatal(err)
	}
	l, _, _, admin := newLocalWith(t)
	all, err := l.ListTenantFeatures(authContext(admin), "")
	if err != nil || len(all) != len(core.Features.All()) {
		t.Fatalf("default registry lists %d flags (%v), want %d", len(all), err, len(core.Features.All()))
	}
}
