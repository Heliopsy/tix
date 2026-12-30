// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

func TestTheExplanationScreenAnswersAndIsOfferedToThoseWhoMayAsk(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	carol := seedActor(t, f.store, f.tenantA.ID, "carol", core.RoleMember)
	if err := f.store.Update(context.Background(), core.TenantScope{TenantID: f.tenantA.ID}, func(tx store.Tx) error {
		return tx.AddMember(context.Background(), &core.Membership{ActorID: carol.ID, Role: core.RoleMember})
	}); err != nil {
		t.Fatal(err)
	}
	task, err := f.svc.CreateTask(f.ctx(), core.CreateTaskInput{ProjectRef: "infra", Title: "rotate keys"})
	if err != nil {
		t.Fatal(err)
	}
	alice := f.as("alice")
	href := `href="/access/explain?target=` + task.Ref + `"`
	if prop := between(t, alice.page("/tasks/"+task.Ref), `data-prop="explain"`, "</div>"); !strings.Contains(prop, href) {
		t.Errorf("the task screen offers an admin no explanation:\n%s", prop)
	}
	member := f.as("member:" + carol.ID)
	if page := member.page("/tasks/" + task.Ref); strings.Contains(page, `data-prop="explain"`) {
		t.Error("the task screen offers a member who manages nothing an explanation of others")
	}
	links := between(t, alice.page("/actors/"+carol.ID), `class="plain actorlinks"`, "</ul>")
	if !strings.Contains(links, `href="/access/explain?subject=carol"`) {
		t.Errorf("the actor screen offers an admin no explanation:\n%s", links)
	}
	if links := between(t, member.page("/actors/"+f.actorA.ID), `class="plain actorlinks"`, "</ul>"); strings.Contains(links, "/access/explain") {
		t.Errorf("the actor screen offers a member an explanation of a colleague:\n%s", links)
	}

	answer := alice.page("/access/explain?subject=carol&target=" + task.Ref + "&action=update")
	verdict := between(t, answer, `class="explainverdict`, "</p>")
	if !strings.Contains(verdict, "verdict-allowed") || !strings.Contains(verdict, "task.update") {
		t.Errorf("the verdict reads:\n%s", verdict)
	}
	if factors := between(t, answer, `<ol class="explainfactors">`, "</ol>"); strings.Count(factors, `<li class="factor`) < 5 {
		t.Errorf("the factors are not listed:\n%s", factors)
	}
	if !strings.Contains(answer, `href="/tasks/`+task.Ref+`" data-way-back`) {
		t.Error("the answer has no way back to the task")
	}

	refused := member.get("/access/explain?subject=alice&target=" + task.Ref)
	body := readAll(t, refused)
	wantStatus(t, refused, http.StatusForbidden)
	if section := between(t, body, `aria-labelledby="explain-error"`, "</section>"); !strings.Contains(section, "tenant admin") {
		t.Errorf("a refused question does not say why:\n%s", section)
	}
	missing := alice.get("/access/explain?target=infra-999")
	_ = readAll(t, missing)
	wantStatus(t, missing, http.StatusNotFound)
}
