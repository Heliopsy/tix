// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// tenantWith creates a tenant whose one admin is given, so the account holds
// a handle there.
func tenantWith(t *testing.T, l *Local, ctx context.Context, key string, admin core.TenantAdminInput) {
	t.Helper()
	if _, err := l.CreateTenant(ctx, core.CreateTenantInput{Key: key, Name: strings.ToUpper(key),
		Admins: []core.TenantAdminInput{admin}}); err != nil {
		t.Fatalf("CreateTenant(%s): %v", key, err)
	}
}

// A handle held by one account names it, as its address would. The account
// holds the handle in two tenants and still counts once, and it keeps the
// handle in the new tenant although its address would suggest another.
func TestCreateTenantNamesAnAdminByAHandleOneAccountHolds(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx, _ := globalAdmin(t, l, actor, "root@acme.test")
	tenantWith(t, l, ctx, "ho", core.TenantAdminInput{Email: "paxton@example.com", Handle: "pax"})
	tenantWith(t, l, ctx, "ho2", core.TenantAdminInput{Email: "paxton@example.com", Handle: "pax"})

	created, err := l.CreateTenant(ctx, core.CreateTenantInput{Key: "test", Name: "Test",
		Admins: []core.TenantAdminInput{{Email: "new@z09.test"}, {Email: " PAX "}}})
	if err != nil {
		t.Fatalf("CreateTenant naming the handle pax = %v, want paxton@example.com made an admin", err)
	}
	if len(created.Admins) != 2 || created.Admins[1].Email != "paxton@example.com" || created.Admins[1].Handle != "pax" {
		t.Fatalf("admins = %+v, want paxton@example.com with the handle pax second", created.Admins)
	}
	if len(created.InitialCredentials) != 1 || created.InitialCredentials[0].Email != "new@z09.test" {
		t.Errorf("credentials = %+v, want one for the new address alone", created.InitialCredentials)
	}
}

func TestCreateTenantRefusesAHandleNoAccountHolds(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx, _ := globalAdmin(t, l, actor, "root@acme.test")
	_, err := l.CreateTenant(ctx, core.CreateTenantInput{Key: "test", Name: "Test",
		Admins: []core.TenantAdminInput{{Email: "new@z09.test"}, {Email: "nobody"}}})
	if !core.IsKind(err, core.KindInvalid) {
		t.Fatalf("CreateTenant naming the handle nobody = %v, want invalid", err)
	}
	want := "no account has the handle nobody; give an email address to create one"
	if !strings.Contains(err.Error(), want) {
		t.Errorf("refusal = %q, want it to say %q", err, want)
	}
	if index, ok := core.IndexOf(err); core.FieldOf(err) != "admins" || !ok || index != 1 {
		t.Errorf("refusal names field %q, index %d (%v), want admins, 1", core.FieldOf(err), index, ok)
	}
	assertNoTenant(t, l, "test")
	assertNoUser(t, l, "new@z09.test")
}

// Handles are unique per tenant only, so two people can share one. The
// refusal names both by address and tenant so the reader can pick.
func TestCreateTenantRefusesAHandleSeveralAccountsHold(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx, _ := globalAdmin(t, l, actor, "root@acme.test")
	tenantWith(t, l, ctx, "a", core.TenantAdminInput{Email: "pax@a.test"})
	tenantWith(t, l, ctx, "b", core.TenantAdminInput{Email: "pax@b.test"})

	_, err := l.CreateTenant(ctx, core.CreateTenantInput{Key: "test", Name: "Test",
		Admins: []core.TenantAdminInput{{Email: "pax"}}})
	if !core.IsKind(err, core.KindInvalid) {
		t.Fatalf("CreateTenant naming a shared handle = %v, want invalid", err)
	}
	for _, match := range []string{"pax@a.test (a)", "pax@b.test (b)", "belongs to 2 accounts"} {
		if !strings.Contains(err.Error(), match) {
			t.Errorf("refusal = %q, want it to name %q", err, match)
		}
	}
	if index, ok := core.IndexOf(err); core.FieldOf(err) != "admins" || !ok || index != 0 {
		t.Errorf("refusal names field %q, index %d (%v), want admins, 0", core.FieldOf(err), index, ok)
	}
	assertNoTenant(t, l, "test")
}

// The handle and its account's address both name the same person, which is
// naming them twice.
func TestCreateTenantRefusesAHandleAndItsAddressTogether(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx, _ := globalAdmin(t, l, actor, "root@acme.test")
	tenantWith(t, l, ctx, "ho", core.TenantAdminInput{Email: "pax@ho.test"})
	_, err := l.CreateTenant(ctx, core.CreateTenantInput{Key: "test", Name: "Test",
		Admins: []core.TenantAdminInput{{Email: "pax@ho.test"}, {Email: "pax"}}})
	if !core.IsKind(err, core.KindInvalid) || !strings.Contains(err.Error(), "named twice") {
		t.Fatalf("CreateTenant naming pax twice = %v, want invalid", err)
	}
	if index, _ := core.IndexOf(err); index != 1 {
		t.Errorf("refusal index = %d, want 1", index)
	}
	assertNoTenant(t, l, "test")
}

func TestListAccountsReachesEveryTenantForAGlobalAdminOnly(t *testing.T) {
	l, _, _, actor := newLocal(t)
	ctx, _ := globalAdmin(t, l, actor, "root@acme.test")
	tenantWith(t, l, ctx, "a", core.TenantAdminInput{Email: "pax@a.test"})
	tenantWith(t, l, ctx, "b", core.TenantAdminInput{Email: "pax@a.test", Handle: "paxa"})
	tenantWith(t, l, ctx, "c", core.TenantAdminInput{Email: "zed@c.test"})

	var seen []string
	cursor := ""
	for range 10 {
		page, next, err := l.ListAccounts(ctx, core.AccountFilter{Page: core.Page{Limit: 2, Cursor: cursor}})
		if err != nil {
			t.Fatalf("ListAccounts: %v", err)
		}
		for _, a := range page {
			seen = append(seen, a.Handle+"@"+a.TenantKey+"="+a.Email)
		}
		if cursor = next; cursor == "" {
			break
		}
	}
	for _, want := range []string{"pax@a=pax@a.test", "paxa@b=pax@a.test", "zed@c=zed@c.test"} {
		if !strings.Contains(strings.Join(seen, " "), want) {
			t.Errorf("accounts = %v, want %s among them", seen, want)
		}
	}
	for i := 1; i < len(seen); i++ {
		if seen[i] <= seen[i-1] {
			t.Errorf("accounts = %v, want them ordered by handle and each once", seen)
			break
		}
	}

	narrowed, _, err := l.ListAccounts(ctx, core.AccountFilter{Handle: "PAXA"})
	if err != nil || len(narrowed) != 1 || narrowed[0].TenantKey != "b" {
		t.Errorf("ListAccounts(handle PAXA) = %+v, %v, want the one membership in b", narrowed, err)
	}

	if _, _, err := l.ListAccounts(tenantAdmin(t, l, actor, "ta@acme.test"), core.AccountFilter{}); !core.IsKind(err, core.KindForbidden) {
		t.Errorf("ListAccounts as a tenant admin = %v, want forbidden", err)
	}
}
