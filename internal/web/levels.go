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
