// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// ListAudit returns one page of audit entries.
func (c *Client) ListAudit(ctx context.Context, f core.AuditFilter) ([]core.AuditEntry, string, error) {
	q := pageQuery(f.Page)
	if f.Expr != "" {
		q.Set("filter", f.Expr)
	}
	if f.SubjectType != "" {
		q.Add("subject_type", f.SubjectType)
	}
	setStrings(q, "subject_type", f.SubjectTypes)
	setStrings(q, "project", f.ProjectIDs)
	setStrings(q, "task", f.TaskIDs)
	if f.Display {
		q.Set("display", "true")
	}
	if f.Fold {
		q.Set("fold", "true")
	}
	if f.SubjectID != "" {
		q.Set("subject_id", f.SubjectID)
	}
	if f.Text != "" {
		q.Set("text", f.Text)
	}
	setStrings(q, "actor_id", f.ActorIDs)
	setStrings(q, "action", f.Actions)
	for _, s := range f.Sources {
		q.Add("source", string(s))
	}
	for _, v := range f.Vias {
		q.Add("via", string(v))
	}
	setStrings(q, "token", f.Tokens)
	setTime(q, "since", f.Since)
	setTime(q, "until", f.Until)
	return list[core.AuditEntry](ctx, c, wire.RouteAudit, q)
}

// AuditFacets returns what an audit filter can be built from.
func (c *Client) AuditFacets(ctx context.Context) (*core.AuditFacets, error) {
	return call[core.AuditFacets](ctx, c, http.MethodGet, wire.RouteAuditFacets, nil, nil)
}

// Prune removes records past their retention window.
func (c *Client) Prune(ctx context.Context, in core.PruneInput) (*core.PruneResult, error) {
	return call[core.PruneResult](ctx, c, http.MethodPost, wire.RoutePrune, nil, in)
}

// GetRetention returns the tenant's retention policy.
func (c *Client) GetRetention(ctx context.Context) (*core.RetentionPolicy, error) {
	return call[core.RetentionPolicy](ctx, c, http.MethodGet, wire.RouteRetention, nil, nil)
}

// PutRetention replaces the tenant's retention policy.
func (c *Client) PutRetention(ctx context.Context, p core.RetentionPolicy) (*core.RetentionPolicy, error) {
	return call[core.RetentionPolicy](ctx, c, http.MethodPut, wire.RouteRetention, nil, p)
}
