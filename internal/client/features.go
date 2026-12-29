// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// ListTenantFeatures lists a tenant's feature flags.
func (c *Client) ListTenantFeatures(ctx context.Context, ref string) ([]core.TenantFeature, error) {
	return listAll[core.TenantFeature](ctx, c, routePath(wire.RouteTenantFeatures, "ref", tenantRef(ref)), nil)
}

// SetTenantFeature turns a feature flag on or off for a tenant.
func (c *Client) SetTenantFeature(ctx context.Context, ref string, name core.Feature, in core.SetTenantFeatureInput) (*core.TenantFeature, error) {
	return call[core.TenantFeature](ctx, c, http.MethodPut,
		routePath(wire.RouteTenantFeature, "ref", tenantRef(ref), "name", string(name)), nil, in)
}

// UnsetTenantFeature clears a tenant's override of a feature flag.
func (c *Client) UnsetTenantFeature(ctx context.Context, ref string, name core.Feature) error {
	return callVoid(ctx, c, http.MethodDelete,
		routePath(wire.RouteTenantFeature, "ref", tenantRef(ref), "name", string(name)), nil, nil)
}
