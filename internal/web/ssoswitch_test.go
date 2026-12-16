// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/web"
)

// ssoSessionToken is the session pat holds in home, minted as a provider
// sign-in would mint it.
const ssoSessionToken = "pat-home-sso-session-token"

// ssoVisitor is pat's browser holding a session of home signed in through
// single sign-on, with the CSRF cookie a first page sets.
func (w *switchWorld) ssoVisitor() *visitor {
	w.t.Helper()
	ctx := context.Background()
	if err := w.store.Update(ctx, core.TenantScope{TenantID: w.home.ID}, func(tx store.Tx) error {
		return tx.CreateSession(ctx, w.patIDs["home"], auth.HashToken(ssoSessionToken), w.clk.Now().Add(time.Hour),
			core.SessionOrigin{Method: core.LoginMethodSSO("okta"), SignedInAt: w.clk.Now()})
	}); err != nil {
		w.t.Fatal(err)
	}
	v := w.visitor()
	u, _ := url.Parse(w.srv.URL)
	v.client.Jar.SetCookies(u, []*http.Cookie{{Name: auth.SessionCookieName, Value: ssoSessionToken, Path: "/"}})
	if resp, _ := v.do(http.MethodGet, web.RouteProjects, nil); resp.StatusCode != http.StatusOK {
		w.t.Fatalf("the single sign-on session reading projects = %d", resp.StatusCode)
	}
	return v
}

// signInTenant is the tenant the browser's jar names to sign in to, read
// where the cookie travels: the sign-in screen, not the root.
func (v *visitor) signInTenant() string {
	u, _ := url.Parse(v.w.srv.URL + web.RouteLogin)
	for _, c := range v.client.Jar.Cookies(u) {
		if c.Name == auth.SignInTenantCookieName {
			return c.Value
		}
	}
	return ""
}

// addGitHubProvider gives a tenant an enabled GitHub provider keyed gh.
func (w *switchWorld) addGitHubProvider(tenantID string) {
	w.t.Helper()
	ctx := core.WithTenant(core.WithActor(context.Background(), core.SystemActor(tenantID)),
		core.TenantScope{TenantID: tenantID})
	if _, err := w.local.CreateSSOProvider(ctx, core.CreateSSOProviderInput{Key: "gh", Kind: core.SSOKindGitHub,
		DisplayName: "GitHub", ClientID: "client", ClientSecret: "secret"}); err != nil {
		w.t.Fatalf("adding a provider: %v", err)
	}
}

// loginsIn counts the sign-ins recorded in a tenant.
func (w *switchWorld) loginsIn(tenantID string) int {
	w.t.Helper()
	n := 0
	ctx := context.Background()
	if err := w.store.View(ctx, core.TenantScope{TenantID: tenantID}, func(tx store.Tx) error {
		entries, err := tx.ListAudit(ctx, core.AuditFilter{Actions: []string{"user.login"}})
		n = len(entries)
		return err
	}); err != nil {
		w.t.Fatal(err)
	}
	return n
}

func TestASingleSignOnSwitchSendsTheBrowserToTheTargetsSignIn(t *testing.T) {
	w := newSwitchWorld(t)
	pat := w.ssoVisitor()
	before := w.loginsIn(w.test.ID)

	resp, page := pat.do(http.MethodPost, web.RouteSwitch, url.Values{"to": {"test"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != web.RouteLogin+"?switched=sso" {
		t.Fatalf("a single sign-on switch = %d to %q, want the target's sign-in screen\n%s",
			resp.StatusCode, resp.Header.Get("Location"), page)
	}
	if got := pat.cookie(auth.SessionCookieName); got != "" {
		t.Errorf("after the refused switch the browser still holds session %q, want it signed out", got)
	}
	if got := pat.signInTenant(); got != "test" {
		t.Errorf("after the refused switch the browser names %q to sign in to, want test", got)
	}
	if got := w.loginsIn(w.test.ID); got != before {
		t.Errorf("the refused switch recorded %d sign-ins in the target, want none", got-before)
	}
	stale := w.visitor()
	u, _ := url.Parse(w.srv.URL)
	stale.client.Jar.SetCookies(u, []*http.Cookie{{Name: auth.SessionCookieName, Value: ssoSessionToken, Path: "/"}})
	if resp, _ := stale.do(http.MethodGet, web.RouteProjects, nil); resp.StatusCode != http.StatusSeeOther {
		t.Errorf("the session the switch left reads projects with %d, want it ended", resp.StatusCode)
	}

	resp, page = pat.do(http.MethodGet, web.RouteLogin+"?switched=sso", nil)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("the sign-in screen = %d", resp.StatusCode)
	}
	if note := between(t, page, `<p class="note" role="status">`, "</p>"); !strings.Contains(note, "single sign-on") {
		t.Errorf("the sign-in screen's notice = %q, want it to say why", note)
	}

	w.addGitHubProvider(w.test.ID)
	resp, _ = pat.do(http.MethodGet, web.RouteLogin+"?switched=sso", nil)
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != "/login/sso/gh?next=%2F" {
		t.Fatalf("the sign-in screen of a tenant with one provider = %d to %q, want its provider",
			resp.StatusCode, resp.Header.Get("Location"))
	}
	resp, _ = pat.do(http.MethodGet, "/login/sso/gh?next=%2F", nil)
	if resp.StatusCode != http.StatusSeeOther || !strings.HasPrefix(resp.Header.Get("Location"), "https://github.com/") {
		t.Errorf("starting the target's provider = %d to %q, want sent to GitHub", resp.StatusCode, resp.Header.Get("Location"))
	}
}

func TestTheSignInTenantCookieOnlyPicksTheSignInScreen(t *testing.T) {
	w := newSwitchWorld(t)
	w.addGitHubProvider(w.test.ID)
	u, _ := url.Parse(w.srv.URL)

	bare := w.visitor()
	if resp, _ := bare.do(http.MethodGet, "/login/sso/gh", nil); resp.StatusCode != http.StatusNotFound {
		t.Errorf("another tenant's provider from the host's own sign-in = %d, want not found", resp.StatusCode)
	}

	stale := w.visitor()
	stale.client.Jar.SetCookies(u, []*http.Cookie{{Name: auth.SignInTenantCookieName, Value: "gone", Path: "/login"}})
	if resp, _ := stale.do(http.MethodGet, web.RouteLogin, nil); resp.StatusCode != http.StatusOK {
		t.Errorf("the sign-in screen with a cookie naming no tenant = %d, want it drawn for the host", resp.StatusCode)
	}
	elsewhere := w.visitor()
	elsewhere.client.Jar.SetCookies(u, []*http.Cookie{{Name: auth.SignInTenantCookieName, Value: "away", Path: "/login"}})
	if resp, _ := elsewhere.do(http.MethodGet, web.RouteLogin, nil); resp.StatusCode != http.StatusOK {
		t.Errorf("the sign-in screen with a cookie naming a tenant served elsewhere = %d, want it drawn", resp.StatusCode)
	}

	pat := w.visitor()
	pat.client.Jar.SetCookies(u, []*http.Cookie{{Name: auth.SignInTenantCookieName, Value: "test", Path: "/login"}})
	if pat.signInTenant() != "test" {
		t.Fatal("the jar does not hold the sign-in cookie the test set")
	}
	pat.signIn("pat@example.test")
	if got := pat.signInTenant(); got != "" {
		t.Errorf("after signing in the browser still names tenant %q to sign in to", got)
	}
}

func TestASingleSignOnSwitchToATenantThePersonIsNotInIsNotFound(t *testing.T) {
	w := newSwitchWorld(t)
	seedTenant(t, w.store, "other", "Other")
	pat := w.ssoVisitor()
	for _, key := range []string{"other", "nowhere"} {
		resp, page := pat.do(http.MethodPost, web.RouteSwitch, url.Values{"to": {key}})
		if resp.StatusCode != http.StatusNotFound || resp.Header.Get("Location") != "" {
			t.Errorf("a single sign-on switch to %s = %d to %q, want not found", key, resp.StatusCode, resp.Header.Get("Location"))
		}
		if strings.Contains(between(t, page, `<section class="failure">`, "</section>"), "single sign-on") {
			t.Errorf("the refusal for %s tells a non-member about single sign-on", key)
		}
		if pat.cookie(auth.SessionCookieName) != ssoSessionToken || pat.signInTenant() != "" {
			t.Errorf("a switch to %s that is not found changed the browser's cookies", key)
		}
	}
}

func TestARefusalForAnotherReasonThanAScopeDoesNotPointAtAnAdministrator(t *testing.T) {
	w := newSwitchWorld(t)
	if err := w.store.Unscoped(context.Background(), func(u store.UnscopedTx) error {
		w.test.RequireTOTPWeb = true
		return u.UpdateTenant(context.Background(), &w.test)
	}); err != nil {
		t.Fatal(err)
	}
	pat := w.visitor()
	pat.signIn("pat@example.test")
	resp, page := pat.do(http.MethodPost, web.RouteSwitch, url.Values{"to": {"test"}})
	if resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a switch owing a second factor = %d, want forbidden", resp.StatusCode)
	}
	failure := between(t, page, `<section class="failure">`, "</section>")
	if strings.Contains(failure, "failure-hint") || strings.Contains(failure, "scope the message names") {
		t.Errorf("a second factor refusal tells the reader to ask for a scope:\n%s", failure)
	}
}

func TestSignInThereFromAConfinedRowLandsOnTheTargetsSignIn(t *testing.T) {
	w := newSwitchWorld(t)
	pat := w.visitor()
	w.ssoSignIn(pat)
	pat.do(http.MethodGet, web.RouteProjects, nil)
	w.addGitHubProvider(w.test.ID)

	_, page := pat.do(http.MethodGet, web.RouteProjects+"?dialog=tenants", nil)
	form := between(t, switcherRowOf(t, page, "test"), `<form method="post" action="/switch"`, "</form>")
	if !strings.Contains(form, `name="to" value="test"`) || !strings.Contains(form, ">Sign in there</button>") {
		t.Fatalf("test's confined row form = %q, want Sign in there posting the switch", form)
	}
	before := w.loginsIn(w.test.ID)
	resp, _ := pat.do(http.MethodPost, web.RouteSwitch, url.Values{"to": {"test"}})
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != web.RouteLogin+"?switched=sso" {
		t.Fatalf("Sign in there = %d to %q, want the target's sign-in", resp.StatusCode, resp.Header.Get("Location"))
	}
	if pat.cookie(auth.SessionCookieName) != "" || pat.signInTenant() != "test" || w.loginsIn(w.test.ID) != before {
		t.Error("Sign in there did not sign out and name test without minting anything there")
	}
	resp, _ = pat.do(http.MethodGet, web.RouteLogin+"?switched=sso", nil)
	if resp.Header.Get("Location") != "/login/sso/gh?next=%2F" {
		t.Errorf("the target's sign-in sent the browser to %q, want its one provider", resp.Header.Get("Location"))
	}
}
