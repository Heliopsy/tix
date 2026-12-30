// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// Audit actions and the event subject for who may use a project.
const (
	auditProjectGrant    = "project.grant"
	auditProjectUngrant  = "project.ungrant"
	auditProjectRestrict = "project.restrict"

	subjectProjectAccess = "project_access"
)

// GetProjectAccess returns whether a project is restricted and every grant on it.
func (l *Local) GetProjectAccess(ctx context.Context, ref string) (*core.ProjectAccess, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectGrant, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out *core.ProjectAccess
	err = l.read(ctx, actor, func(tx store.Tx) error {
		p, err := l.grantProject(ctx, tx, ref)
		if err != nil {
			return err
		}
		out, err = projectAccess(ctx, tx, p)
		return err
	})
	if err != nil {
		return nil, err
	}
	if !actor.LevelsOn {
		for i := range out.Grants {
			out.Grants[i].Ceiling = ""
		}
	}
	return out, nil
}

// PutProjectGrant gives one actor or group a role in a project.
func (l *Local) PutProjectGrant(ctx context.Context, ref string, in core.ProjectGrantInput) (*core.ProjectGrant, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectGrant, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := in.Validate(); err != nil {
		return nil, err
	}
	if in.Ceiling != nil {
		if err := levelsOnFor(actor, "ceiling"); err != nil {
			return nil, err
		}
	}
	var out *core.ProjectGrant
	err = l.write(ctx, actor, func(m *mutation) error {
		p, err := l.grantProject(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		grant, err := grantFor(ctx, m.tx, p, in.Subject)
		if err != nil {
			return err
		}
		before, err := m.tx.GetProjectGrant(ctx, p.ID, grantSubjectOf(grant))
		if err != nil && !core.IsKind(err, core.KindNotFound) {
			return err
		}
		ceiling := core.AccessLevel("")
		if before != nil {
			ceiling = before.Ceiling
		}
		if in.Ceiling != nil {
			if err := withinOwnCeiling(actor, p.ID, *in.Ceiling); err != nil {
				return err
			}
			ceiling = *in.Ceiling
		}
		if before != nil && before.Role == in.Role && before.Ceiling == ceiling {
			before.Subject = grant.Subject
			out = before
			return nil
		}
		grant.Role, grant.Ceiling, grant.CreatedBy = in.Role, ceiling, actor.ID
		if err := m.tx.PutProjectGrant(ctx, grant); err != nil {
			return err
		}
		out = grant
		var prior any
		if before != nil {
			before.Subject = grant.Subject
			prior = before
		}
		payload := map[string]any{"project": p.Key, "subject": grant.Subject, "role": string(grant.Role)}
		if grant.Ceiling != "" {
			payload["ceiling"] = string(grant.Ceiling)
		}
		return m.Record(auditProjectGrant, core.EventProjectAccessChanged, subjectProjectAccess, p.ID, p.ID,
			prior, grant, payload)
	})
	if err != nil {
		return nil, err
	}
	l.access.forget()
	if !actor.LevelsOn {
		out.Ceiling = ""
	}
	return out, nil
}

// RemoveProjectGrant removes the grant one actor or group holds on a project.
func (l *Local) RemoveProjectGrant(ctx context.Context, ref, subject string) error {
	actor, err := l.authorize(ctx, authz.ActionProjectGrant, authz.Resource{})
	if err != nil {
		return err
	}
	if _, _, err := core.ParseGrantSubject(subject); err != nil {
		return err
	}
	err = l.write(ctx, actor, func(m *mutation) error {
		p, err := l.grantProject(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		grant, err := grantFor(ctx, m.tx, p, subject)
		if err != nil {
			return err
		}
		key := grantSubjectOf(grant)
		before, err := m.tx.GetProjectGrant(ctx, p.ID, key)
		if err != nil {
			if core.IsKind(err, core.KindNotFound) {
				return core.NotFound("%s holds no grant on project %q", grant.Subject, p.Key)
			}
			return err
		}
		if _, err := m.tx.DeleteProjectGrant(ctx, p.ID, key); err != nil {
			return err
		}
		before.Subject = grant.Subject
		return m.Record(auditProjectUngrant, core.EventProjectAccessChanged, subjectProjectAccess, p.ID, p.ID,
			before, nil, map[string]any{"project": p.Key, "subject": grant.Subject, "removed": true})
	})
	if err != nil {
		return err
	}
	l.access.forget()
	return nil
}

// SetProjectRestricted restricts a project to tenant admins and the subjects
// of its grants, or opens it to the whole tenant again.
func (l *Local) SetProjectRestricted(ctx context.Context, ref string, in core.ProjectRestrictionInput) (*core.Project, error) {
	actor, err := l.authorize(ctx, authz.ActionProjectGrant, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out *core.Project
	err = l.write(ctx, actor, func(m *mutation) error {
		p, err := l.grantProject(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		out = p
		if p.Restricted == in.Restricted {
			return nil
		}
		before := *p
		p.Restricted = in.Restricted
		if err := m.tx.UpdateProject(ctx, p); err != nil {
			return err
		}
		return m.Record(auditProjectRestrict, core.EventProjectAccessChanged, subjectProjectAccess, p.ID, p.ID,
			map[string]any{"project": before.Key, "restricted": before.Restricted},
			map[string]any{"project": p.Key, "restricted": p.Restricted},
			map[string]any{"project": p.Key, "restricted": p.Restricted})
	})
	if err != nil {
		return nil, err
	}
	l.access.forget()
	caller, err := l.caller(ctx)
	if err != nil {
		return nil, err
	}
	out.YourRole = yourRole(caller, out.ID)
	return out, nil
}

// grantProject resolves the project a grant operation names and checks the
// caller may administer who uses it. A project the caller may not see is not
// found, like one that does not exist.
func (l *Local) grantProject(ctx context.Context, tx store.Tx, ref string) (*core.Project, error) {
	p, err := lookupProject(ctx, tx, ref)
	if err != nil {
		return nil, err
	}
	if _, err := l.authorize(ctx, authz.ActionProjectGrant, authz.Resource{ProjectID: p.ID}); err != nil {
		return nil, err
	}
	return p, nil
}

// grantFor resolves a subject into the grant that would be stored for it on
// a project. An actor must be a person or an agent of the tenant.
func grantFor(ctx context.Context, tx store.Tx, p *core.Project, subject string) (*core.ProjectGrant, error) {
	ref, group, err := core.ParseGrantSubject(subject)
	if err != nil {
		return nil, err
	}
	if group != "" {
		return &core.ProjectGrant{ProjectID: p.ID, Group: group, Subject: core.GroupSubjectPrefix + group}, nil
	}
	a, err := lookupActor(ctx, tx, ref)
	if err != nil {
		return nil, core.OnField(err, "subject")
	}
	if a.Kind == core.ActorSystem {
		return nil, core.Invalid("the system actor cannot be granted a role").WithDetail(core.DetailField, "subject")
	}
	return &core.ProjectGrant{ProjectID: p.ID, ActorID: a.ID, Subject: a.Handle}, nil
}

// projectAccess reads a project's grants and names each subject.
func projectAccess(ctx context.Context, tx store.Tx, p *core.Project) (*core.ProjectAccess, error) {
	grants, err := tx.ListProjectGrants(ctx, p.ID)
	if err != nil {
		return nil, err
	}
	for i := range grants {
		if grants[i].ActorID == "" {
			grants[i].Subject = core.GroupSubjectPrefix + grants[i].Group
			continue
		}
		a, err := tx.GetActor(ctx, grants[i].ActorID)
		switch {
		case err == nil:
			grants[i].Subject = a.Handle
		case core.IsKind(err, core.KindNotFound):
			grants[i].Subject = grants[i].ActorID
		default:
			return nil, err
		}
	}
	slices.SortStableFunc(grants, func(a, b core.ProjectGrant) int {
		if (a.ActorID == "") != (b.ActorID == "") {
			if a.ActorID != "" {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Subject), strings.ToLower(b.Subject))
	})
	return &core.ProjectAccess{Project: p.Key, Restricted: p.Restricted, Grants: grants}, nil
}

// grantSubjectOf is the subject a grant is stored under.
func grantSubjectOf(g *core.ProjectGrant) store.GrantSubject {
	if g.ActorID != "" {
		return store.GrantSubject{Kind: store.GrantActor, Key: g.ActorID}
	}
	return store.GrantSubject{Kind: store.GrantGroup, Key: core.GroupKey(g.Group)}
}
