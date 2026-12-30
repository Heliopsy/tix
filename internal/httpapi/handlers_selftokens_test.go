// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/wire"
)

// selfServiceFixture is the API over the real service, so token routes
// answer as a server does, with the people it creates.
func selfServiceFixture(t *testing.T) *apiFixture {
	t.Helper()
	return newFixtureWith(t, func(f *apiFixture, cfg *httpapi.Config) { cfg.Service = f.local })
}

// loginToken creates a person of the role and stores a token like the one
// tix login mints for them: their role's scopes and account:read.
func loginToken(t *testing.T, f *apiFixture, handle string, role core.Role) (string, *core.User) {
	t.Helper()
	ctx := context.Background()
	u, err := f.local.CreateUser(f.adminContext(), core.CreateUserInput{Email: handle + "@example.com",
		Handle: handle, Role: role})
	if err != nil {
		t.Fatalf("creating %s: %v", handle, err)
	}
	m, err := auth.MintAPIToken(f.clock, f.tenantA.ID, core.CreateTokenInput{Name: handle + "-login",
		ActorID: u.ID, Scopes: append(role.Scopes(), core.ScopeAccountRead)})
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
	return m.Issued.Token, u
}

// adminContext is the fixture's admin, alice, as a token request carries her.
func (f *apiFixture) adminContext() context.Context {
	return core.WithTenant(core.WithActor(context.Background(), &core.Actor{ID: f.actorA.ID, TenantID: f.tenantA.ID,
		Kind: core.ActorUser, Handle: "alice", Scopes: []core.Scope{core.ScopeAll}, TokenID: "fixture"}),
		core.TenantScope{TenantID: f.tenantA.ID})
}

func TestSelfServiceTokenRoutes(t *testing.T) {
	f := selfServiceFixture(t)
	mo, moUser := loginToken(t, f, "mo", core.RoleMember)
	vi, _ := loginToken(t, f, "vi", core.RoleViewer)
	_, nell := loginToken(t, f, "nell", core.RoleMember)

	resp := f.do(http.MethodPost, wire.RouteTokens, f.hostA, vi, core.CreateTokenInput{Name: "vi-cli",
		Scopes: []core.Scope{core.ScopeTaskRead}})
	mustStatus(t, resp, http.StatusCreated)
	_ = resp.Body.Close()
	resp = f.do(http.MethodPost, wire.RouteTokens, f.hostA, vi, core.CreateTokenInput{Name: "vi-write",
		Scopes: []core.Scope{core.ScopeTaskWrite}})
	if code := errorCode(t, resp); resp.StatusCode != http.StatusForbidden || code != core.KindForbidden {
		t.Fatalf("a viewer minting task:write: %d %s", resp.StatusCode, code)
	}
	resp = f.do(http.MethodPost, wire.RouteTokens, f.hostA, mo, core.CreateTokenInput{Name: "for-nell",
		ActorID: nell.ID, Scopes: []core.Scope{core.ScopeTaskRead}})
	mustStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()

	resp = f.do(http.MethodPost, wire.RouteActors, f.hostA, vi, core.CreateAgentInput{Handle: "vi-bot"})
	mustStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()
	resp = f.do(http.MethodPost, wire.RouteActors, f.hostA, mo, core.CreateAgentInput{Handle: "mo-bot"})
	mustStatus(t, resp, http.StatusCreated)
	var bot core.Actor
	decodeBody(t, resp, &bot)
	if bot.Kind != core.ActorAgent || bot.OwnerID != moUser.ID {
		t.Fatalf("created %+v, want an agent mo owns", bot)
	}

	resp = f.do(http.MethodPost, wire.RouteTokens, f.hostA, mo, core.CreateTokenInput{Name: "mo-bot-run",
		ActorID: bot.ID, Scopes: []core.Scope{core.ScopeTaskRead}})
	mustStatus(t, resp, http.StatusCreated)
	var botTok core.IssuedToken
	decodeBody(t, resp, &botTok)
	if botTok.IssuedBy != moUser.ID {
		t.Errorf("issued_by = %q, want mo", botTok.IssuedBy)
	}

	resp = f.call(http.MethodPost, wire.RouteTokens, core.CreateTokenInput{Name: "alice-secret",
		Scopes: []core.Scope{core.ScopeTaskRead}})
	mustStatus(t, resp, http.StatusCreated)
	var aliceTok core.IssuedToken
	decodeBody(t, resp, &aliceTok)

	resp = f.do(http.MethodGet, wire.RouteTokens, f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusOK)
	body := readBody(t, resp)
	if strings.Contains(body, "alice-secret") || strings.Contains(body, "vi-cli") || !strings.Contains(body, "mo-login") {
		t.Errorf("mo's own listing = %s; want mo's tokens only", body)
	}
	resp = f.do(http.MethodGet, wire.RouteTokens+"?actor_id="+bot.ID, f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusOK)
	if body := readBody(t, resp); !strings.Contains(body, "mo-bot-run") {
		t.Errorf("mo's agent listing = %s", body)
	}
	resp = f.do(http.MethodGet, wire.RouteTokens+"?actor_id="+f.actorA.ID, f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusForbidden)
	if body := readBody(t, resp); strings.Contains(body, "alice-secret") {
		t.Errorf("a refused listing leaked a name: %s", body)
	}

	tokenPath := func(route, id string) string { return strings.Replace(route, "{id}", id, 1) }
	resp = f.do(http.MethodDelete, tokenPath(wire.RouteToken, aliceTok.ID), f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusNotFound)
	_ = resp.Body.Close()
	resp = f.do(http.MethodPost, tokenPath(wire.RouteTokenRotate, "alice-secret"), f.hostA, mo, core.RotateTokenInput{})
	mustStatus(t, resp, http.StatusNotFound)
	_ = resp.Body.Close()
	resp = f.do(http.MethodPost, tokenPath(wire.RouteTokenRotate, botTok.ID), f.hostA, mo, core.RotateTokenInput{})
	mustStatus(t, resp, http.StatusCreated)
	var rotated core.IssuedToken
	decodeBody(t, resp, &rotated)
	resp = f.do(http.MethodDelete, tokenPath(wire.RouteToken, rotated.ID), f.hostA, mo, nil)
	mustStatus(t, resp, http.StatusNoContent)
	_ = resp.Body.Close()

	owner := tokenPath(wire.RouteActorOwner, bot.ID)
	resp = f.do(http.MethodPut, owner, f.hostA, mo, core.SetAgentOwnerInput{Owner: "nell"})
	mustStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()
	resp = f.call(http.MethodPut, owner, core.SetAgentOwnerInput{Owner: "nell"})
	mustStatus(t, resp, http.StatusOK)
	var moved core.Actor
	decodeBody(t, resp, &moved)
	if moved.OwnerID != nell.ID {
		t.Errorf("owner after the hand-over = %q, want nell", moved.OwnerID)
	}
	resp = f.do(http.MethodPost, wire.RouteTokens, f.hostA, mo, core.CreateTokenInput{Name: "mo-bot-late",
		ActorID: bot.ID, Scopes: []core.Scope{core.ScopeTaskRead}})
	mustStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()
}

// PUT /actors/{id}/handle renames for an admin and answers status codes a
// client can act on for everybody else.
func TestRenameActorRoute(t *testing.T) {
	f := selfServiceFixture(t)
	mo, moUser := loginToken(t, f, "mo", core.RoleMember)
	loginToken(t, f, "nell", core.RoleMember)
	path := strings.Replace(wire.RouteActorHandle, "{id}", "mo", 1)

	for _, tc := range []struct {
		name  string
		token string
		in    core.RenameActorInput
		want  int
	}{
		{"a member", mo, core.RenameActorInput{Handle: "moe"}, http.StatusForbidden},
		{"a malformed handle", "", core.RenameActorInput{Handle: "mo e"}, http.StatusBadRequest},
		{"a taken handle", "", core.RenameActorInput{Handle: "nell"}, http.StatusConflict},
		{"a reserved handle", "", core.RenameActorInput{Handle: "local"}, http.StatusConflict},
		{"an admin", "", core.RenameActorInput{Handle: "moe"}, http.StatusOK},
	} {
		var resp *http.Response
		if tc.token == "" {
			resp = f.call(http.MethodPut, path, tc.in)
		} else {
			resp = f.do(http.MethodPut, path, f.hostA, tc.token, tc.in)
		}
		if resp.StatusCode != tc.want {
			t.Errorf("%s: status %d, want %d: %s", tc.name, resp.StatusCode, tc.want, readBody(t, resp))
			continue
		}
		if tc.want != http.StatusOK {
			_ = resp.Body.Close()
			continue
		}
		var renamed core.Actor
		decodeBody(t, resp, &renamed)
		if renamed.ID != moUser.ID || renamed.Handle != "moe" {
			t.Errorf("renamed = %+v, want mo's identifier under moe", renamed)
		}
	}
}

// PUT /actors/{id}/visibility holds an agent to a mode for its owner or an
// admin, once the flag is on.
func TestAgentVisibilityRoute(t *testing.T) {
	f := selfServiceFixture(t)
	mo, _ := loginToken(t, f, "mo", core.RoleMember)
	resp := f.do(http.MethodPost, wire.RouteActors, f.hostA, mo, core.CreateAgentInput{Handle: "mo-queue"})
	mustStatus(t, resp, http.StatusCreated)
	var bot core.Actor
	decodeBody(t, resp, &bot)
	path := strings.Replace(wire.RouteActorVisibility, "{id}", bot.ID, 1)
	assigned := core.SetAgentVisibilityInput{Visibility: core.VisibilityAssigned}
	resp = f.call(http.MethodPut, path, assigned)
	mustStatus(t, resp, http.StatusBadRequest)
	_ = resp.Body.Close()
	resp = f.call(http.MethodPut, strings.NewReplacer("{ref}", "~", "{name}", string(core.FeatureAgentVisibility)).Replace(wire.RouteTenantFeature),
		core.SetTenantFeatureInput{Enabled: true})
	mustStatus(t, resp, http.StatusOK)
	_ = resp.Body.Close()
	resp = f.do(http.MethodPut, path, f.hostA, mo, assigned)
	mustStatus(t, resp, http.StatusOK)
	var got core.Actor
	decodeBody(t, resp, &got)
	if got.Visibility != core.VisibilityAssigned {
		t.Errorf("the owner set %q, want assigned", got.Visibility)
	}
	resp = f.call(http.MethodPut, path, core.SetAgentVisibilityInput{Visibility: "mine"})
	mustStatus(t, resp, http.StatusBadRequest)
	_ = resp.Body.Close()
}
