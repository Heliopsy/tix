// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
)

func TestTheTokenFormOffersAVisibilityModeOnlyWhileItIsOn(t *testing.T) {
	m, svc := accountModel(t)
	for _, f := range TokenForm(m.actor, false).Fields {
		if f.Key == "visibility" {
			t.Fatal("with agent visibility off the token form offers a mode")
		}
	}
	m.form = TokenForm(m.actor, true)
	if got := m.form.Value("visibility"); got != string(core.VisibilityGrant) {
		t.Fatalf("the form proposes %q, want grant", got)
	}
	m, _ = fill(t, m, map[string]string{"name": "queue-1", "preset": "Agent", "visibility": "claimable"})
	if m.acct.picker == nil {
		t.Fatal("the token form did not open the scope picker")
	}
	if heading := m.acct.picker.Lines()[0].Text; !strings.Contains(heading, "claimable tasks only") {
		t.Errorf("the picker heading reads %q", heading)
	}
	m, cmd := m.reduce(pressKey("enter"))
	drainAccount(t, m, cmd)
	if len(svc.createdTokens) != 1 || svc.createdTokens[0].Visibility != core.VisibilityClaimable {
		t.Fatalf("CreateToken got %+v, want a claimable token", svc.createdTokens)
	}
}

func TestATokenSummarySaysItsVisibilityMode(t *testing.T) {
	now := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	tok := core.APIToken{Scopes: []core.Scope{core.ScopeTaskRead}, Visibility: core.VisibilityAssigned}
	if got := TokenSummary(tok, now, output.TimeStyle{}); !strings.Contains(got, "sees assigned tasks only") {
		t.Errorf("summary = %q, want it to name the mode", got)
	}
	tok.Visibility = ""
	if got := TokenSummary(tok, now, output.TimeStyle{}); strings.Contains(got, "sees") {
		t.Errorf("summary = %q for a token without a mode", got)
	}
}
