// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"context"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// seedMember is seedPerson made a member of the tenant with the role, as
// user administration leaves a person.
func seedMember(t *testing.T, f *fixture, handle string, role core.Role) core.Actor {
	t.Helper()
	actor := seedPerson(t, f.store, f.tenantA.ID, handle, handle+"@example.com", role)
	ctx := context.Background()
	if err := f.store.Update(ctx, core.TenantScope{TenantID: f.tenantA.ID}, func(tx store.Tx) error {
		return tx.AddMember(ctx, &core.Membership{TenantID: f.tenantA.ID, ActorID: actor.ID, Role: role})
	}); err != nil {
		t.Fatalf("making %s a member: %v", handle, err)
	}
	return actor
}

// A member creates an agent in the browser, owns it, and issues and lists its
// tokens beside their own, without seeing anybody else's.
func TestAMemberRunsTheirOwnAgentInTheBrowser(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	mo := seedMember(t, f, "mo", core.RoleMember)
	_, carols := seedOtherActorsToken(t, f, "carol", "carols-agent")
	b := f.as("member:" + mo.ID)

	if page := b.page("/actors"); !strings.Contains(page, `data-dlg-open="agent-new"`) {
		t.Fatal("a member is not offered New agent on the actors screen")
	}
	if page := f.as("viewer").page("/actors"); strings.Contains(page, `data-dlg-open="agent-new"`) {
		t.Error("a viewer is offered New agent")
	}

	resp := b.post("/actors", url.Values{"handle": {"mo-bot"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	bot, err := f.svc.GetActor(adminCtx(f), "mo-bot")
	if err != nil {
		t.Fatalf("the agent the form created: %v", err)
	}
	if bot.Kind != core.ActorAgent || bot.OwnerID != mo.ID {
		t.Fatalf("created %+v, want an agent mo owns", bot)
	}

	agentPage := b.page("/actors/" + bot.ID)
	if !strings.Contains(agentPage, ">mo<") {
		t.Errorf("the agent's screen does not name its owner")
	}
	if !strings.Contains(agentPage, "/admin/tokens?actor="+bot.ID) {
		t.Errorf("the owner is not offered the agent's tokens")
	}
	if strings.Contains(agentPage, `data-dlg-open="agent-owner"`) {
		t.Errorf("the owner is offered the hand-over only an admin may make")
	}

	resp = issueToken(t, b, url.Values{"name": {"mo-cli"}, "scopes": {"task:read"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	resp = issueToken(t, b, url.Values{"name": {"mo-bot-run"}, "scopes": {"task:read"}, "actor": {bot.ID}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)

	rows := tokenRows(t, b.page("/admin/tokens"))
	for _, want := range []string{"mo-cli", "mo-bot-run"} {
		if !strings.Contains(rows, want) {
			t.Errorf("the member's listing lacks %s:\n%s", want, rows)
		}
	}
	if strings.Contains(rows, "carols-agent") || strings.Contains(rows, carols.ID) {
		t.Errorf("the member's listing shows another person's token:\n%s", rows)
	}
	if offered := revokeControlFor(b.page("/admin/tokens"), carols.ID); offered != "" {
		t.Errorf("a revoke control is offered for another person's token:\n%s", offered)
	}

	resp = b.post("/admin/tokens/revoke", url.Values{"id": {carols.ID}})
	_ = resp.Body.Close()
	if still := tokenRows(t, f.as("alice").page("/admin/tokens")); strings.Contains(still, "tok-revoked") {
		t.Errorf("the member's forged revocation ended carol's token:\n%s", still)
	}
}
