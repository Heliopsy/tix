// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

var projectGrantColumns = []string{
	"project_grants.project_id", "project_grants.subject_kind", "project_grants.subject_key",
	"project_grants.group_name", "project_grants.role", "project_grants.created_by", "project_grants.updated_at",
	"project_grants.ceiling", "project_grants.source",
}

func scanProjectGrant(s scanner) (core.ProjectGrant, error) {
	var (
		g       core.ProjectGrant
		kind    string
		key     string
		ceiling int
		updated sql.NullString
	)
	if err := s.Scan(&g.ProjectID, &kind, &key, &g.Group, &g.Role, &g.CreatedBy, &updated, &ceiling, &g.Source); err != nil {
		return core.ProjectGrant{}, mapErr(err, "scanning project grant")
	}
	if kind == store.GrantActor {
		g.ActorID, g.Group = key, ""
	}
	g.Ceiling = sqlb.CeilingOf(ceiling)
	var err error
	if g.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return core.ProjectGrant{}, err
	}
	return g, nil
}

// ListProjectGrants returns a project's grants, actors before groups.
func (t *tx) ListProjectGrants(ctx context.Context, projectID string) ([]core.ProjectGrant, error) {
	b := t.builder("project_grants").Select(projectGrantColumns...).
		Where("project_grants.project_id = ?", projectID).
		OrderBy("project_grants.subject_kind", core.Ascending).
		OrderBy("project_grants.subject_key", core.Ascending)
	rows, err := t.query(ctx, b, "listing grants on project %q", projectID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	out := []core.ProjectGrant{}
	for rows.Next() {
		g, err := scanProjectGrant(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, mapRowsErr(rows, "listing project grants")
}

// GetProjectGrant returns the grant to one subject on a project.
func (t *tx) GetProjectGrant(ctx context.Context, projectID string, subject store.GrantSubject) (*core.ProjectGrant, error) {
	b := t.grantRow(projectID, subject).Select(projectGrantColumns...).Limit(1)
	q, args := b.SelectQuery()
	g, err := scanProjectGrant(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("grant to %s %q", subject.Kind, subject.Key)
		}
		return nil, err
	}
	return &g, nil
}

// PutProjectGrant creates or replaces the grant to its subject. It reads
// before it writes rather than swallowing a conflict, because on PostgreSQL
// a failed insert aborts the transaction the audit entry is in.
func (t *tx) PutProjectGrant(ctx context.Context, g *core.ProjectGrant) error {
	subject := grantSubjectOf(g)
	g.UpdatedAt = t.store.clock.Now()
	n, err := t.count(ctx, t.grantRow(g.ProjectID, subject), "reading grant on project %q", g.ProjectID)
	if err != nil {
		return err
	}
	if n > 0 {
		b := t.grantRow(g.ProjectID, subject).
			Set("role", string(g.Role)).
			Set("ceiling", sqlb.CeilingRank(g.Ceiling)).
			Set("group_name", g.Group).
			Set("created_by", g.CreatedBy).
			Set("source", g.Source).
			Set("updated_at", sqlb.TimeText(g.UpdatedAt))
		_, err := t.execUpdate(ctx, b, "updating grant on project %q", g.ProjectID)
		return err
	}
	ins := t.insert("project_grants").
		Set("project_id", g.ProjectID).
		Set("subject_kind", subject.Kind).
		Set("subject_key", subject.Key).
		Set("actor_id", sqlb.NullText(g.ActorID)).
		Set("group_name", g.Group).
		Set("role", string(g.Role)).
		Set("ceiling", sqlb.CeilingRank(g.Ceiling)).
		Set("created_by", g.CreatedBy).
		Set("source", g.Source).
		Set("updated_at", sqlb.TimeText(g.UpdatedAt))
	_, err = t.execInsert(ctx, ins, "granting on project %q", g.ProjectID)
	return err
}

// DeleteProjectGrant removes the grant to one subject on a project.
func (t *tx) DeleteProjectGrant(ctx context.Context, projectID string, subject store.GrantSubject) (bool, error) {
	n, err := t.execDelete(ctx, t.grantRow(projectID, subject), "removing grant on project %q", projectID)
	return n > 0, err
}

// ProjectStanding returns the restricted projects and the actor's grants.
func (t *tx) ProjectStanding(ctx context.Context, actorID string) (*store.ProjectStanding, error) {
	out := &store.ProjectStanding{Direct: map[string]core.ProjectRole{}, Groups: map[string]core.ProjectRole{},
		DirectCeilings: map[string]core.AccessLevel{}, GroupCeilings: map[string]core.AccessLevel{},
		GroupInherits: map[string]bool{}}
	restricted := t.builder("projects").Select("projects.id", "projects.key").Where("projects.restricted = 1")
	if err := t.eachPair(ctx, restricted, "reading restricted projects", func(id, _ string) {
		out.Restricted = append(out.Restricted, id)
	}); err != nil {
		return nil, err
	}
	grants := t.builder("project_grants").
		Select("project_grants.project_id", "project_grants.subject_kind", "project_grants.subject_key", "project_grants.role",
			"project_grants.ceiling").
		Where("((project_grants.subject_kind = ? AND project_grants.subject_key = ?) OR project_grants.subject_kind = ?)",
			store.GrantActor, actorID, store.GrantGroup)
	rows, err := t.query(ctx, grants, "reading grants of actor %q", actorID)
	if err != nil {
		return nil, err
	}
	type groupGrant struct {
		project, key string
		role         core.ProjectRole
		ceiling      core.AccessLevel
	}
	var byGroup []groupGrant
	for rows.Next() {
		var project, kind, key, role string
		var ceiling int
		if err := rows.Scan(&project, &kind, &key, &role, &ceiling); err != nil {
			_ = rows.Close()
			return nil, mapErr(err, "scanning grant")
		}
		if kind == store.GrantActor {
			out.Direct[project] = core.ProjectRole(role)
			if c := sqlb.CeilingOf(ceiling); c != "" {
				out.DirectCeilings[project] = c
			}
			continue
		}
		byGroup = append(byGroup, groupGrant{project: project, key: key, role: core.ProjectRole(role),
			ceiling: sqlb.CeilingOf(ceiling)})
	}
	if err := mapRowsErr(rows, "reading grants"); err != nil {
		_ = rows.Close()
		return nil, err
	}
	_ = rows.Close()
	if len(byGroup) == 0 {
		return out, nil
	}
	groups, err := t.actorGroupKeys(ctx, actorID)
	if err != nil {
		return nil, err
	}
	for _, g := range byGroup {
		if !groups[g.key] {
			continue
		}
		if have, ok := out.Groups[g.project]; !ok || g.role.Rank() > have.Rank() {
			out.Groups[g.project] = g.role
		}
		switch have, ok := out.GroupCeilings[g.project]; {
		case g.ceiling == "":
			out.GroupInherits[g.project] = true
		case !ok || g.ceiling.Rank() > have.Rank():
			out.GroupCeilings[g.project] = g.ceiling
		}
	}
	return out, nil
}

// actorGroupKeys are the lowercased names of the SCIM groups the actor is a
// member of and of the groups a provider named for it at sign-in.
func (t *tx) actorGroupKeys(ctx context.Context, actorID string) (map[string]bool, error) {
	out := map[string]bool{}
	scim := t.builder("scim_group_members").
		Select("scim_groups.name_key", "scim_group_members.actor_id").
		Join("JOIN scim_groups ON scim_groups.id = scim_group_members.group_id"+
			" AND scim_groups.tenant_id = scim_group_members.tenant_id").
		Where("scim_group_members.actor_id = ?", actorID)
	if err := t.eachPair(ctx, scim, "reading scim groups", func(key, _ string) { out[key] = true }); err != nil {
		return nil, err
	}
	sso := t.instanceGroupFilter(ctx, t.builder("actor_sso_groups").
		Select("actor_sso_groups.name_key", "actor_sso_groups.actor_id").
		Where("actor_sso_groups.actor_id = ?", actorID))
	if err := t.eachPair(ctx, sso, "reading sign-in groups", func(key, _ string) { out[key] = true }); err != nil {
		return nil, err
	}
	return out, nil
}

// GroupOrigins lists the groups the actor is in and where each came from.
func (t *tx) GroupOrigins(ctx context.Context, actorID string) ([]store.GroupOrigin, error) {
	var out []store.GroupOrigin
	scim := t.builder("scim_group_members").
		Select("scim_groups.name_key", "scim_group_members.actor_id").
		Join("JOIN scim_groups ON scim_groups.id = scim_group_members.group_id"+
			" AND scim_groups.tenant_id = scim_group_members.tenant_id").
		Where("scim_group_members.actor_id = ?", actorID).
		OrderBy("scim_groups.name_key", core.Ascending)
	if err := t.eachPair(ctx, scim, "reading scim groups", func(key, _ string) {
		out = append(out, store.GroupOrigin{Key: key, Source: "scim"})
	}); err != nil {
		return nil, err
	}
	sso := t.instanceGroupFilter(ctx, t.builder("actor_sso_groups").
		Select("actor_sso_groups.name_key", "actor_sso_groups.provider_id").
		Where("actor_sso_groups.actor_id = ?", actorID)).
		OrderBy("actor_sso_groups.name_key", core.Ascending).OrderBy("actor_sso_groups.provider_id", core.Ascending)
	if err := t.eachPair(ctx, sso, "reading sign-in groups", func(key, provider string) {
		out = append(out, store.GroupOrigin{Key: key, Source: "sso:" + provider})
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// SetSSOGroups replaces the groups a provider named for an actor.
func (t *tx) SetSSOGroups(ctx context.Context, actorID, providerID string, keys []string) error {
	del := t.builder("actor_sso_groups").
		Where("actor_sso_groups.actor_id = ?", actorID).
		Where("actor_sso_groups.provider_id = ?", providerID)
	if _, err := t.execDelete(ctx, del, "clearing sign-in groups of %q", actorID); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, key := range keys {
		if key == "" || seen[key] {
			continue
		}
		seen[key] = true
		ins := t.insert("actor_sso_groups").
			Set("actor_id", actorID).
			Set("provider_id", providerID).
			Set("name_key", key)
		if _, err := t.execInsert(ctx, ins, "recording sign-in group of %q", actorID); err != nil {
			return err
		}
	}
	return nil
}

func (t *tx) grantRow(projectID string, subject store.GrantSubject) *sqlb.Builder {
	return t.builder("project_grants").
		Where("project_grants.project_id = ?", projectID).
		Where("project_grants.subject_kind = ?", subject.Kind).
		Where("project_grants.subject_key = ?", subject.Key)
}

// grantSubjectOf is the subject a grant is stored under.
func grantSubjectOf(g *core.ProjectGrant) store.GrantSubject {
	if g.ActorID != "" {
		return store.GrantSubject{Kind: store.GrantActor, Key: g.ActorID}
	}
	return store.GrantSubject{Kind: store.GrantGroup, Key: core.GroupKey(g.Group)}
}
