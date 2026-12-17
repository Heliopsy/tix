// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// An admin renames a person or an agent: the identifier stays, so a token
// minted before still acts as it, and the change is audited and announced.
func TestAnAdminRenamesAPersonAndAnAgent(t *testing.T) {
	f := newSelfFixture(t)
	bot := f.agent(t, f.ada, "ada-bot")
	tok := f.mint(t, f.ada, core.CreateTokenInput{Name: "run", ActorID: bot.ID, Scopes: scopes(core.ScopeTaskRead)})
	boss := authContext(f.boss)

	for ref, want := range map[string]*core.Actor{"bob": f.bob, bot.ID: bot} {
		next := want.Handle + "-renamed"
		got, err := f.l.RenameActor(boss, ref, core.RenameActorInput{Handle: " " + next + " "})
		if err != nil || got.ID != want.ID || got.Handle != next {
			t.Fatalf("renaming %s = %+v, %v; want %s as %s", ref, got, err, want.ID, next)
		}
		read, err := f.l.GetActor(boss, next)
		if err != nil || read.ID != want.ID {
			t.Errorf("looking up %s = %+v, %v", next, read, err)
		}
		if _, err := f.l.GetActor(boss, want.Handle); !core.IsKind(err, core.KindNotFound) {
			t.Errorf("the old handle %s still resolves: %v", want.Handle, err)
		}
	}
	if a := f.mustUse(t, tok); a.ID != bot.ID {
		t.Errorf("the agent's token acts as %s after the rename, want %s", a.ID, bot.ID)
	}
	if again, err := f.l.RenameActor(boss, "BOB-RENAMED", core.RenameActorInput{Handle: "Bob-Renamed"}); err != nil ||
		again.Handle != "bob-renamed" {
		t.Errorf("renaming to the same handle in another case = %+v, %v; want nothing to change", again, err)
	}

	entries, _, err := f.l.ListAudit(authContext(f.shell), core.AuditFilter{Page: core.Page{Limit: 200}})
	if err != nil {
		t.Fatal(err)
	}
	renames := 0
	for _, e := range entries {
		if e.Action == auditActorRename {
			renames++
		}
	}
	events := 0
	ctx := context.Background()
	if err := f.l.store.View(ctx, f.scope, func(tx store.Tx) error {
		all, err := tx.ReadEvents(ctx, 0, 1000)
		for _, e := range all {
			if e.Type == eventActorRenamed {
				events++
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if renames != 2 || events != 2 {
		t.Errorf("trail holds %d actor.rename entries and %d actor.renamed events, want 2 and 2", renames, events)
	}
}

// What a rename refuses: a member, a malformed, taken or reserved handle,
// and tix's own actors. A person merely holding a reserved handle is renamed.
func TestRenamingRefusals(t *testing.T) {
	f := newSelfFixture(t)
	boss := authContext(f.boss)
	_, err := f.l.RenameActor(authContext(f.ada), "bob", core.RenameActorInput{Handle: "robert"})
	wantRefused(t, "a member renaming", err, core.KindForbidden, core.ScopeUserAdmin)
	_, err = f.l.RenameActor(authContext(f.ada), "ada", core.RenameActorInput{Handle: "ada2"})
	wantRefused(t, "a member renaming themselves", err, core.KindForbidden, core.ScopeUserAdmin)

	for handle, kind := range map[string]core.Kind{
		"ada":       core.KindConflict,
		"Local":     core.KindConflict,
		"scim":      core.KindConflict,
		"ext-bob":   core.KindConflict,
		"-bob":      core.KindInvalid,
		"bob smith": core.KindInvalid,
		"":          core.KindInvalid,
	} {
		_, err := f.l.RenameActor(boss, "bob", core.RenameActorInput{Handle: handle})
		wantRefused(t, "renaming bob to "+handle, err, kind, "")
	}
	_, err = f.l.RenameActor(boss, "nobody", core.RenameActorInput{Handle: "somebody"})
	wantRefused(t, "renaming nobody", err, core.KindNotFound, "")

	ctx := context.Background()
	local := core.Actor{Kind: core.ActorUser, Handle: core.LocalActorHandle}
	if err := f.l.store.Update(ctx, f.scope, func(tx store.Tx) error {
		return tx.CreateActor(ctx, &local)
	}); err != nil {
		t.Fatal(err)
	}
	_, err = f.l.RenameActor(boss, local.ID, core.RenameActorInput{Handle: "operator"})
	wantRefused(t, "renaming tix's own local actor", err, core.KindInvalid, "")
	if err := f.l.store.Update(ctx, f.scope, func(tx store.Tx) error {
		return tx.SetActorHandle(ctx, f.vic.ID, core.VisitorActorHandle)
	}); err != nil {
		t.Fatal(err)
	}
	if got, err := f.l.RenameActor(boss, core.VisitorActorHandle, core.RenameActorInput{Handle: "vic"}); err != nil ||
		got.ID != f.vic.ID {
		t.Errorf("renaming a person off the visitor handle = %+v, %v", got, err)
	}
}
