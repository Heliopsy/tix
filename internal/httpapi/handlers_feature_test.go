// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/service"
	"github.com/heliopsy/tix/internal/wire"
)

func featurePath(ref, name string) string {
	p := strings.Replace(wire.RouteTenantFeature, "{ref}", ref, 1)
	return strings.Replace(p, "{name}", name, 1)
}

func TestTenantFeatureEndpoints(t *testing.T) {
	f := newFixtureOver(t, []service.Option{service.WithFeatureRegistry(core.MustFeatureRegistry(
		core.FeatureFlag{Name: "wire-thing", Description: "Tested over the wire.", Stage: core.FeatureBeta}))})
	list := strings.Replace(wire.RouteTenantFeatures, "{ref}", wire.TenantSelf, 1)
	listed := func() []core.TenantFeature {
		t.Helper()
		resp := f.call(http.MethodGet, list, nil)
		mustStatus(t, resp, http.StatusOK)
		var page struct {
			Items []core.TenantFeature `json:"items"`
		}
		decodeBody(t, resp, &page)
		return page.Items
	}
	if got := listed(); len(got) != 1 || got[0].Name != "wire-thing" || got[0].Enabled || got[0].Override != nil {
		t.Fatalf("listed = %+v", got)
	}

	resp := f.call(http.MethodPut, featurePath(wire.TenantSelf, "wire-thing"), core.SetTenantFeatureInput{Enabled: true})
	mustStatus(t, resp, http.StatusOK)
	var set core.TenantFeature
	decodeBody(t, resp, &set)
	if !set.Enabled || set.Override == nil || !*set.Override || set.Source != core.FeatureFromTenant {
		t.Fatalf("put answered %+v", set)
	}
	if got := listed(); !got[0].Enabled || got[0].Override == nil {
		t.Errorf("listed after put = %+v", got)
	}
	resp = f.call(http.MethodGet, wire.RouteWhoAmI, nil)
	mustStatus(t, resp, http.StatusOK)
	var who core.Actor
	decodeBody(t, resp, &who)
	if !slices.Equal(who.Features, []core.Feature{"wire-thing"}) {
		t.Errorf("whoami features = %v", who.Features)
	}

	for range 2 {
		mustStatus(t, f.call(http.MethodDelete, featurePath(wire.TenantSelf, "wire-thing"), nil), http.StatusNoContent)
	}
	if got := listed(); got[0].Enabled || got[0].Override != nil {
		t.Errorf("listed after delete = %+v", got)
	}
	mustStatus(t, f.call(http.MethodPut, featurePath(wire.TenantSelf, "no-such-flag"), core.SetTenantFeatureInput{Enabled: true}),
		http.StatusBadRequest)
	mustStatus(t, f.call(http.MethodGet, strings.Replace(wire.RouteTenantFeatures, "{ref}", "other", 1), nil),
		http.StatusForbidden)
}
