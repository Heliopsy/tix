// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/clock"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// selfFixture is a tenant with an admin (boss), two members (ada and bob), a
// viewer (vic), each signed in to the browser, and the shell holding the
// database. Projects OPS and DEV are open; SEC is restricted and grants
// nothing.
type selfFixture struct {
	l     *Local
	clk   *clock.Fake
	scope core.TenantScope
	shell *core.Actor
	boss  *core.Actor
	ada   *core.Actor
	bob   *core.Actor
	vic   *core.Actor
	ops   *core.Project
	dev   *core.Project
	sec   *core.Project
}

func newSelfFixture(t *testing.T) selfFixture {
	t.Helper()
	l, clk, scope, shell := newLocal(t)
	f := selfFixture{l: l, clk: clk, scope: scope, shell: shell}
	f.boss = f.person(t, "boss", core.RoleAdmin)
	f.ada = f.person(t, "ada", core.RoleMember)
	f.bob = f.person(t, "bob", core.RoleMember)
	f.vic = f.person(t, "vic", core.RoleViewer)
	f.ops = seedProject(t, l, scope, "OPS")
	f.dev = seedProject(t, l, scope, "DEV")
	f.sec = seedProject(t, l, scope, "SEC")
	if _, err := l.SetProjectRestricted(authContext(shell), "SEC", core.ProjectRestrictionInput{Restricted: true}); err != nil {
		t.Fatalf("restricting SEC: %v", err)
	}
	return f
}

// person creates a person of the tenant and answers their browser session.
func (f selfFixture) person(t *testing.T, handle string, role core.Role) *core.Actor {
	t.Helper()
	u, err := f.l.CreateUser(authContext(f.shell), core.CreateUserInput{Email: handle + "@example.com",
		Handle: handle, Role: role})
	if err != nil {
		t.Fatalf("creating %s: %v", handle, err)
	}
	return userActor(t, f.l, u, role)
}

// agent creates an agent as by, who then owns it when by is a member person.
func (f selfFixture) agent(t *testing.T, by *core.Actor, handle string) *core.Actor {
	t.Helper()
	a, err := f.l.CreateAgent(authContext(by), core.CreateAgentInput{Handle: handle})
	if err != nil {
		t.Fatalf("creating agent %s as %s: %v", handle, by.Handle, err)
	}
	return a
}

// mint issues a token as by, failing the test on a refusal.
func (f selfFixture) mint(t *testing.T, by *core.Actor, in core.CreateTokenInput) *core.IssuedToken {
	t.Helper()
	if in.Name == "" {
		in.Name = by.Handle + "-" + in.ActorID + "-" + string(in.Scopes[0])
	}
	tok, err := f.l.CreateToken(authContext(by), in)
	if err != nil {
		t.Fatalf("minting %+v as %s: %v", in, by.Handle, err)
	}
	return tok
}

// requestLookup reads tokens for the verifier as the server does, narrowed by
// TokenStanding and refused when it withdraws them.
type requestLookup struct {
	l     *Local
	scope core.TenantScope
}

func (s requestLookup) TokenByHash(ctx context.Context, hash string) (*core.APIToken, error) {
	var out *core.APIToken
	err := s.l.store.View(ctx, s.scope, func(tx store.Tx) error {
		tok, err := tx.GetTokenByHash(ctx, hash)
		if core.IsKind(err, core.KindNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		standing, err := TokenStanding(ctx, tx, tok)
		if err != nil {
			return err
		}
		if standing == nil {
			return auth.Withdrawn(tok.ID, tok.Name)
		}
		out = standing
		return nil
	})
	return out, err
}

// use presents a token value the way a request does and answers the actor it
// acts as, with its scopes as they stand now.
func (f selfFixture) use(t *testing.T, tok *core.IssuedToken) (*core.Actor, error) {
	t.Helper()
	return auth.NewTokenVerifier(requestLookup{l: f.l, scope: f.scope}, f.clk).Verify(context.Background(), tok.Token)
}

// mustUse is use for a token that has to work.
func (f selfFixture) mustUse(t *testing.T, tok *core.IssuedToken) *core.Actor {
	t.Helper()
	a, err := f.use(t, tok)
	if err != nil {
		t.Fatalf("token %s no longer authenticates: %v", tok.Name, err)
	}
	return a
}

// setRole changes a person's tenant role as the shell.
func (f selfFixture) setRole(t *testing.T, who *core.Actor, role core.Role) {
	t.Helper()
	if _, err := f.l.UpdateUser(authContext(f.shell), who.ID, core.UpdateUserInput{Role: &role}); err != nil {
		t.Fatalf("making %s a %s: %v", who.Handle, role, err)
	}
}

// setDisabled disables or enables a person as the shell.
func (f selfFixture) setDisabled(t *testing.T, who *core.Actor, disabled bool) {
	t.Helper()
	if _, err := f.l.UpdateUser(authContext(f.shell), who.ID, core.UpdateUserInput{Disabled: &disabled}); err != nil {
		t.Fatalf("setting %s disabled=%v: %v", who.Handle, disabled, err)
	}
}

// grant gives a subject a role in a project as the shell.
func (f selfFixture) grant(t *testing.T, project, subject string, role core.ProjectRole) {
	t.Helper()
	if _, err := f.l.PutProjectGrant(authContext(f.shell), project,
		core.ProjectGrantInput{Subject: subject, Role: role}); err != nil {
		t.Fatalf("granting %s %s on %s: %v", subject, role, project, err)
	}
}

// createTask asks for a task in a project as the actor.
func (f selfFixture) createTask(a *core.Actor, project string) error {
	_, err := f.l.CreateTask(authContext(a), core.CreateTaskInput{ProjectRef: project, Title: "work"})
	return err
}

// wantRefused asserts a refusal of the kind, naming the scope when one is
// given.
func wantRefused(t *testing.T, what string, err error, kind core.Kind, scope core.Scope) {
	t.Helper()
	var e *core.Error
	if !errors.As(err, &e) || e.Kind != kind {
		t.Fatalf("%s: err = %v, want %s", what, err, kind)
	}
	if scope != "" && e.Details["scope"] != string(scope) {
		t.Fatalf("%s: refusal %v names scope %v, want %s", what, err, e.Details["scope"], scope)
	}
}

func scopes(s ...core.Scope) []core.Scope { return s }

// Who may mint what without token:admin, on every rule the ceiling has.
func TestSelfServiceMinting(t *testing.T) {
	f := newSelfFixture(t)
	adaBot := f.agent(t, f.ada, "ada-bot")
	bobBot := f.agent(t, f.bob, "bob-bot")
	legacy := seedAgent(t, f.l, f.scope, "legacy")
	f.grant(t, "OPS", "ada", core.ProjectRoleNone)

	for _, tc := range []struct {
		name  string
		by    *core.Actor
		in    core.CreateTokenInput
		kind  core.Kind
		scope core.Scope
	}{
		{"a viewer reads", f.vic, core.CreateTokenInput{Scopes: scopes(core.ScopeTaskRead)}, "", ""},
		{"a viewer writes", f.vic, core.CreateTokenInput{Scopes: scopes(core.ScopeTaskWrite)},
			core.KindForbidden, core.ScopeTaskWrite},
		{"a member writes", f.ada, core.CreateTokenInput{Scopes: scopes(core.ScopeTaskRead, core.ScopeTaskWrite)}, "", ""},
		{"a member names *", f.ada, core.CreateTokenInput{Scopes: scopes(core.ScopeAll)},
			core.KindForbidden, core.ScopeAll},
		{"a member names token:admin", f.ada, core.CreateTokenInput{Scopes: scopes(core.ScopeTokenAdmin)},
			core.KindForbidden, core.ScopeTokenAdmin},
		{"a member reads their account", f.ada, core.CreateTokenInput{Scopes: scopes(core.ScopeAccountRead)}, "", ""},
		{"a member names global:admin", f.ada, core.CreateTokenInput{Scopes: scopes(core.ScopeGlobalAdmin)},
			core.KindForbidden, ""},
		{"a member names scim:provision", f.ada, core.CreateTokenInput{Scopes: scopes(core.ScopeSCIMProvision)},
			core.KindForbidden, core.ScopeSCIMProvision},
		{"a member for another person", f.ada, core.CreateTokenInput{ActorID: "bob", Scopes: scopes(core.ScopeTaskRead)},
			core.KindForbidden, core.ScopeTokenAdmin},
		{"a member for their agent", f.ada, core.CreateTokenInput{ActorID: adaBot.Handle,
			Scopes: scopes(core.ScopeTaskRead, core.ScopeTaskClaim)}, "", ""},
		{"a member's agent reading the member's account", f.ada, core.CreateTokenInput{ActorID: adaBot.Handle,
			Scopes: scopes(core.ScopeAccountRead)}, core.KindForbidden, core.ScopeAccountRead},
		{"a member's agent above the member", f.ada, core.CreateTokenInput{ActorID: adaBot.Handle,
			Scopes: scopes(core.ScopeUserAdmin)}, core.KindForbidden, core.ScopeUserAdmin},
		{"a member for another member's agent", f.ada, core.CreateTokenInput{ActorID: bobBot.Handle,
			Scopes: scopes(core.ScopeTaskRead)}, core.KindForbidden, core.ScopeTokenAdmin},
		{"a member for an unowned agent", f.ada, core.CreateTokenInput{ActorID: legacy.Handle,
			Scopes: scopes(core.ScopeTaskRead)}, core.KindForbidden, core.ScopeTokenAdmin},
		{"a viewer for a member's agent", f.vic, core.CreateTokenInput{ActorID: adaBot.Handle,
			Scopes: scopes(core.ScopeTaskRead)}, core.KindForbidden, core.ScopeTokenAdmin},
		{"an admin for another person", f.boss, core.CreateTokenInput{ActorID: "bob", Scopes: scopes(core.ScopeTaskRead)}, "", ""},
		{"an admin for a member's agent", f.boss, core.CreateTokenInput{ActorID: adaBot.Handle,
			Scopes: scopes(core.ScopeAll)}, "", ""},
		{"an admin for an unowned agent", f.boss, core.CreateTokenInput{ActorID: legacy.Handle,
			Scopes: scopes(core.ScopeTaskRead)}, "", ""},
		{"a member pinned to an open project", f.bob, core.CreateTokenInput{ProjectID: "DEV",
			Scopes: scopes(core.ScopeTaskRead)}, "", ""},
		{"a member pinned to a restricted project", f.bob, core.CreateTokenInput{ProjectID: "SEC",
			Scopes: scopes(core.ScopeTaskRead)}, core.KindNotFound, ""},
		{"a member pinned to a project hidden from them", f.ada, core.CreateTokenInput{ProjectID: "OPS",
			Scopes: scopes(core.ScopeTaskRead)}, core.KindNotFound, ""},
		{"a member's agent pinned to a project hidden from them", f.ada, core.CreateTokenInput{ProjectID: "OPS",
			ActorID: adaBot.Handle, Scopes: scopes(core.ScopeTaskRead)}, core.KindNotFound, ""},
		{"an admin pinned to a restricted project", f.boss, core.CreateTokenInput{ProjectID: "SEC",
			Scopes: scopes(core.ScopeTaskRead)}, "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			in := tc.in
			in.Name = "t-" + tc.name
			tok, err := f.l.CreateToken(authContext(tc.by), in)
			if tc.kind != "" {
				wantRefused(t, tc.name, err, tc.kind, tc.scope)
				return
			}
			if err != nil {
				t.Fatalf("refused: %v", err)
			}
			want := tc.by.ID
			if in.ActorID != "" {
				want = lookupID(t, f, in.ActorID)
			}
			if tok.ActorID != want {
				t.Errorf("token acts as %s, want %s", tok.ActorID, want)
			}
			if tok.ActorID != tc.by.ID && tok.IssuedBy != tc.by.ID {
				t.Errorf("issued_by = %q, want %s", tok.IssuedBy, tc.by.ID)
			}
		})
	}
}

// lookupID resolves a handle to its actor identifier.
func lookupID(t *testing.T, f selfFixture, ref string) string {
	t.Helper()
	a, err := f.l.GetActor(authContext(f.shell), ref)
	if err != nil {
		t.Fatal(err)
	}
	return a.ID
}

// Only a credential that speaks for the person manages their tokens: the
// login token names account:read, a script's star token does not, and a
// pinned token never does. A token's expiry bounds what it mints.
func TestSelfServiceNeedsACredentialSpeakingForThePerson(t *testing.T) {
	f := newSelfFixture(t)
	expires := f.clk.Now().Add(24 * time.Hour)
	login := f.mint(t, f.ada, core.CreateTokenInput{Name: "login",
		Scopes: append(core.RoleMember.Scopes(), core.ScopeAccountRead), ExpiresAt: &expires})
	script := f.mint(t, f.ada, core.CreateTokenInput{Name: "script", Scopes: core.RoleMember.Scopes()})
	pinned := f.mint(t, f.ada, core.CreateTokenInput{Name: "pinned", ProjectID: "DEV",
		Scopes: scopes(core.ScopeTaskRead, core.ScopeAccountRead)})
	bot := f.agent(t, f.ada, "ada-bot")

	asLogin := authContext(f.mustUse(t, login))
	later := f.clk.Now().Add(365 * 24 * time.Hour)
	tok, err := f.l.CreateToken(asLogin, core.CreateTokenInput{Name: "from-login", Scopes: scopes(core.ScopeTaskRead),
		ExpiresAt: &later})
	if err != nil {
		t.Fatalf("the login token minting: %v", err)
	}
	if tok.ExpiresAt == nil || tok.ExpiresAt.After(expires) {
		t.Errorf("a token minted by a token expiring %s expires %v", expires, tok.ExpiresAt)
	}
	if _, err := f.l.CreateToken(asLogin, core.CreateTokenInput{Name: "never", Scopes: scopes(core.ScopeTaskRead)}); err != nil {
		t.Fatalf("the login token minting a token with no expiry: %v", err)
	} else if never := f.tokenNamed(t, "never"); never.ExpiresAt == nil || never.ExpiresAt.After(expires) {
		t.Errorf("a non-expiring token minted by a token expiring %s expires %v", expires, never.ExpiresAt)
	}
	if _, err := f.l.CreateToken(asLogin, core.CreateTokenInput{Name: "bot-from-login", ActorID: bot.Handle,
		Scopes: scopes(core.ScopeTaskRead)}); err != nil {
		t.Errorf("the login token minting for the person's agent: %v", err)
	}

	for name, tok := range map[string]*core.IssuedToken{"script": script, "pinned": pinned} {
		ctx := authContext(f.mustUse(t, tok))
		_, err := f.l.CreateToken(ctx, core.CreateTokenInput{Name: name + "-child", Scopes: scopes(core.ScopeTaskRead)})
		wantRefused(t, name+" minting", err, core.KindForbidden, "")
		_, err = f.l.ListTokens(ctx, "")
		wantRefused(t, name+" listing", err, core.KindForbidden, "")
		wantRefused(t, name+" revoking the login token", f.l.RevokeToken(ctx, login.ID), core.KindForbidden, "")
		_, err = f.l.CreateAgent(ctx, core.CreateAgentInput{Handle: name + "-agent"})
		wantRefused(t, name+" creating an agent", err, core.KindForbidden, "")
		_, err = f.l.CreatePairing(ctx, core.CreatePairingInput{ActorID: bot.Handle, Scopes: scopes(core.ScopeTaskRead)})
		wantRefused(t, name+" pairing", err, core.KindForbidden, "")
	}
	if !f.tokenNamed(t, "login").Active(f.clk.Now()) {
		t.Error("a refused revocation revoked the login token")
	}
	if _, err := f.l.RotateToken(authContext(f.mustUse(t, script)), script.ID, core.RotateTokenInput{}); err != nil {
		t.Errorf("a token rotating itself: %v", err)
	}
}

// tokenNamed reads the live or latest token of a name from the store.
func (f selfFixture) tokenNamed(t *testing.T, name string) *core.APIToken {
	t.Helper()
	var out *core.APIToken
	bg := context.Background()
	if err := f.l.store.View(bg, f.scope, func(tx store.Tx) error {
		var err error
		out, err = liveTokenNamed(bg, tx, name)
		return err
	}); err != nil {
		t.Fatalf("reading token %s: %v", name, err)
	}
	return out
}

// global:admin is minted only for a global admin, whatever their tenant role.
func TestAGlobalAdminMemberMintsGlobalAdmin(t *testing.T) {
	f := newSelfFixture(t)
	makeGlobalAdmin(t, f.l, f.scope, f.bob.UserID)
	tok, err := f.l.CreateToken(authContext(f.bob), core.CreateTokenInput{Name: "ops",
		Scopes: scopes(core.ScopeTaskRead, core.ScopeGlobalAdmin)})
	if err != nil {
		t.Fatalf("a global admin who is a member minting global:admin: %v", err)
	}
	if !slices.Contains(tok.Scopes, core.ScopeGlobalAdmin) {
		t.Errorf("scopes = %v", tok.Scopes)
	}
	_, err = f.l.CreateToken(authContext(f.ada), core.CreateTokenInput{Name: "ops2",
		Scopes: scopes(core.ScopeTaskRead, core.ScopeGlobalAdmin)})
	wantRefused(t, "a member who is not a global admin", err, core.KindForbidden, "")
}

// A person who signed in through single sign-on manages their own tokens
// exactly as a password person does.
func TestASingleSignOnPersonMintsTheirOwnToken(t *testing.T) {
	f := newSSOFixture(t, func(in *core.CreateSSOProviderInput) { in.AutoCreate = true })
	res, err := f.signInSSO(t, person("sub-1", "ada@example.com", true))
	if err != nil {
		t.Fatalf("signing in: %v", err)
	}
	ada := &core.Actor{ID: res.Session.ActorID, TenantID: f.scope.TenantID, Kind: core.ActorUser,
		Role: roleOf(t, f, res.Session.ActorID)}
	ctx := authContext(ada)
	tok, err := f.l.CreateToken(ctx, core.CreateTokenInput{Name: "laptop", Scopes: scopes(core.ScopeTaskRead)})
	if err != nil {
		t.Fatalf("an sso person minting: %v", err)
	}
	listed, err := f.l.ListTokens(ctx, "")
	if err != nil || len(listed) != 1 || listed[0].ID != tok.ID {
		t.Fatalf("listing = %v, %v; want the one token", listed, err)
	}
	if _, err := f.l.RotateToken(ctx, "laptop", core.RotateTokenInput{}); err != nil {
		t.Errorf("rotating: %v", err)
	}
	if err := f.l.RevokeToken(ctx, f.liveToken(t, "laptop")); err != nil {
		t.Errorf("revoking: %v", err)
	}
}

// liveToken is the identifier of the live token of a name.
func (f ssoFixture) liveToken(t *testing.T, name string) string {
	t.Helper()
	var id string
	bg := context.Background()
	if err := f.l.store.View(bg, f.scope, func(tx store.Tx) error {
		tok, err := liveTokenNamed(bg, tx, name)
		if err == nil {
			id = tok.ID
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return id
}

// A reader without token:admin lists their own tokens and their agents', and
// nobody else's.
func TestListingTokensDoesNotReachSomebodyElses(t *testing.T) {
	f := newSelfFixture(t)
	adaBot := f.agent(t, f.ada, "ada-bot")
	bobBot := f.agent(t, f.bob, "bob-bot")
	own := f.mint(t, f.ada, core.CreateTokenInput{Name: "ada-own", Scopes: scopes(core.ScopeTaskRead)})
	botTok := f.mint(t, f.ada, core.CreateTokenInput{Name: "ada-bot-run", ActorID: adaBot.ID, Scopes: scopes(core.ScopeTaskRead)})
	f.mint(t, f.bob, core.CreateTokenInput{Name: "bob-own", Scopes: scopes(core.ScopeTaskRead)})
	f.mint(t, f.bob, core.CreateTokenInput{Name: "bob-bot-run", ActorID: bobBot.ID, Scopes: scopes(core.ScopeTaskRead)})

	ctx := authContext(f.ada)
	names := func(toks []core.APIToken) []string {
		var out []string
		for _, tk := range toks {
			out = append(out, tk.Name)
		}
		return out
	}
	mine, err := f.l.ListTokens(ctx, "")
	if err != nil || !slices.Equal(names(mine), []string{own.Name}) {
		t.Errorf("ada's own listing = %v, %v; want only %s", names(mine), err, own.Name)
	}
	agents, err := f.l.ListTokens(ctx, adaBot.Handle)
	if err != nil || !slices.Equal(names(agents), []string{botTok.Name}) {
		t.Errorf("ada's agent listing = %v, %v; want only %s", names(agents), err, botTok.Name)
	}
	for _, other := range []string{"bob", bobBot.Handle, "boss"} {
		got, err := f.l.ListTokens(ctx, other)
		wantRefused(t, "listing "+other, err, core.KindForbidden, core.ScopeTokenAdmin)
		if len(got) != 0 {
			t.Errorf("a refused listing of %s answered %v", other, names(got))
		}
	}
	if got, err := f.l.ListTokens(authContext(f.boss), "bob"); err != nil || len(got) != 1 {
		t.Errorf("the admin listing bob's tokens = %v, %v", names(got), err)
	}
}

// Without token:admin, somebody else's token is not found, by identifier and
// by name, and keeps working; the reader's agent's tokens are theirs to end.
func TestAStrangersTokenIsNotFound(t *testing.T) {
	f := newSelfFixture(t)
	adaBot := f.agent(t, f.ada, "ada-bot")
	bobTok := f.mint(t, f.bob, core.CreateTokenInput{Name: "bob-own", Scopes: scopes(core.ScopeTaskRead)})
	botTok := f.mint(t, f.ada, core.CreateTokenInput{Name: "ada-bot-run", ActorID: adaBot.ID, Scopes: scopes(core.ScopeTaskRead)})
	ctx := authContext(f.ada)

	wantRefused(t, "revoking bob's token", f.l.RevokeToken(ctx, bobTok.ID), core.KindNotFound, "")
	_, err := f.l.RotateToken(ctx, bobTok.ID, core.RotateTokenInput{})
	wantRefused(t, "rotating bob's token by id", err, core.KindNotFound, "")
	_, err = f.l.RotateToken(ctx, bobTok.Name, core.RotateTokenInput{})
	wantRefused(t, "rotating bob's token by name", err, core.KindNotFound, "")
	_, err = f.l.RotateToken(ctx, "no-such-token", core.RotateTokenInput{})
	wantRefused(t, "rotating a name nobody holds", err, core.KindNotFound, "")
	f.mustUse(t, bobTok)

	rotated, err := f.l.RotateToken(ctx, botTok.Name, core.RotateTokenInput{})
	if err != nil {
		t.Fatalf("ada rotating her agent's token: %v", err)
	}
	if rotated.ActorID != adaBot.ID || rotated.IssuedBy != f.ada.ID {
		t.Errorf("rotated token acts as %s issued by %s", rotated.ActorID, rotated.IssuedBy)
	}
	if err := f.l.RevokeToken(ctx, rotated.ID); err != nil {
		t.Fatalf("ada revoking her agent's token: %v", err)
	}
	if _, err := f.use(t, rotated); err == nil {
		t.Error("a revoked agent token still authenticates")
	}
	entries, _, err := f.l.ListAudit(authContext(f.shell), core.AuditFilter{Page: core.Page{Limit: 200}})
	if err != nil {
		t.Fatal(err)
	}
	var revokedOther, rotatedOther bool
	for _, e := range entries {
		revokedOther = revokedOther || e.Action == auditTokenRevokeOther && e.ActorID == f.ada.ID
		rotatedOther = rotatedOther || e.Action == auditTokenRotateOther && e.ActorID == f.ada.ID
	}
	if !revokedOther || !rotatedOther {
		t.Errorf("trail records revoke_other %v, rotate_other %v by ada; want both", revokedOther, rotatedOther)
	}
	_, err = f.l.RotateToken(authContext(f.boss), bobTok.ID, core.RotateTokenInput{})
	if err != nil {
		t.Errorf("an admin rotating bob's token: %v", err)
	}
}

// A person's own token never does more than the person may now: a demotion,
// a project grant and a disable all reach it on the next request.
func TestAPersonsTokenFollowsThePerson(t *testing.T) {
	f := newSelfFixture(t)
	tok := f.mint(t, f.ada, core.CreateTokenInput{Name: "ada-cli",
		Scopes: scopes(core.ScopeTaskRead, core.ScopeTaskWrite, core.ScopeProjectRead)})
	pinned := f.mint(t, f.ada, core.CreateTokenInput{Name: "ada-ops", ProjectID: "OPS",
		Scopes: scopes(core.ScopeTaskRead, core.ScopeProjectRead)})
	if err := f.createTask(f.mustUse(t, tok), "OPS"); err != nil {
		t.Fatalf("a member's token creating a task: %v", err)
	}

	f.grant(t, "OPS", "ada", core.ProjectRoleViewer)
	wantRefused(t, "a token held to a viewer grant writing", f.createTask(f.mustUse(t, tok), "OPS"),
		core.KindForbidden, "")
	if err := f.createTask(f.mustUse(t, tok), "DEV"); err != nil {
		t.Errorf("a grant on OPS reached DEV: %v", err)
	}

	f.grant(t, "OPS", "ada", core.ProjectRoleNone)
	_, err := f.l.GetProject(authContext(f.mustUse(t, pinned)), "OPS")
	wantRefused(t, "a pinned token whose person lost the project", err, core.KindNotFound, "")

	f.setRole(t, f.ada, core.RoleViewer)
	wantRefused(t, "a demoted person's token writing", f.createTask(f.mustUse(t, tok), "DEV"), core.KindForbidden, "")

	f.setDisabled(t, f.ada, true)
	if _, err := f.use(t, tok); err == nil {
		t.Error("a disabled person's token still authenticates")
	}
}

// An owned agent's tokens answer to the owner, whoever issued them: a
// demotion, a project grant, a restriction, a disable and leaving the tenant
// all reach them, and a hand-over moves the hold at once.
func TestAnOwnedAgentAnswersToItsOwner(t *testing.T) {
	f := newSelfFixture(t)
	bot := f.agent(t, f.ada, "ada-bot")
	if bot.OwnerID != f.ada.ID {
		t.Fatalf("owner = %q, want ada", bot.OwnerID)
	}
	own := f.mint(t, f.ada, core.CreateTokenInput{Name: "bot-own", ActorID: bot.ID,
		Scopes: scopes(core.ScopeTaskRead, core.ScopeTaskWrite, core.ScopeProjectRead)})
	byAdmin := f.mint(t, f.boss, core.CreateTokenInput{Name: "bot-admin", ActorID: bot.ID, Scopes: scopes(core.ScopeAll)})
	if byAdmin.IssuedBy != f.boss.ID {
		t.Fatalf("issued_by = %q, want boss", byAdmin.IssuedBy)
	}

	adminTok := f.mustUse(t, byAdmin)
	if adminTok.HasScope(core.ScopeUserAdmin) || adminTok.HasScope(core.ScopeTenantAdmin) {
		t.Errorf("an admin's * token for a member's agent holds %v, above the member", adminTok.Scopes)
	}
	_, _, err := f.l.ListUsers(authContext(adminTok), core.UserFilter{})
	wantRefused(t, "the admin's token for ada's agent listing users", err, core.KindForbidden, core.ScopeUserAdmin)
	if err := f.createTask(f.mustUse(t, own), "OPS"); err != nil {
		t.Fatalf("the agent writing while its owner is a member: %v", err)
	}

	f.grant(t, "OPS", "ada", core.ProjectRoleViewer)
	for name, tok := range map[string]*core.IssuedToken{"own": own, "admin's": byAdmin} {
		wantRefused(t, name+" token writing where the owner may only view", f.createTask(f.mustUse(t, tok), "OPS"),
			core.KindForbidden, "")
		if err := f.createTask(f.mustUse(t, tok), "DEV"); err != nil {
			t.Errorf("%s token: a grant to the owner on OPS reached DEV: %v", name, err)
		}
	}

	f.grant(t, "SEC", bot.Handle, core.ProjectRoleMember)
	_, err = f.l.GetProject(authContext(f.mustUse(t, own)), "SEC")
	wantRefused(t, "the agent reading a restricted project its owner cannot see", err, core.KindNotFound, "")
	f.grant(t, "SEC", "ada", core.ProjectRoleViewer)
	if _, err := f.l.GetProject(authContext(f.mustUse(t, own)), "SEC"); err != nil {
		t.Errorf("the agent reading SEC once both may: %v", err)
	}
	wantRefused(t, "the agent writing in SEC where its owner only views", f.createTask(f.mustUse(t, own), "SEC"),
		core.KindForbidden, "")

	f.setRole(t, f.ada, core.RoleViewer)
	for name, tok := range map[string]*core.IssuedToken{"own": own, "admin's": byAdmin} {
		wantRefused(t, name+" token writing after the owner's demotion", f.createTask(f.mustUse(t, tok), "DEV"),
			core.KindForbidden, "")
	}

	f.setDisabled(t, f.ada, true)
	for name, tok := range map[string]*core.IssuedToken{"own": own, "admin's": byAdmin} {
		if _, err := f.use(t, tok); err == nil {
			t.Errorf("%s token of a disabled owner's agent still authenticates", name)
		}
	}

	moved, err := f.l.SetAgentOwner(authContext(f.boss), bot.Handle, core.SetAgentOwnerInput{Owner: "bob"})
	if err != nil {
		t.Fatalf("handing the agent to bob: %v", err)
	}
	if moved.OwnerID != f.bob.ID {
		t.Fatalf("owner after the hand-over = %q, want bob", moved.OwnerID)
	}
	if _, err := f.use(t, byAdmin); err != nil {
		t.Errorf("the admin's token after the hand-over to an enabled owner: %v", err)
	}
	if err := f.createTask(f.mustUse(t, byAdmin), "OPS"); err != nil {
		t.Errorf("the agent held to bob writing in OPS, where only ada was a viewer: %v", err)
	}
	if _, err := f.use(t, own); err == nil {
		t.Error("ada's own token for the agent works while ada, its issuer, is disabled")
	}

	if err := f.l.RemoveMember(authContext(f.shell), f.bob.ID); err != nil {
		t.Fatalf("removing bob: %v", err)
	}
	if _, err := f.use(t, byAdmin); err == nil {
		t.Error("the agent's token works after its owner left the tenant")
	}
}

// A deleted owner reads as withdrawn, so their agent stops rather than
// falling back to answering to nobody.
func TestADeletedOwnerStopsTheAgent(t *testing.T) {
	f := newSelfFixture(t)
	bot := f.agent(t, f.ada, "ada-bot")
	tok := f.mint(t, f.boss, core.CreateTokenInput{Name: "bot-admin", ActorID: bot.ID, Scopes: scopes(core.ScopeTaskRead)})
	f.mustUse(t, tok)
	if err := f.l.DeleteUser(authContext(f.shell), f.ada.ID); err != nil {
		t.Fatalf("deleting ada: %v", err)
	}
	if _, err := f.use(t, tok); err == nil {
		t.Error("an agent whose owner was deleted still authenticates")
	}
}

// Creating agents: a member or admin may and owns it, a viewer may not, and
// handles are checked. Only token:admin hands one over, and only to a person
// who is an enabled member.
func TestCreatingAndHandingOverAgents(t *testing.T) {
	f := newSelfFixture(t)
	bot := f.agent(t, f.ada, "ada-bot")
	if bot.Kind != core.ActorAgent || bot.OwnerID != f.ada.ID {
		t.Fatalf("created %+v, want an agent ada owns", bot)
	}
	if got, err := f.l.GetActor(authContext(f.vic), "ada-bot"); err != nil || got.OwnerID != f.ada.ID {
		t.Errorf("the directory answers %+v, %v; want the owner named", got, err)
	}
	if b := f.agent(t, f.boss, "boss-bot"); b.OwnerID != f.boss.ID {
		t.Errorf("an admin's agent is owned by %q", b.OwnerID)
	}
	if s := f.agent(t, f.shell, "shell-bot"); s.OwnerID != "" {
		t.Errorf("an agent the non-member shell created is owned by %q", s.OwnerID)
	}

	_, err := f.l.CreateAgent(authContext(f.vic), core.CreateAgentInput{Handle: "vic-bot"})
	wantRefused(t, "a viewer creating an agent", err, core.KindForbidden, core.ScopeTaskWrite)
	for _, handle := range []string{"ada", "ada-bot", "system", "scim"} {
		_, err := f.l.CreateAgent(authContext(f.ada), core.CreateAgentInput{Handle: handle})
		wantRefused(t, "taking the handle "+handle, err, core.KindConflict, "")
	}
	for _, handle := range []string{"", "-bot", "bot bot", "bot/1"} {
		_, err := f.l.CreateAgent(authContext(f.ada), core.CreateAgentInput{Handle: handle})
		wantRefused(t, "the handle "+handle, err, core.KindInvalid, "")
	}

	_, err = f.l.SetAgentOwner(authContext(f.ada), bot.Handle, core.SetAgentOwnerInput{Owner: "bob"})
	wantRefused(t, "the owner handing over", err, core.KindForbidden, core.ScopeTokenAdmin)
	for _, owner := range []string{"boss-bot", "vic-not-here"} {
		_, err := f.l.SetAgentOwner(authContext(f.boss), bot.Handle, core.SetAgentOwnerInput{Owner: owner})
		if err == nil {
			t.Errorf("handing the agent to %s was allowed", owner)
		}
	}
	f.setDisabled(t, f.vic, true)
	_, err = f.l.SetAgentOwner(authContext(f.boss), bot.Handle, core.SetAgentOwnerInput{Owner: "vic"})
	wantRefused(t, "handing to a disabled person", err, core.KindInvalid, "")
	_, err = f.l.SetAgentOwner(authContext(f.boss), "bob", core.SetAgentOwnerInput{Owner: "ada"})
	wantRefused(t, "giving a person an owner", err, core.KindInvalid, "")

	unowned, err := f.l.SetAgentOwner(authContext(f.boss), bot.Handle, core.SetAgentOwnerInput{})
	if err != nil || unowned.OwnerID != "" {
		t.Fatalf("leaving the agent to the admins = %+v, %v", unowned, err)
	}
	_, err = f.l.CreateToken(authContext(f.ada), core.CreateTokenInput{Name: "late", ActorID: bot.Handle,
		Scopes: scopes(core.ScopeTaskRead)})
	wantRefused(t, "the former owner minting", err, core.KindForbidden, core.ScopeTokenAdmin)

	entries, _, err := f.l.ListAudit(authContext(f.shell), core.AuditFilter{Page: core.Page{Limit: 200}})
	if err != nil {
		t.Fatal(err)
	}
	var created, owned int
	for _, e := range entries {
		switch e.Action {
		case auditAgentCreate:
			created++
		case auditAgentOwner:
			owned++
		}
	}
	if created != 3 || owned != 1 {
		t.Errorf("trail holds %d agent.create and %d agent.owner, want 3 and 1", created, owned)
	}
}

// The owner pairs the app as their agent; nobody else without token:admin.
func TestAnOwnerPairsTheirAgent(t *testing.T) {
	f := newSelfFixture(t)
	bot := f.agent(t, f.ada, "ada-bot")
	issued, err := f.l.CreatePairing(authContext(f.ada), core.CreatePairingInput{ActorID: bot.Handle,
		Scopes: scopes(core.ScopeTaskRead)})
	if err != nil {
		t.Fatalf("the owner pairing: %v", err)
	}
	if issued.ActorID != bot.ID {
		t.Errorf("pairing acts as %s, want the agent", issued.ActorID)
	}
	_, err = f.l.CreatePairing(authContext(f.bob), core.CreatePairingInput{ActorID: bot.Handle,
		Scopes: scopes(core.ScopeTaskRead)})
	wantRefused(t, "another member pairing ada's agent", err, core.KindForbidden, core.ScopeTokenAdmin)
	_, err = f.l.CreatePairing(authContext(f.ada), core.CreatePairingInput{ActorID: bot.Handle,
		Scopes: scopes(core.ScopeUserAdmin)})
	wantRefused(t, "the owner pairing above themselves", err, core.KindForbidden, core.ScopeUserAdmin)
}

// liveTokenNamed is the one live token of a name in the tenant, for tests that
// mint it once.
func liveTokenNamed(ctx context.Context, tx store.Tx, name string) (*core.APIToken, error) {
	named, err := tx.ListLiveTokensByName(ctx, name)
	if err != nil {
		return nil, err
	}
	if len(named) != 1 {
		return nil, core.NotFound("%d live tokens named %q", len(named), name)
	}
	return &named[0], nil
}
