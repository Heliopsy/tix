// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/config"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
)

// CSRFCookieName is the cookie carrying the per-browser CSRF secret over
// plain HTTP.
const CSRFCookieName = "tix_csrf"

// CSRFSecureCookieName is the cookie carrying it over HTTPS.
const CSRFSecureCookieName = "__Host-" + CSRFCookieName

// CSRFFieldName is the hidden form field every state-changing form carries.
const CSRFFieldName = "csrf_token"

// csrfTokenBytes is the entropy of one CSRF value.
const csrfTokenBytes = 32

// csrfKey carries the value issued for this request.
type csrfKey struct{}

// withCSRF returns a request whose context carries the issued CSRF value.
func withCSRF(r *http.Request, token string) *http.Request {
	return r.WithContext(context.WithValue(r.Context(), csrfKey{}, token))
}

// csrfFrom returns the CSRF value issued for this request, masked afresh, so
// it is what a form on this response carries.
//
// Screens are compressed, and a compressed page that both reflects input (the
// filter box echoes q) and carries a constant secret leaks that secret a byte
// at a time to anyone who can watch response sizes and steer requests: BREACH.
// A one-time pad drawn per call makes the bytes of the token different on
// every page, so there is nothing constant for the compression to give away.
func csrfFrom(r *http.Request) string {
	token, _ := r.Context().Value(csrfKey{}).(string)
	return maskCSRF(token)
}

// maskCSRF returns pad || pad XOR token, URL-safe base64, for a token in the
// form newCSRFToken mints. Anything else is returned as it is.
func maskCSRF(token string) string {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) == 0 {
		return token
	}
	out := make([]byte, 2*len(raw))
	if _, err := rand.Read(out[:len(raw)]); err != nil {
		return token
	}
	for i, b := range raw {
		out[len(raw)+i] = out[i] ^ b
	}
	return base64.RawURLEncoding.EncodeToString(out)
}

// unmaskCSRF recovers the token maskCSRF hid, or "" when submitted is not a
// masked value.
func unmaskCSRF(submitted string) string {
	raw, err := base64.RawURLEncoding.DecodeString(submitted)
	if err != nil || len(raw) == 0 || len(raw)%2 != 0 {
		return ""
	}
	n := len(raw) / 2
	out := make([]byte, n)
	for i := range out {
		out[i] = raw[i] ^ raw[n+i]
	}
	return base64.RawURLEncoding.EncodeToString(out)
}

// issueCSRF returns the value this request's forms carry: the browser's CSRF
// secret, minted and set when the request carries none, bound to the session
// the request presents.
func (h *handler) issueCSRF(w http.ResponseWriter, r *http.Request) string {
	secure := h.secureCookie(r)
	if c, err := r.Cookie(csrfCookieName(secure)); err == nil && c.Value != "" {
		return bindCSRF(c.Value, auth.SessionTokenFrom(r))
	}
	return bindCSRF(h.setCSRFCookie(w, secure), auth.SessionTokenFrom(r))
}

// rotateCSRF replaces the browser's CSRF secret, as signing in or out does,
// so a secret known before the change is worth nothing after it. It returns
// the request carrying the value bound to the new secret and the session the
// response leaves the browser with, for a screen drawn in the same response.
func (h *handler) rotateCSRF(w http.ResponseWriter, r *http.Request, session string) *http.Request {
	return withCSRF(r, bindCSRF(h.setCSRFCookie(w, h.secureCookie(r)), session))
}

// setCSRFCookie mints a CSRF secret and sets it, returning it.
func (h *handler) setCSRFCookie(w http.ResponseWriter, secure bool) string {
	token := newCSRFToken()
	http.SetCookie(w, &http.Cookie{ // #nosec G124 -- readable by no script; Secure tracks TLS like the session cookie
		Name:     csrfCookieName(secure),
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
	return token
}

// csrfCookieName is the CSRF cookie's name: __Host- over HTTPS, which a
// sibling subdomain cannot set, so it cannot plant a secret it knows.
func csrfCookieName(secure bool) string {
	if secure {
		return CSRFSecureCookieName
	}
	return CSRFCookieName
}

// bindCSRF is the value a form carries for one CSRF secret and one session: the
// secret itself before sign-in, a MAC of the session under it after. A secret
// someone planted or read is no use against a session they do not hold.
func bindCSRF(secret, session string) string {
	if secret == "" || session == "" {
		return secret
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte("tix-csrf-session\x00" + session))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// newCSRFToken mints one unguessable value.
func newCSRFToken() string {
	buf := make([]byte, csrfTokenBytes)
	if _, err := rand.Read(buf); err != nil {
		return ""
	}
	return base64.RawURLEncoding.EncodeToString(buf)
}

// checkCSRF refuses a submission from another origin, or whose form value does
// not unmask to the value bound to this browser's secret and session, which is
// what stops another origin posting on the session's behalf.
func (h *handler) checkCSRF(r *http.Request, b Binding) error {
	if !httpapi.SameOrigin(r) {
		return core.Forbidden("this form was sent from another site; reload the page and try again")
	}
	cookie, err := r.Cookie(csrfCookieName(h.secureCookie(r)))
	if err != nil || cookie.Value == "" {
		return core.Forbidden("this form has no csrf token; reload the page and try again")
	}
	limit, refusal := int64(maxUploadBytes), formRefusal
	if b.Method == http.MethodPost && b.Pattern == RouteProjectImport {
		limit, refusal = h.importLimit, config.ImportLimitRefusal(h.importLimit)
	}
	if b.Method == http.MethodPost && b.Pattern == RouteActorAvatar {
		limit, refusal = avatarFormLimit, avatarFormRefusal
	}
	if b.Method == http.MethodPost && b.Pattern == RouteTaskArts {
		limit, refusal = config.ArtifactBodyLimit(h.artifactLimit, limit), config.ArtifactLimitRefusal(h.artifactLimit)
	}
	if err := ensureForm(r, limit, refusal); err != nil {
		return err
	}
	submitted := strings.TrimSpace(r.PostFormValue(CSRFFieldName))
	if submitted == "" {
		return core.Forbidden("this form has no csrf token; reload the page and try again")
	}
	want := bindCSRF(cookie.Value, auth.SessionTokenFrom(r))
	if subtle.ConstantTimeCompare([]byte(unmaskCSRF(submitted)), []byte(want)) != 1 {
		return core.Forbidden("this form's csrf token does not match this browser's session")
	}
	return nil
}
