// SPDX-License-Identifier: AGPL-3.0-or-later

package sql

import (
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

func TestSightPredicateNamesEveryModeThatApplies(t *testing.T) {
	now := time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	text := func(t time.Time) any { return TimeText(t) }
	if cond, args := SightPredicate("tasks.id", nil, text, false); cond != "" || args != nil {
		t.Errorf("a nil sight adds %q %v", cond, args)
	}
	cases := []struct {
		name     string
		modes    []core.VisibilityMode
		optional bool
		has, not []string
	}{
		{"claimable", []core.VisibilityMode{core.VisibilityClaimable}, false,
			[]string{"st.completed_at IS NULL", "st.snoozed_until", "sdep.completed_at IS NULL"}, []string{"assignee_actor_id"}},
		{"assigned", []core.VisibilityMode{core.VisibilityAssigned}, false,
			[]string{"st.assignee_actor_id = ?"}, []string{"snoozed_until"}},
		{"both, about at most one task", []core.VisibilityMode{core.VisibilityClaimable, core.VisibilityAssigned}, true,
			[]string{"st.assignee_actor_id = ?", "st.snoozed_until", "task_id IS NULL OR task_id = ''"}, nil},
	}
	for _, tc := range cases {
		sight := core.NewSight("tenant", "me", tc.modes...).At(now)
		col := "tasks.id"
		if tc.optional {
			col = "task_id"
		}
		cond, args := SightPredicate(col, sight, text, tc.optional)
		for _, want := range append([]string{"st.tenant_id = ?", "st.claimed_by_actor_id = ?", "st.creator_actor_id = ?"}, tc.has...) {
			if !strings.Contains(cond, want) {
				t.Errorf("%s: %q lacks %q", tc.name, cond, want)
			}
		}
		for _, unwanted := range tc.not {
			if strings.Contains(cond, unwanted) {
				t.Errorf("%s: %q holds %q", tc.name, cond, unwanted)
			}
		}
		if n := strings.Count(cond, "?"); n != len(args) {
			t.Errorf("%s: %d placeholders and %d arguments", tc.name, n, len(args))
		}
		if args[0] != "tenant" {
			t.Errorf("%s: the subquery is scoped to %v", tc.name, args[0])
		}
	}
	b := MustNew(SQLite, core.TenantScope{TenantID: "tenant"}, "tasks")
	before, _ := b.SelectQuery()
	b.WhereInSight("tasks.id", nil, text, false)
	if after, _ := b.SelectQuery(); after != before {
		t.Errorf("a nil sight changed the query to %q", after)
	}
	b.WhereInSight("tasks.id", core.NewSight("tenant", "me", core.VisibilityAssigned).At(now), text, false)
	if after, _ := b.SelectQuery(); !strings.Contains(after, "SELECT st.id FROM tasks st") {
		t.Errorf("WhereInSight added nothing: %q", after)
	}
}
