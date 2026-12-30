// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// levelsIn reads the actor's access level ceilings through tx, and whether
// the tenant has levels on at all. The ceilings are nil while the flag is
// off and when nothing holds the actor below restricted. The combination
// rule is written down in openspec/changes/task-access-levels/design.md.
func (l *Local) levelsIn(ctx context.Context, tx store.Tx, actor *core.Actor) (*core.LevelCeilings, bool, error) {
	return l.levelsWith(ctx, tx, actor, presentedBy(tx, actor))
}

// levelsWith is levelsIn with the presented token read through tok.
func (l *Local) levelsWith(ctx context.Context, tx store.Tx, actor *core.Actor, tok *presented) (*core.LevelCeilings, bool, error) {
	if actor == nil || actor.Kind == core.ActorSystem || actor.TenantID == "" {
		return nil, false, nil
	}
	on, err := l.featureOn(ctx, tx, core.FeatureTaskAccessLevels)
	if err != nil || !on {
		return nil, false, err
	}
	roles, err := tx.RoleCeilings(ctx)
	if err != nil {
		return nil, true, err
	}
	var out *core.LevelCeilings
	if !actor.HasScope(core.ScopeTenantAdmin) {
		if out, err = memberLevels(ctx, tx, roles, actor.ID, scopeRole(actor)); err != nil {
			return nil, true, err
		}
	}
	if actor.TokenID == "" {
		return out, true, nil
	}
	people, err := tokenPeople(ctx, tx, tok)
	if err != nil {
		return nil, true, err
	}
	for _, id := range people {
		theirs, err := memberLevels(ctx, tx, roles, id, "")
		if err != nil {
			return nil, true, err
		}
		out = out.Narrow(theirs)
	}
	presented, err := tok.token(ctx)
	if err != nil {
		return nil, true, err
	}
	if presented != nil && presented.Ceiling != "" {
		out = out.Cap(presented.Ceiling)
	}
	return out, true, nil
}

// scopeRole is the tenant role an actor that is not a member reads levels
// as: a member when it may change tasks, a viewer otherwise.
func scopeRole(actor *core.Actor) core.Role {
	if actor.HasScope(core.ScopeTaskWrite) {
		return core.RoleMember
	}
	return core.RoleViewer
}

// memberLevels are the ceilings of one member, or of a non-member read as
// fallback. A tenant admin reaches every level. A person who is neither a
// member nor given a fallback reads only public tasks.
func memberLevels(ctx context.Context, tx store.Tx, roles map[core.Role]core.AccessLevel, actorID string, fallback core.Role) (*core.LevelCeilings, error) {
	mc, err := memberCeilingOf(ctx, tx, roles, actorID, fallback)
	if err != nil || mc.role == core.RoleAdmin {
		return nil, err
	}
	return grantCeilings(mc.tenant, mc.standing), nil
}

// memberCeiling is what one member's ceilings are made of: the role they
// are read as, the tenant-wide ceiling and whether their own ceiling set it,
// and the grants that replace it project by project.
type memberCeiling struct {
	role     core.Role
	tenant   core.AccessLevel
	own      bool
	standing *store.ProjectStanding
}

// memberCeilingOf reads what memberLevels combines. A tenant admin's is read
// no further than the role.
func memberCeilingOf(ctx context.Context, tx store.Tx, roles map[core.Role]core.AccessLevel, actorID string, fallback core.Role) (memberCeiling, error) {
	role, err := memberRole(ctx, tx, actorID)
	if err != nil {
		return memberCeiling{}, err
	}
	if role == "" {
		role = fallback
	}
	out := memberCeiling{role: role}
	if role == core.RoleAdmin {
		return out, nil
	}
	if out.tenant, err = tx.MemberCeiling(ctx, actorID); err != nil {
		return memberCeiling{}, err
	}
	out.own = out.tenant != ""
	if !out.own {
		out.tenant = roleCeiling(roles, role)
	}
	out.standing, err = tx.ProjectStanding(ctx, actorID)
	return out, err
}

// roleCeiling is a tenant role's ceiling: the tenant's own setting, else the
// product default. A role the scale does not know reads only public tasks.
func roleCeiling(roles map[core.Role]core.AccessLevel, role core.Role) core.AccessLevel {
	if role == core.RoleAdmin {
		return core.LevelRestricted
	}
	if l, ok := roles[role]; ok {
		return l
	}
	if l, ok := core.DefaultRoleCeilings[role]; ok {
		return l
	}
	return core.LevelPublic
}

// grantCeilings applies grants to a tenant ceiling the way grants replace a
// tenant role: the actor's own grant decides a project, else the highest of
// its groups' grants there, and a grant naming no ceiling keeps the tenant
// one.
func grantCeilings(tenant core.AccessLevel, st *store.ProjectStanding) *core.LevelCeilings {
	out := &core.LevelCeilings{Default: tenant, Projects: map[string]core.AccessLevel{}}
	for id := range st.Direct {
		if c, from := grantCeilingIn(tenant, st, id); from == ceilingFromGrant {
			out.Projects[id] = c
		}
	}
	for id := range st.Groups {
		if c, from := grantCeilingIn(tenant, st, id); from != ceilingFromTenant && from != ceilingFromDirectKeeps {
			out.Projects[id] = c
		}
	}
	return out.Normal()
}

// Where grantCeilingIn found a project's ceiling.
const (
	// ceilingFromTenant is a project no grant decides.
	ceilingFromTenant = "tenant"
	// ceilingFromGrant is the actor's own grant, naming a ceiling.
	ceilingFromGrant = "grant"
	// ceilingFromDirectKeeps is the actor's own grant, naming none.
	ceilingFromDirectKeeps = "grant-keeps"
	// ceilingFromGroup is the highest ceiling among its groups' grants.
	ceilingFromGroup = "group"
	// ceilingFromGroupKeeps is a group grant naming none, whose tenant
	// ceiling is the highest.
	ceilingFromGroupKeeps = "group-keeps"
)

// grantCeilingIn is the ceiling grants leave the actor in one project, and
// which rule decided it.
func grantCeilingIn(tenant core.AccessLevel, st *store.ProjectStanding, projectID string) (core.AccessLevel, string) {
	if _, direct := st.Direct[projectID]; direct {
		if c, ok := st.DirectCeilings[projectID]; ok {
			return c, ceilingFromGrant
		}
		return tenant, ceilingFromDirectKeeps
	}
	if _, group := st.Groups[projectID]; !group {
		return tenant, ceilingFromTenant
	}
	best, set := st.GroupCeilings[projectID]
	if !set || st.GroupInherits[projectID] && tenant.Rank() > best.Rank() {
		return tenant, ceilingFromGroupKeeps
	}
	return best, ceilingFromGroup
}

// levelOfNewTask is the level a task created now gets: public while levels
// are off, as every task stored before them is, else the project's default
// lowered to what the creator reads there.
func levelOfNewTask(ctx context.Context, tx store.Tx, actor *core.Actor, projectID string) (core.AccessLevel, error) {
	if !actor.LevelsOn {
		return core.LevelPublic, nil
	}
	def, err := tx.ProjectDefaultLevel(ctx, projectID)
	if err != nil {
		return "", err
	}
	return core.LowerLevel(def, actor.Levels.For(projectID)), nil
}
