// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// visibilityOn turns agent visibility on for the fixture's tenant.
func visibilityOn(t *testing.T, f *fixture) {
	t.Helper()
	if _, err := f.svc.SetTenantFeature(f.ctx(), "", core.FeatureAgentVisibility, core.SetTenantFeatureInput{Enabled: true}); err != nil {
		t.Fatal(err)
	}
}

func TestTheAgentScreenSetsAVisibilityModeOnlyWhileTheFlagIsOn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	agent, err := f.svc.CreateAgent(f.ctx(), core.CreateAgentInput{Handle: "triage-bot"})
	if err != nil {
		t.Fatal(err)
	}
	b := f.as("alice")
	path := "/actors/" + agent.ID
	if page := b.page(path); strings.Contains(page, `action="`+path+`/visibility"`) || strings.Contains(page, `class="agent-visibility"`) {
		t.Fatal("with the flag off the agent screen draws a visibility mode")
	}
	if page := b.page("/actors"); strings.Contains(page, `id="agent-new-visibility"`) {
		t.Fatal("with the flag off the new agent dialog offers a mode")
	}
	visibilityOn(t, f)
	page := b.page(path)
	form := between(t, page, `action="`+path+`/visibility"`, "</form>")
	if !strings.Contains(form, `name="visibility"`) || !strings.Contains(form, `value="assigned"`) {
		t.Fatalf("the visibility dialog has no mode picker:\n%s", form)
	}
	refused := b.postFrom(path, path+"/visibility", url.Values{"visibility": {"mine"}})
	body := readAll(t, refused)
	if refused.StatusCode != http.StatusBadRequest || !strings.Contains(body, `id="agent-visibility-mode"`) {
		t.Errorf("an unknown mode answered %d without the dialog", refused.StatusCode)
	}
	resp := b.postFrom(path, path+"/visibility", url.Values{"visibility": {"assigned"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	got, err := f.svc.GetActor(f.ctx(), agent.ID)
	if err != nil || got.Visibility != core.VisibilityAssigned {
		t.Fatalf("after saving the agent is %v, %q", err, got.Visibility)
	}
	if fact := between(t, b.page(path), `class="agent-visibility"`, "</dd>"); !strings.Contains(fact, "assigned") {
		t.Errorf("the agent's facts do not say its mode:\n%s", fact)
	}
	if page := b.page("/actors"); !strings.Contains(page, `id="agent-new-visibility"`) {
		t.Error("with the flag on the new agent dialog offers no mode")
	}
	resp = b.postFrom("/actors", "/actors", url.Values{"handle": {"queue-bot"}, "visibility": {"claimable"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	if made, err := f.svc.GetActor(f.ctx(), "queue-bot"); err != nil || made.Visibility != core.VisibilityClaimable {
		t.Errorf("the agent the dialog created is %v, %+v", err, made)
	}
}

func TestTheTokenFormCarriesAVisibilityModeWhileTheFlagIsOn(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	if page := b.page("/admin/tokens"); strings.Contains(page, `id="token-visibility"`) {
		t.Fatal("with the flag off the token form offers a mode")
	}
	visibilityOn(t, f)
	if page := b.page("/admin/tokens"); !strings.Contains(page, `id="token-visibility"`) {
		t.Fatal("with the flag on the token form offers no mode")
	}
	resp := b.postFrom("/admin/tokens", "/admin/tokens", url.Values{"name": {"queue"}, "scopes": {"task:read"},
		"expires": {"30d"}, "visibility": {"claimable"}})
	_ = resp.Body.Close()
	wantStatus(t, resp, http.StatusSeeOther)
	row := between(t, b.page("/admin/tokens"), ">queue", "</tr>")
	if !strings.Contains(row, `class="chip tok-visibility"`) {
		t.Errorf("the token row does not say its mode:\n%s", row)
	}
}
