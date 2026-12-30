// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
)

// visibilityOf is the reader's effective visibility mode, empty while the
// tenant has agent visibility off.
func visibilityOf(me *core.Actor) string {
	if me == nil {
		return ""
	}
	return me.EffectiveVisibility
}

// visibilityPicker is one visibility mode select: its control's id, the
// mode it starts on, empty for grant, and the form's errors.
type visibilityPicker struct {
	ID      string
	Current string
	Errors  fieldErrors
}

// newVisibilityPicker builds the picker a template draws.
func newVisibilityPicker(id, current string, errs fieldErrors) visibilityPicker {
	return visibilityPicker{ID: id, Current: current, Errors: errs}
}

// Modes are the modes offered, widest first.
func (visibilityPicker) Modes() []core.VisibilityMode { return core.VisibilityModes }

// Chose reports whether m is the mode the picker starts on.
func (p visibilityPicker) Chose(m core.VisibilityMode) bool {
	return string(m) == p.Current || m == core.VisibilityGrant && p.Current == ""
}

// agentVisibilityDialog is the agent screen's visibility dialog.
const agentVisibilityDialog = "agent-visibility"

// mayChangeAgentMode reports whether the reader is offered the visibility
// dialog: the agent's owner or a tenant admin, as the service decides.
func mayChangeAgentMode(reader, target *core.Actor) bool {
	if reader == nil || target == nil || target.Kind != core.ActorAgent || target.Handle == core.SCIMAgentHandle {
		return false
	}
	return reader.HasScope(core.ScopeTenantAdmin) || target.OwnerID != "" && target.OwnerID == reader.ID
}

// setAgentVisibility holds an agent to the mode chosen and draws its screen
// again. A refusal comes back in the dialog.
func (h *handler) setAgentVisibility(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	agent, err := h.svc.SetAgentVisibility(r.Context(), id,
		core.SetAgentVisibilityInput{Visibility: core.VisibilityMode(field(r, "visibility"))})
	if err != nil {
		return h.refuseIn(w, r, agentVisibilityDialog, actorPath(id), err, h.showActor)
	}
	redirect(w, r, actorPath(agent.ID), "visibility saved")
	return nil
}
