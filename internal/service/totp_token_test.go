// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

// viaToken is the actor a request presenting an API token of actor's with
// these scopes resolves to.
func viaToken(actor *core.Actor, scopes ...core.Scope) *core.Actor {
	out := *actor
	out.TokenID, out.TokenName, out.Scopes = "tok-"+actor.ID, "ci", scopes
	return &out
}

// A token changes its owner's second factor only when it carries account:read,
// which is minted only for the owner's own actor. A narrow automation token,
// or one a tenant administrator minted for the person, reaches none of it.
func TestATokenWithoutAccountReadCannotTouchTheSecondFactor(t *testing.T) {
	l, clk, scope, admin := newTOTPLocal(t)
	user := seedUser(t, l, admin, "ada@example.com")
	actor := userActor(t, l, user, core.RoleMember)
	secret, _ := enrol(t, l, clk, actor)
	before := storedTOTP(t, l, scope, user.ID)

	for _, scopes := range [][]core.Scope{{core.ScopeTaskRead}, {core.ScopeAll}} {
		ctx := authContext(viaToken(actor, scopes...))
		if _, err := l.RegenerateRecoveryCodes(ctx); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%v: RegenerateRecoveryCodes = %v, want forbidden", scopes, err)
		}
		if _, err := l.BeginTOTPEnrolment(ctx); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%v: BeginTOTPEnrolment = %v, want forbidden", scopes, err)
		}
		if _, err := l.ConfirmTOTPEnrolment(ctx, codeFor(t, secret, clk)); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%v: ConfirmTOTPEnrolment = %v, want forbidden", scopes, err)
		}
		if err := l.VerifySecondFactor(ctx, "000000"); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%v: VerifySecondFactor = %v, want forbidden", scopes, err)
		}
		if err := l.RemoveTOTP(ctx, codeFor(t, secret, clk)); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%v: RemoveTOTP = %v, want forbidden", scopes, err)
		}
	}
	after := storedTOTP(t, l, scope, user.ID)
	if !after.Confirmed() || after.SecretCipher != before.SecretCipher || after.Failures != 0 {
		t.Fatalf("the enrolment changed under refused calls: before %+v, after %+v", before, after)
	}
	result, err := l.Login(loginContext(scope), core.LoginInput{
		Email: "ada@example.com", Password: testPassword, Surface: core.SurfaceCLI,
	})
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if result.Session != nil {
		t.Fatal("a password alone signed in to an account holding a second factor")
	}

	owner := authContext(viaToken(actor, core.ScopeAll, core.ScopeAccountRead))
	if codes, err := l.RegenerateRecoveryCodes(owner); err != nil || len(codes.Codes) == 0 {
		t.Fatalf("the owner's own account token: RegenerateRecoveryCodes = %+v, %v", codes, err)
	}
}

// A confirmed factor is not replaced by starting another enrolment: that would
// leave the account unconfirmed, and so unchallenged, until the new one is
// confirmed.
func TestAConfirmedFactorIsNotReplacedByANewEnrolment(t *testing.T) {
	l, clk, scope, admin := newTOTPLocal(t)
	user := seedUser(t, l, admin, "ada@example.com")
	actor := userActor(t, l, user, core.RoleMember)
	secret, _ := enrol(t, l, clk, actor)
	before := storedTOTP(t, l, scope, user.ID)

	if _, err := l.BeginTOTPEnrolment(authContext(actor)); !core.IsKind(err, core.KindPrecondition) {
		t.Fatalf("BeginTOTPEnrolment over a confirmed factor = %v, want precondition failed", err)
	}
	after := storedTOTP(t, l, scope, user.ID)
	if !after.Confirmed() || after.SecretCipher != before.SecretCipher {
		t.Fatal("starting an enrolment replaced the confirmed factor")
	}
	clk.Advance(30 * time.Second)
	if err := l.RemoveTOTP(authContext(actor), codeFor(t, secret, clk)); err != nil {
		t.Fatalf("RemoveTOTP: %v", err)
	}
	if _, err := l.BeginTOTPEnrolment(authContext(actor)); err != nil {
		t.Fatalf("enrolling again after removing = %v", err)
	}
}
