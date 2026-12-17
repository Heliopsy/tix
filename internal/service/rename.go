// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
)

// The audit action and event of a handle change, on the actor subject.
const (
	auditActorRename = "actor.rename"

	eventActorRenamed core.EventType = "actor.renamed"
)

// RenameActor gives a person or an agent a new handle; see core.Service.
func (l *Local) RenameActor(ctx context.Context, ref string, in core.RenameActorInput) (*core.Actor, error) {
	actor, err := l.authorize(ctx, authz.ActionUserAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	handle := strings.ToLower(strings.TrimSpace(in.Handle))
	var out *core.Actor
	err = l.write(ctx, actor, func(m *mutation) error {
		target, err := lookupActor(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if err := renamable(target); err != nil {
			return err
		}
		if target.Handle == handle {
			out = actorNaming(target)
			return nil
		}
		if target.Kind == core.ActorUser {
			role, err := userRole(ctx, m.tx, target.ID)
			if err != nil {
				return err
			}
			if err := l.roleCeiling(ctx, actor, role); err != nil {
				return err
			}
		}
		if err := handleFree(ctx, m.tx, handle); err != nil {
			return err
		}
		before := actorNaming(target)
		if err := m.tx.SetActorHandle(ctx, target.ID, handle); err != nil {
			return err
		}
		target.Handle = handle
		out = actorNaming(target)
		return m.Record(auditActorRename, eventActorRenamed, subjectActor, target.ID, "", before, out,
			map[string]any{"handle": handle, "previous_handle": before.Handle})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// renamable refuses the actors tix creates for itself, which its bootstraps
// find by handle. An actor merely holding one of their handles is renamable,
// which is how a tenant whose person holds local gets its command line back.
func renamable(a *core.Actor) error {
	if core.KeepsItsHandle(a) {
		return core.Invalid("%s is an actor tix created for itself and keeps its handle", a.Handle).
			WithDetail(core.DetailField, "handle")
	}
	return nil
}
