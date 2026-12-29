// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
)

// featureRoutes are the feature flags screen and its actions.
func (h *handler) featureRoutes() []route {
	return []route{
		get(RouteFeatures, "features.html", h.showFeatures, "ListTenantFeatures"),
		post(RouteFeatureSet, h.setFeature, "SetTenantFeature"),
		post(RouteFeatureUnset, h.unsetFeature, "UnsetTenantFeature"),
	}
}

// featuresView is what the feature flags screen draws.
type featuresView struct {
	Features []core.TenantFeature
}

// showFeatures draws every declared flag as it stands for the tenant.
func (h *handler) showFeatures(w http.ResponseWriter, r *http.Request) error {
	features, err := h.svc.ListTenantFeatures(r.Context(), "")
	if err != nil {
		return err
	}
	return h.render(w, r, "features.html", "Feature flags", featuresView{Features: features})
}

// setFeature turns one flag on or off for the tenant.
func (h *handler) setFeature(w http.ResponseWriter, r *http.Request) error {
	on := field(r, "enabled") == "on"
	if _, err := h.svc.SetTenantFeature(r.Context(), "", core.Feature(field(r, "name")),
		core.SetTenantFeatureInput{Enabled: on}); err != nil {
		return err
	}
	if on {
		redirect(w, r, RouteFeatures, "feature flag turned on")
	} else {
		redirect(w, r, RouteFeatures, "feature flag turned off")
	}
	return nil
}

// unsetFeature clears the tenant's setting of one flag.
func (h *handler) unsetFeature(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.UnsetTenantFeature(r.Context(), "", core.Feature(field(r, "name"))); err != nil {
		return err
	}
	redirect(w, r, RouteFeatures, "feature flag follows the instance default")
	return nil
}
