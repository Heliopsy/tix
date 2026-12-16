// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// registerSignUpRoutes binds the public route a person creates their own
// account at.
func (rt *Router) registerSignUpRoutes() {
	rt.mux.HandleFunc("POST "+wire.RouteSignUp, rt.handleSignUp)
}

// handleSignUp creates an account where the server allows it. The answer is
// the same whether the address was free, and no session is set.
func (rt *Router) handleSignUp(w http.ResponseWriter, r *http.Request) {
	var in core.SignUpInput
	if !readJSON(w, r, &in) {
		return
	}
	out, err := rt.cfg.Service.SignUp(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, out)
}
