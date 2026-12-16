// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// mintSSOSession mints pat a session of home as a provider sign-in would.
func mintSSOSession(t *testing.T, f twoTenants) *core.Session {
	t.Helper()
	actor := &core.Actor{ID: f.homePat.ID, TenantID: f.home.TenantID, Kind: core.ActorUser, Role: core.RoleMember}
	result, err := f.l.mintSessionIf(context.Background(), f.home, actor,
		core.SessionOrigin{Method: core.LoginMethodSSO("okta")}, func(*mutation) (bool, error) { return true, nil })
	if err != nil {
		t.Fatal(err)
	}
	return result.Session
}

// sessionsOf counts the live sessions an actor holds in its tenant.
func sessionsOf(t *testing.T, f twoTenants, scope core.TenantScope, actorID string) int {
	t.Helper()
	n := 0
	if err := f.l.store.View(context.Background(), scope, func(tx store.Tx) error {
		all, err := tx.ListActorSessions(context.Background(), actorID, f.l.clock.Now(), core.Page{Limit: 100})
		n = len(all)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return n
}

func TestASingleSignOnSwitchIsRefusedWithTheTargetToSignInTo(t *testing.T) {
	f := newTwoTenants(t)
	from := mintSSOSession(t, f)
	before := sessionsOf(t, f, f.other, f.otherPat.ID)

	result, err := f.l.SwitchTenant(f.sessionContext(t, from, f.sharedHost()), core.SwitchTenantInput{Tenant: " Other "})
	var domain *core.Error
	if result != nil || !errors.As(err, &domain) || domain.Kind != core.KindForbidden {
		t.Fatalf("a single sign-on switch = %+v, %v, want forbidden", result, err)
	}
	if domain.Details[core.DetailReason] != ReasonSSOSessionConfined || domain.Details[DetailTenant] != "other" {
		t.Errorf("the refusal's details = %v, want reason %s and tenant other", domain.Details, ReasonSSOSessionConfined)
	}
	if !strings.Contains(domain.Message, "tix login --tenant other") || !strings.Contains(domain.Message, "sign-in screen") {
		t.Errorf("the refusal = %q, want it to name the browser sign-in and the command", domain.Message)
	}
	if got := sessionsOf(t, f, f.other, f.otherPat.ID); got != before {
		t.Errorf("the refused switch minted %d sessions in the target, want none", got-before)
	}
	if got := len(logins(t, f.l, f.otherAdmin)); got != 0 {
		t.Errorf("the refused switch recorded %d sign-ins in the target, want none", got)
	}
	if !f.sessionLives(t, from) {
		t.Error("the refused switch ended the session; the surface decides that")
	}
}

func TestASingleSignOnSwitchToATenantThePersonIsNotInIsNotFound(t *testing.T) {
	f := newTwoTenants(t)
	solo := seedUser(t, f.l, f.homeAdmin, "solo@example.com")
	actor := &core.Actor{ID: solo.ID, TenantID: f.home.TenantID, Kind: core.ActorUser, Role: core.RoleMember}
	result, err := f.l.mintSessionIf(context.Background(), f.home, actor,
		core.SessionOrigin{Method: core.LoginMethodSSO("okta")}, func(*mutation) (bool, error) { return true, nil })
	if err != nil {
		t.Fatal(err)
	}
	ctx := f.sessionContext(t, result.Session, f.sharedHost())
	for _, key := range []string{"other", "nowhere"} {
		_, err := f.l.SwitchTenant(ctx, core.SwitchTenantInput{Tenant: key})
		var domain *core.Error
		if !errors.As(err, &domain) || domain.Kind != core.KindNotFound || domain.Details[DetailTenant] != nil ||
			domain.Details[core.DetailReason] != nil {
			t.Errorf("a single sign-on switch to %s = %v, want a bare not found", key, err)
		}
	}
}

func TestASwitchToATenantServedElsewhereNamesItsAddress(t *testing.T) {
	f := newTwoTenants(t)
	if err := f.l.store.Update(context.Background(), f.other, func(tx store.Tx) error {
		return tx.AddDomain(context.Background(), &core.Domain{Hostname: "other.example.test"})
	}); err != nil {
		t.Fatal(err)
	}
	from := mintSSOSession(t, f)
	_, err := f.l.SwitchTenant(f.sessionContext(t, from, f.sharedHost()), core.SwitchTenantInput{Tenant: "other"})
	var domain *core.Error
	if !errors.As(err, &domain) || domain.Details[core.DetailReason] != ReasonServedElsewhere ||
		domain.Details[DetailHost] != "other.example.test" {
		t.Errorf("a switch to a tenant at its own address = %v, want reason %s naming the host", err, ReasonServedElsewhere)
	}
}
