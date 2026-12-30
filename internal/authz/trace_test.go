// SPDX-License-Identifier: AGPL-3.0-or-later

package authz

import (
	"fmt"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// explainActors are actors narrowed in every way the policy reads.
func explainActors() map[string]*core.Actor {
	pinned := scopeActor(core.ScopeAll)
	pinned.ProjectID = projA
	pinnedB := scopeActor(core.ScopeAll)
	pinnedB.ProjectID = projB
	granted := roleActor(core.RoleViewer)
	granted.Projects = core.ProjectScopes{projA: core.ProjectRoleManager.Scopes()}
	hidden := roleActor(core.RoleMember)
	hidden.Projects = core.ProjectScopes{projA: {}}
	low := roleActor(core.RoleMember)
	low.Levels = &core.LevelCeilings{Default: core.LevelInternal}
	narrowed := scopeActor(core.ScopeAll)
	narrowed.Sight = core.NewSight(tenantA, narrowed.ID, core.VisibilityAssigned)
	everything := roleActor(core.RoleMember)
	everything.Levels = &core.LevelCeilings{Default: core.LevelPublic}
	everything.Projects = core.ProjectScopes{projA: {}}
	everything.Sight = core.NewSight(tenantA, everything.ID, core.VisibilityClaimable)
	everything.ProjectID = projB
	return map[string]*core.Actor{
		"admin": roleActor(core.RoleAdmin), "member": roleActor(core.RoleMember), "viewer": roleActor(core.RoleViewer),
		"none": roleActor(""), "read token": scopeActor(core.ScopeTaskRead), "pinned": pinned, "pinned elsewhere": pinnedB,
		"granted": granted, "hidden": hidden, "low ceiling": low, "assigned": narrowed, "everything": everything,
		"other tenant": {ID: "x", TenantID: tenantB, Role: core.RoleAdmin},
	}
}

// explainResources are resources reaching every branch of the policy.
func explainResources() map[string]Resource {
	theirs := core.SightFacts{AssigneeID: "someone", CreatorID: "someone"}
	return map[string]Resource{
		"tenant":         {TenantID: tenantA},
		"no tenant":      {},
		"project":        resource(),
		"other project":  {TenantID: tenantA, ProjectID: projB},
		"public task":    {TenantID: tenantA, ProjectID: projA, Level: core.LevelPublic, Facts: &theirs},
		"secret task":    {TenantID: tenantA, ProjectID: projA, Level: core.LevelRestricted, Facts: &theirs},
		"assigned task":  {TenantID: tenantA, ProjectID: projA, Level: core.LevelInternal, Facts: &core.SightFacts{AssigneeID: "t1"}},
		"foreign tenant": {TenantID: tenantB, ProjectID: projA},
	}
}

func TestExplainDecidesExactlyAsCan(t *testing.T) {
	p := New()
	actions := append(Actions(), Action("no.such"))
	for an, actor := range explainActors() {
		for rn, res := range explainResources() {
			for _, action := range actions {
				name := fmt.Sprintf("%s/%s/%s", an, rn, action)
				want := p.Can(actor, action, res)
				got := p.Explain(actor, action, res)
				if fmt.Sprint(got.Err) != fmt.Sprint(want) {
					t.Errorf("%s: Explain says %v, Can says %v", name, got.Err, want)
					continue
				}
				if want == nil || !core.IsKind(want, core.KindForbidden) {
					continue
				}
				first := firstRefusal(got.Steps)
				if first == nil || fmt.Sprint(first.Err) != fmt.Sprint(want) {
					t.Errorf("%s: the first refusing step is %+v, Can refused with %v", name, first, want)
				}
			}
		}
	}
}

func TestExplainListsEveryRefusalNotOnlyTheFirst(t *testing.T) {
	everything := explainActors()["everything"]
	res := explainResources()["secret task"]
	d := New().Explain(everything, ActionTaskRead, res)
	var kinds []StepKind
	for _, s := range d.Steps {
		if s.Err != nil {
			kinds = append(kinds, s.Kind)
		}
	}
	want := []StepKind{StepPin, StepLevel, StepVisibility, StepProject, StepProjectRole}
	if fmt.Sprint(kinds) != fmt.Sprint(want) {
		t.Fatalf("refusing steps %v, want %v", kinds, want)
	}
	if d.Err == nil || d.Err.Error() != d.Steps[0].Err.Error() {
		t.Fatalf("the verdict %v is not the first refusal %v", d.Err, d.Steps[0].Err)
	}
}

func TestExplainRecordsWhatAllowed(t *testing.T) {
	granted := explainActors()["granted"]
	d := New().Explain(granted, ActionTaskUpdate, explainResources()["public task"])
	if d.Err != nil {
		t.Fatalf("refused: %v", d.Err)
	}
	last := d.Steps[len(d.Steps)-1]
	if last.Kind != StepProjectRole || !last.Allowed || !last.Final {
		t.Fatalf("the deciding step is %+v, want the project role allowing", last)
	}
}

func firstRefusal(steps []Step) *Step {
	for i := range steps {
		if steps[i].Err != nil {
			return &steps[i]
		}
	}
	return nil
}
