// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"slices"
	"strings"
	"time"
)

// VisibilityMode narrows which tasks an agent or a token sees, inside what
// its grants and ceilings already allow.
type VisibilityMode string

// Visibility modes, widest first.
const (
	// VisibilityGrant sees whatever grants and ceilings allow, as before.
	VisibilityGrant VisibilityMode = "grant"
	// VisibilityClaimable sees the tasks open to a claim right now, the tasks
	// it holds a claim on, and the tasks it created.
	VisibilityClaimable VisibilityMode = "claimable"
	// VisibilityAssigned sees the tasks assigned to it, the tasks it holds a
	// claim on, and the tasks it created.
	VisibilityAssigned VisibilityMode = "assigned"
)

// VisibilityModes lists every mode, widest first.
var VisibilityModes = []VisibilityMode{VisibilityGrant, VisibilityClaimable, VisibilityAssigned}

// Valid reports whether m names a mode. The empty mode is grant.
func (m VisibilityMode) Valid() bool { return m == "" || slices.Contains(VisibilityModes, m) }

// Or is the mode, with the empty one read as grant.
func (m VisibilityMode) Or() VisibilityMode {
	if m == "" {
		return VisibilityGrant
	}
	return m
}

// ParseVisibilityMode reads a mode name, ignoring case and surrounding space.
// The empty string is grant.
func ParseVisibilityMode(s string) (VisibilityMode, error) {
	m := VisibilityMode(strings.ToLower(strings.TrimSpace(s)))
	if m == "" {
		return VisibilityGrant, nil
	}
	if !m.Valid() {
		return "", Invalid("visibility %q is not one of grant, claimable, assigned", s).
			WithDetail(DetailField, "visibility")
	}
	return m, nil
}

// validVisibility refuses a mode that names none. Empty is grant.
func validVisibility(m VisibilityMode) error {
	if m.Valid() {
		return nil
	}
	return Invalid("visibility %q is not one of grant, claimable, assigned", m).WithDetail(DetailField, "visibility")
}

// Sight is what the visibility modes applying to one actor leave it. Every
// mode that applies narrows it: an agent's mode and its token's are both
// kept, so a token never sees a task its agent's mode hides. A nil sight
// sees whatever grants and ceilings allow.
type Sight struct {
	// TenantID is the actor's tenant, which scopes the predicate's subquery.
	TenantID string
	// ActorID is the actor whose claims, assignments and creations count.
	ActorID string
	// Claimable keeps only tasks open to a claim, beside the held and created.
	Claimable bool
	// Assigned keeps only tasks assigned to the actor, beside the held and
	// created.
	Assigned bool
	// Now is the instant a lease and a snooze are judged at.
	Now time.Time
}

// NewSight is the sight a set of modes leaves an actor, nil when every mode
// is grant.
func NewSight(tenantID, actorID string, modes ...VisibilityMode) *Sight {
	s := &Sight{TenantID: tenantID, ActorID: actorID}
	for _, m := range modes {
		switch m {
		case VisibilityClaimable:
			s.Claimable = true
		case VisibilityAssigned:
			s.Assigned = true
		}
	}
	if !s.Narrowed() {
		return nil
	}
	return s
}

// Narrowed reports whether the sight keeps any task from the actor.
func (s *Sight) Narrowed() bool { return s != nil && (s.Claimable || s.Assigned) }

// At is a copy of the sight judged at now.
func (s *Sight) At(now time.Time) *Sight {
	if !s.Narrowed() {
		return nil
	}
	out := *s
	out.Now = now
	return &out
}

// Mode names the sight as WhoAmI reports it: grant, claimable, assigned, or
// claimable+assigned when both apply.
func (s *Sight) Mode() string {
	switch {
	case !s.Narrowed():
		return string(VisibilityGrant)
	case s.Claimable && s.Assigned:
		return string(VisibilityClaimable) + "+" + string(VisibilityAssigned)
	case s.Claimable:
		return string(VisibilityClaimable)
	default:
		return string(VisibilityAssigned)
	}
}

// SightFacts are what a sight reads of one task at one instant.
type SightFacts struct {
	// AssigneeID is the actor the task is assigned to.
	AssigneeID string
	// CreatorID is the actor who created the task.
	CreatorID string
	// HolderID is the actor holding a live claim on it, empty when none does.
	HolderID string
	// Claimable is whether the task is open to a claim: live, not finished,
	// not held by a live lease, not snoozed, and waiting on no unfinished
	// dependency.
	Claimable bool
}

// FactsOf reads the facts of a task as the store returned it, at now.
func FactsOf(t *Task, now time.Time) SightFacts {
	out := SightFacts{AssigneeID: t.AssigneeActorID, CreatorID: t.CreatorActorID}
	if t.ClaimedAtTime(now) {
		out.HolderID = t.ClaimedByActorID
	}
	out.Claimable = !t.Deleted() && t.CompletedAt == nil && out.HolderID == "" && !t.Blocked &&
		(t.SnoozedUntil == nil || !t.SnoozedUntil.After(now))
	return out
}

// Admits reports whether the sight shows a task with these facts. A task
// the actor holds a claim on, or created, is always shown; otherwise every
// mode that applies must accept it.
func (s *Sight) Admits(f SightFacts) bool {
	if !s.Narrowed() {
		return true
	}
	if f.HolderID == s.ActorID || f.CreatorID == s.ActorID {
		return true
	}
	if s.Claimable && !f.Claimable {
		return false
	}
	if s.Assigned && f.AssigneeID != s.ActorID {
		return false
	}
	return true
}

// AdmitsTask is Admits over a task as the store returned it.
func (s *Sight) AdmitsTask(t *Task) bool {
	if !s.Narrowed() || t == nil {
		return true
	}
	return s.Admits(FactsOf(t, s.Now))
}
