// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"

	"github.com/heliopsy/tix/internal/core"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// SetTaskLevel changes a task's level and the level every audit entry and
// event about it keeps.
func (t *tx) SetTaskLevel(ctx context.Context, taskID string, level core.AccessLevel) error {
	b := t.builder("tasks").Where("tasks.id = ?", taskID).Set("access_level", level.Rank())
	n, err := t.execUpdate(ctx, b, "setting the level of task %q", taskID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("task %q", taskID)
	}
	for _, table := range []string{"audit_entries", "events"} {
		b := t.builder(table).Where(table+".task_id = ?", taskID).Set("access_level", level.Rank())
		if _, err := t.execUpdate(ctx, b, "setting the level of the %s of task %q", table, taskID); err != nil {
			return err
		}
	}
	return nil
}

// ProjectDefaultLevel returns the level a project gives a new task.
func (t *tx) ProjectDefaultLevel(ctx context.Context, projectID string) (core.AccessLevel, error) {
	rank, err := t.intOf(ctx, t.builder("projects").Select("projects.default_level").
		Where("projects.id = ?", projectID), "project %q", projectID)
	return core.LevelAt(rank), err
}

// SetProjectDefaultLevel changes the level a project gives a new task.
func (t *tx) SetProjectDefaultLevel(ctx context.Context, projectID string, level core.AccessLevel) error {
	b := t.builder("projects").Where("projects.id = ?", projectID).Set("default_level", level.Rank())
	n, err := t.execUpdate(ctx, b, "setting the default level of project %q", projectID)
	if err == nil && n == 0 {
		return core.NotFound("project %q", projectID)
	}
	return err
}

// RoleCeilings returns the ceilings the tenant set for its roles.
func (t *tx) RoleCeilings(ctx context.Context) (map[core.Role]core.AccessLevel, error) {
	b := t.builder("tenant_role_ceilings").Select("tenant_role_ceilings.role", "tenant_role_ceilings.ceiling")
	rows, err := t.query(ctx, b, "reading role ceilings")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := map[core.Role]core.AccessLevel{}
	for rows.Next() {
		var role string
		var rank int
		if err := rows.Scan(&role, &rank); err != nil {
			return nil, mapErr(err, "scanning a role ceiling")
		}
		out[core.Role(role)] = core.LevelAt(rank)
	}
	return out, mapRowsErr(rows, "reading role ceilings")
}

// SetRoleCeiling sets or clears the tenant's ceiling for a role.
func (t *tx) SetRoleCeiling(ctx context.Context, role core.Role, level core.AccessLevel, by string) error {
	row := func() *sqlb.Builder {
		return t.builder("tenant_role_ceilings").Where("tenant_role_ceilings.role = ?", string(role))
	}
	if level == "" {
		_, err := t.execDelete(ctx, row(), "clearing the ceiling of role %q", role)
		return err
	}
	now := sqlb.TimeText(t.store.clock.Now())
	n, err := t.count(ctx, row(), "reading the ceiling of role %q", role)
	if err != nil {
		return err
	}
	if n > 0 {
		_, err := t.execUpdate(ctx, row().Set("ceiling", level.Rank()).Set("updated_by", by).Set("updated_at", now),
			"setting the ceiling of role %q", role)
		return err
	}
	ins := t.insert("tenant_role_ceilings").
		Set("role", string(role)).
		Set("ceiling", level.Rank()).
		Set("updated_by", by).
		Set("updated_at", now)
	_, err = t.execInsert(ctx, ins, "setting the ceiling of role %q", role)
	return err
}

// MemberCeiling returns a member's own ceiling, empty when unset.
func (t *tx) MemberCeiling(ctx context.Context, actorID string) (core.AccessLevel, error) {
	rank, err := t.intOf(ctx, t.builder("tenant_members").Select("tenant_members.ceiling").
		Where("tenant_members.actor_id = ?", actorID), "member %q", actorID)
	if core.IsKind(err, core.KindNotFound) {
		return "", nil
	}
	return sqlb.CeilingOf(rank), err
}

// SetMemberCeiling sets or clears a member's own ceiling by hand, which no
// mapping changes afterwards.
func (t *tx) SetMemberCeiling(ctx context.Context, actorID string, level core.AccessLevel) error {
	b := t.builder("tenant_members").Where("tenant_members.actor_id = ?", actorID).
		Set("ceiling", sqlb.CeilingRank(level)).Set("ceiling_source", "")
	n, err := t.execUpdate(ctx, b, "setting the ceiling of member %q", actorID)
	if err == nil && n == 0 {
		return core.NotFound("actor %q is not a member of this tenant", actorID)
	}
	return err
}

// TokenCeiling returns a token's own ceiling, empty when unset.
func (t *tx) TokenCeiling(ctx context.Context, tokenID string) (core.AccessLevel, error) {
	rank, err := t.intOf(ctx, t.builder("api_tokens").Select("api_tokens.ceiling").
		Where("api_tokens.id = ?", tokenID), "token %q", tokenID)
	if core.IsKind(err, core.KindNotFound) {
		return "", nil
	}
	return sqlb.CeilingOf(rank), err
}

// SetTokenCeiling sets or clears a token's own ceiling.
func (t *tx) SetTokenCeiling(ctx context.Context, tokenID string, level core.AccessLevel) error {
	b := t.builder("api_tokens").Where("api_tokens.id = ?", tokenID).Set("ceiling", sqlb.CeilingRank(level))
	n, err := t.execUpdate(ctx, b, "setting the ceiling of token %q", tokenID)
	if err == nil && n == 0 {
		return core.NotFound("token %q", tokenID)
	}
	return err
}

// intOf reads one integer column of one row, not found when there is none.
func (t *tx) intOf(ctx context.Context, b *sqlb.Builder, what string, whatArgs ...any) (int, error) {
	q, args := b.Limit(1).SelectQuery()
	var n int
	if err := t.ex.QueryRowContext(ctx, q, args...).Scan(&n); err != nil {
		if core.IsKind(mapErr(err, "reading"), core.KindNotFound) {
			return 0, core.NotFound(what, whatArgs...)
		}
		return 0, mapErr(err, "reading "+what, whatArgs...)
	}
	return n, nil
}
