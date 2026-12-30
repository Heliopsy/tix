// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// Audit actions and events for agents. They are recorded on the actor
// subject, whose events only user:admin subscribers receive.
const (
	auditAgentCreate = "agent.create"
	auditAgentOwner  = "agent.owner"

	eventAgentCreated      core.EventType = "agent.created"
	eventAgentOwnerChanged core.EventType = "agent.owner_changed"

	subjectActor = "actor"
)

// maxOwnedAgents is how many agents a person without token:admin may own. It
// bounds how many handles one member can hold, so a run of agents cannot crowd
// out the names people signing in later would get.
const maxOwnedAgents = 20

// CreateAgent adds an agent owned by the caller; see core.Service.
func (l *Local) CreateAgent(ctx context.Context, in core.CreateAgentInput) (*core.Actor, error) {
	actor, err := l.caller(ctx)
	if err != nil {
		return nil, err
	}
	if err := l.policy.CanCreateAgent(actor); err != nil {
		noteDenied(ctx, actor, err)
		return nil, err
	}
	if err := l.requireFactor(ctx, actor); err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := visibilityOnFor(actor, in.Visibility, "visibility"); err != nil {
		return nil, err
	}
	handle := strings.ToLower(strings.TrimSpace(in.Handle))
	var out *core.Actor
	err = l.write(ctx, actor, func(m *mutation) error {
		if err := handleFree(ctx, m.tx, handle); err != nil {
			return err
		}
		owner, err := agentOwnerFor(ctx, m.tx, actor)
		if err != nil {
			return err
		}
		if err := ownsRoomForAnAgent(ctx, m.tx, actor, owner); err != nil {
			return err
		}
		a := &core.Actor{Kind: core.ActorAgent, Handle: handle, DisplayName: strings.TrimSpace(in.DisplayName),
			OwnerID: owner}
		if err := m.tx.CreateActor(ctx, a); err != nil {
			return err
		}
		if mode := shownMode(in.Visibility); mode != "" {
			if err := m.tx.SetActorVisibility(ctx, a.ID, mode); err != nil {
				return err
			}
		}
		out = actorNaming(a)
		out.Visibility = shownMode(in.Visibility)
		return m.Record(auditAgentCreate, eventAgentCreated, subjectActor, a.ID, "", nil, out,
			map[string]any{"handle": a.Handle, "owner_id": a.OwnerID})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// handleFree refuses a handle the tenant already uses, one reserved for an
// actor tix creates for itself, or one an import's placeholders are named by.
// Every path that names a new actor asks it, except the import creating its
// own placeholder.
func handleFree(ctx context.Context, tx store.Tx, handle string) error {
	if handleReserved(handle) {
		return core.Conflict("handle %q is reserved for an actor tix creates itself; pass another handle", handle).
			WithDetail(core.DetailField, "handle")
	}
	taken, err := handleTaken(ctx, tx, handle)
	if err != nil {
		return err
	}
	if taken {
		return core.Conflict("handle %q is already in use in this tenant; pass another handle", handle).
			WithDetail(core.DetailField, "handle")
	}
	return nil
}

// handleReserved reports whether a handle names a built-in actor or starts
// with the prefix an import's placeholders carry. An actor anybody could name
// ext-... would be taken for a placeholder and handed an import's assignments.
func handleReserved(handle string) bool {
	return core.ReservedHandle(handle) || strings.HasPrefix(strings.ToLower(handle), placeholderPrefix)
}

// handleTaken reports whether a handle is reserved or held in the tenant, for
// the pickers that try the next one rather than refuse.
func handleTaken(ctx context.Context, tx store.Tx, handle string) (bool, error) {
	if handleReserved(handle) {
		return true, nil
	}
	switch _, err := tx.GetActorByHandle(ctx, handle); {
	case err == nil:
		return true, nil
	case !core.IsKind(err, core.KindNotFound):
		return false, err
	}
	return false, nil
}

// ownsRoomForAnAgent refuses a person without token:admin who already owns
// maxOwnedAgents agents.
func ownsRoomForAnAgent(ctx context.Context, tx store.Tx, caller *core.Actor, owner string) error {
	if owner == "" || caller.HasScope(core.ScopeTokenAdmin) {
		return nil
	}
	n, err := tx.CountOwnedAgents(ctx, owner)
	if err != nil {
		return err
	}
	if n >= maxOwnedAgents {
		return core.Conflict("you own %d agents, the most a person without token:admin may; "+
			"remove one or ask an admin to create it", n)
	}
	return nil
}

// agentOwnerFor is who owns an agent the caller creates: the caller when it
// is a person who is a member of the tenant, and nobody otherwise, as for the
// shell holding the database or a global admin visiting.
func agentOwnerFor(ctx context.Context, tx store.Tx, caller *core.Actor) (string, error) {
	if core.DirectStoreFrom(ctx) {
		return "", nil
	}
	a, err := tx.GetActor(ctx, caller.ID)
	if core.IsKind(err, core.KindNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	if a.UserID == "" {
		return "", nil
	}
	role, err := memberRole(ctx, tx, a.ID)
	if err != nil || role == "" {
		return "", err
	}
	return a.ID, nil
}

// SetAgentOwner gives an agent to another person or to nobody; see
// core.Service.
func (l *Local) SetAgentOwner(ctx context.Context, ref string, in core.SetAgentOwnerInput) (*core.Actor, error) {
	actor, err := l.authorize(ctx, authz.ActionTokenAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out *core.Actor
	err = l.write(ctx, actor, func(m *mutation) error {
		agent, err := lookupActor(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if agent.Kind != core.ActorAgent || agent.Handle == core.SCIMAgentHandle {
			return core.Invalid("%s is not an agent anybody can own", agent.Handle)
		}
		owner, err := ownerToBe(ctx, m.tx, in.Owner)
		if err != nil {
			return err
		}
		before := actorNaming(agent)
		before.OwnerID = agent.OwnerID
		if err := m.tx.SetActorOwner(ctx, agent.ID, owner); err != nil {
			return err
		}
		agent.OwnerID = owner
		out = actorNaming(agent)
		return m.Record(auditAgentOwner, eventAgentOwnerChanged, subjectActor, agent.ID, "", before, out,
			map[string]any{"handle": agent.Handle, "owner_id": owner, "previous_owner_id": before.OwnerID})
	})
	if err != nil {
		return nil, err
	}
	l.access.forget()
	return out, nil
}

// ownerToBe resolves the person an agent is given to: a person of this tenant
// who is a member and not disabled. Empty is nobody.
func ownerToBe(ctx context.Context, tx store.Tx, ref string) (string, error) {
	if strings.TrimSpace(ref) == "" {
		return "", nil
	}
	person, err := lookupActor(ctx, tx, ref)
	if err != nil {
		return "", err
	}
	refused := core.Invalid("%s cannot own an agent: an owner is a person who is a member of this tenant", person.Handle).
		WithDetail(core.DetailField, "owner")
	if person.Kind != core.ActorUser || person.UserID == "" {
		return "", refused
	}
	role, err := memberRole(ctx, tx, person.ID)
	if err != nil {
		return "", err
	}
	withdrawn, err := StandingWithdrawn(ctx, tx, person.ID)
	if err != nil {
		return "", err
	}
	if role == "" || withdrawn {
		return "", refused
	}
	return person.ID, nil
}
