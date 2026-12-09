// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// ListMemberships returns every tenant an account holds a membership in.
func (t *tx) ListMemberships(ctx context.Context, userID string) ([]core.AccountMembership, error) {
	if err := t.accountLookup(ctx, true); err != nil {
		return nil, err
	}
	defer func() { _ = t.accountLookup(ctx, false) }()

	q, args := sqlb.AccountMembershipsQuery(dialect, userID)
	rows, err := t.ex.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mapErr(err, "listing the memberships of user %q", userID)
	}
	defer func() { _ = rows.Close() }()
	out := []core.AccountMembership{}
	for rows.Next() {
		var m core.AccountMembership
		if err := rows.Scan(&m.TenantID, &m.TenantKey, &m.TenantName, &m.ActorID, &m.Handle, &m.Role, &m.Host, &m.Icon, &m.IconName, &m.IconImage); err != nil {
			return nil, mapErr(err, "scanning a membership")
		}
		out = append(out, m)
	}
	return out, mapRowsErr(rows, "listing memberships")
}

// ListAccounts lists the people of every live tenant, one row per membership.
func (t *tx) ListAccounts(ctx context.Context, in store.AccountQuery) ([]core.TenantAccount, error) {
	if err := t.accountLookup(ctx, true); err != nil {
		return nil, err
	}
	defer func() { _ = t.accountLookup(ctx, false) }()

	q, args := sqlb.AccountsQuery(dialect, in.Handle, in.AfterHandle, in.AfterActor, in.Limit)
	rows, err := t.ex.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mapErr(err, "listing accounts")
	}
	defer func() { _ = rows.Close() }()
	out := []core.TenantAccount{}
	for rows.Next() {
		var a core.TenantAccount
		if err := rows.Scan(&a.UserID, &a.Email, &a.DisplayName, &a.ActorID, &a.Handle, &a.TenantKey, &a.TenantName); err != nil {
			return nil, mapErr(err, "scanning an account")
		}
		out = append(out, a)
	}
	return out, mapRowsErr(rows, "listing accounts")
}

// accountLookup raises or lowers the flag accountLookupPolicy reads. It is
// transaction-local, so it cannot outlive the listing that raised it, and this
// is deliberately the only place in the tree that writes it.
func (t *tx) accountLookup(ctx context.Context, on bool) error {
	value := ""
	if on {
		value = accountLookupOn
	}
	if _, err := t.ex.ExecContext(ctx,
		`SELECT set_config($1, $2, true)`, accountLookupSetting, value); err != nil {
		return mapErr(err, "admitting the membership listing")
	}
	return nil
}
