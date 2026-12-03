// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// personWithToken creates a person of the tenant holding role, and a live
// token and a session of theirs, as the admin.
func personWithToken(t *testing.T, l *Local, scope core.TenantScope, admin *core.Actor, handle string,
	role core.Role,
) (*core.User, *core.IssuedToken) {
	t.Helper()
	ctx := authContext(admin)
	u, err := l.CreateUser(ctx, core.CreateUserInput{Email: handle + "@example.com", Handle: handle, Role: role})
	if err != nil {
		t.Fatalf("creating %s: %v", handle, err)
	}
	tok, err := l.CreateToken(ctx, core.CreateTokenInput{Name: handle + "-cli", ActorID: u.ID,
		Scopes: []core.Scope{core.ScopeTaskRead}})
	if err != nil {
		t.Fatalf("minting %s's token: %v", handle, err)
	}
	bg := context.Background()
	if err := l.store.Update(bg, scope, func(tx store.Tx) error {
		return tx.CreateSession(bg, u.ID, handle+"-session", time.Now().Add(time.Hour), core.SessionOrigin{})
	}); err != nil {
		t.Fatal(err)
	}
	return u, tok
}

// credentialsLive reports whether the token still works and whether the
// person still has a session.
func credentialsLive(t *testing.T, l *Local, scope core.TenantScope, userID, tokenID string) (token, session bool) {
	t.Helper()
	bg := context.Background()
	if err := l.store.View(bg, scope, func(tx store.Tx) error {
		tok, err := tx.GetToken(bg, tokenID)
		if err != nil {
			return err
		}
		token = tok.Active(time.Now())
		sessions, err := tx.ListActorSessions(bg, userID, time.Now(), core.Page{Limit: 10})
		session = len(sessions) > 0
		return err
	}); err != nil {
		t.Fatal(err)
	}
	return token, session
}

func TestRemovingAMemberEndsTheirTokensAndSessions(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	bob, tok := personWithToken(t, l, scope, admin, "bob", core.RoleMember)
	if err := l.RemoveMember(authContext(admin), bob.ID); err != nil {
		t.Fatalf("RemoveMember: %v", err)
	}
	token, session := credentialsLive(t, l, scope, bob.ID, tok.ID)
	if token || session {
		t.Errorf("after removal token live = %v, session live = %v; want both ended", token, session)
	}
}

func TestAnAdminPasswordResetEndsThePersonsSessionsAndTokens(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	bob, tok := personWithToken(t, l, scope, admin, "bob", core.RoleMember)
	pw, bobName := "a-brand-new-password", "Bob"
	if _, err := l.UpdateUser(authContext(admin), bob.ID, core.UpdateUserInput{DisplayName: &bobName}); err != nil {
		t.Fatalf("renaming: %v", err)
	}
	if token, session := credentialsLive(t, l, scope, bob.ID, tok.ID); !token || !session {
		t.Fatalf("a rename ended credentials: token %v, session %v", token, session)
	}
	if _, err := l.UpdateUser(authContext(admin), bob.ID, core.UpdateUserInput{Password: &pw}); err != nil {
		t.Fatalf("resetting the password: %v", err)
	}
	if token, session := credentialsLive(t, l, scope, bob.ID, tok.ID); token || session {
		t.Errorf("after a reset token live = %v, session live = %v; want both ended", token, session)
	}
}

// A delegate holding user:admin, or tenant:admin, without "*" is not a tenant
// admin, and must not be able to make one or take one over. Holding what a
// member holds, it may still manage members.
func TestARoleIsGrantedOnlyByACallerHoldingAllOfIt(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	boss, _ := personWithToken(t, l, scope, admin, "boss", core.RoleAdmin)
	staff, _ := personWithToken(t, l, scope, admin, "staff", core.RoleMember)
	delegate := &core.Actor{ID: staff.ID, TenantID: admin.TenantID, Kind: core.ActorUser, Handle: "staff",
		Scopes:  append([]core.Scope{core.ScopeUserAdmin, core.ScopeTenantAdmin}, core.RoleMember.Scopes()...),
		TokenID: "delegate-token"}
	ctx := authContext(delegate)
	adminRole, memberRole := core.RoleAdmin, core.RoleMember
	pw := "a-brand-new-password"

	refused := []struct {
		name string
		do   func() error
	}{
		{"creating an admin", func() error {
			_, err := l.CreateUser(ctx, core.CreateUserInput{Email: "eve@example.com", Role: core.RoleAdmin})
			return err
		}},
		{"promoting itself", func() error {
			_, err := l.UpdateUser(ctx, staff.ID, core.UpdateUserInput{Role: &adminRole})
			return err
		}},
		{"resetting an admin's password", func() error {
			_, err := l.UpdateUser(ctx, boss.ID, core.UpdateUserInput{Password: &pw})
			return err
		}},
		{"demoting an admin", func() error {
			_, err := l.UpdateUser(ctx, boss.ID, core.UpdateUserInput{Role: &memberRole})
			return err
		}},
		{"deleting an admin", func() error { return l.DeleteUser(ctx, boss.ID) }},
		{"removing an admin", func() error { return l.RemoveMember(ctx, boss.ID) }},
		{"inviting an admin", func() error {
			_, err := l.CreateInvite(ctx, core.CreateInviteInput{Email: "mal@example.com", Role: core.RoleAdmin})
			return err
		}},
		{"adding an admin member", func() error {
			agent := core.Actor{Kind: core.ActorAgent, Handle: "bot"}
			bg := context.Background()
			if err := l.store.Update(bg, scope, func(tx store.Tx) error { return tx.CreateActor(bg, &agent) }); err != nil {
				return err
			}
			_, err := l.AddMember(ctx, agent.ID, core.RoleAdmin)
			return err
		}},
	}
	for _, tc := range refused {
		if err := tc.do(); !core.IsKind(err, core.KindForbidden) {
			t.Errorf("%s: %v, want forbidden", tc.name, err)
		}
	}

	if _, err := l.CreateUser(ctx, core.CreateUserInput{Email: "new@example.com", Role: core.RoleMember}); err != nil {
		t.Errorf("creating a member: %v", err)
	}
	if _, err := l.UpdateUser(ctx, staff.ID, core.UpdateUserInput{Password: &pw}); err != nil {
		t.Errorf("resetting a member's password: %v", err)
	}
}

// The last enabled admin stepping down would leave the tenant with nobody to
// administer it, so it is refused until another admin can act.
func TestTheLastAdminCannotBeRemovedOrDemoted(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	carol, _ := personWithToken(t, l, scope, admin, "carol", core.RoleAdmin)
	dave, _ := personWithToken(t, l, scope, admin, "dave", core.RoleAdmin)
	ctx := authContext(&core.Actor{ID: carol.ID, TenantID: admin.TenantID, Kind: core.ActorUser,
		Handle: "carol", Role: core.RoleAdmin})
	off := true
	if _, err := l.UpdateUser(authContext(admin), dave.ID, core.UpdateUserInput{Disabled: &off}); err != nil {
		t.Fatalf("disabling dave: %v", err)
	}
	member := core.RoleMember

	refused := []struct {
		name string
		do   func() error
	}{
		{"removing", func() error { return l.RemoveMember(ctx, carol.ID) }},
		{"demoting", func() error {
			_, err := l.UpdateUser(ctx, carol.ID, core.UpdateUserInput{Role: &member})
			return err
		}},
		{"deleting", func() error { return l.DeleteUser(ctx, carol.ID) }},
	}
	for _, tc := range refused {
		err := tc.do()
		var e *core.Error
		if !core.IsKind(err, core.KindConflict) || !asError(err, &e) || e.Details["reason"] != ReasonLastAdmin {
			t.Errorf("the last enabled admin %s herself: %v, want a last-admin conflict", tc.name, err)
		}
	}

	on := false
	if _, err := l.UpdateUser(authContext(admin), dave.ID, core.UpdateUserInput{Disabled: &on}); err != nil {
		t.Fatalf("enabling dave: %v", err)
	}
	if _, err := l.UpdateUser(ctx, carol.ID, core.UpdateUserInput{Role: &member}); err != nil {
		t.Errorf("an admin stepping down while another remains: %v", err)
	}
}

func TestAPinnedTokenCannotCreateAProject(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	p := seedProject(t, l, scope, "work")
	pinned := scopedActor(admin, core.ScopeProjectWrite, core.ScopeProjectRead)
	pinned.ProjectID, pinned.TokenID = p.ID, "pinned-token"
	_, err := l.CreateProject(authContext(pinned), core.CreateProjectInput{Key: "escape", Name: "Escape",
		WorkflowKey: "work"})
	if !core.IsKind(err, core.KindForbidden) {
		t.Errorf("a pinned token creating a project: %v, want forbidden", err)
	}
	if _, err := l.CreateProject(authContext(admin), core.CreateProjectInput{Key: "fine", Name: "Fine",
		WorkflowKey: "work"}); err != nil {
		t.Errorf("an unpinned admin creating a project: %v", err)
	}
}

// An answer carrying a minted secret is never kept for replay, so the secret
// does not sit in the idempotency table and a repeat is told the request was
// applied instead of being shown it.
func TestAMintedSecretIsNotKeptForReplay(t *testing.T) {
	h, advance := newIdemHarness(t)
	start := h.begin("mint", "fp")
	ctx := WithIdempotencyClaim(h.ctx, start.Claim)
	issued, err := h.l.CreateToken(ctx, core.CreateTokenInput{Name: "agent", Scopes: []core.Scope{core.ScopeTaskRead}})
	if err != nil {
		t.Fatalf("CreateToken: %v", err)
	}
	h.finish(start.Claim, IdempotentResponse{Status: http.StatusCreated, ContentType: "application/json",
		Body: []byte(`{"token":"` + issued.Token + `"}`)})
	advance(2 * time.Minute)
	if again := h.begin("mint", "fp"); again.Outcome != IdempotentLost {
		t.Errorf("repeating a mint = %v, want lost (applied, answer not kept)", again.Outcome)
	}
}

// Keys are kept per actor, so another credential of the same actor reusing a
// key is a different request and is never shown the first one's answer.
func TestAnIdempotentAnswerReplaysOnlyToTheCredentialThatAskedIt(t *testing.T) {
	h, _ := newIdemHarness(t)
	h.actor.TokenID = "strong"
	h.ctx = core.WithActor(context.Background(), h.actor)
	first := h.begin("k", "fp")
	h.commit(first.Claim)
	h.finish(first.Claim, IdempotentResponse{Status: http.StatusCreated, Body: []byte(`{"ok":true}`)})
	if same := h.begin("k", "fp"); same.Outcome != IdempotentReplay {
		t.Fatalf("the same token repeating = %v, want replay", same.Outcome)
	}
	weak := *h.actor
	weak.TokenID = "weak"
	h.ctx = core.WithActor(context.Background(), &weak)
	if other := h.begin("k", "fp"); other.Outcome == IdempotentReplay {
		t.Errorf("another token of the same actor was replayed the answer")
	}
}
