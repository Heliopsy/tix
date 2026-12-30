// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"time"

	"github.com/heliopsy/tix/internal/core"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// ActorVisibility returns an actor's own visibility mode, grant when unset.
func (t *tx) ActorVisibility(ctx context.Context, actorID string) (core.VisibilityMode, error) {
	v, err := t.textOf(ctx, t.builder("actors").Select("actors.visibility").
		Where("actors.id = ?", actorID), "actor %q", actorID)
	if core.IsKind(err, core.KindNotFound) {
		return core.VisibilityGrant, nil
	}
	return core.VisibilityMode(v).Or(), err
}

// SetActorVisibility sets an actor's own visibility mode.
func (t *tx) SetActorVisibility(ctx context.Context, actorID string, mode core.VisibilityMode) error {
	b := t.builder("actors").Where("actors.id = ?", actorID).Set("visibility", storedMode(mode))
	n, err := t.execUpdate(ctx, b, "setting the visibility of actor %q", actorID)
	if err == nil && n == 0 {
		return core.NotFound("actor %q", actorID)
	}
	return err
}

// TokenVisibility returns a token's visibility mode, grant when unset.
func (t *tx) TokenVisibility(ctx context.Context, tokenID string) (core.VisibilityMode, error) {
	v, err := t.textOf(ctx, t.builder("api_tokens").Select("api_tokens.visibility").
		Where("api_tokens.id = ?", tokenID), "token %q", tokenID)
	if core.IsKind(err, core.KindNotFound) {
		return core.VisibilityGrant, nil
	}
	return core.VisibilityMode(v).Or(), err
}

// SetTokenVisibility sets a token's visibility mode.
func (t *tx) SetTokenVisibility(ctx context.Context, tokenID string, mode core.VisibilityMode) error {
	b := t.builder("api_tokens").Where("api_tokens.id = ?", tokenID).Set("visibility", storedMode(mode))
	n, err := t.execUpdate(ctx, b, "setting the visibility of token %q", tokenID)
	if err == nil && n == 0 {
		return core.NotFound("token %q", tokenID)
	}
	return err
}

// storedMode is how a mode is stored: empty for grant.
func storedMode(mode core.VisibilityMode) string {
	if mode.Or() == core.VisibilityGrant {
		return ""
	}
	return string(mode)
}

// TaskFacts reads what a sight decides each task by, at the store's now.
// The holder and the claimable flag are read through the same conditions
// the sight predicate uses, so a single task and a listing never disagree.
func (t *tx) TaskFacts(ctx context.Context, taskIDs []string) (map[string]core.SightFacts, error) {
	out := make(map[string]core.SightFacts, len(taskIDs))
	if len(taskIDs) == 0 {
		return out, nil
	}
	now := t.now()
	base := t.builder("tasks").
		Select("tasks.id", "COALESCE(tasks.assignee_actor_id, '')", "COALESCE(tasks.creator_actor_id, '')")
	base.WhereIn("tasks.id", taskIDs)
	rows, err := t.query(ctx, base, "reading task facts")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var f core.SightFacts
		if err := rows.Scan(&id, &f.AssigneeID, &f.CreatorID); err != nil {
			return nil, mapErr(err, "reading task facts")
		}
		out[id] = f
	}
	if err := mapRowsErr(rows, "reading task facts"); err != nil {
		return nil, err
	}
	held := t.builder("tasks").Select("tasks.id", "tasks.claimed_by_actor_id").
		Where("tasks.claimed_by_actor_id IS NOT NULL AND tasks.lease_expires_at > ?", now)
	held.WhereIn("tasks.id", taskIDs)
	if err := t.eachPair(ctx, held, "reading task holders", func(id, holder string) {
		f := out[id]
		f.HolderID = holder
		out[id] = f
	}); err != nil {
		return nil, err
	}
	cond, args := sqlb.ClaimableCondition("tasks", now)
	open := t.builder("tasks").Select("tasks.id", "tasks.id").Where(cond, args...)
	open.WhereIn("tasks.id", taskIDs)
	return out, t.eachPair(ctx, open, "reading claimable tasks", func(id, _ string) {
		f := out[id]
		f.Claimable = true
		out[id] = f
	})
}

// MemberCeilingSource returns a member's own ceiling and what wrote it.
func (t *tx) MemberCeilingSource(ctx context.Context, actorID string) (core.AccessLevel, string, error) {
	level, err := t.MemberCeiling(ctx, actorID)
	if err != nil || level == "" {
		return level, "", err
	}
	source, err := t.textOf(ctx, t.builder("tenant_members").Select("tenant_members.ceiling_source").
		Where("tenant_members.actor_id = ?", actorID), "member %q", actorID)
	return level, source, err
}

// SetMappedCeiling sets or clears a member's ceiling for a mapping.
func (t *tx) SetMappedCeiling(ctx context.Context, actorID string, level core.AccessLevel, source string) error {
	if level == "" {
		source = ""
	}
	b := t.builder("tenant_members").Where("tenant_members.actor_id = ?", actorID).
		Set("ceiling", sqlb.CeilingRank(level)).Set("ceiling_source", source)
	n, err := t.execUpdate(ctx, b, "setting the mapped ceiling of member %q", actorID)
	if err == nil && n == 0 {
		return core.NotFound("actor %q is not a member of this tenant", actorID)
	}
	return err
}

// textOf reads one text column of one row, not found when there is none.
func (t *tx) textOf(ctx context.Context, b *sqlb.Builder, what string, whatArgs ...any) (string, error) {
	q, args := b.Limit(1).SelectQuery()
	var s string
	if err := t.ex.QueryRowContext(ctx, q, args...).Scan(&s); err != nil {
		if core.IsKind(mapErr(err, "reading"), core.KindNotFound) {
			return "", core.NotFound(what, whatArgs...)
		}
		return "", mapErr(err, "reading "+what, whatArgs...)
	}
	return s, nil
}

// sightTime renders a sight's instant the way task times are stored.
func sightTime(t time.Time) any { return sqlb.TimeText(t) }
