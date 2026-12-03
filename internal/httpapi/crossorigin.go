// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// SameOrigin reports whether a request that changes state may act on the
// cookies it carries: a safe method, a browser saying it comes from this
// origin, or a client that is not a browser at all and sends neither
// Sec-Fetch-Site nor Origin. Another subdomain of the same site is another
// origin, which SameSite=Lax alone does not stop.
func SameOrigin(r *http.Request) bool {
	if safeMethod(r.Method) {
		return true
	}
	switch r.Header.Get("Sec-Fetch-Site") {
	case "":
	case "same-origin", "none":
		return true
	default:
		return false
	}
	origin := r.Header.Get("Origin")
	if origin == "" {
		return true
	}
	u, err := url.Parse(origin)
	if err != nil || u.Host == "" {
		return false
	}
	if strings.EqualFold(u.Host, r.Host) {
		return true
	}
	if public, err := url.Parse(PublicOrigin(r)); err == nil && public.Host != "" {
		return strings.EqualFold(u.Host, public.Host) && strings.EqualFold(u.Scheme, public.Scheme)
	}
	return false
}

// refuseCookieRequest answers a state-changing API request that a session
// cookie alone authenticates, when it comes from another origin or carries a
// body without naming its type, and reports whether it did. A request carrying
// a bearer token is never checked: a browser does not send one on its own.
func refuseCookieRequest(w http.ResponseWriter, r *http.Request) bool {
	if safeMethod(r.Method) || r.Header.Get(wire.HeaderAuth) != "" || auth.SessionTokenFrom(r) == "" ||
		!strings.HasPrefix(r.URL.Path, wire.APIPrefix) {
		return false
	}
	if !SameOrigin(r) {
		WriteError(w, core.Forbidden("a request from another origin cannot use this browser's session"))
		return true
	}
	if r.ContentLength != 0 && r.Header.Get(wire.HeaderContentType) == "" {
		writeStatusError(w, http.StatusUnsupportedMediaType, core.KindInvalid,
			"a request authenticated by a session cookie must name its Content-Type")
		return true
	}
	return false
}

// safeMethod reports whether a method only reads.
func safeMethod(m string) bool {
	return m == http.MethodGet || m == http.MethodHead || m == http.MethodOptions
}

// FramePolicy is the Content-Security-Policy every response carries unless
// its handler sets a stricter one: no page of tix may be framed, so none can
// be overlaid to steal a click.
const FramePolicy = "frame-ancestors 'none'"

// SetDefaultHeaders writes the headers every response starts from: no
// framing, and no storing by a browser or a shared cache. A handler whose
// response may be cached, an asset or an icon, sets its own Cache-Control,
// and one serving untrusted bytes sets its own policy; both replace these.
func SetDefaultHeaders(h http.Header) {
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", FramePolicy)
	h.Set("Cache-Control", "no-store")
}

// defaultHeaders starts every response from SetDefaultHeaders.
func defaultHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		SetDefaultHeaders(w.Header())
		next.ServeHTTP(w, r)
	})
}
