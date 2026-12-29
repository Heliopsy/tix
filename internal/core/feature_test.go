// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"slices"
	"testing"
	"time"
)

func TestNewFeatureRegistryRefusesMalformedFlags(t *testing.T) {
	t.Parallel()
	ok := FeatureFlag{Name: "access-levels", Description: "Levels.", Stage: FeatureBeta}
	for _, tc := range []struct {
		name  string
		flags []FeatureFlag
		valid bool
	}{
		{"empty", nil, true},
		{"one", []FeatureFlag{ok}, true},
		{"twice", []FeatureFlag{ok, ok}, false},
		{"capitals", []FeatureFlag{{Name: "Access", Description: "x", Stage: FeatureBeta}}, false},
		{"leading dash", []FeatureFlag{{Name: "-a", Description: "x", Stage: FeatureBeta}}, false},
		{"double dash", []FeatureFlag{{Name: "a--b", Description: "x", Stage: FeatureBeta}}, false},
		{"underscore", []FeatureFlag{{Name: "a_b", Description: "x", Stage: FeatureBeta}}, false},
		{"no description", []FeatureFlag{{Name: "a", Stage: FeatureBeta}}, false},
		{"no stage", []FeatureFlag{{Name: "a", Description: "x"}}, false},
	} {
		_, err := NewFeatureRegistry(tc.flags...)
		if (err == nil) != tc.valid {
			t.Errorf("%s: err = %v, want valid=%v", tc.name, err, tc.valid)
		}
	}
	r := MustFeatureRegistry(ok)
	if _, found := r.Lookup("access-levels"); !found {
		t.Error("a declared flag is not found")
	}
	if got := r.Unknown([]string{"access-levels", "nope"}); !slices.Equal(got, []string{"nope"}) {
		t.Errorf("unknown = %v", got)
	}
	all := r.All()
	all[0].Name = "changed"
	if _, found := r.Lookup("access-levels"); !found {
		t.Error("a caller's copy changed the registry")
	}
}

func TestResolveFeatureTakesTheNearestLayer(t *testing.T) {
	t.Parallel()
	f := FeatureFlag{Name: "x", Description: "x", Stage: FeatureBeta}
	at := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	on := &FeatureOverride{Name: "x", Enabled: true, UpdatedBy: "a1", UpdatedAt: at}
	off := &FeatureOverride{Name: "x", Enabled: false, UpdatedAt: at}
	for _, tc := range []struct {
		name     string
		instance map[Feature]bool
		override *FeatureOverride
		enabled  bool
		source   FeatureSource
	}{
		{"declared default", nil, nil, false, FeatureFromDefault},
		{"instance on", map[Feature]bool{"x": true}, nil, true, FeatureFromInstance},
		{"another flag on the instance", map[Feature]bool{"y": true}, nil, false, FeatureFromDefault},
		{"tenant on", nil, on, true, FeatureFromTenant},
		{"tenant off over instance on", map[Feature]bool{"x": true}, off, false, FeatureFromTenant},
	} {
		got := ResolveFeature(f, tc.instance, tc.override)
		if got.Enabled != tc.enabled || got.Source != tc.source || (got.Override != nil) != (tc.override != nil) {
			t.Errorf("%s: %+v, want enabled=%v from %s", tc.name, got, tc.enabled, tc.source)
		}
	}
	if got := ResolveFeature(f, nil, on); got.UpdatedBy != "a1" || got.UpdatedAt == nil || !got.UpdatedAt.Equal(at) {
		t.Errorf("override provenance lost: %+v", got)
	}
}
