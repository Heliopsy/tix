// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"bytes"
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

func readAvatar(t *testing.T, f fixture, actorID string) (*core.AvatarImage, error) {
	t.Helper()
	var out *core.AvatarImage
	err := f.store.View(context.Background(), f.scope, func(tx store.Tx) error {
		var err error
		out, err = tx.GetActorAvatar(context.Background(), actorID)
		return err
	})
	return out, err
}

func putAvatar(f fixture, actorID string, data []byte) error {
	img := &core.AvatarImage{ActorID: actorID, ContentType: core.AvatarContentType,
		Digest: core.AvatarDigest(data), Data: data}
	return f.store.Update(context.Background(), f.scope, func(tx store.Tx) error {
		return tx.PutActorAvatar(context.Background(), img)
	})
}

func readActorRow(t *testing.T, f fixture, actorID string) core.Actor {
	t.Helper()
	var (
		one    *core.Actor
		listed []core.Actor
	)
	if err := f.store.View(context.Background(), f.scope, func(tx store.Tx) error {
		var err error
		if one, err = tx.GetActor(context.Background(), actorID); err != nil {
			return err
		}
		listed, err = tx.ListActors(context.Background(), core.Page{Limit: core.MaxPageLimit})
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, a := range listed {
		if a.ID == actorID && a.AvatarImage != one.AvatarImage {
			t.Fatalf("the listing carries avatar_image %q, the read %q", a.AvatarImage, one.AvatarImage)
		}
	}
	return *one
}

func TestActorAvatarsRoundTripReplaceAndRemove(t *testing.T) {
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	ctx := context.Background()

	if _, err := readAvatar(t, f, f.actor.ID); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("reading an absent picture = %v, want not found", err)
	}
	if got := readActorRow(t, f, f.actor.ID).AvatarImage; got != "" {
		t.Fatalf("a new actor carries avatar_image %q", got)
	}
	first := []byte("\x89PNG\r\n\x1a\nfirst\x00\xff")
	second := []byte("\x89PNG\r\n\x1a\nsecond")
	for _, data := range [][]byte{first, second} {
		if err := putAvatar(f, f.actor.ID, data); err != nil {
			t.Fatalf("storing a picture: %v", err)
		}
	}
	got, err := readAvatar(t, f, f.actor.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got.Data, second) || got.ContentType != core.AvatarContentType ||
		got.Digest != core.AvatarDigest(second) || got.ActorID != f.actor.ID || got.UpdatedAt.IsZero() {
		t.Fatalf("read back %+v", got)
	}
	if row := readActorRow(t, f, f.actor.ID); row.AvatarImage != core.AvatarDigest(second) {
		t.Fatalf("the actor carries avatar_image %q, want the digest of the second picture", row.AvatarImage)
	}

	if err := s.Update(ctx, f.scope, func(tx store.Tx) error { return tx.DeleteActorAvatar(ctx, f.actor.ID) }); err != nil {
		t.Fatal(err)
	}
	if _, err := readAvatar(t, f, f.actor.ID); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("reading a removed picture = %v, want not found", err)
	}
	if row := readActorRow(t, f, f.actor.ID); row.AvatarImage != "" {
		t.Fatalf("a removed picture left avatar_image %q on the actor", row.AvatarImage)
	}
}

func TestActorAvatarOfAnUnknownActorIsNotFound(t *testing.T) {
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	if err := putAvatar(f, "01NOSUCHACTOR", []byte("x")); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("storing a picture for no actor = %v, want not found", err)
	}
}

func TestActorAvatarsStayInTheirTenant(t *testing.T) {
	s, clk := newStore(t)
	acme := seed(t, s, clk, "acme")
	beta := seed(t, s, clk, "beta")
	ctx := context.Background()
	data := []byte("\x89PNG\r\n\x1a\nacme")
	if err := putAvatar(acme, acme.actor.ID, data); err != nil {
		t.Fatal(err)
	}

	if _, err := readAvatar(t, beta, acme.actor.ID); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("tenant beta reading acme's picture = %v, want not found", err)
	}
	if err := putAvatar(beta, acme.actor.ID, []byte("beta")); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("tenant beta replacing acme's picture = %v, want not found", err)
	}
	if err := s.Update(ctx, beta.scope, func(tx store.Tx) error { return tx.DeleteActorAvatar(ctx, acme.actor.ID) }); !core.IsKind(err, core.KindNotFound) {
		t.Fatalf("tenant beta removing acme's picture = %v, want not found", err)
	}
	got, err := readAvatar(t, acme, acme.actor.ID)
	if err != nil || !bytes.Equal(got.Data, data) {
		t.Fatalf("acme's picture after beta's attempts = %+v, %v", got, err)
	}
}

// The migration gives every actor already in a database no picture, and a
// table the picture can then be stored in.
func TestActorAvatarMigrationUpgradesExistingActors(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "acme")
	rewindTo(t, s, migrationNamed(t, "actor_avatars")-1)
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("migrating: %v", err)
	}
	if got := readActorRow(t, f, f.actor.ID).AvatarImage; got != "" {
		t.Fatalf("an upgraded actor carries avatar_image %q", got)
	}
	if err := putAvatar(f, f.actor.ID, []byte("after")); err != nil {
		t.Fatalf("storing a picture after the upgrade: %v", err)
	}
	if row := readActorRow(t, f, f.actor.ID); row.AvatarImage != core.AvatarDigest([]byte("after")) {
		t.Fatalf("avatar_image after the upgrade = %q", row.AvatarImage)
	}
}
