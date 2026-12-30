// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// Audit actions of the level surfaces.
const (
	auditTaskLevel     = "task.level"
	auditMemberCeiling = "member.ceiling"
)

// levelsOnFor refuses setting a level or a ceiling while the caller's tenant
// has task access levels off, naming the field the value came in.
func levelsOnFor(actor *core.Actor, field string) error {
	if actor != nil && actor.LevelsOn {
		return nil
	}
	return core.Invalid("task access levels are off for this tenant; turn on the %s feature flag first",
		core.FeatureTaskAccessLevels).WithDetail(core.DetailField, field)
}

// withinOwnCeiling refuses a level above what the caller reads in the
// project, so nobody hands out or creates more sight than they hold. An
// empty level, which clears a ceiling, is always within it.
func withinOwnCeiling(actor *core.Actor, projectID string, level core.AccessLevel) error {
	if level == "" || level.Rank() <= actor.Levels.For(projectID).Rank() {
		return nil
	}
	return core.Forbidden("%s is above your own ceiling of %s in this project",
		level, actor.Levels.For(projectID)).WithDetail(core.DetailField, "level")
}

// withinTenantCeiling refuses a ceiling above the caller's own default one,
// for a ceiling that applies across the tenant.
func withinTenantCeiling(actor *core.Actor, level core.AccessLevel, field string) error {
	if level == "" || actor.Levels == nil || level.Rank() <= actor.Levels.Default.Rank() {
		return nil
	}
	return core.Forbidden("%s is above your own ceiling of %s", level, actor.Levels.Default).
		WithDetail(core.DetailField, field)
}

// actsForAnAgent reports whether the caller is an agent. A token's actor
// reads as an agent whoever it was minted for, so the stored actor decides.
func actsForAnAgent(ctx context.Context, tx store.Tx, actor *core.Actor) (bool, error) {
	if actor == nil || actor.Kind != core.ActorAgent {
		return false, nil
	}
	stored, err := tx.GetActor(ctx, actor.ID)
	if err != nil {
		return false, err
	}
	return stored.Kind == core.ActorAgent, nil
}

// blankLevels leaves the levels out of tasks for a caller whose tenant has
// levels off.
func blankLevels(actor *core.Actor, tasks ...*core.Task) {
	if actor != nil && actor.LevelsOn {
		return
	}
	for _, t := range tasks {
		if t != nil {
			t.Level = ""
		}
	}
}

// blankProjectLevels leaves the default level out of projects for a caller
// whose tenant has levels off.
func blankProjectLevels(actor *core.Actor, projects ...*core.Project) {
	if actor != nil && actor.LevelsOn {
		return
	}
	for _, p := range projects {
		if p != nil {
			p.DefaultLevel = ""
		}
	}
}

// blankProjectSlice is blankProjectLevels over a slice.
func blankProjectSlice(actor *core.Actor, projects []core.Project) {
	for i := range projects {
		blankProjectLevels(actor, &projects[i])
	}
}

// blankTokenCeilings leaves token ceilings out while levels are off.
func blankTokenCeilings(actor *core.Actor, tokens []core.APIToken) {
	if actor != nil && actor.LevelsOn {
		return
	}
	for i := range tokens {
		tokens[i].Ceiling = ""
	}
}

// levelless is a snapshot for an audit entry with the levels left out, when
// the writer's tenant has them off, so the log does not carry them either.
func levelless(actor *core.Actor, v any) any {
	if actor != nil && actor.LevelsOn {
		return v
	}
	switch t := v.(type) {
	case core.Task:
		t.Level = ""
		return t
	case *core.Task:
		if t != nil {
			c := *t
			c.Level = ""
			return &c
		}
	case core.Project:
		t.DefaultLevel = ""
		return t
	case *core.Project:
		if t != nil {
			c := *t
			c.DefaultLevel = ""
			return &c
		}
	}
	return v
}

// SetTaskLevel changes a task's access level; see core.Service.
func (l *Local) SetTaskLevel(ctx context.Context, ref core.TaskRef, in core.TaskLevelInput) (*core.Task, error) {
	t, err := l.setTaskLevel(ctx, ref, in)
	return l.linked(ctx, t, err)
}

// setTaskLevel changes a task's level, and with it the level every audit
// entry and event about the task keeps. The caller needs task.level in the
// task's project, may not set a level above their own ceiling there, and an
// agent may lower a level but never raise one.
func (l *Local) setTaskLevel(ctx context.Context, ref core.TaskRef, in core.TaskLevelInput) (*core.Task, error) {
	actor, err := l.authorize(ctx, authz.ActionTaskLevel, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := levelsOnFor(actor, "level"); err != nil {
		return nil, err
	}
	var out *core.Task
	err = l.write(ctx, actor, func(m *mutation) error {
		task, err := liveTask(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if err := l.authorizeTask(ctx, authz.ActionTaskLevel, task); err != nil {
			return err
		}
		if err := withinOwnCeiling(actor, task.ProjectID, in.Level); err != nil {
			return err
		}
		agent, err := actsForAnAgent(ctx, m.tx, actor)
		if err != nil {
			return err
		}
		if agent && in.Level.Rank() > task.Level.Rank() {
			return core.Forbidden("an agent may lower a task's level but never raise it").
				WithDetail(core.DetailField, "level")
		}
		if in.Level == task.Level {
			out = task
			return nil
		}
		if err := m.tx.SetTaskLevel(ctx, task.ID, in.Level); err != nil {
			return err
		}
		after, err := m.tx.GetTask(ctx, core.TaskRef{ID: task.ID})
		if err != nil {
			return err
		}
		out = after
		return m.Record(auditTaskLevel, core.EventTaskUpdated, "task", task.ID, task.ProjectID,
			map[string]any{"ref": task.Ref, "level": string(task.Level)},
			map[string]any{"ref": task.Ref, "level": string(after.Level)},
			map[string]any{"ref": task.Ref, "level": string(after.Level), "was": string(task.Level)})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// levelForNewTask is the level a task created now gets. A level the creator
// names is refused while levels are off and above their ceiling in the
// project; without one the project's default applies.
func levelForNewTask(ctx context.Context, tx store.Tx, actor *core.Actor, projectID string, asked core.AccessLevel) (core.AccessLevel, error) {
	if asked == "" {
		return levelOfNewTask(ctx, tx, actor, projectID)
	}
	if err := levelsOnFor(actor, "level"); err != nil {
		return "", err
	}
	if err := withinOwnCeiling(actor, projectID, asked); err != nil {
		return "", err
	}
	return asked, nil
}

// SetMemberCeiling sets or clears a member's own ceiling; see core.Service.
func (l *Local) SetMemberCeiling(ctx context.Context, ref string, in core.MemberCeilingInput) (*core.Membership, error) {
	actor, err := l.authorize(ctx, authz.ActionTenantAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if err := levelsOnFor(actor, "ceiling"); err != nil {
		return nil, err
	}
	if err := withinTenantCeiling(actor, in.Ceiling, "ceiling"); err != nil {
		return nil, err
	}
	var out *core.Membership
	err = l.write(ctx, actor, func(m *mutation) error {
		subject, err := lookupActor(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		mem, err := m.tx.GetMember(ctx, subject.ID)
		if err != nil {
			return err
		}
		if mem.Ceiling == in.Ceiling {
			out = mem
			return nil
		}
		before := *mem
		if err := m.tx.SetMemberCeiling(ctx, subject.ID, in.Ceiling); err != nil {
			return err
		}
		mem.Ceiling = in.Ceiling
		out = mem
		return m.Record(auditMemberCeiling, eventUserUpdated, "user", subject.ID, "",
			map[string]any{"ceiling": string(before.Ceiling)}, map[string]any{"ceiling": string(in.Ceiling)},
			map[string]any{"ceiling": string(in.Ceiling), "was": string(before.Ceiling)})
	})
	if err != nil {
		return nil, err
	}
	l.access.forget()
	return out, nil
}

// roleCeilingsOf are the tenant's viewer and member ceilings, its own or the
// defaults.
func roleCeilingsOf(ctx context.Context, tx store.Tx) (map[core.Role]core.AccessLevel, error) {
	set, err := tx.RoleCeilings(ctx)
	if err != nil {
		return nil, err
	}
	return map[core.Role]core.AccessLevel{
		core.RoleViewer: roleCeiling(set, core.RoleViewer),
		core.RoleMember: roleCeiling(set, core.RoleMember),
	}, nil
}

// scimCeilingSource is what a member ceiling SCIM group mappings wrote records
// as its source.
const scimCeilingSource = "scim"

// ssoCeilingSource is what a member ceiling a provider's ceiling mapping wrote
// records as its source.
func ssoCeilingSource(p core.SSOProvider) string { return "sso:" + p.ID }

// followMapping makes a member's own ceiling what a mapping now gives them.
// A ceiling a tenant admin set by hand stays as set. Otherwise want replaces
// it, and when want is empty a ceiling this same mapping wrote is cleared, so
// leaving the last mapped group drops what the group gave; one another
// mapping wrote is left to that mapping.
func followMapping(ctx context.Context, tx store.Tx, actorID string, want core.AccessLevel, source string) error {
	have, from, err := tx.MemberCeilingSource(ctx, actorID)
	switch {
	case err != nil:
		return err
	case have != "" && from == "":
		return nil
	case want == "" && (have == "" || from != source):
		return nil
	case want == have && from == source:
		return nil
	}
	return tx.SetMappedCeiling(ctx, actorID, want, source)
}

// mappedCeiling is the highest ceiling a set of mappings gives, or "".
func mappedCeiling(levels []core.AccessLevel) core.AccessLevel {
	best := core.AccessLevel("")
	for _, l := range levels {
		if l != "" && (best == "" || l.Rank() > best.Rank()) {
			best = l
		}
	}
	return best
}
