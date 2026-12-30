// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// ListInstanceSSOProviders lists the instance sign-in providers.
func (c *Client) ListInstanceSSOProviders(ctx context.Context) ([]core.InstanceSSOProvider, error) {
	return listAll[core.InstanceSSOProvider](ctx, c, wire.RouteInstanceSSOProviders, nil)
}

// GetInstanceSSOProvider returns one instance sign-in provider.
func (c *Client) GetInstanceSSOProvider(ctx context.Context, ref string) (*core.InstanceSSOProvider, error) {
	return call[core.InstanceSSOProvider](ctx, c, http.MethodGet, routePath(wire.RouteInstanceSSOProvider, "id", ref), nil, nil)
}

// CreateInstanceSSOProvider adds an instance sign-in provider.
func (c *Client) CreateInstanceSSOProvider(ctx context.Context, in core.CreateInstanceSSOProviderInput,
) (*core.InstanceSSOProvider, error) {
	return call[core.InstanceSSOProvider](ctx, c, http.MethodPost, wire.RouteInstanceSSOProviders, nil, in)
}

// UpdateInstanceSSOProvider changes an instance sign-in provider.
func (c *Client) UpdateInstanceSSOProvider(ctx context.Context, ref string, in core.UpdateInstanceSSOProviderInput,
) (*core.InstanceSSOProvider, error) {
	return call[core.InstanceSSOProvider](ctx, c, http.MethodPatch, routePath(wire.RouteInstanceSSOProvider, "id", ref), nil, in)
}

// DeleteInstanceSSOProvider removes an instance sign-in provider.
func (c *Client) DeleteInstanceSSOProvider(ctx context.Context, ref string) error {
	return callVoid(ctx, c, http.MethodDelete, routePath(wire.RouteInstanceSSOProvider, "id", ref), nil, nil)
}

// ListSSOOptIns lists the instance providers this tenant may opt in to.
func (c *Client) ListSSOOptIns(ctx context.Context) ([]core.SSOOptIn, error) {
	return listAll[core.SSOOptIn](ctx, c, wire.RouteSSOOptIns, nil)
}

// SetSSOOptIn opts this tenant in to an instance provider or changes its opt-in.
func (c *Client) SetSSOOptIn(ctx context.Context, ref string, in core.SetSSOOptInInput) (*core.SSOOptIn, error) {
	return call[core.SSOOptIn](ctx, c, http.MethodPut, routePath(wire.RouteSSOOptIn, "id", ref), nil, in)
}

// DeleteSSOOptIn opts this tenant out of an instance provider.
func (c *Client) DeleteSSOOptIn(ctx context.Context, ref string) (*core.SSOOptOut, error) {
	return call[core.SSOOptOut](ctx, c, http.MethodDelete, routePath(wire.RouteSSOOptIn, "id", ref), nil, nil)
}
