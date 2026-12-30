// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// MemberRoleSource returns what set a member's role and the role it held
// before a mapping took it over.
func (t *tx) MemberRoleSource(ctx context.Context, actorID string) (string, core.Role, error) {
	b := t.builder("tenant_members").Select("tenant_members.role_source", "tenant_members.role_base").
		Where("tenant_members.actor_id = ?", actorID).Limit(1)
	q, args := b.SelectQuery()
	var source, base string
	if err := t.ex.QueryRowContext(ctx, q, args...).Scan(&source, &base); err != nil {
		err = mapErr(err, "reading the role source of member %q", actorID)
		if core.IsKind(err, core.KindNotFound) {
			return "", "", core.NotFound("actor %q is not a member of this tenant", actorID)
		}
		return "", "", err
	}
	return source, core.Role(base), nil
}

// SetMemberRoleSource records what set a member's role.
func (t *tx) SetMemberRoleSource(ctx context.Context, actorID, source string, base core.Role) error {
	if source == "" {
		base = ""
	}
	b := t.builder("tenant_members").Where("tenant_members.actor_id = ?", actorID).
		Set("role_source", source).Set("role_base", string(base))
	n, err := t.execUpdate(ctx, b, "recording the role source of member %q", actorID)
	if err == nil && n == 0 {
		return core.NotFound("actor %q is not a member of this tenant", actorID)
	}
	return err
}

// SourcedMembers lists the members whose role or ceiling source names source.
func (t *tx) SourcedMembers(ctx context.Context, source string) ([]store.SourcedMember, error) {
	b := t.builder("tenant_members").
		Select("tenant_members.actor_id", "tenant_members.role", "tenant_members.role_source",
			"tenant_members.role_base", "tenant_members.ceiling_source").
		Where("(tenant_members.role_source = ? OR tenant_members.ceiling_source = ?)", source, source).
		OrderBy("tenant_members.actor_id", core.Ascending)
	rows, err := t.query(ctx, b, "listing members written by %q", source)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []store.SourcedMember
	for rows.Next() {
		var m store.SourcedMember
		var role, base string
		if err := rows.Scan(&m.ActorID, &role, &m.RoleSource, &base, &m.CeilingSource); err != nil {
			return nil, mapErr(err, "scanning a sourced member")
		}
		m.Role, m.RoleBase = core.Role(role), core.Role(base)
		out = append(out, m)
	}
	return out, mapRowsErr(rows, "listing sourced members")
}

// ActorGrantsFrom returns the direct grants to an actor that source wrote.
func (t *tx) ActorGrantsFrom(ctx context.Context, actorID, source string) ([]core.ProjectGrant, error) {
	b := t.builder("project_grants").Select(projectGrantColumns...).
		Where("project_grants.subject_kind = ?", store.GrantActor).
		Where("project_grants.subject_key = ?", actorID).
		Where("project_grants.source = ?", source).
		OrderBy("project_grants.project_id", core.Ascending)
	rows, err := t.query(ctx, b, "listing grants to %q from %q", actorID, source)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var out []core.ProjectGrant
	for rows.Next() {
		g, err := scanProjectGrant(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, mapRowsErr(rows, "listing sourced grants")
}

// DeleteGrantsFrom removes every grant source wrote, counting them.
func (t *tx) DeleteGrantsFrom(ctx context.Context, source string) (int, error) {
	if source == "" {
		return 0, core.Invalid("refusing to delete the grants put by hand")
	}
	n, err := t.execDelete(ctx, t.builder("project_grants").Where("project_grants.source = ?", source),
		"removing grants written by %q", source)
	return int(n), err
}

// instanceGroupFilter leaves out the groups an instance provider recorded
// when the caller asked for that.
func (t *tx) instanceGroupFilter(ctx context.Context, b *sqlb.Builder) *sqlb.Builder {
	if !store.InstanceGroupsSkipped(ctx) {
		return b
	}
	return b.Where("actor_sso_groups.provider_id NOT IN (SELECT sp.id FROM sso_providers sp "+
		"WHERE sp.tenant_id = ? AND sp.instance_provider_id <> '')", t.scope.TenantID)
}
