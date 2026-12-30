// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// CreateTenant creates a tenant.
func (c *Client) CreateTenant(ctx context.Context, in core.CreateTenantInput) (*core.CreatedTenant, error) {
	return call[core.CreatedTenant](ctx, c, http.MethodPost, wire.RouteTenants, nil, in)
}

// GetTenant returns one tenant.
func (c *Client) GetTenant(ctx context.Context, ref string) (*core.Tenant, error) {
	return call[core.Tenant](ctx, c, http.MethodGet, routePath(wire.RouteTenant, "ref", tenantRef(ref)), nil, nil)
}

// GetTenantIcon fetches a tenant's uploaded icon image.
func (c *Client) GetTenantIcon(ctx context.Context, ref string) (*core.TenantIconImage, error) {
	ctx, cancel := c.withTimeout(ctx)
	defer cancel()
	req, err := c.newRequest(ctx, http.MethodGet, routePath(wire.RouteTenantIcon, "ref", tenantRef(ref)), nil, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(wire.HeaderAccept, "image/*, "+wire.ContentJSON)
	resp, err := c.send(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	data, err := io.ReadAll(io.LimitReader(resp.Body, core.MaxProjectIconBytes+1))
	if err != nil {
		return nil, core.Internal("reading the icon of tenant %q: %v", ref, err).Wrap(err)
	}
	return &core.TenantIconImage{
		ContentType: resp.Header.Get(wire.HeaderContentType),
		Digest:      strings.Trim(resp.Header.Get("ETag"), `"`),
		Data:        data,
	}, nil
}

// tenantRef renders a tenant reference for a URL.
//
// The contract lets an empty reference mean the caller's own tenant, which no
// path segment can carry, so it travels as wire.TenantSelf and the server turns
// it back. This is transport spelling, not a rule: the meaning is decided by the
// service on the other side exactly as it is for a direct caller.
func tenantRef(ref string) string {
	if strings.TrimSpace(ref) == "" {
		return wire.TenantSelf
	}
	return ref
}

// ListTenants returns one page of tenants.
func (c *Client) ListTenants(ctx context.Context, page core.Page) ([]core.Tenant, string, error) {
	return list[core.Tenant](ctx, c, wire.RouteTenants, pageQuery(page))
}

// UpdateTenant changes a tenant.
func (c *Client) UpdateTenant(ctx context.Context, ref string, in core.UpdateTenantInput) (*core.Tenant, error) {
	return call[core.Tenant](ctx, c, http.MethodPatch, routePath(wire.RouteTenant, "ref", tenantRef(ref)), nil, in)
}

// DeleteTenant removes a tenant.
func (c *Client) DeleteTenant(ctx context.Context, ref string) error {
	return callVoid(ctx, c, http.MethodDelete, routePath(wire.RouteTenant, "ref", tenantRef(ref)), nil, nil)
}

// AddDomain maps a hostname to the current tenant.
func (c *Client) AddDomain(ctx context.Context, in core.AddDomainInput) (*core.Domain, error) {
	return call[core.Domain](ctx, c, http.MethodPost, wire.RouteDomains, nil, in)
}

// ListDomains returns the tenant's domains.
func (c *Client) ListDomains(ctx context.Context) ([]core.Domain, error) {
	return listAll[core.Domain](ctx, c, wire.RouteDomains, nil)
}

// RemoveDomain unmaps a hostname.
func (c *Client) RemoveDomain(ctx context.Context, hostname string) error {
	return callVoid(ctx, c, http.MethodDelete, routePath(wire.RouteDomain, "hostname", hostname), nil, nil)
}

// UpdateDomain changes a domain of any tenant.
func (c *Client) UpdateDomain(ctx context.Context, hostname string, in core.UpdateDomainInput) (*core.Domain, error) {
	return call[core.Domain](ctx, c, http.MethodPatch, routePath(wire.RouteDomain, "hostname", hostname), nil, in)
}

// ListTenantDomains returns a named tenant's domains.
func (c *Client) ListTenantDomains(ctx context.Context, tenant string) ([]core.Domain, error) {
	return listAll[core.Domain](ctx, c, routePath(wire.RouteTenantDomains, "ref", tenantRef(tenant)), nil)
}

// ResolveDomain returns the tenant a hostname belongs to.
func (c *Client) ResolveDomain(ctx context.Context, hostname string) (*core.Tenant, error) {
	return call[core.Tenant](ctx, c, http.MethodGet, routePath(wire.RouteDomain, "hostname", hostname), nil, nil)
}

// AddMember grants an actor a role in the current tenant.
func (c *Client) AddMember(ctx context.Context, actorID string, role core.Role) (*core.Membership, error) {
	body := struct {
		ActorID string    `json:"actor_id"`
		Role    core.Role `json:"role"`
	}{ActorID: actorID, Role: role}
	return call[core.Membership](ctx, c, http.MethodPost, wire.RouteMembers, nil, body)
}

// ListMembers returns the tenant's memberships.
func (c *Client) ListMembers(ctx context.Context) ([]core.Membership, error) {
	return listAll[core.Membership](ctx, c, wire.RouteMembers, nil)
}

// RemoveMember revokes a membership.
func (c *Client) RemoveMember(ctx context.Context, actorID string) error {
	return callVoid(ctx, c, http.MethodDelete, routePath(wire.RouteMember, "actorID", actorID), nil, nil)
}

// SetMemberCeiling sets or clears one member's task access level ceiling.
func (c *Client) SetMemberCeiling(ctx context.Context, actorID string, in core.MemberCeilingInput) (*core.Membership, error) {
	return call[core.Membership](ctx, c, http.MethodPut, routePath(wire.RouteMemberCeiling, "actorID", actorID), nil, in)
}

// ListTenantUsers returns one page of a tenant's users.
func (c *Client) ListTenantUsers(ctx context.Context, tenant string, f core.UserFilter) ([]core.TenantUser, string, error) {
	return list[core.TenantUser](ctx, c, routePath(wire.RouteTenantUsers, "ref", tenantRef(tenant)), userQuery(f))
}

// userQuery is a user listing's filter as query parameters.
func userQuery(f core.UserFilter) url.Values {
	q := pageQuery(f.Page)
	setBool(q, "include_removed", f.IncludeRemoved)
	setBool(q, "without_totp", f.WithoutTOTP)
	return q
}

// CreateTenantUser creates a user in a tenant.
func (c *Client) CreateTenantUser(ctx context.Context, tenant string, in core.CreateUserInput) (*core.User, error) {
	return call[core.User](ctx, c, http.MethodPost, routePath(wire.RouteTenantUsers, "ref", tenantRef(tenant)), nil, in)
}

// GetAccountLog returns one page of the caller's account log.
func (c *Client) GetAccountLog(ctx context.Context, page core.Page) ([]core.AccountLogEntry, string, error) {
	return list[core.AccountLogEntry](ctx, c, wire.RouteAccountLog, pageQuery(page))
}

// GetAccountLogFor returns one page of an account's log, for a global admin.
func (c *Client) GetAccountLogFor(ctx context.Context, email string, page core.Page) ([]core.AccountLogEntry, string, error) {
	return list[core.AccountLogEntry](ctx, c, routePath(wire.RouteAccountLogFor, "email", email), pageQuery(page))
}

// ListAccounts returns one page of every tenant's people.
func (c *Client) ListAccounts(ctx context.Context, f core.AccountFilter) ([]core.TenantAccount, string, error) {
	q := pageQuery(f.Page)
	if f.Handle != "" {
		q.Set("handle", f.Handle)
	}
	return list[core.TenantAccount](ctx, c, wire.RouteAccounts, q)
}

// AddTenantMember adds an existing account to a tenant.
func (c *Client) AddTenantMember(ctx context.Context, tenant string, in core.AddTenantMemberInput) (*core.User, error) {
	return call[core.User](ctx, c, http.MethodPost, routePath(wire.RouteTenantMembers, "ref", tenantRef(tenant)), nil, in)
}

// UpdateTenantUser changes a user of a tenant.
func (c *Client) UpdateTenantUser(ctx context.Context, tenant, id string, in core.UpdateUserInput) (*core.User, error) {
	return call[core.User](ctx, c, http.MethodPatch,
		routePath(wire.RouteTenantUser, "ref", tenantRef(tenant), "id", id), nil, in)
}

// DeleteTenantUser deletes a user of a tenant.
func (c *Client) DeleteTenantUser(ctx context.Context, tenant, id string) error {
	return callVoid(ctx, c, http.MethodDelete, routePath(wire.RouteTenantUser, "ref", tenantRef(tenant), "id", id), nil, nil)
}
