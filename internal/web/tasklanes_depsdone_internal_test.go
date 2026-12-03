// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"slices"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/service"
)

// A lane offers no tick or status move across an edge that requires done
// dependencies for a task that still waits, and offers both for one that
// does not.
func TestLanesLockTheRuleOnlyForABlockedTask(t *testing.T) {
	t.Parallel()
	member := holds(core.ScopeTaskTransition)
	def := service.BuiltinWorkflow()
	for i, tr := range def.Transitions {
		if tr.To == "done" {
			def.Transitions[i].RequiresDependenciesDone = true
		}
	}
	routes, _, locked := tickRoutes(def, "doing", member, false, true)
	if len(routes) != 0 || locked.Key != "finishing it waits on open dependencies" {
		t.Errorf("blocked tick = %v, %q; want locked on open dependencies", routes, locked.Key)
	}
	if !slices.Contains(lockKeys, locked.Key) {
		t.Errorf("lock reason %q is not in lockKeys, so no catalog test sees it", locked.Key)
	}
	for _, r := range statusMoves(def, "doing", member, true) {
		if r.To.Key == "done" {
			t.Errorf("a blocked task is offered %s", r.Value())
		}
	}
	if routes, _, locked := tickRoutes(def, "doing", member, false, false); len(routes) != 1 || locked.Key != "" {
		t.Errorf("unblocked tick = %v, %q; want the route to done", routes, locked.Key)
	}
}

// Two workflows that differ only in the rule are not one board: a drop legal
// in one project would be refused in the other.
func TestTheBoardShapeComparesTheRule(t *testing.T) {
	t.Parallel()
	gated := service.BuiltinWorkflow()
	gated.Transitions[0].RequiresDependenciesDone = true
	if workflowShape(gated) == workflowShape(service.BuiltinWorkflow()) {
		t.Error("a workflow requiring done dependencies has the same board shape as one that does not")
	}
}
