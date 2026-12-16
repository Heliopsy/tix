// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/service"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/web"
)

// The sign-up page, end to end, as plain form posts with a cookie jar and no
// script.

const signUpPassword = "a-long-enough-password"

// signUpFixture serves tenant acme with the given sign-up policy.
func signUpFixture(t *testing.T, p core.SignUpPolicy) *fixture {
	t.Helper()
	return newFixtureService(t, []service.Option{service.WithSignUp(p)})
}

// openOnAcme is sign-up open on the fixture's tenant at the given role.
func openOnAcme(role core.Role) core.SignUpPolicy {
	return core.SignUpPolicy{Mode: core.SignUpOpen, Tenant: "acme", Role: role}
}

// signUpForm returns the sign-up form, and only it.
func signUpForm(t *testing.T, page string) string {
	t.Helper()
	form := between(t, page, `<form method="post" action="/signup"`, "</form>")
	if form == "" {
		t.Fatalf("the page has no sign-up form:\n%s", page)
	}
	return form
}

// loginCard returns the sign-in card, where the link to sign up belongs.
func loginCard(t *testing.T, page string) string {
	t.Helper()
	card := between(t, page, `<div class="card authcard">`, `<p class="login-help">`)
	if card == "" {
		t.Fatalf("the sign-in screen has no card:\n%s", page)
	}
	return card
}

// fieldBlock returns what the form draws from one control to the next label,
// which is where that control's own refusal belongs.
func fieldBlock(t *testing.T, form, id string) string {
	t.Helper()
	start := strings.Index(form, `<input id="`+id+`"`)
	if start < 0 {
		t.Fatalf("the form has no %s control:\n%s", id, form)
	}
	rest := form[start:]
	if end := strings.Index(rest[1:], "<label"); end >= 0 {
		return rest[:end+1]
	}
	if end := strings.Index(rest, `<div class="actions">`); end >= 0 {
		return rest[:end]
	}
	return rest
}

// accountRole reads the role the account holding an address has in tenant
// acme, and whether such an account exists at all.
func (f *fixture) accountRole(email string) (core.Role, bool) {
	f.t.Helper()
	ctx := context.Background()
	var role core.Role
	found := false
	if err := f.store.Unscoped(ctx, func(u store.UnscopedTx) error {
		user, _, err := u.GetUserByEmail(ctx, email)
		if core.IsKind(err, core.KindNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		found = true
		if user.GlobalAdmin {
			role = "global admin"
			return nil
		}
		return f.store.View(ctx, core.TenantScope{TenantID: f.tenantA.ID}, func(tx store.Tx) error {
			actor, err := tx.GetActorByUser(ctx, user.ID)
			if err != nil {
				return err
			}
			m, err := tx.GetMember(ctx, actor.ID)
			if err != nil {
				return err
			}
			role = m.Role
			return nil
		})
	}); err != nil {
		f.t.Fatalf("reading %s: %v", email, err)
	}
	return role, found
}

func validSignUp(email string) url.Values {
	return url.Values{"email": {email}, "password": {signUpPassword}, "confirm": {signUpPassword}}
}

func TestSignUpIsNowhereWhileOff(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		fix  func(t *testing.T) *fixture
	}{
		{"off", newFixture},
		{"open for another tenant", func(t *testing.T) *fixture {
			return signUpFixture(t, core.SignUpPolicy{Mode: core.SignUpOpen, Tenant: "other"})
		}},
		{"tenant without passwords", func(t *testing.T) *fixture {
			f := signUpFixture(t, openOnAcme(""))
			ctx := context.Background()
			if err := f.store.Unscoped(ctx, func(u store.UnscopedTx) error {
				tenant, err := u.GetTenantByID(ctx, f.tenantA.ID)
				if err != nil {
					return err
				}
				tenant.PasswordLogin = core.PasswordLoginDisabled
				return u.UpdateTenant(ctx, tenant)
			}); err != nil {
				t.Fatal(err)
			}
			return f
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := tc.fix(t)
			anonymous := f.as("")
			if login := anonymous.page("/login"); strings.Contains(login, "/signup") {
				t.Errorf("the sign-in screen links to sign-up:\n%s", loginCard(t, login))
			}
			if users := f.as("alice").page("/admin/users"); strings.Contains(users, "signup-on") {
				t.Error("the People screen says sign-up is on")
			}
			shown := anonymous.get("/signup")
			page := body(t, shown)
			wantStatus(t, shown, http.StatusNotFound)
			if strings.Contains(page, `action="/signup"`) {
				t.Errorf("the 404 draws the form:\n%s", page)
			}
			for _, form := range []url.Values{
				validSignUp("new@example.com"),
				{"email": {"new@example.com"}, "password": {signUpPassword}, "confirm": {"something-else-here"}},
				{"email": {"not an address"}, "password": {"x"}, "confirm": {"x"}},
			} {
				posted := anonymous.post("/signup", form)
				_ = posted.Body.Close()
				wantStatus(t, posted, http.StatusNotFound)
			}
			if _, found := f.accountRole("new@example.com"); found {
				t.Fatal("a post created an account while sign-up is not offered")
			}
		})
	}
}

func TestSignUpCreatesAnAccountThatSignsIn(t *testing.T) {
	t.Parallel()
	f := signUpFixture(t, openOnAcme(core.RoleMember))
	b := f.as("")

	card := loginCard(t, b.page("/login"))
	if !strings.Contains(between(t, card, `<p class="signup-link">`, "</p>"), `href="/signup"`) {
		t.Fatalf("the sign-in card has no link to sign up:\n%s", card)
	}
	page := b.page("/signup")
	form := signUpForm(t, page)
	for _, want := range []string{`name="csrf_token"`, `name="email"`, `name="password"`, `name="confirm"`,
		`name="handle"`, `name="display_name"`} {
		if !strings.Contains(form, want) {
			t.Errorf("the sign-up form has no %s", want)
		}
	}
	if strings.Contains(form, `name="role"`) {
		t.Error("the sign-up form offers a role")
	}
	if !strings.Contains(page, "with the role member") {
		t.Error("the page does not say which role new accounts get")
	}

	form2 := validSignUp("ada@example.com")
	form2.Set("display_name", "Ada")
	resp := b.post("/signup", form2)
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	if got := resp.Header.Get("Location"); got != "/login?signed_up=1" {
		t.Fatalf("a sign-up went to %q, want the sign-in screen", got)
	}
	if strings.Contains(resp.Header.Get("Set-Cookie"), auth.SessionCookieName) {
		t.Fatal("sign-up signed the person in")
	}
	landed := b.page("/login?signed_up=1")
	notice := between(t, landed, `<p class="note signup-done" role="status">`, "</p>")
	if !strings.Contains(notice, "your account is ready") {
		t.Fatalf("the sign-in screen does not say what happened:\n%s", loginCard(t, landed))
	}
	if role, _ := f.accountRole("ada@example.com"); role != core.RoleMember {
		t.Fatalf("the account's role is %q, want member", role)
	}

	login := b.post("/login", url.Values{"email": {"ada@example.com"}, "password": {signUpPassword},
		"next": {"/tasks"}})
	_ = login.Body.Close()
	wantStatus(t, login, http.StatusSeeOther)
	if !strings.Contains(login.Header.Get("Set-Cookie"), auth.SessionCookieName) {
		t.Fatal("signing in after sign-up issued no session")
	}
}

func TestSignUpIgnoresForgedRoleFields(t *testing.T) {
	t.Parallel()
	f := signUpFixture(t, openOnAcme(""))
	form := validSignUp("mallory@example.com")
	form.Set("role", "admin")
	form.Set("global_admin", "on")
	form.Set("scopes", "*")
	resp := f.as("").post("/signup", form)
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	if role, found := f.accountRole("mallory@example.com"); !found || role != core.RoleViewer {
		t.Fatalf("forged fields made the account %q (found %v), want viewer", role, found)
	}
}

func TestSignUpAnswersATakenAddressLikeAFreeOne(t *testing.T) {
	t.Parallel()
	f := signUpFixture(t, openOnAcme(""))
	b := f.as("")
	free := b.post("/signup", validSignUp("fresh@example.com"))
	_ = free.Body.Close()
	taken := b.post("/signup", validSignUp("ALICE@acme.test"))
	_ = taken.Body.Close()
	takenHandle := validSignUp("third@example.com")
	takenHandle.Set("handle", "alice")
	handle := b.post("/signup", takenHandle)
	_ = handle.Body.Close()
	for name, resp := range map[string]*http.Response{"taken address": taken, "taken handle": handle} {
		if resp.StatusCode != free.StatusCode || resp.Header.Get("Location") != free.Header.Get("Location") {
			t.Errorf("a %s answered %d %q, a free one %d %q", name, resp.StatusCode, resp.Header.Get("Location"),
				free.StatusCode, free.Header.Get("Location"))
		}
	}
	if _, found := f.accountRole("fresh@example.com"); !found {
		t.Error("the free address got no account")
	}
}

func TestSignUpShowsEachRefusalUnderItsField(t *testing.T) {
	t.Parallel()
	domains := core.SignUpPolicy{Mode: core.SignUpDomains, Tenant: "acme", Domains: []string{"example.org"}}
	for _, tc := range []struct {
		name   string
		policy core.SignUpPolicy
		form   url.Values
		field  string
		status int
		says   string
	}{
		{"not an address", openOnAcme(""), url.Values{"email": {"ada.example.com"}, "password": {signUpPassword},
			"confirm": {signUpPassword}}, "email", http.StatusBadRequest, "is not an email address"},
		{"short password", openOnAcme(""), url.Values{"email": {"ada@example.com"}, "password": {"short-pass"},
			"confirm": {"short-pass"}}, "password", http.StatusBadRequest, "at least 12 characters"},
		{"passwords differ", openOnAcme(""), url.Values{"email": {"ada@example.com"}, "password": {signUpPassword},
			"confirm": {"a-different-password"}}, "confirm", http.StatusUnprocessableEntity, "do not match"},
		{"bad handle", openOnAcme(""), url.Values{"email": {"ada@example.com"}, "handle": {"Ada Lovelace"},
			"password": {signUpPassword}, "confirm": {signUpPassword}}, "handle", http.StatusBadRequest, "a handle is up to"},
		{"long display name", openOnAcme(""), url.Values{"email": {"ada@example.com"},
			"display_name": {strings.Repeat("x", 65)}, "password": {signUpPassword}, "confirm": {signUpPassword}},
			"display_name", http.StatusBadRequest, "at most 64 characters"},
		{"unlisted domain", domains, validSignUp("ada@example.com"), "email", http.StatusBadRequest,
			"addresses at example.org only"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			f := signUpFixture(t, tc.policy)
			resp := f.as("").post("/signup", tc.form)
			page := body(t, resp)
			wantStatus(t, resp, tc.status)
			form := signUpForm(t, page)
			block := fieldBlock(t, form, tc.field)
			refusal := between(t, block, `<p class="field-error" id="`+tc.field+`-error" role="alert">`, "</p>")
			if !strings.Contains(refusal, tc.says) {
				t.Fatalf("no refusal saying %q under %s:\n%s", tc.says, tc.field, form)
			}
			if !strings.Contains(between(t, block, `<input id="`+tc.field+`"`, ">"), `aria-invalid="true"`) {
				t.Errorf("the %s control is not marked invalid:\n%s", tc.field, block)
			}
			if got := strings.Count(form, `class="field-error"`); got != 1 {
				t.Errorf("the form shows %d refusals, want 1:\n%s", got, form)
			}
			if got := inputValue(t, form, "email"); got != tc.form.Get("email") {
				t.Errorf("the typed address came back as %q", got)
			}
			if strings.Contains(form, signUpPassword) {
				t.Error("the redrawn form carries the password")
			}
			if _, found := f.accountRole(strings.ToLower(tc.form.Get("email"))); found {
				t.Fatal("a refused sign-up created an account")
			}
		})
	}
}

// fieldlessRefusal answers every sign-up with a refusal naming a field the
// form does not draw, the shape that once made a form drop its message.
type fieldlessRefusal struct{ *webService }

func (fieldlessRefusal) SignUp(context.Context, core.SignUpInput) (*core.SignUpReceipt, error) {
	return nil, core.Invalid("something the form has no control for").WithDetail(core.DetailField, "nickname")
}

func TestSignUpShowsARefusalForNoDrawnFieldAboveTheForm(t *testing.T) {
	t.Parallel()
	f := signUpFixture(t, openOnAcme(""))
	f.server = httptest.NewServer(f.authenticate(web.Handler(fieldlessRefusal{f.svc})))
	t.Cleanup(f.server.Close)
	resp := f.as("").post("/signup", validSignUp("ada@example.com"))
	page := body(t, resp)
	wantStatus(t, resp, http.StatusBadRequest)
	above := between(t, page, `<h1>`, `<form method="post" action="/signup"`)
	if !strings.Contains(above, "something the form has no control for") {
		t.Fatalf("the refusal was dropped:\n%s", page)
	}
}

func TestSignUpRefusesAPostWithoutItsCSRFToken(t *testing.T) {
	t.Parallel()
	f := signUpFixture(t, openOnAcme(""))
	b := f.as("")
	_ = b.page("/signup")
	for name, token := range map[string]string{"missing": "", "forged": "AAAA" + strings.Repeat("A", 40)} {
		form := validSignUp(name + "@example.com")
		if token != "" {
			form.Set("csrf_token", token)
		}
		resp := b.postRaw("/signup", form)
		_ = resp.Body.Close()
		wantStatus(t, resp, http.StatusForbidden)
		if _, found := f.accountRole(name + "@example.com"); found {
			t.Fatalf("a post with a %s token created an account", name)
		}
	}
}

func TestThePeopleScreenSaysSignUpIsOn(t *testing.T) {
	t.Parallel()
	f := signUpFixture(t, core.SignUpPolicy{Mode: core.SignUpDomains, Tenant: "acme",
		Domains: []string{"example.org"}})
	page := f.as("alice").page("/admin/users")
	note := between(t, page, `<p class="note signup-on">`, "</p>")
	if !strings.Contains(note, "with the role viewer") || !strings.Contains(note, "example.org") {
		t.Fatalf("the People screen does not say sign-up is on:\n%s", note)
	}
	if signUp := f.as("").page("/signup"); !strings.Contains(between(t, signUp, `<p class="note" id="signup-domains">`, "</p>"),
		"example.org") {
		t.Errorf("the sign-up page does not name the accepted domains")
	}
}
