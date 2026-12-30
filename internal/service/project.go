// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// lookupProject resolves a project by identifier or by key, accepting a key in
// any case because references are typed by hand.
func lookupProject(ctx context.Context, tx store.Tx, ref string) (*core.Project, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, core.Invalid("project reference is required")
	}
	p, err := tx.GetProject(ctx, ref)
	if err == nil {
		return unseenProject(ctx, tx, p, ref)
	}
	if !core.IsKind(err, core.KindNotFound) {
		return nil, err
	}
	if lower := strings.ToLower(ref); lower != ref {
		p, err := tx.GetProject(ctx, lower)
		if err != nil {
			return nil, err
		}
		return unseenProject(ctx, tx, p, lower)
	}
	return nil, err
}

// unseenProject answers a project the caller may not see, outside its pin or
// kept from it by a grant or a restriction, as the store answers a reference
// that names no project, so the caller learns nothing about it. The request
// log still records the refusal.
func unseenProject(ctx context.Context, tx store.Tx, p *core.Project, ref string) (*core.Project, error) {
	hidden, err := callerHides(ctx, tx, p.ID)
	if err != nil {
		return nil, err
	}
	if hidden {
		if actor, ok := core.ActorFrom(ctx); ok {
			noteRefused(ctx, actor, auth.RefusedProjectDenied)
		}
		return nil, core.NotFound("project %q", strings.ToLower(ref))
	}
	return p, nil
}

// projectPage normalizes a project filter's page and fixes its sort field.
func projectPage(f core.ProjectFilter) (core.ProjectFilter, error) {
	if f.Page.Sort == "" {
		f.Page.Sort = core.SortCreatedAt
	}
	page, err := f.Page.Normalize()
	if err != nil {
		return f, err
	}
	if err := mustCursorMatch(page); err != nil {
		return f, err
	}
	f.Page = page
	return f, nil
}

func mustCursorMatch(p core.Page) error {
	if p.Cursor == "" {
		return nil
	}
	c, err := core.DecodeCursor(p.Cursor)
	if err != nil {
		return err
	}
	return c.CheckOrdering(p.Sort, p.Direction)
}

// nextProjectCursor returns the cursor for the page after these projects.
func nextProjectCursor(page core.Page, items []core.Project) string {
	if len(items) == 0 || len(items) < page.Limit {
		return ""
	}
	last := items[len(items)-1]
	var value string
	switch page.Sort {
	case core.SortUpdatedAt:
		value = sqlb.TimeText(last.UpdatedAt)
	case "key":
		value = last.Key
	case "name":
		value = last.Name
	default:
		value = sqlb.TimeText(last.CreatedAt)
	}
	return core.Cursor{
		SortValue: value,
		ID:        last.ID,
		Sort:      page.Sort,
		Direction: page.Direction,
	}.Encode()
}

// CreateProject creates a project and assigns it a workflow.
func (l *Local) CreateProject(ctx context.Context, in core.CreateProjectInput) (*core.Project, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectCreate, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	color, err := core.NormalizeProjectColor(in.Color)
	if err != nil {
		return nil, core.OnField(err, "color")
	}
	icon, err := resolveIcon(in.Icon, in.IconName, in.IconFile)
	if err != nil {
		return nil, core.OnField(err, "icon")
	}
	key := strings.ToLower(strings.TrimSpace(in.Key))
	workflowKey := strings.TrimSpace(in.WorkflowKey)
	if workflowKey == "" {
		workflowKey = BuiltinWorkflowKey
	}
	var tpl *core.WorkflowTemplate
	if ref := strings.TrimSpace(in.WorkflowTemplate); ref != "" {
		found, err := workflowTemplate(ref)
		if err != nil {
			return nil, core.OnField(err, "workflow_template")
		}
		tpl = &found
	}

	var out *core.Project
	err = l.write(ctx, actor, func(m *mutation) error {
		if err := keyAvailable(ctx, m.tx, key, ""); err != nil {
			return err
		}
		var wf *core.Workflow
		var err error
		if tpl != nil {
			wf, err = l.projectTemplateWorkflow(ctx, m, *tpl)
			if err != nil {
				return core.OnField(err, "workflow_template")
			}
		} else if wf, err = lookupWorkflow(ctx, m.tx, workflowKey); err != nil {
			return core.OnField(err, "workflow_key")
		}
		p := &core.Project{
			Key:         key,
			Name:        in.Name,
			Description: in.Description,
			WorkflowID:  wf.ID,
			Color:       color,
		}
		icon.apply(p)
		if err := m.tx.CreateProject(ctx, p); err != nil {
			return err
		}
		if err := icon.store(ctx, m.tx, p.ID, ""); err != nil {
			return err
		}
		out = p
		if err := m.Record(auditProjectCreate, core.EventProjectCreated, "project", p.ID, p.ID, nil, p,
			map[string]any{"key": p.Key, "workflow_key": wf.Key}); err != nil {
			return err
		}
		if tpl == nil {
			return nil
		}
		return l.putTemplateFields(ctx, m, p, *tpl)
	})
	if err != nil {
		return nil, err
	}
	blankProjectLevels(actor, out)
	return out, nil
}

// GetProject returns a project by identifier or key.
func (l *Local) GetProject(ctx context.Context, ref string) (*core.Project, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectRead, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out *core.Project
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		p, err := lookupProject(ctx, tx, ref)
		if err != nil {
			return err
		}
		one := []core.Project{*p}
		if err := markProjectsStarred(ctx, tx, actor.ID, one); err != nil {
			return err
		}
		out = &one[0]
		return nil
	}); err != nil {
		return nil, err
	}
	if _, err := l.authorize(ctx, authz.ActionProjectRead, authz.Resource{ProjectID: out.ID}); err != nil {
		return nil, err
	}
	out.YourRole = yourRole(actor, out.ID)
	blankProjectLevels(actor, out)
	return out, nil
}

// markYourRole sets each project's YourRole for the reader.
func markYourRole(actor *core.Actor, projects []core.Project) {
	for i := range projects {
		projects[i].YourRole = yourRole(actor, projects[i].ID)
	}
}

// yourRole is the role the actor holds in a project: what a grant gives it
// there, or what its tenant authority amounts to.
func yourRole(actor *core.Actor, projectID string) core.ProjectRole {
	if held, ok := actor.Projects[projectID]; ok {
		return core.ProjectRoleFor(held)
	}
	if actor.TokenID == "" && actor.Role != "" {
		return core.ProjectRoleFor(actor.Role.Scopes())
	}
	return core.ProjectRoleFor(actor.Scopes)
}

// ListProjects returns projects matching the filter, keyset paginated.
func (l *Local) ListProjects(ctx context.Context, f core.ProjectFilter) ([]core.Project, string, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectRead, authz.Resource{})
	if err != nil {
		return nil, "", err
	}
	f, err = projectPage(f)
	if err != nil {
		return nil, "", err
	}
	f.HiddenIDs = actor.Projects.Hidden()

	out := []core.Project{}
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		found, err := tx.ListProjects(ctx, f)
		if err != nil {
			return err
		}
		out = found
		return markProjectsStarred(ctx, tx, actor.ID, out)
	}); err != nil {
		return nil, "", err
	}
	markYourRole(actor, out)
	blankProjectSlice(actor, out)
	if actor.ScopedToProject() {
		kept := out[:0]
		for _, p := range out {
			if p.ID == actor.ProjectID {
				kept = append(kept, p)
			}
		}
		return kept, "", nil
	}
	return out, nextProjectCursor(f.Page, out), nil
}

// UpdateProject changes a project's mutable fields.
func (l *Local) UpdateProject(ctx context.Context, ref string, in core.UpdateProjectInput) (*core.Project, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectWrite, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if in.Name != nil && strings.TrimSpace(*in.Name) == "" {
		return nil, core.Invalid("project name is required").WithDetail(core.DetailField, "name")
	}
	var key string
	if in.Key != nil {
		key = strings.ToLower(strings.TrimSpace(*in.Key))
		if err := core.ValidateProjectKey(key); err != nil {
			return nil, core.OnField(err, "key")
		}
	}
	var color core.ProjectColor
	if in.Color != nil {
		if color, err = core.NormalizeProjectColor(*in.Color); err != nil {
			return nil, core.OnField(err, "color")
		}
	}
	var icon projectIcon
	if in.IconChanged() {
		if icon, err = resolveIcon(deref(in.Icon), deref(in.IconName), in.IconFile); err != nil {
			return nil, core.OnField(err, "icon")
		}
	}

	var out *core.Project
	err = l.write(ctx, actor, func(m *mutation) error {
		p, err := lookupProject(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if _, err := l.authorize(ctx, authz.ActionProjectWrite, authz.Resource{ProjectID: p.ID}); err != nil {
			return err
		}
		before := *p
		payload := map[string]any{}
		if in.Key != nil && key != p.Key {
			if err := rekeyProject(ctx, m.tx, p, key); err != nil {
				return err
			}
			payload["previous_key"] = before.Key
		}
		if in.Name != nil {
			p.Name = *in.Name
		}
		if in.Description != nil {
			p.Description = *in.Description
		}
		if in.Color != nil {
			p.Color = color
		}
		if in.IconChanged() {
			icon.apply(p)
			if err := icon.store(ctx, m.tx, p.ID, before.IconImage); err != nil {
				return err
			}
		}
		if in.WorkflowKey != nil {
			wf, err := lookupWorkflow(ctx, m.tx, *in.WorkflowKey)
			if err != nil {
				return core.OnField(err, "workflow_key")
			}
			if err := ensureStatusesSurvive(ctx, m.tx, p, wf); err != nil {
				return core.OnField(err, "workflow_key")
			}
			p.WorkflowID = wf.ID
		}
		if in.LeaseDefault != nil || in.LeaseMax != nil {
			if in.LeaseDefault != nil {
				p.LeaseDefault = *in.LeaseDefault
			}
			if in.LeaseMax != nil {
				p.LeaseMax = *in.LeaseMax
			}
			if err := l.checkProjectLease(ctx, m.tx, p); err != nil {
				return err
			}
		}
		if in.DefaultLevel != nil {
			if err := l.setDefaultLevel(ctx, actor, p, *in.DefaultLevel, payload); err != nil {
				return err
			}
		}
		if err := m.tx.UpdateProject(ctx, p); err != nil {
			return err
		}
		out = p
		payload["key"] = p.Key
		return m.Record(auditProjectUpdate, core.EventProjectUpdated, "project", p.ID, p.ID, before, p, payload)
	})
	if err != nil {
		return nil, err
	}
	blankProjectLevels(actor, out)
	return out, nil
}

// setDefaultLevel changes the level a project gives new tasks. It needs what
// changing a task's level needs there, and holds the default to the caller's
// own ceiling, so nobody makes the project create tasks they cannot read.
func (l *Local) setDefaultLevel(ctx context.Context, actor *core.Actor, p *core.Project, level core.AccessLevel, payload map[string]any) error {
	if err := levelsOnFor(actor, "default_level"); err != nil {
		return err
	}
	if !level.Valid() {
		return core.Invalid("level %q is not one of public, internal, confidential, restricted", level).
			WithDetail(core.DetailField, "default_level")
	}
	if _, err := l.authorize(ctx, authz.ActionTaskLevel, authz.Resource{ProjectID: p.ID}); err != nil {
		return err
	}
	if err := withinOwnCeiling(actor, p.ID, level); err != nil {
		return core.OnField(err, "default_level")
	}
	p.DefaultLevel = level
	payload["default_level"] = string(level)
	return nil
}

// projectIcon is one validated icon choice: at most one of the three kinds.
type projectIcon struct {
	text  string
	name  string
	image *core.ProjectIconImage
}

// resolveIcon validates an icon choice and types an uploaded image by its bytes.
func resolveIcon(text, name string, file *core.ProjectIconFile) (projectIcon, error) {
	if err := core.ValidateProjectIconChoice(text, name, file); err != nil {
		return projectIcon{}, err
	}
	var out projectIcon
	out.text, _ = core.NormalizeProjectIcon(text)
	out.name, _ = core.NormalizeProjectIconName(name)
	if !file.Empty() {
		img, err := core.NewProjectIconImage(*file)
		if err != nil {
			return projectIcon{}, err
		}
		out.image = &img
	}
	return out, nil
}

// apply replaces whichever icon the project carried with this one.
func (i projectIcon) apply(p *core.Project) {
	p.Icon, p.IconName, p.IconImage = i.text, i.name, ""
	if i.image != nil {
		p.IconImage = i.image.Digest
	}
}

// store writes the image this choice carries, and removes the one the project
// had when the choice no longer names it.
func (i projectIcon) store(ctx context.Context, tx store.Tx, projectID, previous string) error {
	if i.image == nil {
		if previous == "" {
			return nil
		}
		return tx.DeleteProjectIcon(ctx, projectID)
	}
	if i.image.Digest == previous {
		return nil
	}
	i.image.ProjectID = projectID
	return tx.PutProjectIcon(ctx, i.image)
}

// carryIconImage settles what an import does with the image a project it
// updates already has, since snapshots and bundles carry no image bytes: the
// project keeps it when the incoming record names no other icon, and loses it
// when the record names one.
func carryIconImage(ctx context.Context, tx store.Tx, existing, target *core.Project) error {
	if existing == nil || existing.IconImage == "" {
		return nil
	}
	if target.Icon == "" && target.IconName == "" {
		target.IconImage = existing.IconImage
		return nil
	}
	return tx.DeleteProjectIcon(ctx, existing.ID)
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// GetProjectIcon returns a project's uploaded icon image.
func (l *Local) GetProjectIcon(ctx context.Context, ref string) (*core.ProjectIconImage, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectRead, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out *core.ProjectIconImage
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		p, err := lookupProject(ctx, tx, ref)
		if err != nil {
			return err
		}
		if _, err := l.authorize(ctx, authz.ActionProjectRead, authz.Resource{ProjectID: p.ID}); err != nil {
			return err
		}
		if p.IconImage == "" {
			return core.NotFound("project %q has no icon image", p.Key)
		}
		out, err = tx.GetProjectIcon(ctx, p.ID)
		return err
	}); err != nil {
		return nil, err
	}
	return out, nil
}

// keyAvailable refuses a key that already addresses a project other than the
// one named by self, whether as its key or as a key it was renamed from. An
// old key is never handed to another project, because links written while it
// was current would then open somebody else's tasks.
func keyAvailable(ctx context.Context, tx store.Tx, key, self string) error {
	holder, err := tx.GetProject(ctx, key)
	switch {
	case core.IsKind(err, core.KindNotFound):
		return nil
	case err != nil:
		return err
	case holder.ID == self:
		return nil
	case holder.Key != key:
		return core.Conflict("project key %q is kept as an old key of project %q, so its links keep working", key, holder.Key).
			WithDetail("project", holder.Key).WithDetail(core.DetailField, "key")
	default:
		return core.Conflict("project key %q is already in use", key).WithDetail(core.DetailField, "key")
	}
}

// rekeyProject moves a project to a new key and keeps the old one as an alias.
// Taking back one of the project's own old keys turns that alias back into the
// key, so a rename can be undone.
func rekeyProject(ctx context.Context, tx store.Tx, p *core.Project, key string) error {
	if err := keyAvailable(ctx, tx, key, p.ID); err != nil {
		return err
	}
	if _, err := tx.DeleteProjectAlias(ctx, key); err != nil {
		return err
	}
	if err := tx.AddProjectAlias(ctx, p.Key, p.ID); err != nil {
		return err
	}
	p.Key = key
	return nil
}

// ensureStatusesSurvive refuses a workflow reassignment that would leave a task
// of the project in a status the new workflow does not define.
func ensureStatusesSurvive(ctx context.Context, tx store.Tx, p *core.Project, next *core.Workflow) error {
	if p.WorkflowID == next.ID {
		return nil
	}
	current, err := tx.GetWorkflowByID(ctx, p.WorkflowID)
	if err != nil {
		return err
	}
	for _, s := range current.Definition.States {
		if next.Definition.HasState(s.Key) {
			continue
		}
		tasks, err := tx.ListTasks(ctx, core.TaskFilter{
			ProjectIDs: []string{p.ID},
			Statuses:   []string{s.Key},
			Page:       core.Page{Limit: 1},
		})
		if err != nil {
			return err
		}
		if len(tasks) > 0 {
			return core.Conflict("workflow %q does not define state %q, which tasks of project %q are in",
				next.Key, s.Key, p.Key).WithDetail("state", s.Key)
		}
	}
	return nil
}

// ArchiveProject hides a project without destroying its history.
func (l *Local) ArchiveProject(ctx context.Context, ref string) error {
	actor, err := l.authorize(ctx, authz.ActionProjectWrite, authz.Resource{})
	if err != nil {
		return err
	}
	return l.write(ctx, actor, func(m *mutation) error {
		p, err := lookupProject(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		if _, err := l.authorize(ctx, authz.ActionProjectWrite, authz.Resource{ProjectID: p.ID}); err != nil {
			return err
		}
		if p.Archived() {
			return core.Conflict("project %q is already archived", p.Key)
		}
		before := *p
		now := m.now
		p.ArchivedAt = &now
		if err := m.tx.UpdateProject(ctx, p); err != nil {
			return err
		}
		return m.Record(auditProjectUpdate, core.EventProjectUpdated, "project", p.ID, p.ID, before, p,
			map[string]any{"key": p.Key, "archived": true})
	})
}
