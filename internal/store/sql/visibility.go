// SPDX-License-Identifier: AGPL-3.0-or-later

package sql

import (
	"time"

	"github.com/heliopsy/tix/internal/core"
)

// ClaimableCondition is the condition that the task row alias names is open
// to a claim at now: live, not finished, not held by a live lease, not
// snoozed, and waiting on no unfinished dependency. core.FactsOf reads the
// same columns the same way, and the store tests hold the two together.
func ClaimableCondition(alias string, now any) (string, []any) {
	return "(" + alias + ".deleted_at IS NULL AND " + alias + ".completed_at IS NULL" +
		" AND (" + alias + ".claimed_by_actor_id IS NULL OR " + alias + ".lease_expires_at IS NULL OR " +
		alias + ".lease_expires_at <= ?)" +
		" AND (" + alias + ".snoozed_until IS NULL OR " + alias + ".snoozed_until <= ?)" +
		" AND NOT EXISTS (SELECT 1 FROM task_deps sd WHERE sd.tenant_id = " + alias + ".tenant_id" +
		" AND sd.task_id = " + alias + ".id AND EXISTS (SELECT 1 FROM tasks sdep WHERE sdep.tenant_id = sd.tenant_id" +
		" AND sdep.id = sd.depends_on AND sdep.deleted_at IS NULL AND sdep.completed_at IS NULL)))", []any{now, now}
}

// HeldCondition is the condition that actorID holds a live claim on the task
// row alias names at now.
func HeldCondition(alias, actorID string, now any) (string, []any) {
	return "(" + alias + ".claimed_by_actor_id = ? AND " + alias + ".lease_expires_at > ?)", []any{actorID, now}
}

// SightPredicate is the condition keeping rows whose task, named by idCol,
// the sight admits, with its arguments: the tasks the actor holds a claim
// on or created, and those every mode that applies accepts. It is empty for
// a sight that narrows nothing. With optional, a row about no task is kept,
// and decided by its project as before. timeArg renders the sight's instant
// the way the engine compares task times. core.Sight.Admits decides one task
// by the same rule.
func SightPredicate(idCol string, s *core.Sight, timeArg func(time.Time) any, optional bool) (string, []any) {
	if !s.Narrowed() {
		return "", nil
	}
	now := timeArg(s.Now)
	held, args := HeldCondition("st", s.ActorID, now)
	modes := "1 = 1"
	var modeArgs []any
	if s.Claimable {
		cond, a := ClaimableCondition("st", now)
		modes += " AND " + cond
		modeArgs = append(modeArgs, a...)
	}
	if s.Assigned {
		modes += " AND st.assignee_actor_id = ?"
		modeArgs = append(modeArgs, s.ActorID)
	}
	cond := idCol + " IN (SELECT st.id FROM tasks st WHERE st.tenant_id = ? AND (" + held +
		" OR st.creator_actor_id = ? OR (" + modes + ")))"
	all := append([]any{s.TenantID}, args...)
	all = append(all, s.ActorID)
	all = append(all, modeArgs...)
	if optional {
		cond = "(" + idCol + " IS NULL OR " + idCol + " = '' OR " + cond + ")"
	}
	return cond, all
}

// WhereInSight keeps the rows whose task the sight admits, and adds nothing
// for a sight that narrows nothing.
func (b *Builder) WhereInSight(idCol string, s *core.Sight, timeArg func(time.Time) any, optional bool) *Builder {
	if cond, args := SightPredicate(idCol, s, timeArg, optional); cond != "" {
		b.Where(cond, args...)
	}
	return b
}
