// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// registerInstanceSSORoutes binds the instance sign-in providers and a
// tenant's opt-ins to them.
func (rt *Router) registerInstanceSSORoutes() {
	rt.mux.HandleFunc("GET "+wire.RouteInstanceSSOProviders, rt.handleListInstanceSSOProviders)
	rt.mux.HandleFunc("POST "+wire.RouteInstanceSSOProviders, rt.handleCreateInstanceSSOProvider)
	rt.mux.HandleFunc("GET "+wire.RouteInstanceSSOProvider, rt.handleGetInstanceSSOProvider)
	rt.mux.HandleFunc("PATCH "+wire.RouteInstanceSSOProvider, rt.handleUpdateInstanceSSOProvider)
	rt.mux.HandleFunc("DELETE "+wire.RouteInstanceSSOProvider, rt.handleDeleteInstanceSSOProvider)

	rt.mux.HandleFunc("GET "+wire.RouteSSOOptIns, rt.handleListSSOOptIns)
	rt.mux.HandleFunc("PUT "+wire.RouteSSOOptIn, rt.handleSetSSOOptIn)
	rt.mux.HandleFunc("DELETE "+wire.RouteSSOOptIn, rt.handleDeleteSSOOptIn)
}

// handleListInstanceSSOProviders lists the instance sign-in providers.
func (rt *Router) handleListInstanceSSOProviders(w http.ResponseWriter, r *http.Request) {
	out, err := rt.cfg.Service.ListInstanceSSOProviders(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, out, "")
}

// handleCreateInstanceSSOProvider adds an instance sign-in provider.
func (rt *Router) handleCreateInstanceSSOProvider(w http.ResponseWriter, r *http.Request) {
	var in core.CreateInstanceSSOProviderInput
	if !readJSON(w, r, &in) {
		return
	}
	out, err := rt.cfg.Service.CreateInstanceSSOProvider(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, out)
}

// handleGetInstanceSSOProvider returns one instance sign-in provider.
func (rt *Router) handleGetInstanceSSOProvider(w http.ResponseWriter, r *http.Request) {
	out, err := rt.cfg.Service.GetInstanceSSOProvider(r.Context(), r.PathValue("id"))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, out)
}

// handleUpdateInstanceSSOProvider changes an instance sign-in provider.
func (rt *Router) handleUpdateInstanceSSOProvider(w http.ResponseWriter, r *http.Request) {
	var in core.UpdateInstanceSSOProviderInput
	if !readJSON(w, r, &in) {
		return
	}
	out, err := rt.cfg.Service.UpdateInstanceSSOProvider(r.Context(), r.PathValue("id"), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, out)
}

// handleDeleteInstanceSSOProvider removes an instance sign-in provider.
func (rt *Router) handleDeleteInstanceSSOProvider(w http.ResponseWriter, r *http.Request) {
	if err := rt.cfg.Service.DeleteInstanceSSOProvider(r.Context(), r.PathValue("id")); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleListSSOOptIns lists the instance providers this tenant may opt in to.
func (rt *Router) handleListSSOOptIns(w http.ResponseWriter, r *http.Request) {
	out, err := rt.cfg.Service.ListSSOOptIns(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, out, "")
}

// handleSetSSOOptIn opts this tenant in to an instance provider or changes
// its opt-in.
func (rt *Router) handleSetSSOOptIn(w http.ResponseWriter, r *http.Request) {
	var in core.SetSSOOptInInput
	if !readJSON(w, r, &in) {
		return
	}
	out, err := rt.cfg.Service.SetSSOOptIn(r.Context(), r.PathValue("id"), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, out)
}

// handleDeleteSSOOptIn opts this tenant out of an instance provider.
func (rt *Router) handleDeleteSSOOptIn(w http.ResponseWriter, r *http.Request) {
	out, err := rt.cfg.Service.DeleteSSOOptIn(r.Context(), r.PathValue("id"))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, out)
}
