// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"errors"
	"net/http"
	"net/url"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
)

// RouteSwitch is the Choose a tenant screen and the form moving a session to
// another tenant on this host.
const RouteSwitch = "/switch"

// switcherDialog is the id of the header's tenant dialog, so ?dialog=tenants
// draws it in place without scripting.
const switcherDialog = "tenants"

// switchTemplate is the Choose a tenant screen.
const switchTemplate = "switch.html"

// switchRoutes are the tenant switcher's screen and form.
func (h *handler) switchRoutes() []route {
	return []route{
		get(RouteSwitch, switchTemplate, h.showSwitch, "WhoAmI"),
		post(RouteSwitch, h.doSwitch, "SwitchTenant", "Logout"),
		getFile(RouteTenantIcon, h.showTenantIcon, "GetTenantIcon"),
	}
}

// tenantSwitcher is the reader's tenants, for the header's dialog and the
// Choose a tenant screen. It is drawn only for somebody who belongs to more
// than one.
type tenantSwitcher struct {
	Current string
	Rows    []switcherRow
	// GlobalAdmin links the dialog to the Global admin area, where a global
	// admin reaches tenants they are no member of; those are not listed here.
	GlobalAdmin bool
	CSRF        string
	Here        string
	Next        string
	Opener      dialogOpener
	// Mark is the current tenant's icon, drawn on the button opening the
	// dialog.
	Mark iconMark
}

// switcherRow is one of the reader's tenants.
type switcherRow struct {
	Key  string
	Name string
	Role core.Role
	// Mark is the tenant's icon, or a monogram of its name.
	Mark iconMark
	// Current marks the tenant this session is in; it has no button.
	Current bool
	// Switch offers the Switch button: the tenant is served on this host.
	Switch bool
	// Confined marks a tenant this host serves that the session, signed in
	// through single sign-on, cannot switch to. It has no Switch button;
	// Sign in there posts the switch, whose refusal leads to that tenant's
	// own sign-in.
	Confined bool
	// Link is the tenant's own sign-in page, for a tenant served at an
	// address of its own.
	Link string
}

// Many reports whether the reader has a tenant to move to at all.
func (s *tenantSwitcher) Many() bool { return s != nil && len(s.Rows) > 1 }

// Choices counts the tenants the reader could pick on this host.
func (s *tenantSwitcher) Choices() int {
	if s == nil {
		return 0
	}
	n := 0
	for _, r := range s.Rows {
		if r.Current || r.Switch {
			n++
		}
	}
	return n
}

// switcherFor builds the reader's switcher from their whoami answer, which
// lists memberships only for a session. A tenant this host serves is a
// Switch button, unless the session would be refused there; one at an address
// of its own is a link to its sign-in page; one this host cannot serve and
// that has no address is listed plainly.
func (h *handler) switcherFor(r *http.Request, me *core.Actor, here string) *tenantSwitcher {
	if me == nil || len(me.Memberships) < 2 {
		return nil
	}
	served, _ := core.ServedHostFrom(r.Context())
	scheme := "http"
	if h.secureCookie(r) {
		scheme = "https"
	}
	name := me.TenantName
	out := &tenantSwitcher{Current: me.TenantKey, GlobalAdmin: me.GlobalAdmin, CSRF: csrfFrom(r), Here: here,
		Mark: tenantMark(me.TenantKey, me.TenantName, me.TenantIcon, me.TenantIconName, me.TenantIconImage, true)}
	for _, m := range me.Memberships {
		row := switcherRow{Key: m.TenantKey, Name: m.TenantName, Role: m.Role, Current: m.TenantID == me.TenantID,
			Mark: tenantMark(m.TenantKey, m.TenantName, m.Icon, m.IconName, m.IconImage, true)}
		switch {
		case row.Current:
			name = m.TenantName
			out.Mark = row.Mark
		case served.Serves(m.TenantID, m.Host):
			row.Switch = m.SwitchRefused == ""
			row.Confined = !row.Switch
		case m.Host != "":
			row.Link = (&url.URL{Scheme: scheme, Host: m.Host, Path: RouteLogin}).String()
		}
		out.Rows = append(out.Rows, row)
	}
	out.Opener = newOpener(switcherDialog, name, "tenant-switch", "", here)
	return out
}

// brandMark is the icon the reader's tenant set for itself, for the page
// header, or nothing when it set none: the header keeps the logo rather than
// a monogram of the name written beside it.
func brandMark(me *core.Actor) iconMark {
	if me == nil {
		return iconMark{}
	}
	m := iconMark{Key: me.TenantKey, Name: me.TenantName, Text: me.TenantIcon, Builtin: me.TenantIconName,
		Image: me.TenantIconImage, Hidden: true, Tenant: true}
	if m.Key == "" {
		return iconMark{}
	}
	return m
}

// whoAmI is the reader's identity for the page frame, or nil when there is
// none to show.
func (h *handler) whoAmI(r *http.Request) *core.Actor {
	if _, ok := core.ActorFrom(r.Context()); !ok {
		return nil
	}
	me, err := h.svc.WhoAmI(r.Context())
	if err != nil {
		return nil
	}
	return me
}

// switchView is the Choose a tenant screen, and the code step of a switch to
// a tenant that asks for a second factor this session did not pass.
type switchView struct {
	Switcher *tenantSwitcher
	Next     string
	// Code names the tenant a code is being asked for, on the code step.
	Code   string
	Errors fieldErrors
}

// showSwitch draws the Choose a tenant screen, which a sign-in on a shared
// host lands on when the account has more than one tenant here. With nothing
// to choose it goes straight on.
func (h *handler) showSwitch(w http.ResponseWriter, r *http.Request) error {
	next := safeNext(r.URL.Query().Get("next"))
	me, err := h.svc.WhoAmI(r.Context())
	if err != nil {
		return err
	}
	sw := h.switcherFor(r, me, RouteSwitch)
	if sw.Choices() < 2 && r.URL.Query().Get("next") != "" {
		// #nosec G710 -- safeNext keeps the target on this origin.
		http.Redirect(w, r, next, http.StatusSeeOther)
		return nil
	}
	return h.render(w, r, switchTemplate, "Choose a tenant", switchView{Switcher: sw, Next: next})
}

// doSwitch moves the session to the tenant the form names. The new session
// replaces the cookie, and the reader lands on the projects of the tenant
// they moved to, since where they were belongs to the tenant they left.
func (h *handler) doSwitch(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "to")
	result, err := h.svc.SwitchTenant(r.Context(), core.SwitchTenantInput{
		Tenant: key, Code: field(r, "code"), Surface: core.SurfaceWeb,
	})
	if err != nil {
		if _, sentCode := sent(r, "code"); sentCode && (refusable(err) || core.IsKind(err, core.KindUnauthenticated)) {
			return h.renderSwitchCode(w, r, core.KindOf(err).HTTPStatus(), key,
				fieldErrors{"code": safeMessage(err, core.KindOf(err))})
		}
		if target := h.signInElsewhere(w, r, err); target != "" {
			// #nosec G710 -- built from the refusal's server-side tenant data, never from the request.
			http.Redirect(w, r, target, http.StatusSeeOther)
			return nil
		}
		return err
	}
	if result.Challenge != nil {
		return h.renderSwitchCode(w, r, http.StatusOK, key, nil)
	}
	session := result.Session
	http.SetCookie(w, auth.SessionCookie(*session, h.secureCookie(r)))
	http.Redirect(w, r, RouteProjects, http.StatusSeeOther)
	return nil
}

// renderSwitchCode draws the code step of a switch, refusal and all.
func (h *handler) renderSwitchCode(w http.ResponseWriter, r *http.Request, status int, key string, errs fieldErrors) error {
	return h.renderStatus(w, r, status, switchTemplate, "Second factor",
		switchView{Code: key, Next: RouteProjects, Errors: errs})
}

// Refusal reasons of a switch that the browser answers by sending the reader
// to sign in where they were going. They mirror the service's.
const (
	reasonSSOSessionConfined = "sso_session_confined"
	reasonServedElsewhere    = "served_elsewhere"
)

// SwitchSignInNotice is the query value of the sign-in screen a refused
// single sign-on switch lands on, which says why the reader signs in again.
const SwitchSignInNotice = "sso"

// signInElsewhere answers where a refused switch sends the browser to sign in
// to the tenant it asked for, or "" when the refusal is one the error screen
// explains. A session signed in through single sign-on never carries into
// another tenant, so it is signed out here, as a switch would end it, and the
// browser lands on the target's own sign-in screen on this host; a tenant at
// an address of its own is signed in to there. The target comes from the
// refusal, which the service builds only after it found the person a member
// of that tenant, so nothing typed into the request reaches the address and a
// tenant they are not in still reads as not found.
func (h *handler) signInElsewhere(w http.ResponseWriter, r *http.Request, err error) string {
	var domain *core.Error
	if !errors.As(err, &domain) {
		return ""
	}
	reason, _ := domain.Details[core.DetailReason].(string)
	switch reason {
	case reasonSSOSessionConfined:
		key, _ := domain.Details["tenant"].(string)
		if key == "" {
			return ""
		}
		if err := h.svc.Logout(r.Context()); err != nil && !core.IsKind(err, core.KindUnauthenticated) {
			return ""
		}
		secure := h.secureCookie(r)
		for _, c := range auth.ClearSessionCookies(secure) {
			http.SetCookie(w, c)
		}
		h.rotateCSRF(w, r, "")
		http.SetCookie(w, auth.SignInTenantCookie(key, secure))
		return RouteLogin + "?switched=" + SwitchSignInNotice
	case reasonServedElsewhere:
		host, _ := domain.Details["host"].(string)
		if host == "" || strings.ContainsAny(host, "/?#@\\") {
			return ""
		}
		scheme := "http"
		if h.secureCookie(r) {
			scheme = "https"
		}
		return (&url.URL{Scheme: scheme, Host: host, Path: RouteLogin}).String()
	}
	return ""
}
