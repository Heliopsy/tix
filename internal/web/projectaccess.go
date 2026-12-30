// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"context"
	"net/http"
	"slices"
	"strconv"

	"github.com/heliopsy/tix/internal/core"
)

// grantDialog is the id of the Add access dialog on a project's settings.
const grantDialog = "grant-new"

// projectAccessView is the People and access section of a project's
// settings: whether the project is restricted, who holds a grant on it, and
// the roles a grant can give.
type projectAccessView struct {
	Restricted bool
	Grants     []core.ProjectGrant
	Roles      []core.ProjectRole
}

// UngrantDialog is the id of the dialog that confirms removing the i-th grant.
func (projectAccessView) UngrantDialog(i int) string { return "ungrant-" + strconv.Itoa(i) }

// projectAccessOf reads the section for a reader who may manage the project,
// and nil for one who may not, whose settings screen simply goes without it.
func (h *handler) projectAccessOf(r *http.Request, key string) (*projectAccessView, error) {
	access, err := h.svc.GetProjectAccess(r.Context(), key)
	if core.IsKind(err, core.KindForbidden) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &projectAccessView{Restricted: access.Restricted, Grants: access.Grants, Roles: core.ProjectRoles}, nil
}

// accessPath is the People and access section of a project's settings.
func accessPath(key string) string { return settingsPath(key) + "#access" }

// putProjectGrant gives one person or group a role in the project. A refusal
// comes back in the Add access dialog, holding what was typed.
func (h *handler) putProjectGrant(w http.ResponseWriter, r *http.Request) error {
	key := r.PathValue("key")
	in := core.ProjectGrantInput{Subject: field(r, "subject"), Role: core.ProjectRole(field(r, "role"))}
	if field(r, "ceiling") != "" {
		level, err := core.ParseCeiling(field(r, "ceiling"))
		if err != nil {
			return h.refuseIn(w, r, grantDialog, settingsPath(key), err, h.showProjectSettings)
		}
		in.Ceiling = &level
	}
	if _, err := h.svc.PutProjectGrant(r.Context(), key, in); err != nil {
		return h.refuseIn(w, r, grantDialog, settingsPath(key), err, h.showProjectSettings)
	}
	redirect(w, r, accessPath(key), "access saved")
	return nil
}

// removeProjectGrant takes one subject's grant away, after the confirm
// dialog it is posted from.
func (h *handler) removeProjectGrant(w http.ResponseWriter, r *http.Request) error {
	key := r.PathValue("key")
	if err := h.svc.RemoveProjectGrant(r.Context(), key, field(r, "subject")); err != nil {
		return err
	}
	redirect(w, r, accessPath(key), "access removed")
	return nil
}

// restrictProject restricts the project to tenant admins and the subjects
// of its grants, or opens it to the whole tenant again.
func (h *handler) restrictProject(w http.ResponseWriter, r *http.Request) error {
	key := r.PathValue("key")
	in := core.ProjectRestrictionInput{Restricted: checkedValue(field(r, "restricted"))}
	if _, err := h.svc.SetProjectRestricted(r.Context(), key, in); err != nil {
		return err
	}
	if in.Restricted {
		redirect(w, r, accessPath(key), "project restricted")
		return nil
	}
	redirect(w, r, accessPath(key), "project opened to the tenant")
	return nil
}

// projectRoleKey carries the reader's role in the project a screen is about.
type projectRoleKey struct{}

// withProjectRole is the request with the reader's role in one project, so
// readerHasScope answers for that project rather than for the tenant. A
// project read that did not say the reader's role leaves the request alone.
func withProjectRole(r *http.Request, p *core.Project) *http.Request {
	if p == nil || p.YourRole == "" {
		return r
	}
	return r.WithContext(context.WithValue(r.Context(), projectRoleKey{}, p.YourRole))
}

// projectScoped are the scopes a project role decides. Any other scope is the
// tenant's to decide, whatever the project.
var projectScoped = core.ProjectRoleManager.Scopes()

// hasInProject answers whether the reader holds a scope in one project: what
// its role there carries for a scope a role decides, else what the tenant
// gives it. The service still checks.
func hasInProject(actor *core.Actor, role core.ProjectRole) func(core.Scope) bool {
	held := role.Scopes()
	return func(s core.Scope) bool {
		if role != "" && slices.Contains(projectScoped, s) {
			return slices.Contains(held, s)
		}
		return actor != nil && actor.HasScope(s)
	}
}
