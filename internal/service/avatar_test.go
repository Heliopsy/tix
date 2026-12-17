// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// testPicture is a PNG of w by h in one colour.
func testPicture(t *testing.T, w, h int, c color.NRGBA) core.AvatarFile {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetNRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return core.AvatarFile{Name: "me.png", ContentType: "image/png", Data: buf.Bytes()}
}

// roleActor is the actor a person of the given role signs in as.
func roleActor(u *core.User, tenantID, handle string, role core.Role) *core.Actor {
	return &core.Actor{ID: u.ID, TenantID: tenantID, Kind: core.ActorUser, Handle: handle, Role: role}
}

// avatarAudit lists the picture entries about one actor.
func avatarAudit(t *testing.T, l *Local, admin *core.Actor, subject string) []core.AuditEntry {
	t.Helper()
	entries, _, err := l.ListAudit(authContext(admin), core.AuditFilter{SubjectType: "actor", SubjectID: subject,
		Actions: []string{auditAvatarSet, auditAvatarRemove}, Page: core.Page{Limit: 50}})
	if err != nil {
		t.Fatalf("ListAudit: %v", err)
	}
	return entries
}

func TestSetActorAvatarStoresTheReencodedPictureOnTheCaller(t *testing.T) {
	l, _, _, admin := newLocal(t)
	ctx := authContext(admin)
	upload := testPicture(t, 300, 200, color.NRGBA{G: 255, A: 255})

	got, err := l.SetActorAvatar(ctx, "", upload)
	if err != nil {
		t.Fatalf("SetActorAvatar: %v", err)
	}
	if got.ID != admin.ID || got.AvatarImage == "" {
		t.Fatalf("answered %+v, want the caller carrying a digest", got)
	}
	img, err := l.GetActorAvatar(ctx, admin.ID)
	if err != nil {
		t.Fatalf("GetActorAvatar: %v", err)
	}
	if img.Digest != got.AvatarImage || img.ContentType != "image/png" || bytes.Equal(img.Data, upload.Data) {
		t.Fatalf("stored %s %s, %d bytes; want the re-encoded PNG under the answered digest",
			img.ContentType, img.Digest, len(img.Data))
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(img.Data))
	if err != nil || cfg.Width != core.AvatarSide || cfg.Height != core.AvatarSide {
		t.Fatalf("stored picture is %dx%d (%v)", cfg.Width, cfg.Height, err)
	}

	for name, read := range map[string]func() (string, error){
		"GetActor": func() (string, error) { a, err := l.GetActor(ctx, admin.ID); return avatarOf(a), err },
		"WhoAmI":   func() (string, error) { a, err := l.WhoAmI(ctx); return avatarOf(a), err },
		"ListActors": func() (string, error) {
			all, _, err := l.ListActors(ctx, core.Page{})
			for _, a := range all {
				if a.ID == admin.ID {
					return a.AvatarImage, err
				}
			}
			return "", err
		},
	} {
		if digest, err := read(); err != nil || digest != got.AvatarImage {
			t.Errorf("%s carries avatar_image %q (%v), want %q", name, digest, err, got.AvatarImage)
		}
	}
}

func avatarOf(a *core.Actor) string {
	if a == nil {
		return ""
	}
	return a.AvatarImage
}

func TestUserListingsCarryThePicture(t *testing.T) {
	l, _, _, admin := newLocal(t)
	ada := seedUser(t, l, admin, "ada@example.com")
	set, err := l.SetActorAvatar(authContext(admin), ada.ID, testPicture(t, 64, 64, color.NRGBA{R: 255, A: 255}))
	if err != nil {
		t.Fatal(err)
	}
	one, err := l.GetUser(authContext(admin), ada.ID)
	if err != nil || one.AvatarImage != set.AvatarImage {
		t.Fatalf("GetUser avatar_image %q (%v), want %q", one.AvatarImage, err, set.AvatarImage)
	}
	users, _, err := l.ListUsers(authContext(admin), core.UserFilter{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, u := range users {
		if u.ID == ada.ID {
			found = u.AvatarImage == set.AvatarImage
		}
	}
	if !found {
		t.Fatalf("ListUsers does not carry ada's avatar_image %q", set.AvatarImage)
	}
}

func TestEveryRoleSetsAndRemovesItsOwnPicture(t *testing.T) {
	for _, role := range core.Roles {
		t.Run(string(role), func(t *testing.T) {
			l, _, scope, admin := newLocal(t)
			u := seedUser(t, l, admin, "ada@example.com")
			if _, err := l.UpdateUser(authContext(admin), u.ID, core.UpdateUserInput{Role: &role}); err != nil {
				t.Fatal(err)
			}
			me := authContext(roleActor(u, scope.TenantID, "ada", role))
			if _, err := l.SetActorAvatar(me, "", testPicture(t, 40, 40, color.NRGBA{B: 255, A: 255})); err != nil {
				t.Fatalf("a %s setting their own picture: %v", role, err)
			}
			if err := l.RemoveActorAvatar(me, ""); err != nil {
				t.Fatalf("a %s removing their own picture: %v", role, err)
			}
			if _, err := l.GetActorAvatar(me, ""); !core.IsKind(err, core.KindNotFound) {
				t.Fatalf("a removed picture reads as %v, want not found", err)
			}
		})
	}
}

func TestOnlyAUserAdminChangesAnotherActorsPicture(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	ada := seedUser(t, l, admin, "ada@example.com")
	bob := seedUser(t, l, admin, "bob@example.com")
	viewerRole := core.RoleViewer
	if _, err := l.UpdateUser(authContext(admin), bob.ID, core.UpdateUserInput{Role: &viewerRole}); err != nil {
		t.Fatal(err)
	}
	agent := seedAgent(t, l, scope, "atlas")
	original, err := l.SetActorAvatar(authContext(admin), ada.ID, testPicture(t, 32, 32, color.NRGBA{R: 9, A: 255}))
	if err != nil {
		t.Fatal(err)
	}

	member := authContext(roleActor(ada, scope.TenantID, "ada", core.RoleMember))
	viewer := authContext(roleActor(bob, scope.TenantID, "bob", core.RoleViewer))
	refused := []struct {
		name   string
		ctx    context.Context
		target string
	}{
		{"member on a viewer", member, bob.ID},
		{"member on an agent", member, agent.ID},
		{"member on the admin by handle", member, "alice"},
		{"viewer on a member", viewer, ada.ID},
		{"viewer on an agent", viewer, "atlas"},
	}
	for _, tc := range refused {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := l.SetActorAvatar(tc.ctx, tc.target, testPicture(t, 8, 8, color.NRGBA{A: 255})); !core.IsKind(err, core.KindForbidden) {
				t.Fatalf("set = %v, want forbidden", err)
			}
			if err := l.RemoveActorAvatar(tc.ctx, tc.target); !core.IsKind(err, core.KindForbidden) {
				t.Fatalf("remove = %v, want forbidden", err)
			}
		})
	}
	if got, err := l.GetActorAvatar(authContext(admin), ada.ID); err != nil || got.Digest != original.AvatarImage {
		t.Fatalf("ada's picture after the refusals = %+v, %v; want it unchanged", got, err)
	}
	if entries := avatarAudit(t, l, admin, bob.ID); len(entries) != 0 {
		t.Fatalf("refused changes wrote %d audit entries", len(entries))
	}
}

func TestAnAdminSetsAnAgentsPictureAndTheAuditSaysSo(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	agent := seedAgent(t, l, scope, "atlas")
	got, err := l.SetActorAvatar(authContext(admin), "atlas", testPicture(t, 50, 80, color.NRGBA{R: 200, G: 100, A: 255}))
	if err != nil {
		t.Fatalf("SetActorAvatar on an agent: %v", err)
	}
	if got.ID != agent.ID || got.Kind != core.ActorAgent || got.AvatarImage == "" {
		t.Fatalf("answered %+v", got)
	}
	entries := avatarAudit(t, l, admin, agent.ID)
	if len(entries) != 1 {
		t.Fatalf("%d picture entries, want 1", len(entries))
	}
	e := entries[0]
	if e.Action != auditAvatarSet || e.ActorID != admin.ID || e.SubjectID != agent.ID {
		t.Fatalf("entry %+v", e)
	}
	if !strings.Contains(string(e.After), got.AvatarImage) || strings.Contains(string(e.Before), got.AvatarImage) {
		t.Fatalf("before %s after %s; want the digest after only", e.Before, e.After)
	}
	if strings.Contains(string(e.After), "iVBOR") || len(e.After) > 1024 {
		t.Fatalf("the entry carries the image bytes: %d bytes after", len(e.After))
	}

	if err := l.RemoveActorAvatar(authContext(admin), agent.ID); err != nil {
		t.Fatal(err)
	}
	if err := l.RemoveActorAvatar(authContext(admin), agent.ID); err != nil {
		t.Fatalf("removing a picture that is not set: %v", err)
	}
	entries = avatarAudit(t, l, admin, agent.ID)
	removes := 0
	for _, e := range entries {
		if e.Action == auditAvatarRemove {
			removes++
		}
	}
	if removes != 1 {
		t.Fatalf("%d remove entries, want 1: removing nothing writes nothing", removes)
	}
	a, err := l.GetActor(authContext(admin), agent.ID)
	if err != nil || a.AvatarImage != "" {
		t.Fatalf("the agent after removal carries %q (%v)", a.AvatarImage, err)
	}
}

func TestATokenWithUserAdminCannotChangeAnAdminsPicture(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	ada := seedUser(t, l, admin, "ada@example.com")
	adminRole := core.RoleAdmin
	if _, err := l.UpdateUser(authContext(admin), ada.ID, core.UpdateUserInput{Role: &adminRole}); err != nil {
		t.Fatal(err)
	}
	limited := authContext(&core.Actor{ID: "01TOKENACTOR", TenantID: scope.TenantID, Kind: core.ActorAgent,
		Scopes: []core.Scope{core.ScopeUserAdmin}, TokenID: "tok"})
	if _, err := l.SetActorAvatar(limited, ada.ID, testPicture(t, 8, 8, color.NRGBA{A: 255})); !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a user:admin token changing an admin's picture = %v, want forbidden", err)
	}
}

func TestAProjectPinnedTokenCannotChangeItsOwnPicture(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	project := seedProject(t, l, scope, "OPS")
	pinned := authContext(&core.Actor{ID: admin.ID, TenantID: scope.TenantID, Kind: core.ActorAgent,
		Scopes: []core.Scope{core.ScopeTaskRead}, TokenID: "tok", ProjectID: project.ID})
	if _, err := l.SetActorAvatar(pinned, "", testPicture(t, 8, 8, color.NRGBA{A: 255})); !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a pinned token = %v, want forbidden", err)
	}
}

func TestSetActorAvatarRefusesABadUploadAndKeepsThePicture(t *testing.T) {
	l, _, _, admin := newLocal(t)
	ctx := authContext(admin)
	first, err := l.SetActorAvatar(ctx, "", testPicture(t, 20, 20, color.NRGBA{G: 9, A: 255}))
	if err != nil {
		t.Fatal(err)
	}
	png := testPicture(t, 20, 20, color.NRGBA{A: 255})
	for name, f := range map[string]core.AvatarFile{
		"text":         {Name: "notes.txt", Data: []byte("hello")},
		"wrong name":   {Name: "me.jpg", Data: png.Data},
		"polyglot":     {Data: append(append([]byte{}, png.Data...), []byte("PK\x03\x04<script>")...)},
		"over the cap": {Data: append(append([]byte{}, png.Data...), make([]byte, core.MaxAvatarBytes)...)},
	} {
		_, err := l.SetActorAvatar(ctx, "", f)
		var ce *core.Error
		if !core.IsKind(err, core.KindInvalid) || !asError(err, &ce) || ce.Details[core.DetailField] != core.AvatarField {
			t.Errorf("%s: %v, want invalid on the avatar field", name, err)
		}
	}
	a, err := l.GetActor(ctx, admin.ID)
	if err != nil || a.AvatarImage != first.AvatarImage {
		t.Fatalf("after the refusals the caller carries %q (%v), want %q", a.AvatarImage, err, first.AvatarImage)
	}
}

func TestActorPicturesStayInTheirTenant(t *testing.T) {
	l, _, _, admin := newLocal(t)
	if _, err := l.SetActorAvatar(authContext(admin), "", testPicture(t, 16, 16, color.NRGBA{R: 1, A: 255})); err != nil {
		t.Fatal(err)
	}
	stranger := otherTenantActor(t, l)
	ctx := authContext(stranger)
	if _, err := l.GetActorAvatar(ctx, admin.ID); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("another tenant reading the picture = %v, want not found", err)
	}
	if _, err := l.SetActorAvatar(ctx, admin.ID, testPicture(t, 8, 8, color.NRGBA{A: 255})); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("another tenant's admin setting the picture = %v, want not found", err)
	}
	if err := l.RemoveActorAvatar(ctx, admin.ID); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("another tenant's admin removing the picture = %v, want not found", err)
	}
	unknown, unknownErr := l.GetActorAvatar(ctx, "01NOSUCHACTORANYWHERE00000")
	_, crossErr := l.GetActorAvatar(ctx, admin.ID)
	if unknown != nil || core.KindOf(unknownErr) != core.KindOf(crossErr) {
		t.Fatalf("an unknown actor answers %v, another tenant's %v; they must read alike", unknownErr, crossErr)
	}
	if _, err := l.GetActorAvatar(authContext(admin), ""); err != nil {
		t.Fatalf("the owner's own picture after the attempts: %v", err)
	}
}

func TestAnyMemberReadsAPictureAndNoPictureIsNotFound(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	bob := seedUser(t, l, admin, "bob@example.com")
	viewer := authContext(roleActor(bob, scope.TenantID, "bob", core.RoleViewer))
	if _, err := l.GetActorAvatar(viewer, admin.ID); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("an actor with no picture = %v, want not found", err)
	}
	if _, err := l.SetActorAvatar(authContext(admin), "", testPicture(t, 16, 16, color.NRGBA{R: 1, A: 255})); err != nil {
		t.Fatal(err)
	}
	if _, err := l.GetActorAvatar(viewer, "alice"); err != nil {
		t.Fatalf("a viewer reading a picture by handle: %v", err)
	}
	if _, err := l.GetActorAvatar(context.Background(), admin.ID); !core.IsKind(err, core.KindUnauthenticated) {
		t.Fatalf("an unauthenticated read = %v, want unauthenticated", err)
	}
}

func TestTheSystemActorCarriesNoPicture(t *testing.T) {
	l, _, _, admin := newLocal(t)
	if _, err := l.SetActorAvatar(authContext(admin), "system", testPicture(t, 8, 8, color.NRGBA{A: 255})); !core.IsKind(err, core.KindInvalid) {
		t.Fatalf("setting the system actor's picture = %v, want invalid", err)
	}
}

func TestAPictureChangeEmitsAGatedActorEvent(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	if _, err := l.SetActorAvatar(authContext(admin), "", testPicture(t, 8, 8, color.NRGBA{A: 255})); err != nil {
		t.Fatal(err)
	}
	var found bool
	if err := l.store.View(context.Background(), scope, func(tx store.Tx) error {
		events, err := tx.ReadEvents(context.Background(), 0, 100)
		for _, e := range events {
			if e.Type == eventActorUpdated && e.SubjectType == "actor" && e.SubjectID == admin.ID {
				found = true
			}
		}
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("no actor.updated event names the actor")
	}
	if subjectScope["actor"] != core.ScopeUserAdmin {
		t.Fatalf("actor events are gated by %q, want user:admin", subjectScope["actor"])
	}
}

func TestProjectGrantsNeitherBlockNorWidenPictureChanges(t *testing.T) {
	f := newAccessFixture(t)
	f.restrict(t, "secret", true)
	f.grant(t, "infra", f.moA.ID, core.ProjectRoleNone)
	f.grant(t, "infra", f.viA.ID, core.ProjectRoleManager)
	pic := testPicture(t, 12, 12, color.NRGBA{B: 200, A: 255})

	if _, err := f.l.SetActorAvatar(f.mo, "", pic); err != nil {
		t.Fatalf("an actor every project is hidden from setting their own picture: %v", err)
	}
	if _, err := f.l.SetActorAvatar(f.vi, f.moA.ID, pic); !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a project manager without user:admin setting another's picture = %v, want forbidden", err)
	}
	if err := f.l.RemoveActorAvatar(f.vi, f.moA.ID); !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("a project manager without user:admin removing another's picture = %v, want forbidden", err)
	}
	img, err := f.l.GetActorAvatar(f.vi, f.moA.ID)
	if err != nil || img.ActorID != f.moA.ID {
		t.Fatalf("reading the picture of somebody who sees no project = %+v, %v", img, err)
	}
	if err := f.l.RemoveActorAvatar(f.admin, f.moA.ID); err != nil {
		t.Fatalf("an admin removing the picture: %v", err)
	}
}
