// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// The handles tix's own actors are found by are refused to anybody else, on
// every path that names a new actor, and skipped by the pickers that choose
// one for somebody signing in.
func TestReservedHandlesAreRefusedEverywhere(t *testing.T) {
	f := newSelfFixture(t)
	for _, handle := range []string{core.LocalActorHandle, core.VisitorActorHandle, core.SystemActorHandle,
		core.SCIMAgentHandle} {
		_, err := f.l.CreateAgent(authContext(f.ada), core.CreateAgentInput{Handle: handle})
		wantRefused(t, "a member's agent named "+handle, err, core.KindConflict, "")
		_, err = f.l.CreateAgent(authContext(f.boss), core.CreateAgentInput{Handle: handle})
		wantRefused(t, "an admin's agent named "+handle, err, core.KindConflict, "")
		_, err = f.l.CreateUser(authContext(f.shell), core.CreateUserInput{Email: handle + "@example.com",
			Handle: handle, Role: core.RoleMember})
		wantRefused(t, "a person named "+handle, err, core.KindConflict, "")
	}
	ctx := context.Background()
	if err := f.l.store.View(ctx, f.scope, func(tx store.Tx) error {
		got, err := freeHandleNear(ctx, tx, core.LocalActorHandle, "")
		if err == nil && got == core.LocalActorHandle {
			t.Errorf("a sign-in asking for %q was given it", got)
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
}

// A token rotating another token never outlives itself without token:admin,
// as a token minting one does not; a token rotating itself keeps its lifetime.
func TestRotationIsBoundByTheRotatorsExpiry(t *testing.T) {
	f := newSelfFixture(t)
	bot := f.agent(t, f.ada, "ada-bot")
	hour := f.clk.Now().Add(time.Hour)
	login := f.mint(t, f.ada, core.CreateTokenInput{Name: "login",
		Scopes: append(core.RoleMember.Scopes(), core.ScopeAccountRead), ExpiresAt: &hour})
	own := f.mint(t, f.ada, core.CreateTokenInput{Name: "cli", Scopes: scopes(core.ScopeTaskRead)})
	agent := f.mint(t, f.ada, core.CreateTokenInput{Name: "run", ActorID: bot.ID, Scopes: scopes(core.ScopeTaskRead)})
	if own.ExpiresAt != nil || agent.ExpiresAt != nil {
		t.Fatal("the session minted expiring tokens; the test needs immortal ones")
	}

	ctx := authContext(f.mustUse(t, login))
	var rotated []*core.IssuedToken
	for _, tok := range []*core.IssuedToken{own, agent} {
		r, err := f.l.RotateToken(ctx, tok.ID, core.RotateTokenInput{})
		if err != nil {
			t.Fatalf("the login token rotating %s: %v", tok.Name, err)
		}
		if r.ExpiresAt == nil || r.ExpiresAt.After(hour) {
			t.Errorf("%s rotated by a token expiring %s expires %v", tok.Name, hour, r.ExpiresAt)
		}
		rotated = append(rotated, r)
	}
	f.clk.Advance(48 * time.Hour)
	for _, r := range rotated {
		if _, err := f.use(t, r); err == nil {
			t.Errorf("%s still authenticates two days after the token that rotated it expired", r.Name)
		}
	}

	week := f.clk.Now().Add(7 * 24 * time.Hour)
	self := f.mint(t, f.ada, core.CreateTokenInput{Name: "self", Scopes: scopes(core.ScopeTaskRead), ExpiresAt: &week})
	f.clk.Advance(24 * time.Hour)
	renewed, err := f.l.RotateToken(authContext(f.mustUse(t, self)), self.ID, core.RotateTokenInput{})
	if err != nil {
		t.Fatalf("a token rotating itself: %v", err)
	}
	if renewed.ExpiresAt == nil || !renewed.ExpiresAt.Equal(f.clk.Now().Add(7*24*time.Hour)) {
		t.Errorf("a token rotating itself expires %v, want its week counted from now", renewed.ExpiresAt)
	}
}

// A script's token, which does not speak for its person, rotates itself and
// nothing else, not even a sibling of the same person.
func TestAScriptTokenRotatesOnlyItself(t *testing.T) {
	f := newSelfFixture(t)
	script := f.mint(t, f.ada, core.CreateTokenInput{Name: "script", Scopes: core.RoleMember.Scopes()})
	sibling := f.mint(t, f.ada, core.CreateTokenInput{Name: "sibling", Scopes: scopes(core.ScopeTaskRead)})
	ctx := authContext(f.mustUse(t, script))
	_, err := f.l.RotateToken(ctx, sibling.ID, core.RotateTokenInput{})
	wantRefused(t, "a script rotating a sibling", err, core.KindForbidden, "")
	if _, err := f.l.RotateToken(ctx, script.ID, core.RotateTokenInput{}); err != nil {
		t.Errorf("a script rotating itself: %v", err)
	}
}

// Names are unique per actor: two people may both call a token ci, nobody may
// hold two, a name resolves among the tokens the caller manages, and a name
// somebody else holds reads exactly as a name nobody holds.
func TestTokenNamesBelongToTheirActor(t *testing.T) {
	f := newSelfFixture(t)
	f.mint(t, f.bob, core.CreateTokenInput{Name: "ci", Scopes: scopes(core.ScopeTaskRead)})
	bobs := f.mint(t, f.bob, core.CreateTokenInput{Name: "deploy", Scopes: scopes(core.ScopeTaskRead)})
	f.mint(t, f.ada, core.CreateTokenInput{Name: "ci", Scopes: scopes(core.ScopeTaskRead)})
	_, err := f.l.CreateToken(authContext(f.ada), core.CreateTokenInput{Name: "ci", Scopes: scopes(core.ScopeTaskRead)})
	wantRefused(t, "ada's second ci", err, core.KindConflict, "")

	r, err := f.l.RotateToken(authContext(f.ada), "ci", core.RotateTokenInput{})
	if err != nil || r.ActorID != f.ada.ID {
		t.Fatalf("ada rotating ci by name = %+v, %v; want hers", r, err)
	}
	_, deploy := f.l.RotateToken(authContext(f.ada), "deploy", core.RotateTokenInput{})
	_, nothing := f.l.RotateToken(authContext(f.ada), "nothing", core.RotateTokenInput{})
	_, deployAs := f.l.RotateToken(authContext(f.ada), "deploy", core.RotateTokenInput{ActorID: "ada"})
	_, nothingAs := f.l.RotateToken(authContext(f.ada), "nothing", core.RotateTokenInput{ActorID: "ada"})
	if deploy == nil || core.KindOf(deploy) != core.KindNotFound ||
		strings.ReplaceAll(deploy.Error(), "deploy", "X") != strings.ReplaceAll(nothing.Error(), "nothing", "X") ||
		strings.ReplaceAll(deployAs.Error(), "deploy", "X") != strings.ReplaceAll(nothingAs.Error(), "nothing", "X") {
		t.Errorf("bob's deploy reads %v / %v, a missing name %v / %v; want the same",
			deploy, deployAs, nothing, nothingAs)
	}

	bot := f.agent(t, f.ada, "ada-bot")
	f.mint(t, f.ada, core.CreateTokenInput{Name: "shared", ActorID: bot.ID, Scopes: scopes(core.ScopeTaskRead)})
	f.mint(t, f.bob, core.CreateTokenInput{Name: "shared", Scopes: scopes(core.ScopeTaskRead)})
	if r, err := f.l.RotateToken(authContext(f.ada), "shared", core.RotateTokenInput{}); err != nil || r.ActorID != bot.ID {
		t.Errorf("ada rotating the shared name = %+v, %v; want her agent's, with bob's never counted", r, err)
	}

	ghost := "01ZZZZZZZZZZZZZZZZZZZZZZZZ"
	for _, actorRef := range []string{"", "ada"} {
		_, stranger := f.l.RotateToken(authContext(f.ada), bobs.ID, core.RotateTokenInput{ActorID: actorRef})
		_, missing := f.l.RotateToken(authContext(f.ada), ghost, core.RotateTokenInput{ActorID: actorRef})
		if stranger == nil || missing == nil ||
			strings.ReplaceAll(stranger.Error(), bobs.ID, "X") != strings.ReplaceAll(missing.Error(), ghost, "X") {
			t.Errorf("--actor %q: bob's token by id reads %v, a missing id %v; want the same", actorRef, stranger, missing)
		}
	}

	_, err = f.l.RotateToken(authContext(f.boss), "ci", core.RotateTokenInput{})
	wantRefused(t, "the admin naming a ci only other people hold", err, core.KindNotFound, "")
	if err == nil || !strings.Contains(err.Error(), "--actor") {
		t.Errorf("the admin's miss reads %v; want it to point at --actor", err)
	}
	moved, err := f.l.RotateToken(authContext(f.boss), "ci", core.RotateTokenInput{ActorID: "bob"})
	if err != nil || moved.ActorID != f.bob.ID {
		t.Errorf("the admin rotating bob's ci = %+v, %v", moved, err)
	}
}

// A person without token:admin owns at most maxOwnedAgents agents; an admin
// is not held to it.
func TestAPersonOwnsABoundedNumberOfAgents(t *testing.T) {
	f := newSelfFixture(t)
	for i := range maxOwnedAgents {
		f.agent(t, f.ada, fmt.Sprintf("ada-bot-%d", i))
	}
	_, err := f.l.CreateAgent(authContext(f.ada), core.CreateAgentInput{Handle: "ada-bot-extra"})
	wantRefused(t, "an agent past the cap", err, core.KindConflict, "")
	for i := range maxOwnedAgents + 1 {
		f.agent(t, f.boss, fmt.Sprintf("boss-bot-%d", i))
	}
}

// A run of squatted handles costs a person signing in their number, never
// their account: both pickers fall back to a random suffix.
func TestHandlePickersSurviveSquatting(t *testing.T) {
	f := newSelfFixture(t)
	ctx := context.Background()
	if err := f.l.store.Update(ctx, f.scope, func(tx store.Tx) error {
		for n := 1; n <= 1000; n++ {
			for _, h := range []string{fmt.Sprintf("jane-%d", n), fmt.Sprintf("jane%d", n)} {
				if err := tx.CreateActor(ctx, &core.Actor{Kind: core.ActorAgent, Handle: h, OwnerID: f.ada.ID}); err != nil {
					return err
				}
			}
		}
		return tx.CreateActor(ctx, &core.Actor{Kind: core.ActorAgent, Handle: "jane", OwnerID: f.ada.ID})
	}); err != nil {
		t.Fatal(err)
	}
	if err := f.l.store.View(ctx, f.scope, func(tx store.Tx) error {
		sso, err := freeHandleNear(ctx, tx, "jane", "")
		if err != nil {
			return fmt.Errorf("sso picker: %w", err)
		}
		scim, err := freeHandle(ctx, tx, "jane")
		if err != nil {
			return fmt.Errorf("scim picker: %w", err)
		}
		for _, h := range []string{sso, scim} {
			if !strings.HasPrefix(h, "jane-") || len(h) != len("jane-")+8 {
				t.Errorf("picked %q, want jane with a random suffix", h)
			}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}
