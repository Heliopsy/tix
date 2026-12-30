// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
)

// setTaskLevel changes a task's access level from the level picker.
func (h *handler) setTaskLevel(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	task, err := h.svc.SetTaskLevel(r.Context(), ref, core.TaskLevelInput{Level: core.AccessLevel(field(r, "level"))})
	if err != nil {
		return err
	}
	redirect(w, r, h.backFrom(r), task.Ref+" is now "+string(task.Level))
	return nil
}

// setMemberCeiling sets or clears one member's task access level ceiling.
func (h *handler) setMemberCeiling(w http.ResponseWriter, r *http.Request) error {
	ceiling, err := core.ParseCeiling(field(r, "ceiling"))
	if err != nil {
		return err
	}
	if _, err := h.svc.SetMemberCeiling(r.Context(), field(r, "actor_id"), core.MemberCeilingInput{Ceiling: ceiling}); err != nil {
		return err
	}
	redirect(w, r, RouteTenant, "ceiling saved")
	return nil
}

// ceilingsOf are the reader's ceilings from whoami, nil while levels are off.
func ceilingsOf(me *core.Actor) *core.LevelCeilingReport {
	if me == nil {
		return nil
	}
	return me.Ceilings
}

// levelChoices are the levels a picker offers a reader in one project: every
// level up to their ceiling there.
func levelChoices(c *core.LevelCeilingReport, projectID string) []core.AccessLevel {
	if c == nil {
		return nil
	}
	return core.LevelsUpTo(c.For(projectID))
}

// roleNames types role names for a template, which indexes maps by role.
func roleNames(names ...string) []core.Role {
	out := make([]core.Role, len(names))
	for i, n := range names {
		out[i] = core.Role(n)
	}
	return out
}

// setRoleCeilings saves the ceilings of the viewer and member roles.
func (h *handler) setRoleCeilings(w http.ResponseWriter, r *http.Request) error {
	in := core.UpdateTenantInput{RoleCeilings: map[core.Role]core.AccessLevel{}}
	for _, role := range []core.Role{core.RoleViewer, core.RoleMember} {
		if raw := field(r, string(role)+"_ceiling"); raw != "" {
			level, err := core.ParseCeiling(raw)
			if err != nil {
				return err
			}
			in.RoleCeilings[role] = level
		}
	}
	if _, err := h.svc.UpdateTenant(r.Context(), "", in); err != nil {
		return err
	}
	redirect(w, r, RouteTenant+"#access-levels", "ceilings saved")
	return nil
}
