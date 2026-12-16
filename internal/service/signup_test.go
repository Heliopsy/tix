// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// openSignUp is sign-up open on the test tenant, acme, at the default role.
var openSignUp = core.SignUpPolicy{Mode: core.SignUpOpen, Tenant: "acme"}

// signUpPassword is long enough for the administrator's rule.
const signUpPassword = "a-long-enough-password"

// signUp submits a sign-up as an anonymous caller of scope's tenant.
func signUp(l *Local, scope core.TenantScope, in core.SignUpInput) (*core.SignUpReceipt, error) {
	return l.SignUp(loginContext(scope), in)
}

// accountByEmail reads the account holding an address, nil when none does.
func accountByEmail(t *testing.T, l *Local, email string) *core.User {
	t.Helper()
	found, err := l.inviteeByEmail(context.Background(), email)
	if err != nil {
		t.Fatalf("reading %s: %v", email, err)
	}
	return found.user
}

// actorOf reads the actor an account holds in a tenant, nil when it holds none.
func actorOf(t *testing.T, l *Local, scope core.TenantScope, userID string) (*core.Actor, core.Role) {
	t.Helper()
	ctx := context.Background()
	var actor *core.Actor
	var role core.Role
	if err := l.store.View(ctx, scope, func(tx store.Tx) error {
		a, err := tx.GetActorByUser(ctx, userID)
		if core.IsKind(err, core.KindNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		actor = a
		role, err = userRole(ctx, tx, a.ID)
		return err
	}); err != nil {
		t.Fatalf("reading actor: %v", err)
	}
	return actor, role
}

// signUpAudit lists every entry in a tenant's audit log, oldest first.
func signUpAudit(t *testing.T, l *Local, scope core.TenantScope) []core.AuditEntry {
	t.Helper()
	ctx := context.Background()
	var out []core.AuditEntry
	if err := l.store.View(ctx, scope, func(tx store.Tx) error {
		var err error
		out, err = tx.ListAudit(ctx, core.AuditFilter{Page: core.Page{Limit: 1000}})
		return err
	}); err != nil {
		t.Fatalf("reading audit: %v", err)
	}
	return out
}

// secondTenant creates the tenant "other" beside acme.
func secondTenant(t *testing.T, l *Local) core.TenantScope {
	t.Helper()
	ctx := context.Background()
	tenant := core.Tenant{Key: "other", Name: "Other"}
	if err := l.store.Unscoped(ctx, func(u store.UnscopedTx) error {
		return u.CreateTenant(ctx, &tenant)
	}); err != nil {
		t.Fatalf("creating tenant: %v", err)
	}
	return core.TenantScope{TenantID: tenant.ID}
}

func TestSignUpIsNotFoundWhereItIsNotOffered(t *testing.T) {
	for _, tc := range []struct {
		name   string
		policy core.SignUpPolicy
		other  bool
	}{
		{"no policy at all", core.SignUpPolicy{}, false},
		{"mode off with a tenant", core.SignUpPolicy{Mode: core.SignUpOff, Tenant: "acme"}, false},
		{"open with no tenant", core.SignUpPolicy{Mode: core.SignUpOpen}, false},
		{"open for another tenant", core.SignUpPolicy{Mode: core.SignUpOpen, Tenant: "other"}, false},
		{"open for acme, asked on other", openSignUp, true},
		{"an unknown mode", core.SignUpPolicy{Mode: "everyone", Tenant: "acme"}, false},
		{"admin role built by hand", core.SignUpPolicy{Mode: core.SignUpOpen, Tenant: "acme", Role: core.RoleAdmin}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, _, scope, _ := newLocalWith(t, WithSignUp(tc.policy))
			if tc.other {
				scope = secondTenant(t, l)
			}
			before := len(signUpAudit(t, l, scope))
			for _, in := range []core.SignUpInput{
				{Email: "new@example.com", Password: signUpPassword},
				{Email: "not an address", Password: "short"},
			} {
				_, err := signUp(l, scope, in)
				if !core.IsKind(err, core.KindNotFound) {
					t.Fatalf("SignUp(%+v) = %v, want not found", in, err)
				}
				if core.FieldOf(err) != "" {
					t.Errorf("an unavailable sign-up named the field %q: it read the input", core.FieldOf(err))
				}
			}
			if accountByEmail(t, l, "new@example.com") != nil {
				t.Fatal("an account was created where sign-up is not offered")
			}
			if got := len(signUpAudit(t, l, scope)); got != before {
				t.Errorf("audit entries went from %d to %d", before, got)
			}
			options, err := l.SignInOptions(loginContext(scope))
			if err != nil {
				t.Fatal(err)
			}
			if options.SignUp != nil {
				t.Errorf("sign-in options offer sign-up: %+v", options.SignUp)
			}
		})
	}
}

func TestSignUpCreatesAnAccountAtTheConfiguredRoleThatCanSignIn(t *testing.T) {
	for _, tc := range []struct {
		name string
		role core.Role
		want core.Role
	}{
		{"default role", "", core.RoleViewer},
		{"viewer", core.RoleViewer, core.RoleViewer},
		{"member", core.RoleMember, core.RoleMember},
	} {
		t.Run(tc.name, func(t *testing.T) {
			policy := openSignUp
			policy.Role = tc.role
			l, _, scope, _ := newLocalWith(t, WithSignUp(policy))
			receipt, err := signUp(l, scope, core.SignUpInput{Email: "  Ada@Example.COM ", Password: signUpPassword,
				DisplayName: "Ada Lovelace"})
			if err != nil {
				t.Fatalf("SignUp: %v", err)
			}
			if receipt.Email != "ada@example.com" || receipt.Message != core.SignUpMessage {
				t.Errorf("receipt = %+v", receipt)
			}
			user := accountByEmail(t, l, "ada@example.com")
			if user == nil {
				t.Fatal("no account was created")
			}
			if user.GlobalAdmin {
				t.Fatal("sign-up made a global admin")
			}
			actor, role := actorOf(t, l, scope, user.ID)
			if actor == nil || role != tc.want {
				t.Fatalf("actor %+v with role %q, want %q", actor, role, tc.want)
			}
			if actor.Handle != "ada" || actor.DisplayName != "Ada Lovelace" {
				t.Errorf("handle %q, name %q", actor.Handle, actor.DisplayName)
			}
			session, err := signIn(l, scope, "ada@example.com", signUpPassword)
			if err != nil || session == nil {
				t.Fatalf("signing in after sign-up: %v", err)
			}
			if session.ActorID != actor.ID {
				t.Errorf("the session acts as %q, want the new actor %q", session.ActorID, actor.ID)
			}
		})
	}
}

func TestSignUpNeverWritesARoleAboveMember(t *testing.T) {
	l, _, scope, _ := newLocalWith(t, WithSignUp(openSignUp))
	err := l.write(context.Background(), core.SystemActor(scope.TenantID), func(m *mutation) error {
		return l.createSignedUp(context.Background(), m, "boss@example.com", "hash",
			core.SignUpInput{Email: "boss@example.com"}, core.RoleAdmin)
	})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("writing an admin sign-up = %v, want forbidden", err)
	}
	if accountByEmail(t, l, "boss@example.com") != nil {
		t.Fatal("the refused write left an account behind")
	}
}

func TestSignUpAnswersATakenAddressExactlyLikeAFreeOne(t *testing.T) {
	l, _, scope, admin := newLocalWith(t, WithSignUp(openSignUp))
	other := secondTenant(t, l)
	existing := seedUser(t, l, admin, "taken@example.com")
	elsewhere := core.User{Email: "elsewhere@example.com"}
	if err := l.store.Update(context.Background(), other, func(tx store.Tx) error {
		if err := tx.CreateUser(context.Background(), &elsewhere, ""); err != nil {
			return err
		}
		return tx.CreateActor(context.Background(), &core.Actor{Kind: core.ActorUser, UserID: elsewhere.ID,
			Handle: "elsewhere"})
	}); err != nil {
		t.Fatal(err)
	}

	free, err := signUp(l, scope, core.SignUpInput{Email: "free@example.com", Password: signUpPassword})
	if err != nil {
		t.Fatalf("free address: %v", err)
	}
	entries := len(signUpAudit(t, l, scope))
	for _, email := range []string{"TAKEN@example.com", "elsewhere@example.com"} {
		got, err := signUp(l, scope, core.SignUpInput{Email: email, Password: "an-attackers-password",
			Handle: "intruder"})
		if err != nil {
			t.Fatalf("%s: %v, want the usual answer", email, err)
		}
		if got.Message != free.Message || got.Email != core.NormalEmail(email) {
			t.Errorf("%s answered %+v, a free address %+v", email, got, free)
		}
	}
	if got := len(signUpAudit(t, l, scope)); got != entries {
		t.Errorf("a taken address wrote %d audit entries", got-entries)
	}
	if _, err := signIn(l, scope, "taken@example.com", testPassword); err != nil {
		t.Errorf("the existing account lost its password: %v", err)
	}
	if _, err := signIn(l, scope, "taken@example.com", "an-attackers-password"); err == nil {
		t.Error("the sign-up's password signs in to the existing account")
	}
	if _, role := actorOf(t, l, scope, existing.ID); role != core.RoleMember {
		t.Errorf("the existing member's role became %q", role)
	}
	if actor, _ := actorOf(t, l, scope, elsewhere.ID); actor != nil {
		t.Errorf("another tenant's account was given an actor here: %+v", actor)
	}
}

func TestSignUpReplacesATakenHandleInsteadOfRefusing(t *testing.T) {
	l, _, scope, _ := newLocalWith(t, WithSignUp(openSignUp))
	for _, tc := range []struct {
		email, handle, want string
	}{
		{"one@example.com", "alice", "alice-2"},
		{"two@example.com", "Alice", "alice-3"},
		{"bob@example.com", "", "bob"},
		{"bob@other.example", "", "bob-2"},
	} {
		if _, err := signUp(l, scope, core.SignUpInput{Email: tc.email, Password: signUpPassword,
			Handle: tc.handle}); err != nil {
			t.Fatalf("%s: %v", tc.email, err)
		}
		user := accountByEmail(t, l, tc.email)
		if user == nil {
			t.Fatalf("%s asking for %q got no account", tc.email, tc.handle)
		}
		actor, _ := actorOf(t, l, scope, user.ID)
		if actor.Handle != tc.want {
			t.Errorf("%s asking for %q got %q, want %q", tc.email, tc.handle, actor.Handle, tc.want)
		}
	}
}

func TestSignUpRefusesInputUnderTheFieldItIsAbout(t *testing.T) {
	domains := core.SignUpPolicy{Mode: core.SignUpDomains, Tenant: "acme", Domains: []string{"example.org"}}
	for _, tc := range []struct {
		name   string
		policy core.SignUpPolicy
		in     core.SignUpInput
		field  string
	}{
		{"no address", openSignUp, core.SignUpInput{Password: signUpPassword}, "email"},
		{"not an address", openSignUp, core.SignUpInput{Email: "ada.example.com", Password: signUpPassword}, "email"},
		{"no password", openSignUp, core.SignUpInput{Email: "a@example.com"}, "password"},
		{"short password", openSignUp, core.SignUpInput{Email: "a@example.com", Password: "eleven-char"}, "password"},
		{"handle with a space", openSignUp, core.SignUpInput{Email: "a@example.com", Password: signUpPassword, Handle: "a b"}, "handle"},
		{"handle starting with a dash", openSignUp, core.SignUpInput{Email: "a@example.com", Password: signUpPassword, Handle: "-ab"}, "handle"},
		{"handle too long", openSignUp, core.SignUpInput{Email: "a@example.com", Password: signUpPassword, Handle: strings.Repeat("a", 33)}, "handle"},
		{"display name too long", openSignUp, core.SignUpInput{Email: "a@example.com", Password: signUpPassword, DisplayName: strings.Repeat("é", 65)}, "display_name"},
		{"unlisted domain", domains, core.SignUpInput{Email: "a@example.com", Password: signUpPassword}, "email"},
		{"subdomain of a listed one", domains, core.SignUpInput{Email: "a@mail.example.org", Password: signUpPassword}, "email"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			l, _, scope, _ := newLocalWith(t, WithSignUp(tc.policy))
			_, err := signUp(l, scope, tc.in)
			if !core.IsKind(err, core.KindInvalid) || core.FieldOf(err) != tc.field {
				t.Fatalf("SignUp = %v (field %q), want invalid on %q", err, core.FieldOf(err), tc.field)
			}
			if tc.in.Email != "" && accountByEmail(t, l, core.NormalEmail(tc.in.Email)) != nil {
				t.Fatal("a refused sign-up created an account")
			}
		})
	}
}

func TestSignUpInDomainsModeTakesOnlyAListedDomain(t *testing.T) {
	policy := core.SignUpPolicy{Mode: core.SignUpDomains, Tenant: "acme", Domains: []string{"example.org", "uni.test"}}
	l, _, scope, _ := newLocalWith(t, WithSignUp(policy))
	if _, err := signUp(l, scope, core.SignUpInput{Email: "Student@UNI.test", Password: signUpPassword}); err != nil {
		t.Fatalf("listed domain: %v", err)
	}
	if accountByEmail(t, l, "student@uni.test") == nil {
		t.Fatal("no account for a listed domain")
	}
	for _, email := range []string{"ada@elsewhere.org", "ada@sub.uni.test", "ada@uni.test.evil"} {
		_, err := signUp(l, scope, core.SignUpInput{Email: email, Password: signUpPassword})
		if core.KindOf(err) != core.KindInvalid || core.FieldOf(err) != "email" {
			t.Errorf("%s: want an invalid email refusal, got %v", email, err)
		}
		if accountByEmail(t, l, email) != nil {
			t.Errorf("%s: an unlisted domain got an account", email)
		}
	}
	options, err := l.SignInOptions(loginContext(scope))
	if err != nil {
		t.Fatal(err)
	}
	if options.SignUp == nil || options.SignUp.Role != core.RoleViewer ||
		strings.Join(options.SignUp.Domains, ",") != "example.org,uni.test" {
		t.Fatalf("sign-in options offer %+v", options.SignUp)
	}
}

func TestSignUpIsNotOfferedOnATenantWithoutPasswords(t *testing.T) {
	l, _, scope, _ := newLocalWith(t, WithSignUp(openSignUp))
	ctx := context.Background()
	if err := l.store.Unscoped(ctx, func(u store.UnscopedTx) error {
		tenant, err := u.GetTenantByID(ctx, scope.TenantID)
		if err != nil {
			return err
		}
		tenant.PasswordLogin = core.PasswordLoginDisabled
		return u.UpdateTenant(ctx, tenant)
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := signUp(l, scope, core.SignUpInput{Email: "a@example.com", Password: signUpPassword}); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("SignUp on a single sign-on tenant = %v, want not found", err)
	}
	options, err := l.SignInOptions(loginContext(scope))
	if err != nil {
		t.Fatal(err)
	}
	if options.SignUp != nil {
		t.Fatalf("a single sign-on tenant offers sign-up: %+v", options.SignUp)
	}
}

func TestSignUpIsAuditedWithoutThePassword(t *testing.T) {
	l, _, scope, _ := newLocalWith(t, WithSignUp(core.SignUpPolicy{Mode: core.SignUpOpen, Tenant: "acme",
		Role: core.RoleMember}))
	if _, err := signUp(l, scope, core.SignUpInput{Email: "ada@example.com", Password: signUpPassword,
		Handle: "ada"}); err != nil {
		t.Fatal(err)
	}
	user := accountByEmail(t, l, "ada@example.com")
	var entry *core.AuditEntry
	for _, e := range signUpAudit(t, l, scope) {
		if e.Action == auditUserSignUp {
			entry = &e
		}
	}
	if entry == nil {
		t.Fatal("no user.signup entry")
	}
	if system := core.SystemActor(scope.TenantID).ID; entry.SubjectType != "user" || entry.SubjectID != user.ID ||
		entry.ActorID != system {
		t.Errorf("entry %s %s by %q, want user %s by the system", entry.SubjectType, entry.SubjectID, entry.ActorID, user.ID)
	}
	var after map[string]any
	if err := json.Unmarshal(entry.After, &after); err != nil {
		t.Fatal(err)
	}
	if after["email"] != "ada@example.com" || after["role"] != "member" || after["handle"] != "ada" ||
		after["via"] != "signup" {
		t.Errorf("entry records %v", after)
	}
	if strings.Contains(string(entry.After), signUpPassword) || strings.Contains(string(entry.After), "argon2") {
		t.Errorf("the entry carries the password or its hash: %s", entry.After)
	}
}

func TestSignUpJoinsOnlyTheConfiguredTenant(t *testing.T) {
	l, _, scope, _ := newLocalWith(t, WithSignUp(openSignUp))
	other := secondTenant(t, l)
	if _, err := signUp(l, scope, core.SignUpInput{Email: "ada@example.com", Password: signUpPassword}); err != nil {
		t.Fatal(err)
	}
	user := accountByEmail(t, l, "ada@example.com")
	if actor, _ := actorOf(t, l, scope, user.ID); actor == nil {
		t.Fatal("no actor in the configured tenant")
	}
	if actor, _ := actorOf(t, l, other, user.ID); actor != nil {
		t.Fatalf("an actor in another tenant: %+v", actor)
	}
	if _, err := signIn(l, other, "ada@example.com", signUpPassword); err == nil {
		t.Fatal("the account signs in to a tenant it never joined")
	}
}
