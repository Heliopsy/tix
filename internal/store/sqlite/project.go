// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/id"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

var projectColumns = []string{
	"id", "tenant_id", "key", "name", "description", "workflow_id",
	"color", "icon", "icon_name", "icon_image", "lease_default", "lease_max", "archived_at", "created_at", "updated_at",
	"restricted", "default_level",
}

var projectSortColumns = map[string]string{
	"created_at": "created_at",
	"updated_at": "updated_at",
	"key":        "key",
	"name":       "name",
}

func scanProject(s scanner) (core.Project, error) {
	var level int
	var (
		p        core.Project
		archived sql.NullString
		leaseDef string
		leaseMax string
		created  sql.NullString
		updated  sql.NullString
		limited  int64
	)
	if err := s.Scan(&p.ID, &p.TenantID, &p.Key, &p.Name, &p.Description, &p.WorkflowID,
		&p.Color, &p.Icon, &p.IconName, &p.IconImage, &leaseDef, &leaseMax, &archived, &created, &updated, &limited, &level); err != nil {
		return core.Project{}, mapErr(err, "scanning project")
	}
	p.DefaultLevel = core.LevelAt(level)
	p.Restricted = sqlb.Bool(limited)
	var err error
	if p.LeaseDefault, err = sqlb.ScanDuration(leaseDef, "project lease default"); err != nil {
		return core.Project{}, err
	}
	if p.LeaseMax, err = sqlb.ScanDuration(leaseMax, "project lease maximum"); err != nil {
		return core.Project{}, err
	}
	if p.ArchivedAt, err = sqlb.ScanNullTime(archived); err != nil {
		return core.Project{}, err
	}
	if p.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return core.Project{}, err
	}
	if p.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return core.Project{}, err
	}
	return p, nil
}

// CreateProject inserts a project.
func (t *tx) CreateProject(ctx context.Context, p *core.Project) error {
	if p.ID == "" {
		p.ID = id.New()
	}
	p.TenantID = t.scope.TenantID
	if p.CreatedAt.IsZero() {
		p.CreatedAt = t.store.clock.Now()
	}
	p.UpdatedAt = t.store.clock.Now()

	ins := t.insert("projects").
		Set("id", p.ID).
		Set("key", p.Key).
		Set("name", p.Name).
		Set("description", p.Description).
		Set("workflow_id", p.WorkflowID).
		Set("color", string(p.Color)).
		Set("icon", p.Icon).
		Set("icon_name", p.IconName).
		Set("icon_image", p.IconImage).
		Set("lease_default", sqlb.DurationText(p.LeaseDefault)).
		Set("default_level", projectDefaultLevel(p)).
		Set("lease_max", sqlb.DurationText(p.LeaseMax)).
		Set("archived_at", sqlb.NullTimeText(p.ArchivedAt)).
		Set("restricted", sqlb.BoolInt(p.Restricted)).
		Set("created_at", sqlb.TimeText(p.CreatedAt)).
		Set("updated_at", sqlb.TimeText(p.UpdatedAt))
	_, err := t.execInsert(ctx, ins, "creating project %q", p.Key)
	return err
}

// GetProject returns a project by identifier, by key, or by a key it was
// renamed from.
func (t *tx) GetProject(ctx context.Context, ref string) (*core.Project, error) {
	b := t.builder("projects").
		Select(projectColumns...).
		Where("(id = ? OR key = ?)", ref, ref).
		Limit(1)
	q, args := b.SelectQuery()
	p, err := scanProject(t.ex.QueryRowContext(ctx, q, args...))
	if err == nil {
		return &p, nil
	}
	if !core.IsKind(err, core.KindNotFound) {
		return nil, err
	}
	projectID, err := t.ProjectAliasTarget(ctx, ref)
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("project %q", ref)
		}
		return nil, err
	}
	b = t.builder("projects").Select(projectColumns...).Where("id = ?", projectID).Limit(1)
	q, args = b.SelectQuery()
	if p, err = scanProject(t.ex.QueryRowContext(ctx, q, args...)); err != nil {
		return nil, err
	}
	return &p, nil
}

// ListProjects returns projects matching the filter, keyset paginated.
func (t *tx) ListProjects(ctx context.Context, f core.ProjectFilter) ([]core.Project, error) {
	spec, err := resolvePage(f.Page, "created_at", projectSortColumns)
	if err != nil {
		return nil, err
	}
	b := t.builder("projects").Select(projectColumns...)
	if len(f.Keys) > 0 {
		b.WhereIn("key", f.Keys)
	}
	if !f.IncludeArchived {
		b.Where("archived_at IS NULL")
	}
	if len(f.HiddenIDs) > 0 {
		b.WhereNotIn("id", f.HiddenIDs)
	}
	rows, err := t.query(ctx, spec.apply(b, "id"), "listing projects")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []core.Project{}
	for rows.Next() {
		v, err := scanProject(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, mapRowsErr(rows, "listing projects")
}

// UpdateProject writes a project's mutable fields.
func (t *tx) UpdateProject(ctx context.Context, p *core.Project) error {
	p.UpdatedAt = t.store.clock.Now()
	b := t.builder("projects").
		Where("id = ?", p.ID).
		Set("key", p.Key).
		Set("name", p.Name).
		Set("description", p.Description).
		Set("workflow_id", p.WorkflowID).
		Set("color", string(p.Color)).
		Set("icon", p.Icon).
		Set("icon_name", p.IconName).
		Set("icon_image", p.IconImage).
		Set("lease_default", sqlb.DurationText(p.LeaseDefault)).
		Set("default_level", projectDefaultLevel(p)).
		Set("lease_max", sqlb.DurationText(p.LeaseMax)).
		Set("archived_at", sqlb.NullTimeText(p.ArchivedAt)).
		Set("restricted", sqlb.BoolInt(p.Restricted)).
		Set("updated_at", sqlb.TimeText(p.UpdatedAt))
	n, err := t.execUpdate(ctx, b, "updating project %q", p.ID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("project %q", p.ID)
	}
	return nil
}

// DeleteProject removes a project and everything cascading from it.
func (t *tx) DeleteProject(ctx context.Context, projectID string) error {
	b := t.builder("projects").Where("id = ?", projectID)
	n, err := t.execDelete(ctx, b, "deleting project %q", projectID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("project %q", projectID)
	}
	return nil
}

var fieldDefColumns = []string{
	"id", "tenant_id", "project_id", "key", "tag", "type", "required",
	"enum_options", "default_value", "position",
}

func scanFieldDef(s scanner) (core.FieldDef, error) {
	var (
		d        core.FieldDef
		required int64
		options  sql.NullString
		def      sql.NullString
	)
	if err := s.Scan(&d.ID, &d.TenantID, &d.ProjectID, &d.Key, &d.Label, &d.Type,
		&required, &options, &def, &d.Position); err != nil {
		return core.FieldDef{}, mapErr(err, "scanning field definition")
	}
	d.Required = sqlb.Bool(required)
	if err := sqlb.ParseJSON(sqlb.Text(options), &d.EnumOptions); err != nil {
		return core.FieldDef{}, core.Internal("decoding enum options of field %q", d.Key).Wrap(err)
	}
	if def.Valid && def.String != "" {
		if err := sqlb.ParseJSON(def.String, &d.Default); err != nil {
			return core.FieldDef{}, core.Internal("decoding default of field %q", d.Key).Wrap(err)
		}
	}
	return d, nil
}

// PutFieldDef creates or replaces a custom field definition.
func (t *tx) PutFieldDef(ctx context.Context, d *core.FieldDef) error {
	d.TenantID = t.scope.TenantID
	options, err := sqlb.JSONText(d.EnumOptions, "")
	if err != nil {
		return core.Internal("encoding enum options of field %q", d.Key).Wrap(err)
	}
	def, err := sqlb.JSONText(d.Default, "")
	if err != nil {
		return core.Internal("encoding default of field %q", d.Key).Wrap(err)
	}

	upd := t.builder("field_defs").
		Where("project_id = ?", d.ProjectID).
		Where("key = ?", d.Key).
		Set("tag", d.Label).
		Set("type", string(d.Type)).
		Set("required", sqlb.BoolInt(d.Required)).
		Set("enum_options", sqlb.NullText(options)).
		Set("default_value", sqlb.NullText(def)).
		Set("position", d.Position)
	n, err := t.execUpdate(ctx, upd, "updating field %q", d.Key)
	if err != nil {
		return err
	}
	if n > 0 {
		if d.ID == "" {
			existing, err := t.getFieldDef(ctx, d.ProjectID, d.Key)
			if err != nil {
				return err
			}
			d.ID = existing.ID
		}
		return nil
	}

	if d.ID == "" {
		d.ID = id.New()
	}
	ins := t.insert("field_defs").
		Set("id", d.ID).
		Set("project_id", d.ProjectID).
		Set("key", d.Key).
		Set("tag", d.Label).
		Set("type", string(d.Type)).
		Set("required", sqlb.BoolInt(d.Required)).
		Set("enum_options", sqlb.NullText(options)).
		Set("default_value", sqlb.NullText(def)).
		Set("position", d.Position)
	_, err = t.execInsert(ctx, ins, "creating field %q", d.Key)
	return err
}

func (t *tx) getFieldDef(ctx context.Context, projectID, key string) (*core.FieldDef, error) {
	b := t.builder("field_defs").
		Select(fieldDefColumns...).
		Where("project_id = ?", projectID).
		Where("key = ?", key).
		Limit(1)
	q, args := b.SelectQuery()
	d, err := scanFieldDef(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("field %q on project %q", key, projectID)
		}
		return nil, err
	}
	return &d, nil
}

// ListFieldDefs returns a project's custom field definitions in display order.
func (t *tx) ListFieldDefs(ctx context.Context, projectID string) ([]core.FieldDef, error) {
	b := t.builder("field_defs").
		Select(fieldDefColumns...).
		Where("project_id = ?", projectID).
		OrderBy("position", core.Ascending).
		OrderBy("key", core.Ascending)
	rows, err := t.query(ctx, b, "listing field definitions")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []core.FieldDef{}
	for rows.Next() {
		v, err := scanFieldDef(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, mapRowsErr(rows, "listing field definitions")
}

// DeleteFieldDef removes a custom field definition.
func (t *tx) DeleteFieldDef(ctx context.Context, projectID, key string) error {
	b := t.builder("field_defs").
		Where("project_id = ?", projectID).
		Where("key = ?", key)
	n, err := t.execDelete(ctx, b, "deleting field %q", key)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("field %q on project %q", key, projectID)
	}
	return nil
}

// projectDefaultLevel is the rank a new project stores as its default level,
// internal unless the project names one.
func projectDefaultLevel(p *core.Project) int {
	if p.DefaultLevel == "" {
		p.DefaultLevel = core.DefaultProjectLevel
	}
	return p.DefaultLevel.Rank()
}
