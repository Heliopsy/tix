// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// An invite that sets a password is checked again when it is used: an account
// that joined another tenant after the invite was written now has a password
// that reaches that tenant too, so the link is no longer this tenant's to give.
func TestAnInviteCannotSetThePasswordOfAnAccountThatJoinedAnotherTenant(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	otherTenantActor(t, l)
	global, _ := globalAdmin(t, l, admin, "root@acme.test")
	issued := invite(t, l, admin, core.CreateInviteInput{Email: "xavier@example.com", Role: core.RoleMember})
	if _, err := l.AddTenantMember(global, "other", core.AddTenantMemberInput{Email: "xavier@example.com"}); err != nil {
		t.Fatalf("adding xavier to the other tenant: %v", err)
	}

	result, err := l.AcceptInvite(loginContext(scope), issued.Token, core.AcceptInviteInput{Password: changedPassword})
	if err == nil || (result != nil && result.Session != nil) {
		t.Fatalf("AcceptInvite = %+v, %v; want a refusal", result, err)
	}
	if hash := storedPasswordHash(t, l, "xavier@example.com"); hash != "" {
		t.Fatal("the invite set a password on an account that belongs to another tenant")
	}
	if _, err := l.ReissueInvite(authContext(admin), issued.ID, core.ReissueInviteInput{}); !core.IsKind(err, core.KindConflict) {
		t.Errorf("ReissueInvite = %v, want conflict", err)
	}
}

// Accepting an invite is a password sign-in, so a tenant that signs in through
// single sign-on only refuses it as it refuses the sign-in form.
func TestAcceptingAnInviteHonoursPasswordSignInDisabled(t *testing.T) {
	l, _, scope, admin := newLocal(t)
	issued := invite(t, l, admin, core.CreateInviteInput{Email: "ada@example.com", Role: core.RoleMember})
	ctx := context.Background()
	if err := l.store.Unscoped(ctx, func(u store.UnscopedTx) error {
		tenant, err := u.GetTenantByID(ctx, scope.TenantID)
		if err != nil {
			return err
		}
		tenant.PasswordLogin = core.PasswordLoginDisabled
		return u.UpdateTenant(ctx, tenant)
	}); err != nil {
		t.Fatalf("disabling password sign-in: %v", err)
	}

	result, err := l.AcceptInvite(loginContext(scope), issued.Token, core.AcceptInviteInput{Password: changedPassword})
	if !core.IsKind(err, core.KindForbidden) {
		t.Fatalf("AcceptInvite = %+v, %v; want forbidden", result, err)
	}
	if hash := storedPasswordHash(t, l, "ada@example.com"); hash != "" {
		t.Fatal("a refused acceptance set a password")
	}
}
