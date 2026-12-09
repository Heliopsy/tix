// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// accountSort is the one ordering the listing of every tenant's people has.
const accountSort = "handle"

// maxHandleMatches is how many of the accounts sharing a handle a refusal
// names. Past it the reader is better served by typing the address.
const maxHandleMatches = 5

// ListAccounts lists the people of every live tenant, one row per membership,
// for a global admin.
func (l *Local) ListAccounts(ctx context.Context, f core.AccountFilter) ([]core.TenantAccount, string, error) {
	if _, err := l.authorizeGlobal(ctx); err != nil {
		return nil, "", err
	}
	page, err := f.Page.Normalize()
	if err != nil {
		return nil, "", err
	}
	if page.Sort != "" && page.Sort != accountSort {
		return nil, "", core.Invalid("accounts are listed by handle only, not by %q", page.Sort)
	}
	if page.Direction != core.Ascending {
		return nil, "", core.Invalid("accounts are listed in ascending order only")
	}
	cursor, err := core.DecodeCursor(page.Cursor)
	if err != nil {
		return nil, "", err
	}
	if err := cursor.CheckOrdering(accountSort, core.Ascending); err != nil {
		return nil, "", err
	}
	out, err := l.accounts(ctx, store.AccountQuery{
		Handle:      strings.ToLower(strings.TrimSpace(f.Handle)),
		AfterHandle: cursor.SortValue, AfterActor: cursor.ID, Limit: page.Limit,
	})
	if err != nil {
		return nil, "", err
	}
	next := ""
	if len(out) == page.Limit {
		last := out[len(out)-1]
		next = core.Cursor{SortValue: last.Handle, ID: last.ActorID, Sort: accountSort, Direction: core.Ascending}.Encode()
	}
	return out, next, nil
}

// accounts reads one page of every tenant's people.
func (l *Local) accounts(ctx context.Context, q store.AccountQuery) ([]core.TenantAccount, error) {
	var out []core.TenantAccount
	err := l.store.ViewUnscoped(ctx, func(u store.UnscopedTx) error {
		var err error
		out, err = u.ListAccounts(ctx, q)
		return err
	})
	return out, err
}

// resolveAdminHandles replaces each first admin named by a handle with the
// address of the one account holding that handle, which also keeps the handle
// in the new tenant unless another was given. Handles are unique only within
// a tenant, so a handle held by several accounts is refused with each of them
// named, and one held by none is refused with the way to create the person.
func (l *Local) resolveAdminHandles(ctx context.Context, in []core.TenantAdminInput) ([]core.TenantAdminInput, error) {
	out := slices.Clone(in)
	for i, a := range out {
		if !a.ByHandle() {
			continue
		}
		handle := strings.ToLower(strings.TrimSpace(a.Email))
		rows, err := l.accounts(ctx, store.AccountQuery{Handle: handle, Limit: core.MaxPageLimit})
		if err != nil {
			return nil, err
		}
		holders := distinctAccounts(rows)
		switch len(holders) {
		case 0:
			return nil, core.OnAdmin(core.Invalid("no account has the handle %s; give an email address to create one",
				handle), i)
		case 1:
			out[i].Email = holders[0].Email
			if strings.TrimSpace(out[i].Handle) == "" {
				out[i].Handle = strings.ToLower(holders[0].Handle)
			}
		default:
			return nil, core.OnAdmin(core.Invalid("the handle %s belongs to %d accounts: %s; give the email "+
				"address of the one you mean", handle, len(holders), describeHolders(holders)), i)
		}
	}
	return out, nil
}

// distinctAccounts keeps the first row of each account, so a person holding
// the same handle in several tenants counts once.
func distinctAccounts(rows []core.TenantAccount) []core.TenantAccount {
	seen := map[string]bool{}
	var out []core.TenantAccount
	for _, r := range rows {
		if !seen[r.UserID] {
			seen[r.UserID] = true
			out = append(out, r)
		}
	}
	return out
}

// describeHolders names the accounts sharing a handle by address and tenant,
// at most maxHandleMatches of them.
func describeHolders(holders []core.TenantAccount) string {
	names := make([]string, 0, maxHandleMatches)
	for _, h := range holders[:min(len(holders), maxHandleMatches)] {
		names = append(names, fmt.Sprintf("%s (%s)", h.Email, h.TenantKey))
	}
	text := strings.Join(names, ", ")
	if extra := len(holders) - len(names); extra > 0 {
		text += fmt.Sprintf(" and %d more", extra)
	}
	return text
}
