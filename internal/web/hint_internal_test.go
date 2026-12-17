// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"fmt"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func TestTheScopeHintIsOnlyForARefusalNamingAScope(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want string
	}{
		{"a scope refusal", core.Forbidden("needs task:write").WithDetail("action", "task.update").WithDetail("scope", "task:write"), hintScope},
		{"a wrapped scope refusal", fmt.Errorf("saving: %w", core.Forbidden("needs task:write").WithDetail("scope", "task:write")), hintScope},
		{"a single sign-on session that stays in its tenant", core.Forbidden("stays in its tenant").
			WithDetail(core.DetailReason, reasonSSOSessionConfined).WithDetail("tenant", "other"), ""},
		{"a second factor owed", core.Forbidden("requires a second factor").WithDetail(core.DetailReason, "second_factor_required"), ""},
		{"a refusal naming nothing", core.Forbidden("the tenant is taken from the signed-in session"), ""},
		{"a conflict", core.Conflict("changed"), hintReload},
		{"not found", core.NotFound("task"), ""},
	}
	for _, c := range cases {
		if got := hintFor(c.err); got != c.want {
			t.Errorf("hint for %s = %q, want %q", c.name, got, c.want)
		}
	}
}
