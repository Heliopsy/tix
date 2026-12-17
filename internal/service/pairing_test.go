// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// pairingFixture is a tenant with an admin person (boss), a member (ada) and
// a service account (ci), on a service that can mint second factor tickets.
type pairingFixture struct {
	l     *Local
	clk   *clock.Fake
	scope core.TenantScope
	shell *core.Actor
	boss  *core.Actor
	ada   *core.Actor
	adaU  *core.User
	ci    core.Actor
}

func newPairingFixture(t *testing.T) pairingFixture {
	t.Helper()
	l, clk, scope, shell := newTOTPLocal(t)
	f := pairingFixture{l: l, clk: clk, scope: scope, shell: shell}
	bossU, _ := personWithToken(t, l, scope, shell, "boss", core.RoleAdmin)
	f.boss = userActor(t, l, bossU, core.RoleAdmin)
	f.adaU = seedUser(t, l, shell, "ada@example.com")
	f.ada = userActor(t, l, f.adaU, core.RoleMember)
	f.ci = core.Actor{Kind: core.ActorAgent, Handle: "ci"}
	bg := context.Background()
	if err := l.store.Update(bg, scope, func(tx store.Tx) error { return tx.CreateActor(bg, &f.ci) }); err != nil {
		t.Fatal(err)
	}
	f.ci.TenantID = scope.TenantID
	return f
}

// redeem trades a code on an unauthenticated request, as the app sends it.
func (f pairingFixture) redeem(code string) (*core.PairingResult, error) {
	return f.l.RedeemPairing(loginContext(f.scope), core.RedeemPairingInput{Code: code})
}

// pairCI pairs the service account with scopes, as boss.
func (f pairingFixture) pairCI(t *testing.T, in core.CreatePairingInput) *core.IssuedPairing {
	t.Helper()
	in.ActorID = f.ci.Handle
	if len(in.Scopes) == 0 {
		in.Scopes = []core.Scope{core.ScopeTaskRead}
	}
	issued, err := f.l.CreatePairing(authContext(f.boss), in)
	if err != nil {
		t.Fatalf("pairing ci: %v", err)
	}
	return issued
}

// pairSelf pairs ada's own sign-in from ctx.
func (f pairingFixture) pairSelf(t *testing.T, ctx context.Context) *core.IssuedPairing {
	t.Helper()
	issued, err := f.l.CreatePairing(ctx, core.CreatePairingInput{})
	if err != nil {
		t.Fatalf("pairing ada: %v", err)
	}
	return issued
}

// refusedAsBadCode asserts err is the one answer every refused redemption gets.
func refusedAsBadCode(t *testing.T, what string, err error) *core.Error {
	t.Helper()
	var e *core.Error
	if !errors.As(err, &e) || e.Kind != core.KindUnauthenticated || e.Message != "invalid credentials" {
		t.Fatalf("%s = %v, want unauthenticated invalid credentials", what, err)
	}
	return e
}

// sessionOrigin reads back how a minted session signed in.
func (f pairingFixture) sessionOrigin(t *testing.T, token string) core.SessionOrigin {
	t.Helper()
	var out core.SessionOrigin
	bg := context.Background()
	if err := f.l.store.View(bg, f.scope, func(tx store.Tx) error {
		var err error
		out, err = tx.GetSessionOrigin(bg, auth.HashToken(token))
		return err
	}); err != nil {
		t.Fatalf("reading the session's origin: %v", err)
	}
	return out
}

func TestATokenPairingMintsTheChosenTokenForItsActor(t *testing.T) {
	f := newPairingFixture(t)
	project := seedProject(t, f.l, f.scope, "ops")
	expires := f.clk.Now().Add(30 * 24 * time.Hour).UTC().Truncate(time.Second)
	issued := f.pairCI(t, core.CreatePairingInput{Name: "ci-phone", ProjectID: "ops", ExpiresAt: &expires,
		RequireClaim: true, Scopes: []core.Scope{core.ScopeTaskRead, core.ScopeTaskClaim}})
	if issued.Kind != core.PairingToken || issued.ActorID != f.ci.ID || issued.TokenName != "ci-phone" {
		t.Fatalf("issued = %+v, want a token pairing for ci named ci-phone", issued.Pairing)
	}

	got, err := f.redeem(issued.Code)
	if err != nil {
		t.Fatalf("redeeming: %v", err)
	}
	tok := got.Token
	if tok == nil || tok.Token == "" {
		t.Fatalf("redeemed %+v, want a token", got)
	}
	if got.Session != nil || got.Challenge != nil {
		t.Errorf("a token pairing also answered a session or a challenge: %+v", got.LoginResult)
	}
	if tok.ActorID != f.ci.ID || got.ActorID != f.ci.ID || got.TenantKey != "acme" {
		t.Errorf("token acts as %q in %q, want ci in acme", tok.ActorID, got.TenantKey)
	}
	if !slices.Equal(tok.Scopes, []core.Scope{core.ScopeTaskRead, core.ScopeTaskClaim}) {
		t.Errorf("scopes = %v, want exactly task:read and task:claim", tok.Scopes)
	}
	if tok.ProjectID != project.ID || !tok.RequireClaim || tok.ExpiresAt == nil || !tok.ExpiresAt.Equal(expires) {
		t.Errorf("token = project %q claim %v expires %v, want %q, true, %v", tok.ProjectID, tok.RequireClaim,
			tok.ExpiresAt, project.ID, expires)
	}
	if tok.IssuedBy != f.boss.ID {
		t.Errorf("issued_by = %q, want boss, who paired it", tok.IssuedBy)
	}
	bg := context.Background()
	if err := f.l.store.View(bg, f.scope, func(tx store.Tx) error {
		stored, err := tx.GetTokenByHash(bg, auth.HashToken(tok.Token))
		if err != nil {
			return err
		}
		if stored.ID != tok.ID {
			t.Errorf("the value answered belongs to token %q, want %q", stored.ID, tok.ID)
		}
		return nil
	}); err != nil {
		t.Fatalf("the token answered is not one the store knows: %v", err)
	}
}

func TestAPairingWorksOnce(t *testing.T) {
	f := newPairingFixture(t)
	issued := f.pairCI(t, core.CreatePairingInput{})
	if _, err := f.redeem(issued.Code); err != nil {
		t.Fatalf("first redemption: %v", err)
	}
	_, err := f.redeem(issued.Code)
	refusedAsBadCode(t, "a second redemption", err)
	tokens, err := f.l.ListTokens(authContext(f.shell), f.ci.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 1 {
		t.Errorf("ci holds %d tokens after two redemptions, want 1", len(tokens))
	}
}

func TestAPairingStopsWorkingAfterTenMinutes(t *testing.T) {
	f := newPairingFixture(t)
	early := f.pairCI(t, core.CreatePairingInput{Name: "early"})
	late := f.pairCI(t, core.CreatePairingInput{Name: "late"})
	if !late.ExpiresAt.Equal(late.CreatedAt.Add(10 * time.Minute)) {
		t.Fatalf("expires %v after creation at %v, want ten minutes", late.ExpiresAt, late.CreatedAt)
	}
	f.clk.Advance(core.PairingTTL - time.Second)
	if _, err := f.redeem(early.Code); err != nil {
		t.Fatalf("redeeming a second before expiry: %v", err)
	}
	f.clk.Advance(time.Second)
	_, err := f.redeem(late.Code)
	refusedAsBadCode(t, "redeeming at expiry", err)
}

func TestRefusedRedemptionsAreIndistinguishable(t *testing.T) {
	f := newPairingFixture(t)
	used := f.pairCI(t, core.CreatePairingInput{Name: "used"})
	if _, err := f.redeem(used.Code); err != nil {
		t.Fatal(err)
	}
	expired := f.pairCI(t, core.CreatePairingInput{Name: "expired"})
	f.clk.Advance(core.PairingTTL + time.Minute)

	cases := map[string]string{
		"wrong":   strings.Repeat("A", len(used.Code)),
		"used":    used.Code,
		"expired": expired.Code,
		"long":    strings.Repeat("A", 300),
	}
	var first *core.Error
	for name, code := range cases {
		ctx, note := auth.WithRefusalNote(loginContext(f.scope))
		_, err := f.l.RedeemPairing(ctx, core.RedeemPairingInput{Code: code})
		e := refusedAsBadCode(t, name, err)
		if r, ok := note.Get(); !ok || r.Reason != auth.RefusedPairingCode {
			t.Errorf("%s: refusal noted = %+v, want %s", name, r, auth.RefusedPairingCode)
		}
		if first == nil {
			first = e
			continue
		}
		if e.Kind != first.Kind || e.Message != first.Message || len(e.Details) != len(first.Details) {
			t.Errorf("%s answered %+v, unlike %+v", name, e, first)
		}
	}
}

func TestOnlyThePairingCodesHashIsStored(t *testing.T) {
	f := newPairingFixture(t)
	issued := f.pairCI(t, core.CreatePairingInput{})
	if len(issued.Code) < 43 {
		t.Fatalf("code %q is shorter than 32 random bytes encoded", issued.Code)
	}
	bg := context.Background()
	if err := f.l.store.View(bg, f.scope, func(tx store.Tx) error {
		if _, err := tx.GetPairing(bg, issued.Code, f.clk.Now()); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("looking the pairing up by its plain code = %v, want not found", err)
		}
		row, err := tx.GetPairing(bg, auth.HashToken(issued.Code), f.clk.Now())
		if err != nil {
			return err
		}
		if row.CodeHash != auth.HashToken(issued.Code) || strings.Contains(row.CodeHash, issued.Code) {
			t.Errorf("stored code_hash = %q, want the SHA-256 of the code", row.CodeHash)
		}
		return nil
	}); err != nil {
		t.Fatalf("reading the pairing back by the code's hash: %v", err)
	}
	if _, err := f.redeem(issued.Code); err != nil {
		t.Fatal(err)
	}
	if history := historyText(t, f.l, f.scope); strings.Contains(history, issued.Code) {
		t.Errorf("the code reached the audit trail or an event:\n%s", history)
	}
}

func TestAMemberCannotPairSomebodyElsesServiceAccount(t *testing.T) {
	f := newPairingFixture(t)
	events, audits := countRows(t, f.l, f.scope)
	_, err := f.l.CreatePairing(authContext(f.ada), core.CreatePairingInput{ActorID: "ci",
		Scopes: []core.Scope{core.ScopeTaskRead}})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a member pairing ci = %v, want permission denied", err)
	}
	if e2, a2 := countRows(t, f.l, f.scope); e2 != events || a2 != audits {
		t.Errorf("a refused pairing wrote %d events and %d audit entries", e2-events, a2-audits)
	}
}

func TestATokenPairingCarriesNoScopeItsCreatorLacks(t *testing.T) {
	f := newPairingFixture(t)
	narrow := &core.Actor{ID: f.boss.ID, TenantID: f.scope.TenantID, Kind: core.ActorUser, Handle: "boss",
		TokenID: "tok", Scopes: []core.Scope{core.ScopeTokenAdmin, core.ScopeTaskRead}}
	_, err := f.l.CreatePairing(authContext(narrow), core.CreatePairingInput{ActorID: "ci",
		Scopes: []core.Scope{core.ScopeTaskWrite}})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("pairing a scope the creator lacks = %v, want permission denied", err)
	}
}

func TestATokenCannotPairASignIn(t *testing.T) {
	f := newPairingFixture(t)
	viaToken := *f.ada
	viaToken.TokenID = "ada-cli"
	_, err := f.l.CreatePairing(authContext(&viaToken), core.CreatePairingInput{})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a token pairing its person's sign-in = %v, want permission denied", err)
	}
}

func TestASignInPairingIsForOneselfOnly(t *testing.T) {
	f := newPairingFixture(t)
	_, err := f.l.CreatePairing(authContext(f.boss), core.CreatePairingInput{ActorID: f.ada.ID})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("an admin pairing ada's sign-in = %v, want permission denied", err)
	}
	_, err = f.l.CreatePairing(authContext(f.shell), core.CreatePairingInput{})
	if !core.IsKind(err, core.KindForbidden) {
		t.Errorf("pairing the sign-in of an actor with no account = %v, want permission denied", err)
	}
}

func TestASignInPairingSignsInItsPerson(t *testing.T) {
	f := newPairingFixture(t)
	issued := f.pairSelf(t, authContext(f.ada))
	if issued.Kind != core.PairingSession || issued.ActorID != f.ada.ID {
		t.Fatalf("issued = %+v, want a sign-in pairing for ada", issued.Pairing)
	}
	got, err := f.redeem(issued.Code)
	if err != nil {
		t.Fatalf("redeeming: %v", err)
	}
	if got.Session == nil || got.Session.ActorID != f.ada.ID || got.Token != nil || got.Challenge != nil {
		t.Fatalf("redeemed %+v, want a session for ada and nothing else", got)
	}
	origin := f.sessionOrigin(t, got.Session.Token)
	if origin.Method != core.LoginMethodPair || origin.SecondFactor || !origin.Remembered {
		t.Errorf("session origin = %+v, want method pair, no second factor, kept signed in", origin)
	}
}

func TestASignInPairingAsksForTheSecondFactor(t *testing.T) {
	f := newPairingFixture(t)
	secret, _ := enrol(t, f.l, f.clk, f.ada)
	issued := f.pairSelf(t, authContext(f.ada))

	got, err := f.redeem(issued.Code)
	if err != nil {
		t.Fatalf("redeeming: %v", err)
	}
	if got.Session != nil || got.Challenge == nil || got.Challenge.Kind != core.ChallengeCode {
		t.Fatalf("redeemed %+v, want a code challenge and no session", got.LoginResult)
	}
	_, err = f.redeem(issued.Code)
	refusedAsBadCode(t, "the code after its challenge", err)

	f.clk.Advance(auth.TOTPPeriod)
	done, err := f.l.Login(loginContext(f.scope), core.LoginInput{Ticket: got.Challenge.Ticket,
		Code: codeFor(t, secret, f.clk), Surface: core.SurfaceCLI})
	if err != nil || done.Session == nil {
		t.Fatalf("completing the challenge = %+v, %v; want a session", done, err)
	}
	origin := f.sessionOrigin(t, done.Session.Token)
	if origin.Method != core.LoginMethodPair || !origin.SecondFactor {
		t.Errorf("session origin = %+v, want method pair with a second factor", origin)
	}
}

func TestASignInPairingEnrolsWhereTheTenantRequiresAFactor(t *testing.T) {
	f := newPairingFixture(t)
	requireTOTP(t, f.l, f.scope, core.SurfaceCLI)
	issued := f.pairSelf(t, authContext(f.ada))
	got, err := f.redeem(issued.Code)
	if err != nil {
		t.Fatalf("redeeming: %v", err)
	}
	if got.Session != nil || got.Challenge == nil || got.Challenge.Kind != core.ChallengeEnrol {
		t.Fatalf("redeemed %+v, want an enrolment challenge and no session", got.LoginResult)
	}
}

func TestASingleSignOnSessionPairsItsProvider(t *testing.T) {
	f := newPairingFixture(t)
	const token = "ada-sso-session"
	bg := context.Background()
	if err := f.l.store.Update(bg, f.scope, func(tx store.Tx) error {
		return tx.CreateSession(bg, f.ada.ID, auth.HashToken(token), f.clk.Now().Add(time.Hour),
			core.SessionOrigin{Method: core.LoginMethodSSO("okta")})
	}); err != nil {
		t.Fatal(err)
	}
	signedIn := *f.ada
	signedIn.SessionID = "s1"
	issued := f.pairSelf(t, WithSessionToken(authContext(&signedIn), token))
	got, err := f.redeem(issued.Code)
	if err != nil || got.Session == nil {
		t.Fatalf("redeeming = %+v, %v; want a session", got, err)
	}
	if origin := f.sessionOrigin(t, got.Session.Token); origin.Method != "sso:okta" {
		t.Errorf("paired session method = %q, want sso:okta, the session it was paired from", origin.Method)
	}
}

func TestAPairingForAPersonWhoLeftIsRefused(t *testing.T) {
	f := newPairingFixture(t)
	issued := f.pairSelf(t, authContext(f.ada))
	if err := f.l.RemoveMember(authContext(f.shell), f.ada.ID); err != nil {
		t.Fatal(err)
	}
	_, err := f.redeem(issued.Code)
	refusedAsBadCode(t, "redeeming after leaving the tenant", err)
}

func TestATakenTokenNameLeavesTheCodeWorking(t *testing.T) {
	f := newPairingFixture(t)
	issued := f.pairCI(t, core.CreatePairingInput{Name: "phone"})
	squatter, err := f.l.CreateToken(authContext(f.shell), core.CreateTokenInput{Name: "phone",
		ActorID: f.ci.ID, Scopes: []core.Scope{core.ScopeTaskRead}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.redeem(issued.Code); !core.IsKind(err, core.KindConflict) {
		t.Fatalf("redeeming onto a taken name = %v, want a conflict", err)
	}
	if err := f.l.RevokeToken(authContext(f.shell), squatter.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.redeem(issued.Code); err != nil {
		t.Errorf("redeeming once the name is free = %v, want the token: the failed mint spent nothing", err)
	}
}

func TestPairingIsAudited(t *testing.T) {
	f := newPairingFixture(t)
	issued := f.pairCI(t, core.CreatePairingInput{})
	got, err := f.redeem(issued.Code)
	if err != nil {
		t.Fatal(err)
	}
	entries, _, err := f.l.ListAudit(authContext(f.shell), core.AuditFilter{Page: core.Page{Limit: 100}})
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]core.AuditEntry{}
	for _, e := range entries {
		seen[e.Action] = e
	}
	create, ok := seen[auditPairingCreate]
	if !ok || create.SubjectID != issued.ID || create.ActorID != f.boss.ID {
		t.Errorf("pairing.create = %+v, want one naming the pairing, by boss", create)
	}
	redeem, ok := seen[auditPairingRedeem]
	if !ok || redeem.SubjectID != issued.ID || redeem.ActorID != f.ci.ID {
		t.Errorf("pairing.redeem = %+v, want one naming the pairing, by ci", redeem)
	}
	minted, ok := seen[auditTokenCreate]
	if !ok || minted.SubjectID != got.Token.ID {
		t.Errorf("token.create = %+v, want one naming token %s", minted, got.Token.ID)
	}
	if !strings.Contains(historyText(t, f.l, f.scope), "token_id="+got.Token.ID) {
		t.Error("the redemption's event does not name the token it minted")
	}
}

func TestASignInPairingTakesNoTokenFields(t *testing.T) {
	f := newPairingFixture(t)
	_, err := f.l.CreatePairing(authContext(f.ada), core.CreatePairingInput{Name: "phone"})
	if !core.IsKind(err, core.KindInvalid) {
		t.Fatalf("a sign-in pairing with a token name = %v, want invalid", err)
	}
}
