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
	people, err := tokenPeople(ctx, tx, actor)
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
	tokenCap, err := tx.TokenCeiling(ctx, actor.TokenID)
	if err != nil {
		return nil, true, err
	}
	if tokenCap != "" {
		out = out.Cap(tokenCap)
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
	role, err := memberRole(ctx, tx, actorID)
	if err != nil {
		return nil, err
	}
	if role == "" {
		role = fallback
	}
	if role == core.RoleAdmin {
		return nil, nil
	}
	tenant, err := tx.MemberCeiling(ctx, actorID)
	if err != nil {
		return nil, err
	}
	if tenant == "" {
		tenant = roleCeiling(roles, role)
	}
	st, err := tx.ProjectStanding(ctx, actorID)
	if err != nil {
		return nil, err
	}
	return grantCeilings(tenant, st), nil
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
		if c, ok := st.DirectCeilings[id]; ok {
			out.Projects[id] = c
		}
	}
	for id := range st.Groups {
		if _, direct := st.Direct[id]; direct {
			continue
		}
		best, set := st.GroupCeilings[id]
		if !set || st.GroupInherits[id] && tenant.Rank() > best.Rank() {
			best = tenant
		}
		out.Projects[id] = best
	}
	return out.Normal()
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
