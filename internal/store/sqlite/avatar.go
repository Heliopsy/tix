// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"

	"github.com/heliopsy/tix/internal/core"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// PutActorAvatar stores an actor's picture, replacing any it had, and sets
// its digest on the actor. It deletes before it inserts rather than
// upserting, as PutProjectIcon does.
func (t *tx) PutActorAvatar(ctx context.Context, img *core.AvatarImage) error {
	if err := t.setActorAvatar(ctx, img.ActorID, img.Digest); err != nil {
		return err
	}
	b := t.builder("actor_avatars").Where("actor_id = ?", img.ActorID)
	if _, err := t.execDelete(ctx, b, "replacing the picture of actor %q", img.ActorID); err != nil {
		return err
	}
	img.UpdatedAt = t.store.clock.Now()
	ins := t.insert("actor_avatars").
		Set("actor_id", img.ActorID).
		Set("content_type", img.ContentType).
		Set("digest", img.Digest).
		Set("data", img.Data).
		Set("updated_at", sqlb.TimeText(img.UpdatedAt))
	_, err := t.execInsert(ctx, ins, "storing the picture of actor %q", img.ActorID)
	return err
}

// GetActorAvatar reads an actor's picture.
func (t *tx) GetActorAvatar(ctx context.Context, actorID string) (*core.AvatarImage, error) {
	b := t.builder("actor_avatars").
		Select("actor_id", "content_type", "digest", "data", "updated_at").
		Where("actor_id = ?", actorID).
		Limit(1)
	q, args := b.SelectQuery()
	var (
		img     core.AvatarImage
		updated sql.NullString
	)
	err := t.ex.QueryRowContext(ctx, q, args...).Scan(&img.ActorID, &img.ContentType, &img.Digest, &img.Data, &updated)
	if err != nil {
		err = mapErr(err, "reading the picture of actor %q", actorID)
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("picture of actor %q", actorID)
		}
		return nil, err
	}
	if img.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return nil, err
	}
	return &img, nil
}

// DeleteActorAvatar removes an actor's picture, if it has one, and clears its
// digest on the actor.
func (t *tx) DeleteActorAvatar(ctx context.Context, actorID string) error {
	if err := t.setActorAvatar(ctx, actorID, ""); err != nil {
		return err
	}
	b := t.builder("actor_avatars").Where("actor_id = ?", actorID)
	_, err := t.execDelete(ctx, b, "removing the picture of actor %q", actorID)
	return err
}

// setActorAvatar writes the digest an actor row carries.
func (t *tx) setActorAvatar(ctx context.Context, actorID, digest string) error {
	b := t.builder("actors").Where("id = ?", actorID).Set("avatar_image", digest)
	n, err := t.execUpdate(ctx, b, "setting the picture of actor %q", actorID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("actor %q", actorID)
	}
	return nil
}
