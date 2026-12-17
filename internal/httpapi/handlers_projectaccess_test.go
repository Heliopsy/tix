// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/wire"
)

func projectRoute(route, ref string) string { return strings.Replace(route, "{ref}", ref, 1) }

// memberToken seeds a tenant member and a token carrying a member's scopes.
func memberToken(t *testing.T, f *apiFixture, handle string) string {
	t.Helper()
	ctx := context.Background()
	actor := core.Actor{Kind: core.ActorUser, Handle: handle, Role: core.RoleMember}
	minted := func() string {
		if err := f.store.Update(ctx, core.TenantScope{TenantID: f.tenantA.ID}, func(tx store.Tx) error {
			return tx.CreateActor(ctx, &actor)
		}); err != nil {
			t.Fatalf("creating %s: %v", handle, err)
		}
		m, err := auth.MintAPIToken(f.clock, f.tenantA.ID, core.CreateTokenInput{
			Name: handle + "-token", ActorID: actor.ID, Scopes: core.RoleMember.Scopes(),
		})
		if err != nil {
			t.Fatalf("minting: %v", err)
		}
		stored := m.Issued.APIToken
		if err := f.store.Update(ctx, core.TenantScope{TenantID: f.tenantA.ID}, func(tx store.Tx) error {
			row := stored
			return tx.CreateToken(ctx, &row, m.Hash)
		}); err != nil {
			t.Fatalf("storing token: %v", err)
		}
		f.lookup.byHash[m.Hash] = &stored
		return m.Issued.Token
	}
	return minted()
}

func TestProjectAccessEndpoints(t *testing.T) {
	f := newFixture(t)
	mo := memberToken(t, f, "mo")
	seedProject(t, f.store, f.tenantA.ID, "secret")

	resp := f.call(http.MethodPut, projectRoute(wire.RouteProjectRestriction, "secret"), core.ProjectRestrictionInput{Restricted: true})
	mustStatus(t, resp, http.StatusOK)
	var restricted core.Project
	decodeBody(t, resp, &restricted)
	if !restricted.Restricted {
		t.Fatalf("the restriction answer = %+v", restricted)
	}

	resp = f.do(http.MethodGet, projectRoute(wire.RouteProject, "secret"), f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusNotFound)
	_ = resp.Body.Close()
	hidden := f.do(http.MethodGet, projectRoute(wire.RouteProjectAccess, "secret"), f.hostA, mo, nil)
	unknown := f.do(http.MethodGet, projectRoute(wire.RouteProjectAccess, "nosuch"), f.hostA, mo, nil)
	if hidden.StatusCode != unknown.StatusCode || errorCode(t, hidden) != errorCode(t, unknown) {
		t.Fatalf("reading a hidden project's grants answers %d, an unknown one's %d", hidden.StatusCode, unknown.StatusCode)
	}
	resp = f.do(http.MethodGet, projectRoute(wire.RouteProjectAccess, "infra"), f.hostA, mo, nil)
	if code := errorCode(t, resp); resp.StatusCode != http.StatusForbidden || code != core.KindForbidden {
		t.Fatalf("a member reading grants: %d %s", resp.StatusCode, code)
	}

	resp = f.call(http.MethodPut, projectRoute(wire.RouteProjectGrants, "secret"), core.ProjectGrantInput{Subject: "mo", Role: core.ProjectRoleViewer})
	mustStatus(t, resp, http.StatusOK)
	var grant core.ProjectGrant
	decodeBody(t, resp, &grant)
	if grant.Subject != "mo" || grant.Role != core.ProjectRoleViewer || grant.ActorID == "" {
		t.Fatalf("the grant answer = %+v", grant)
	}
	resp = f.call(http.MethodPut, projectRoute(wire.RouteProjectGrants, "secret"), core.ProjectGrantInput{Subject: "mo", Role: "owner"})
	if code := errorCode(t, resp); resp.StatusCode != http.StatusBadRequest || code != core.KindInvalid {
		t.Fatalf("an unknown role: %d %s", resp.StatusCode, code)
	}

	resp = f.call(http.MethodGet, projectRoute(wire.RouteProjectAccess, "secret"), nil)
	mustStatus(t, resp, http.StatusOK)
	var access core.ProjectAccess
	decodeBody(t, resp, &access)
	if !access.Restricted || access.Project != "secret" || len(access.Grants) != 1 {
		t.Fatalf("the access answer = %+v", access)
	}

	resp = f.do(http.MethodGet, projectRoute(wire.RouteProject, "secret"), f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusOK)
	var seen core.Project
	decodeBody(t, resp, &seen)
	if seen.YourRole != core.ProjectRoleViewer || !seen.Restricted {
		t.Fatalf("the grantee reads %+v", seen)
	}

	grantPath := strings.Replace(projectRoute(wire.RouteProjectGrant, "secret"), "{subject}", "mo", 1)
	resp = f.call(http.MethodDelete, grantPath, nil)
	mustStatus(t, resp, http.StatusNoContent)
	_ = resp.Body.Close()
	resp = f.call(http.MethodDelete, grantPath, nil)
	mustStatus(t, resp, http.StatusNotFound)
	_ = resp.Body.Close()
	resp = f.do(http.MethodGet, projectRoute(wire.RouteProject, "secret"), f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusNotFound)
	_ = resp.Body.Close()
}
