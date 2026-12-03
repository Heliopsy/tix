// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/wire"
)

// eitherAuthenticator answers a bearer header or a session cookie with the
// same actor, so a test can tell the two credentials apart only by the check
// the router puts on a cookie.
type eitherAuthenticator struct{ actor core.Actor }

func (a eitherAuthenticator) Authenticate(_ context.Context, r *http.Request) (*core.Actor, error) {
	out := a.actor
	switch {
	case r.Header.Get(wire.HeaderAuth) != "":
		out.TokenID = "tok-test"
	case auth.SessionTokenFrom(r) != "":
		out.SessionID = "s-test"
	default:
		return nil, auth.ErrNoCredential
	}
	return &out, nil
}

// TestACookieCannotBeSpentFromAnotherOrigin pins the API's own CSRF defence.
// SameSite=Lax lets a sibling subdomain's page send the session cookie, and a
// no-cors fetch with a body of no declared type reached a JSON handler that
// read it as JSON. A bearer token and a client that is not a browser are
// untouched.
func TestACookieCannotBeSpentFromAnotherOrigin(t *testing.T) {
	body := `{"project_ref":"infra","title":"from elsewhere"}`
	tests := []struct {
		name    string
		cookie  string
		bearer  bool
		headers map[string]string
		ctype   string
		want    int
	}{
		{"sibling subdomain by fetch metadata", wire.SessionCookieName, false,
			map[string]string{"Sec-Fetch-Site": "same-site"}, wire.ContentJSON, http.StatusForbidden},
		{"another site by fetch metadata", auth.SecureSessionCookieName, false,
			map[string]string{"Sec-Fetch-Site": "cross-site"}, wire.ContentJSON, http.StatusForbidden},
		{"another origin by Origin alone", wire.SessionCookieName, false,
			map[string]string{"Origin": "http://evil.example"}, wire.ContentJSON, http.StatusForbidden},
		{"an opaque origin", wire.SessionCookieName, false,
			map[string]string{"Origin": "null"}, wire.ContentJSON, http.StatusForbidden},
		{"a body of no declared type", wire.SessionCookieName, false, nil, "", http.StatusUnsupportedMediaType},
		{"this origin's own page", wire.SessionCookieName, false,
			map[string]string{"Sec-Fetch-Site": "same-origin"}, wire.ContentJSON, http.StatusCreated},
		{"a client that is not a browser", wire.SessionCookieName, false, nil, wire.ContentJSON, http.StatusCreated},
		{"a bearer token from anywhere", "", true,
			map[string]string{"Sec-Fetch-Site": "cross-site", "Origin": "http://evil.example"}, "", http.StatusCreated},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFixtureWith(t, func(f *apiFixture, cfg *httpapi.Config) {
				cfg.Authenticator = eitherAuthenticator{actor: f.actorA}
			})
			req := f.newRequest(http.MethodPost, wire.RouteTasks, strings.NewReader(body))
			if !tt.bearer {
				req.Header.Del(wire.HeaderAuth)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: tt.cookie, Value: "the-session"})
			}
			if tt.ctype != "" {
				req.Header.Set(wire.HeaderContentType, tt.ctype)
			}
			for k, v := range tt.headers {
				req.Header.Set(k, v)
			}
			resp, err := f.server.Client().Do(req)
			if err != nil {
				t.Fatal(err)
			}
			_ = resp.Body.Close()
			mustStatus(t, resp, tt.want)
			if tt.want == http.StatusCreated {
				return
			}
			list := f.call(http.MethodGet, wire.RouteTasks, nil)
			raw, err := io.ReadAll(list.Body)
			_ = list.Body.Close()
			if err != nil {
				t.Fatal(err)
			}
			if list.StatusCode != http.StatusOK || strings.Contains(string(raw), "from elsewhere") {
				t.Fatalf("listing after a refusal: status %d, body %s", list.StatusCode, raw)
			}
		})
	}
}

// TestSameOriginAcceptsTheConfiguredPublicAddress covers a proxy that hands
// tix another Host than the one the browser addressed: the public URL is this
// origin too.
func TestSameOriginAcceptsTheConfiguredPublicAddress(t *testing.T) {
	tests := []struct {
		origin string
		want   bool
	}{
		{"https://tix.example.com", true},
		{"http://tix.example.com", false},
		{"https://evil.example.com", false},
	}
	for _, tt := range tests {
		r, err := http.NewRequest(http.MethodPost, "http://127.0.0.1:8080/api/v1/tasks", nil)
		if err != nil {
			t.Fatal(err)
		}
		r = r.WithContext(httpapi.WithPublicURL(r.Context(), "https://tix.example.com"))
		r.Header.Set("Origin", tt.origin)
		if got := httpapi.SameOrigin(r); got != tt.want {
			t.Errorf("Origin %s: SameOrigin = %v, want %v", tt.origin, got, tt.want)
		}
	}
}

// TestEveryResponseRefusesFramingAndStorage pins the defaults every response
// starts from: API JSON named no Cache-Control, and nothing said it may not be
// framed. A handler that caches by design, an icon, keeps its own.
func TestEveryResponseRefusesFramingAndStorage(t *testing.T) {
	f := newFixture(t)
	for _, path := range []string{wire.RouteTasks, wire.RouteWhoAmI, wire.RouteHealth} {
		resp := f.call(http.MethodGet, path, nil)
		_ = resp.Body.Close()
		mustStatus(t, resp, http.StatusOK)
		h := resp.Header
		if h.Get("Cache-Control") != "no-store" {
			t.Errorf("%s: Cache-Control %q, want no-store", path, h.Get("Cache-Control"))
		}
		if h.Get("X-Frame-Options") != "DENY" || h.Get("Content-Security-Policy") != httpapi.FramePolicy {
			t.Errorf("%s may be framed: X-Frame-Options %q, CSP %q", path, h.Get("X-Frame-Options"),
				h.Get("Content-Security-Policy"))
		}
	}
}
