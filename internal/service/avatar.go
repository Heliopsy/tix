// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/avatar"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// Picture audit actions and the event both emit.
const (
	auditAvatarSet    = "actor.avatar_set"
	auditAvatarRemove = "actor.avatar_remove"

	eventActorUpdated core.EventType = "actor.updated"
)

// SetActorAvatar checks an uploaded picture, re-encodes it to the stored
// square PNG and makes it the actor's picture, replacing any it had.
func (l *Local) SetActorAvatar(ctx context.Context, ref string, file core.AvatarFile) (*core.Actor, error) {
	caller, target, err := l.avatarTarget(ctx, ref)
	if err != nil {
		return nil, err
	}
	img, err := avatar.Normalize(file)
	if err != nil {
		return nil, err
	}
	var out *core.Actor
	err = l.write(ctx, caller, func(m *mutation) error {
		subject, err := lookupActor(ctx, m.tx, target)
		if err != nil {
			return err
		}
		before := actorNaming(subject)
		img.ActorID = subject.ID
		if err := m.tx.PutActorAvatar(ctx, &img); err != nil {
			return err
		}
		subject.AvatarImage = img.Digest
		out = actorNaming(subject)
		return m.Record(auditAvatarSet, eventActorUpdated, "actor", subject.ID, "", before, out,
			map[string]any{"handle": subject.Handle, "avatar_image": img.Digest})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// RemoveActorAvatar removes an actor's picture, so surfaces draw its monogram
// again. Removing a picture that is not set changes nothing.
func (l *Local) RemoveActorAvatar(ctx context.Context, ref string) error {
	caller, target, err := l.avatarTarget(ctx, ref)
	if err != nil {
		return err
	}
	return l.write(ctx, caller, func(m *mutation) error {
		subject, err := lookupActor(ctx, m.tx, target)
		if err != nil || subject.AvatarImage == "" {
			return err
		}
		before := actorNaming(subject)
		if err := m.tx.DeleteActorAvatar(ctx, subject.ID); err != nil {
			return err
		}
		subject.AvatarImage = ""
		return m.Record(auditAvatarRemove, eventActorUpdated, "actor", subject.ID, "", before, actorNaming(subject),
			map[string]any{"handle": subject.Handle, "avatar_image": ""})
	})
}

// GetActorAvatar returns an actor's picture. Any signed-in caller of the
// tenant reads it, as it reads the directory; an actor of another tenant is
// not found, the same as one that does not exist.
func (l *Local) GetActorAvatar(ctx context.Context, ref string) (*core.AvatarImage, error) {
	caller, err := core.RequireActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := l.requireFactor(ctx, caller); err != nil {
		return nil, err
	}
	ref = strings.TrimSpace(ref)
	if ref == "" {
		ref = caller.ID
	}
	var out *core.AvatarImage
	err = l.read(ctx, caller, func(tx store.Tx) error {
		subject, err := lookupActor(ctx, tx, ref)
		if err != nil {
			return err
		}
		if subject.AvatarImage == "" {
			return core.NotFound("actor %q has no picture", ref)
		}
		out, err = tx.GetActorAvatar(ctx, subject.ID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// avatarTarget authorizes a change to the picture of the actor ref names, the
// caller when it is empty, and returns the caller and the actor's identifier.
// The caller's own picture needs avatar.self; anybody else's needs
// user:admin and a role the caller may grant.
func (l *Local) avatarTarget(ctx context.Context, ref string) (*core.Actor, string, error) {
	caller, err := core.RequireActor(ctx)
	if err != nil {
		return nil, "", err
	}
	ref = strings.TrimSpace(ref)
	if ref == "" || ref == caller.ID {
		if _, err := l.authorize(ctx, authz.ActionAvatarSelf, authz.Resource{}); err != nil {
			return nil, "", err
		}
		return caller, caller.ID, l.mustBeActor(ctx, caller, caller.ID)
	}
	if ref == systemActorID {
		return nil, "", core.Invalid("the system actor carries no picture").WithDetail(core.DetailField, "actor")
	}
	var subject *core.Actor
	if err := l.read(ctx, caller, func(tx store.Tx) error {
		subject, err = lookupActor(ctx, tx, ref)
		return err
	}); err != nil {
		return nil, "", err
	}
	if subject.ID == caller.ID {
		if _, err := l.authorize(ctx, authz.ActionAvatarSelf, authz.Resource{}); err != nil {
			return nil, "", err
		}
		return caller, subject.ID, nil
	}
	if _, err := l.authorize(ctx, authz.ActionUserAdmin, authz.Resource{}); err != nil {
		return nil, "", err
	}
	var role core.Role
	if err := l.read(ctx, caller, func(tx store.Tx) error {
		role, err = userRole(ctx, tx, subject.ID)
		return err
	}); err != nil {
		return nil, "", err
	}
	if err := l.roleCeiling(ctx, caller, role); err != nil {
		return nil, "", err
	}
	return caller, subject.ID, nil
}

// mustBeActor refuses a caller with no actor row to hang a picture on, as
// the shell holding the database is.
func (l *Local) mustBeActor(ctx context.Context, caller *core.Actor, id string) error {
	return l.read(ctx, caller, func(tx store.Tx) error {
		_, err := tx.GetActor(ctx, id)
		if core.IsKind(err, core.KindNotFound) {
			return core.Invalid("this caller has no actor in the tenant to carry a picture; name the actor whose picture to change")
		}
		return err
	})
}

// ownAvatar sets the picture digest the caller's own actor row carries.
func ownAvatar(ctx context.Context, tx store.Tx, out *core.Actor) error {
	a, err := tx.GetActor(ctx, out.ID)
	switch {
	case core.IsKind(err, core.KindNotFound):
		return nil
	case err != nil:
		return err
	}
	out.AvatarImage = a.AvatarImage
	return nil
}
