// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// registerPairingRoutes binds pairing the mobile app: creating a code, and
// redeeming one without a credential.
func (rt *Router) registerPairingRoutes() {
	rt.mux.HandleFunc("POST "+wire.RoutePairings, rt.handleCreatePairing)
	rt.mux.HandleFunc("POST "+wire.RoutePairRedeem, rt.handleRedeemPairing)
}

// handleCreatePairing issues a pairing code, its link built on the address
// this request arrived at, and answers it once.
func (rt *Router) handleCreatePairing(w http.ResponseWriter, r *http.Request) {
	var in core.CreatePairingInput
	if !readOptionalJSON(w, r, &in) {
		return
	}
	issued, err := rt.cfg.Service.CreatePairing(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	issued.At(Origin(r))
	WriteJSON(w, http.StatusCreated, issued)
}

// handleRedeemPairing trades a pairing code for a token, a session or a
// second factor challenge. It sets no cookie: the caller is an app.
func (rt *Router) handleRedeemPairing(w http.ResponseWriter, r *http.Request) {
	var in core.RedeemPairingInput
	if !readJSON(w, r, &in) {
		return
	}
	result, err := rt.cfg.Service.RedeemPairing(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, result)
}
