// SPDX-License-Identifier: AGPL-3.0-or-later

package auth

import (
	"net/http"
	"strings"
	"time"
)

// SignInTenantCookieName names the tenant a browser is signing in to on a host
// serving several, the browser's form of the X-Tix-Tenant header. It travels
// only to the sign-in screens and grants nothing: it picks whose sign-in
// screen is drawn, as the header already does for any client.
const SignInTenantCookieName = "tix_signin_tenant"

// SignInTenantPath scopes the cookie to the sign-in screen and the single
// sign-on routes under it.
const SignInTenantPath = "/login"

// SignInTenantTTL bounds how long the choice outlives the screen that made it.
const SignInTenantTTL = 15 * time.Minute

// SignInTenantCookie builds the cookie naming the tenant key to sign in to.
func SignInTenantCookie(key string, secure bool) *http.Cookie {
	// #nosec G124 -- HttpOnly and SameSite always; Secure tracks TLS, as the session cookie does.
	return &http.Cookie{Name: SignInTenantCookieName, Value: key, Path: SignInTenantPath, HttpOnly: true,
		Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: int(SignInTenantTTL / time.Second)}
}

// ClearSignInTenantCookie builds the cookie that forgets the choice, once a
// sign-in has landed.
func ClearSignInTenantCookie(secure bool) *http.Cookie {
	// #nosec G124 -- clears the cookie; HttpOnly and SameSite as it was set.
	return &http.Cookie{Name: SignInTenantCookieName, Value: "", Path: SignInTenantPath, HttpOnly: true,
		Secure: secure, SameSite: http.SameSiteLaxMode, MaxAge: -1}
}

// SignInTenantFrom returns the tenant key a sign-in request names through the
// cookie, or "" when the request is not for a sign-in screen or names none.
func SignInTenantFrom(r *http.Request) string {
	if r.URL.Path != SignInTenantPath && !strings.HasPrefix(r.URL.Path, SignInTenantPath+"/") {
		return ""
	}
	c, err := r.Cookie(SignInTenantCookieName)
	if err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(c.Value))
}
