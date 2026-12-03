// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/web"
)

// postWith submits a form with the given CSRF value and extra headers.
func (b *browser) postWith(path string, form url.Values, token string, headers map[string]string) *http.Response {
	b.t.Helper()
	form.Set(web.CSRFFieldName, token)
	req, err := http.NewRequest(http.MethodPost, b.fix.server.URL+path, strings.NewReader(form.Encode()))
	if err != nil {
		b.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	b.stamp(req)
	resp, err := b.client.Do(req)
	if err != nil {
		b.t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp
}

// setSession puts a session cookie in the browser's jar.
func (b *browser) setSession(value string) {
	b.t.Helper()
	u, err := url.Parse(b.fix.server.URL)
	if err != nil {
		b.t.Fatal(err)
	}
	b.client.Jar.SetCookies(u, []*http.Cookie{{Name: auth.SessionCookieName, Value: value, Path: "/"}})
}

// TestAFormTokenIsBoundToTheSession pins that knowing the browser's CSRF
// cookie is not enough once it is signed in: the value a form carries is bound
// to the session, so a cookie someone planted or read buys nothing, and the
// cookie's own value, masked or not, is refused.
func TestAFormTokenIsBoundToTheSession(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "star me")
	cookie := b.csrfCookie()
	b.setSession("the-browser-session")

	for _, tc := range []struct {
		name  string
		token string
		want  int
	}{
		{"bound to this session", web.FormToken(cookie, "the-browser-session"), http.StatusSeeOther},
		{"bound to another session", web.FormToken(cookie, "someone-elses-session"), http.StatusForbidden},
		{"the cookie alone, masked", web.FormToken(cookie, ""), http.StatusForbidden},
		{"the cookie alone, plain", cookie, http.StatusForbidden},
	} {
		resp := b.postWith("/tasks/"+ref+"/star", url.Values{"next": {"/tasks"}}, tc.token, nil)
		if resp.StatusCode != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, resp.StatusCode, tc.want)
		}
	}
}

// TestAFormFromAnotherOriginIsRefused covers a sibling subdomain, which is the
// same site, so SameSite=Lax sends it the cookies, but another origin.
func TestAFormFromAnotherOriginIsRefused(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	for _, tc := range []struct {
		name    string
		headers map[string]string
		want    int
	}{
		{"a sibling subdomain", map[string]string{"Sec-Fetch-Site": "same-site"}, http.StatusForbidden},
		{"another site by Origin", map[string]string{"Origin": "http://evil.example"}, http.StatusForbidden},
		{"this origin", map[string]string{"Sec-Fetch-Site": "same-origin"}, http.StatusSeeOther},
		{"no browser metadata", nil, http.StatusSeeOther},
	} {
		title := "from " + tc.name
		resp := b.postWith("/tasks", url.Values{"project_ref": {"infra"}, "title": {title}}, b.csrf(), tc.headers)
		if resp.StatusCode != tc.want {
			t.Errorf("%s: status %d, want %d", tc.name, resp.StatusCode, tc.want)
		}
		created := strings.Contains(b.page("/tasks"), ">"+title+"<")
		if created != (tc.want == http.StatusSeeOther) {
			t.Errorf("%s: task created = %v, want %v", tc.name, created, tc.want == http.StatusSeeOther)
		}
	}
}

// TestSigningInAndOutRotatesTheCSRFCookie pins that a CSRF secret known before
// sign-in, as one planted on the sign-in form would be, is gone after it.
func TestSigningInAndOutRotatesTheCSRFCookie(t *testing.T) {
	t.Parallel()
	w := newSwitchWorld(t)
	v := w.visitor()
	v.do(http.MethodGet, web.RouteLogin, nil)
	before := v.cookie(web.CSRFCookieName)
	if before == "" {
		t.Fatal("the sign-in form set no CSRF cookie")
	}
	v.signIn("solo@example.test")
	after := v.cookie(web.CSRFCookieName)
	if after == "" || after == before {
		t.Errorf("CSRF cookie across sign-in: %q then %q, want a new one", before, after)
	}
	resp, _ := v.do(http.MethodPost, web.RouteLogout, url.Values{})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("signing out = %d", resp.StatusCode)
	}
	if out := v.cookie(web.CSRFCookieName); out == "" || out == after {
		t.Errorf("CSRF cookie across sign-out: %q then %q, want a new one", after, out)
	}
}

// TestTheCookiesTakeTheHostPrefixOverHTTPS pins the __Host- names, which a
// sibling subdomain cannot set, on a deployment served over HTTPS.
func TestTheCookiesTakeTheHostPrefixOverHTTPS(t *testing.T) {
	t.Parallel()
	f := newFixtureWith(t, web.WithSecureCookies(true))
	resp := f.as("alice").get("/login")
	_ = resp.Body.Close()
	var names []string
	for _, c := range resp.Cookies() {
		names = append(names, c.Name)
		if c.Name == web.CSRFSecureCookieName && (!c.Secure || c.Path != "/" || c.Domain != "") {
			t.Errorf("%s is set as %+v, which a browser refuses for the prefix", c.Name, c)
		}
	}
	if !strings.Contains(strings.Join(names, " "), web.CSRFSecureCookieName) {
		t.Errorf("cookies set over https: %v, want %s", names, web.CSRFSecureCookieName)
	}
}

// TestNoResponseMayBeFramedOrStored covers what renderStatus does not draw: the
// live fragments and the CSV export, as well as a screen, carry no-store and
// refuse to be framed.
func TestNoResponseMayBeFramedOrStored(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	b.createTask("infra", "a row")
	for _, path := range []string{"/tasks", web.RouteTasksLive, web.RouteActivityFeed, web.RouteTasksCSV} {
		resp := b.get(path)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Errorf("%s: status %d, so this is not a real response", path, resp.StatusCode)
			continue
		}
		h := resp.Header
		if !strings.Contains(h.Get("Cache-Control"), "no-store") {
			t.Errorf("%s carries Cache-Control %q, want no-store", path, h.Get("Cache-Control"))
		}
		if h.Get("X-Frame-Options") != "DENY" || !strings.Contains(h.Get("Content-Security-Policy"), "frame-ancestors 'none'") {
			t.Errorf("%s may be framed: X-Frame-Options %q, CSP %q", path, h.Get("X-Frame-Options"),
				h.Get("Content-Security-Policy"))
		}
	}
}

// TestACraftedUndoDrawsNoUndo pins that the toast's Undo comes only from an
// address the server wrote for this browser: a link naming any task and any
// action draws a toast with no form to press.
func TestACraftedUndoDrawsNoUndo(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "leave me be")

	crafted := "/tasks?flash=x&flashref=" + ref + "&" + web.FlashUndoParam + "=doing%3Edone"
	if page := b.page(crafted); strings.Contains(page, `id="flash-undo"`) {
		t.Errorf("a crafted address drew an Undo form:\n%s", between(t, page, `id="flash-undo"`, "</form>"))
	}
	forged := crafted + "&" + web.FlashSigParam + "=AAAA"
	if page := b.page(forged); strings.Contains(page, `id="flash-undo"`) {
		t.Error("a forged signature drew an Undo form")
	}

	resp := b.post("/tasks/"+ref+"/transition", url.Values{"route": {"doing"}, "next": {"/tasks"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	loc := resp.Header.Get("Location")
	if !strings.Contains(loc, web.FlashSigParam+"=") {
		t.Fatalf("the server's own undo %q carries no signature", loc)
	}
	if page := b.page(loc); !strings.Contains(page, `id="flash-undo"`) {
		t.Error("the server's own undo drew no Undo form")
	}
	other := f.as("bob")
	if page := other.page(loc); strings.Contains(page, `id="flash-undo"`) {
		t.Error("an undo signed for one browser drew a form in another")
	}
}
