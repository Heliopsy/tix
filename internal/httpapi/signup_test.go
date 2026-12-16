// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/service"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/wire"
)

// signUpBody is a sign-up request as a client sends it, with room for fields
// the contract does not have.
type signUpBody map[string]any

// openSignUpFixture serves tenant acme with sign-up open at the given role.
func openSignUpFixture(t *testing.T, role core.Role) *apiFixture {
	t.Helper()
	return newFixtureOver(t, []service.Option{service.WithSignUp(core.SignUpPolicy{
		Mode: core.SignUpOpen, Tenant: "acme", Role: role})},
		func(f *apiFixture, cfg *httpapi.Config) { cfg.Clock = f.clock })
}

// memberRole reads the role the account holding an address has in a tenant,
// empty when it has no actor there.
func memberRole(t *testing.T, f *apiFixture, tenantID, email string) core.Role {
	t.Helper()
	ctx := context.Background()
	var role core.Role
	if err := f.store.Unscoped(ctx, func(u store.UnscopedTx) error {
		user, _, err := u.GetUserByEmail(ctx, email)
		if core.IsKind(err, core.KindNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		return f.store.View(ctx, core.TenantScope{TenantID: tenantID}, func(tx store.Tx) error {
			actor, err := tx.GetActorByUser(ctx, user.ID)
			if core.IsKind(err, core.KindNotFound) {
				return nil
			}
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
		t.Fatalf("reading %s: %v", email, err)
	}
	return role
}

func TestSignUpIsNotFoundOverHTTPWhileOff(t *testing.T) {
	f := newFixture(t)
	resp := f.do(http.MethodPost, wire.RouteSignUp, f.hostA, "",
		signUpBody{"email": "new@example.com", "password": "a-long-enough-password"})
	text := bodyText(t, resp)
	if resp.StatusCode != http.StatusNotFound || !strings.Contains(text, `"not_found"`) {
		t.Fatalf("sign-up while off answered %d %s, want 404 not_found", resp.StatusCode, text)
	}
	if resp.Header.Get("Set-Cookie") != "" {
		t.Error("a refused sign-up set a cookie")
	}
	options := f.do(http.MethodGet, wire.RouteSignInOptions, f.hostA, "", nil)
	if text := bodyText(t, options); strings.Contains(text, "sign_up") {
		t.Fatalf("sign-in options mention sign-up while it is off: %s", text)
	}
}

func TestSignUpOverHTTP(t *testing.T) {
	f := openSignUpFixture(t, core.RoleViewer)

	options := f.do(http.MethodGet, wire.RouteSignInOptions, f.hostA, "", nil)
	var offered core.SignInOptions
	if err := json.Unmarshal([]byte(bodyText(t, options)), &offered); err != nil {
		t.Fatal(err)
	}
	if offered.SignUp == nil || offered.SignUp.Role != core.RoleViewer {
		t.Fatalf("sign-in options offer %+v, want viewer", offered.SignUp)
	}

	forged := f.do(http.MethodPost, wire.RouteSignUp, f.hostA, "", signUpBody{"email": "ada@example.com",
		"password": "a-long-enough-password", "role": "admin", "global_admin": true, "scopes": []string{"*"}})
	first := bodyText(t, forged)
	if forged.StatusCode != http.StatusOK || forged.Header.Get("Set-Cookie") != "" {
		t.Fatalf("sign-up answered %d %s (cookie %q), want 200 and no session", forged.StatusCode, first,
			forged.Header.Get("Set-Cookie"))
	}
	var receipt core.SignUpReceipt
	if err := json.Unmarshal([]byte(first), &receipt); err != nil || receipt.Email != "ada@example.com" ||
		receipt.Message == "" {
		t.Fatalf("receipt %s (%v)", first, err)
	}
	if role := memberRole(t, f, f.tenantA.ID, "ada@example.com"); role != core.RoleViewer {
		t.Fatalf("forged fields made the account %q, want viewer", role)
	}

	again := f.do(http.MethodPost, wire.RouteSignUp, f.hostA, "", signUpBody{"email": "ADA@example.com",
		"password": "another-long-password"})
	if text := bodyText(t, again); again.StatusCode != http.StatusOK || text != first {
		t.Fatalf("a taken address answered %d %s, a free one %s", again.StatusCode, text, first)
	}

	signedIn, err := f.local.Login(core.WithTenant(context.Background(), core.TenantScope{TenantID: f.tenantA.ID}),
		core.LoginInput{Email: "ada@example.com", Password: "a-long-enough-password", Surface: core.SurfaceCLI})
	if err != nil || signedIn.Session == nil {
		t.Fatalf("signing in after sign-up: %v", err)
	}

	bad := f.do(http.MethodPost, wire.RouteSignUp, f.hostA, "", signUpBody{"email": "bob@example.com",
		"password": "short"})
	if text := bodyText(t, bad); bad.StatusCode != http.StatusBadRequest || !strings.Contains(text, `"field":"password"`) {
		t.Fatalf("a short password answered %d %s, want 400 naming the password field", bad.StatusCode, text)
	}

	elsewhere := f.do(http.MethodPost, wire.RouteSignUp, f.hostB, "", signUpBody{"email": "carol@example.com",
		"password": "a-long-enough-password"})
	if text := bodyText(t, elsewhere); elsewhere.StatusCode != http.StatusNotFound {
		t.Fatalf("sign-up on another tenant answered %d %s, want 404", elsewhere.StatusCode, text)
	}
	if role := memberRole(t, f, f.tenantB.ID, "ada@example.com"); role != "" {
		t.Fatalf("the account has role %q in the other tenant", role)
	}
}

// Sign-ups from one address are throttled apart from sign-in: a burst of five
// goes through, the sixth is refused with 429 and Retry-After before reaching
// the service, sign-in from the same address is untouched, and the allowance
// comes back with time.
func TestSignUpsAreThrottledPerAddressApartFromSignIn(t *testing.T) {
	for _, path := range []string{wire.RouteSignUp, "/signup"} {
		t.Run(path, func(t *testing.T) {
			f := openSignUpFixture(t, core.RoleViewer)
			junk := signUpBody{"email": "not an address", "password": "x"}
			for i := range 5 {
				resp := f.do(http.MethodPost, path, f.hostA, "", junk)
				_ = resp.Body.Close()
				if resp.StatusCode == http.StatusTooManyRequests {
					t.Fatalf("sign-up %d was throttled inside the burst", i+1)
				}
			}
			resp := f.do(http.MethodPost, path, f.hostA, "", signUpBody{"email": "late@example.com",
				"password": "a-long-enough-password"})
			text := bodyText(t, resp)
			if resp.StatusCode != http.StatusTooManyRequests || resp.Header.Get("Retry-After") == "" ||
				!strings.Contains(text, "too many sign-ups") {
				t.Fatalf("sign-up 6 answered %d %q Retry-After %q, want 429", resp.StatusCode, text,
					resp.Header.Get("Retry-After"))
			}
			if role := memberRole(t, f, f.tenantA.ID, "late@example.com"); role != "" {
				t.Fatal("a throttled sign-up created an account")
			}
			login := f.do(http.MethodPost, wire.RouteLogin, f.hostA, "", core.LoginInput{Email: "x@example.com",
				Password: "not-the-password"})
			_ = login.Body.Close()
			if login.StatusCode == http.StatusTooManyRequests {
				t.Fatal("sign-ups spent the sign-in allowance")
			}
			f.clock.Advance(time.Minute)
			soon := f.do(http.MethodPost, path, f.hostA, "", junk)
			_ = soon.Body.Close()
			if soon.StatusCode != http.StatusTooManyRequests {
				t.Fatalf("a minute later the allowance was back (%d); it refills every 10 minutes", soon.StatusCode)
			}
			f.clock.Advance(10 * time.Minute)
			later := f.do(http.MethodPost, path, f.hostA, "", junk)
			_ = later.Body.Close()
			if later.StatusCode == http.StatusTooManyRequests {
				t.Fatal("the allowance did not come back with time")
			}
		})
	}
}
