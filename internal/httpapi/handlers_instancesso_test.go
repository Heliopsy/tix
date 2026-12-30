// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/egress"
	"github.com/heliopsy/tix/internal/service"
	"github.com/heliopsy/tix/internal/sso/ssotest"
	"github.com/heliopsy/tix/internal/wire"
)

func TestInstanceSSOOverHTTP(t *testing.T) {
	f := newFixtureOver(t, []service.Option{service.WithTOTPKey(apiTOTPKey), service.WithEgress(egress.Permissive())})
	idp := ssotest.NewOIDC(t, f.clock.Now)
	global := f.globalAdminToken()
	in := core.CreateInstanceSSOProviderInput{Key: "corp", Kind: core.SSOKindOIDC, Issuer: idp.Issuer(),
		ClientID: idp.ClientID, ClientSecret: idp.ClientSecret}
	refused := f.do(http.MethodPost, wire.RouteInstanceSSOProviders, f.hostA, f.tokenA, in)
	mustStatus(t, refused, http.StatusForbidden)
	resp := f.do(http.MethodPost, wire.RouteInstanceSSOProviders, f.hostA, global, in)
	mustStatus(t, resp, http.StatusCreated)
	var created core.InstanceSSOProvider
	decodeBody(t, resp, &created)
	if !created.SecretSet {
		t.Errorf("created = %+v, want the secret set", created)
	}
	path := strings.Replace(wire.RouteInstanceSSOProvider, "{id}", "corp", 1)
	name := "Corp ID"
	for _, call := range []struct {
		method string
		body   any
	}{{http.MethodGet, nil}, {http.MethodPatch, core.UpdateInstanceSSOProviderInput{DisplayName: &name}}} {
		resp := f.do(call.method, path, f.hostA, global, call.body)
		mustStatus(t, resp, http.StatusOK)
		_ = resp.Body.Close()
	}
	listed := f.do(http.MethodGet, wire.RouteInstanceSSOProviders, f.hostA, global, nil)
	mustStatus(t, listed, http.StatusOK)
	var page wire.Page[core.InstanceSSOProvider]
	decodeBody(t, listed, &page)
	if len(page.Items) != 1 || page.Items[0].DisplayName != name {
		t.Fatalf("listed = %+v", page.Items)
	}

	optIns := f.do(http.MethodGet, wire.RouteSSOOptIns, f.hostA, f.tokenA, nil)
	mustStatus(t, optIns, http.StatusUnprocessableEntity)
	_ = optIns.Body.Close()
	flag := strings.Replace(strings.Replace(wire.RouteTenantFeature, "{ref}", wire.TenantSelf, 1), "{name}",
		string(core.FeatureInstanceSSO), 1)
	mustStatus(t, f.do(http.MethodPut, flag, f.hostA, f.tokenA, core.SetTenantFeatureInput{Enabled: true}), http.StatusOK)
	optIn := strings.Replace(wire.RouteSSOOptIn, "{id}", "corp", 1)
	resp = f.do(http.MethodPut, optIn, f.hostA, f.tokenA, core.SetSSOOptInInput{
		RoleMapping: &map[string]core.Role{"eng": core.RoleMember}})
	mustStatus(t, resp, http.StatusOK)
	var opted core.SSOOptIn
	decodeBody(t, resp, &opted)
	if !opted.OptedIn || opted.RoleMapping["eng"] != core.RoleMember {
		t.Errorf("opted in = %+v", opted)
	}
	optIns = f.do(http.MethodGet, wire.RouteSSOOptIns, f.hostA, f.tokenA, nil)
	mustStatus(t, optIns, http.StatusOK)
	_ = optIns.Body.Close()
	resp = f.do(http.MethodDelete, optIn, f.hostA, f.tokenA, nil)
	mustStatus(t, resp, http.StatusOK)
	var out core.SSOOptOut
	decodeBody(t, resp, &out)
	if out.Key != "corp" {
		t.Errorf("opted out = %+v", out)
	}
	mustStatus(t, f.do(http.MethodDelete, path, f.hostA, global, nil), http.StatusNoContent)
	gone := f.do(http.MethodGet, path, f.hostA, global, nil)
	mustStatus(t, gone, http.StatusNotFound)
	_ = gone.Body.Close()
	bad := f.do(http.MethodPost, wire.RouteInstanceSSOProviders, f.hostA, global, "not an object")
	mustStatus(t, bad, http.StatusBadRequest)
	_ = bad.Body.Close()
}
