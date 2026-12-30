// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// Audit actions and events for instance providers and the tenants that opt
// in to them.
const (
	auditSSOInstanceCreate = "sso.instance.create"
	auditSSOInstanceUpdate = "sso.instance.update"
	auditSSOInstanceDelete = "sso.instance.delete"
	auditSSOOptIn          = "sso.instance.opt_in"
	auditSSOOptInMapping   = "sso.instance.mapping"
	auditSSOOptOut         = "sso.instance.opt_out"

	eventSSOInstanceChanged core.EventType = "sso.instance.changed"
	eventSSOOptInChanged    core.EventType = "sso.opt_in.changed"

	subjectSSOInstance = "sso_instance_provider"
)

// ssoInstanceSealContext binds a sealed client secret to one instance
// provider, so it opens for no tenant's own provider.
func ssoInstanceSealContext(instanceID string) string {
	return "sso-instance-provider\x00" + instanceID
}

// instanceOn reports whether the transaction's tenant has instance sign-in
// providers on.
func (l *Local) instanceOn(ctx context.Context, tx store.Tx) (bool, error) {
	return l.featureOn(ctx, tx, core.FeatureInstanceSSO)
}

// requireInstanceSSO refuses an opt-in call while the flag is off.
func (l *Local) requireInstanceSSO(ctx context.Context, tx store.Tx) error {
	on, err := l.instanceOn(ctx, tx)
	if err != nil || on {
		return err
	}
	return core.Precondition("instance sign-in providers are off for this tenant; turn on the %s feature flag first",
		core.FeatureInstanceSSO).WithDetail(core.DetailReason, "feature_off")
}

// usableProviders are the tenant's providers a sign-in may use: its own, and
// its opt-ins while the flag is on.
func (l *Local) usableProviders(ctx context.Context, tx store.Tx) ([]core.SSOProvider, error) {
	all, err := tx.ListSSOProviders(ctx)
	if err != nil {
		return nil, err
	}
	on, err := l.instanceOn(ctx, tx)
	if err != nil || on {
		return all, err
	}
	return ownProviders(all), nil
}

// instanceGroupsIn is ctx asking the store to leave out the groups instance
// providers recorded while the tenant has the flag off.
func (l *Local) instanceGroupsIn(ctx context.Context, tx store.Tx) (context.Context, error) {
	on, err := l.instanceOn(ctx, tx)
	if err != nil || on {
		return ctx, err
	}
	return store.WithoutInstanceGroups(ctx), nil
}

// ListInstanceSSOProviders lists the instance sign-in providers tenants may
// opt in to. Only a global admin may.
func (l *Local) ListInstanceSSOProviders(ctx context.Context) ([]core.InstanceSSOProvider, error) {
	actor, err := l.authorizeGlobal(ctx)
	if err != nil {
		return nil, err
	}
	var out []core.InstanceSSOProvider
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		out, err = tx.ListInstanceSSOProviders(ctx)
		return err
	}); err != nil {
		return nil, err
	}
	for i := range out {
		l.withInstanceAddress(ctx, &out[i])
	}
	return out, nil
}

// GetInstanceSSOProvider returns one instance sign-in provider by key or
// identifier. Only a global admin may.
func (l *Local) GetInstanceSSOProvider(ctx context.Context, ref string) (*core.InstanceSSOProvider, error) {
	actor, err := l.authorizeGlobal(ctx)
	if err != nil {
		return nil, err
	}
	var out *core.InstanceSSOProvider
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		out, err = lookupInstanceSSO(ctx, tx, ref)
		return err
	}); err != nil {
		return nil, err
	}
	l.withInstanceAddress(ctx, out)
	return out, nil
}

func lookupInstanceSSO(ctx context.Context, tx store.Tx, ref string) (*core.InstanceSSOProvider, error) {
	ref = strings.TrimSpace(ref)
	if ref == "" {
		return nil, core.Invalid("an instance provider key or identifier is required")
	}
	i, err := tx.GetInstanceSSOProvider(ctx, ref)
	if core.IsKind(err, core.KindNotFound) && strings.ToLower(ref) != ref {
		return tx.GetInstanceSSOProvider(ctx, strings.ToLower(ref))
	}
	return i, err
}

// withInstanceAddress fills the address to register with the provider.
func (l *Local) withInstanceAddress(ctx context.Context, i *core.InstanceSSOProvider) {
	if base := l.webBase(ctx); base != "" {
		i.RedirectURL = base + core.SSOCallbackPath
	}
}

// CreateInstanceSSOProvider adds an instance sign-in provider, an OIDC or
// GitHub client defined once that tenants opt in to. Only a global admin may.
// The client secret is sealed and never returned.
func (l *Local) CreateInstanceSSOProvider(ctx context.Context, in core.CreateInstanceSSOProviderInput,
) (*core.InstanceSSOProvider, error) {
	actor, err := l.authorizeGlobal(ctx)
	if err != nil {
		return nil, err
	}
	i := in.Provider()
	i.Normalize()
	if err := i.Validate(); err != nil {
		return nil, err
	}
	if err := l.requireSSOKey(); err != nil {
		return nil, err
	}
	secret := strings.TrimSpace(in.ClientSecret)
	if secret == "" && i.Kind == core.SSOKindGitHub {
		return nil, core.OnField(core.Invalid("a GitHub provider needs its client secret"), "client_secret")
	}
	i.ID = l.ids.New()
	if err := l.sealInstanceSecret(&i, secret); err != nil {
		return nil, err
	}
	err = l.write(ctx, actor, func(m *mutation) error {
		switch _, err := m.tx.GetInstanceSSOProvider(ctx, i.Key); {
		case err == nil:
			return core.OnField(core.Conflict("there is already an instance provider %q", i.Key), "key")
		case !core.IsKind(err, core.KindNotFound):
			return err
		}
		if err := m.tx.CreateInstanceSSOProvider(ctx, &i); err != nil {
			return err
		}
		return m.Record(auditSSOInstanceCreate, eventSSOInstanceChanged, subjectSSOInstance, i.ID, "",
			nil, i.Redacted(), map[string]any{"key": i.Key, "kind": string(i.Kind)})
	})
	if err != nil {
		return nil, err
	}
	l.withInstanceAddress(ctx, &i)
	return &i, nil
}

// UpdateInstanceSSOProvider changes an instance sign-in provider in every
// tenant that opted in to it. Only a global admin may.
func (l *Local) UpdateInstanceSSOProvider(ctx context.Context, ref string, in core.UpdateInstanceSSOProviderInput,
) (*core.InstanceSSOProvider, error) {
	actor, err := l.authorizeGlobal(ctx)
	if err != nil {
		return nil, err
	}
	var out core.InstanceSSOProvider
	err = l.write(ctx, actor, func(m *mutation) error {
		existing, err := lookupInstanceSSO(ctx, m.tx, ref)
		if err != nil {
			return err
		}
		next := in.Apply(*existing)
		next.Normalize()
		if err := next.Validate(); err != nil {
			return err
		}
		if in.ClientSecret != nil {
			secret := strings.TrimSpace(*in.ClientSecret)
			if secret == "" && next.Kind == core.SSOKindGitHub {
				return core.OnField(core.Invalid("a GitHub provider needs its client secret"), "client_secret")
			}
			next.SealedSecret, next.SecretNonce, next.SecretHint = "", "", ""
			if err := l.sealInstanceSecret(&next, secret); err != nil {
				return err
			}
		}
		if err := m.tx.UpdateInstanceSSOProvider(ctx, &next); err != nil {
			return err
		}
		out = next
		return m.Record(auditSSOInstanceUpdate, eventSSOInstanceChanged, subjectSSOInstance, next.ID, "",
			existing.Redacted(), next.Redacted(), map[string]any{"key": next.Key, "kind": string(next.Kind),
				"secret_changed": in.ClientSecret != nil})
	})
	if err != nil {
		return nil, err
	}
	l.forgetSSOIssuer(out.Issuer)
	l.withInstanceAddress(ctx, &out)
	return &out, nil
}

// DeleteInstanceSSOProvider removes an instance sign-in provider. Every
// tenant that opted in is opted out first, each recorded in its own audit
// log, which restores the roles and clears the ceilings and grants its
// mapping wrote there. Only a global admin may.
func (l *Local) DeleteInstanceSSOProvider(ctx context.Context, ref string) error {
	actor, err := l.authorizeGlobal(ctx)
	if err != nil {
		return err
	}
	var existing *core.InstanceSSOProvider
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		existing, err = lookupInstanceSSO(ctx, tx, ref)
		return err
	}); err != nil {
		return err
	}
	tenants, err := l.tenantsOptedIn(ctx, actor, existing.ID)
	if err != nil {
		return err
	}
	for _, t := range tenants {
		inner, err := l.inTenant(ctx, t.Key)
		if err != nil {
			return err
		}
		stand, err := core.RequireActor(inner)
		if err != nil {
			return err
		}
		if _, err := l.optOut(inner, stand, existing.ID, "provider_removed"); err != nil {
			return core.Precondition("opting tenant %q out of %q: %s", t.Key, existing.Key, messageOf(err)).
				WithDetail(DetailTenant, t.Key)
		}
	}
	return l.write(ctx, actor, func(m *mutation) error {
		if err := m.tx.DeleteInstanceSSOProvider(ctx, existing.ID); err != nil {
			return err
		}
		return m.Record(auditSSOInstanceDelete, eventSSOInstanceChanged, subjectSSOInstance, existing.ID, "",
			existing.Redacted(), nil, map[string]any{"key": existing.Key, "kind": string(existing.Kind),
				"tenants_opted_out": len(tenants)})
	})
}

// tenantsOptedIn lists the live tenants holding an opt-in to an instance
// provider, reading each tenant in its own scope.
func (l *Local) tenantsOptedIn(ctx context.Context, actor *core.Actor, instanceID string) ([]core.Tenant, error) {
	var out []core.Tenant
	page := core.Page{Limit: core.MaxPageLimit}
	for {
		found, next, err := l.listEveryTenant(ctx, actor, page)
		if err != nil {
			return nil, err
		}
		for _, t := range found {
			err := l.read(ctx, core.SystemActor(t.ID), func(tx store.Tx) error {
				_, err := tx.GetSSOOptIn(ctx, instanceID)
				return err
			})
			switch {
			case err == nil:
				out = append(out, t)
			case !core.IsKind(err, core.KindNotFound):
				return nil, err
			}
		}
		if next == "" {
			return out, nil
		}
		page.Cursor = next
	}
}

// sealInstanceSecret seals a client secret onto an instance provider.
func (l *Local) sealInstanceSecret(i *core.InstanceSSOProvider, secret string) error {
	i.SecretSet = false
	if secret == "" {
		return nil
	}
	sealed, nonce, err := l.totpSealer.Seal(ssoInstanceSealContext(i.ID), secret)
	if err != nil {
		return core.Internal("sealing the client secret")
	}
	i.SealedSecret, i.SecretNonce, i.SecretSet = sealed, nonce, true
	if len(secret) >= ssoSecretHintMin {
		i.SecretHint = secret[len(secret)-4:]
	}
	return nil
}

// ListSSOOptIns lists the instance sign-in providers this tenant may opt in
// to, each with the tenant's own opt-in and group mapping. Nothing about
// other tenants is included.
func (l *Local) ListSSOOptIns(ctx context.Context) ([]core.SSOOptIn, error) {
	actor, err := l.authorize(ctx, authz.ActionSSOAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	out := []core.SSOOptIn{}
	err = l.read(ctx, actor, func(tx store.Tx) error {
		if err := l.requireInstanceSSO(ctx, tx); err != nil {
			return err
		}
		all, err := tx.ListInstanceSSOProviders(ctx)
		if err != nil {
			return err
		}
		for _, i := range all {
			row, err := tx.GetSSOOptIn(ctx, i.ID)
			if err != nil && !core.IsKind(err, core.KindNotFound) {
				return err
			}
			if !i.Enabled && row == nil {
				continue
			}
			out = append(out, l.optInView(ctx, tx, actor, i, row))
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// optInView is an instance provider as the tenant sees it.
func (l *Local) optInView(ctx context.Context, tx store.Tx, actor *core.Actor, i core.InstanceSSOProvider,
	row *core.SSOProvider,
) core.SSOOptIn {
	out := core.SSOOptIn{Key: i.Key, Kind: i.Kind, DisplayName: i.DisplayName, Issuer: i.Issuer,
		InstanceDomains: i.AllowedDomains, DefaultRole: core.RoleMember}
	if base := l.webBase(ctx); base != "" {
		out.RedirectURL = base + core.SSOCallbackPath
	}
	if row == nil {
		return out
	}
	out.OptedIn, out.ProviderID = true, row.ID
	out.Enabled, out.AutoCreate, out.DefaultRole, out.TrustMFA = row.Instance.TenantEnabled, row.AutoCreate,
		row.DefaultRole, row.TrustMFA
	out.AllowedDomains, out.RoleMapping = row.AllowedDomains, row.RoleMapping
	if actor.LevelsOn {
		out.CeilingMapping = row.CeilingMapping
	}
	for _, m := range row.ProjectMapping {
		if p, err := tx.GetProject(ctx, m.ProjectID); err == nil {
			m.Project = p.Key
		}
		if !actor.LevelsOn {
			m.Ceiling = ""
		}
		out.ProjectMapping = append(out.ProjectMapping, m)
	}
	return out
}

// SetSSOOptIn opts this tenant in to an instance sign-in provider, or
// changes its opt-in: whether it is offered, just-in-time creation, the
// default role, trusting the provider's second factor, the tenant's own
// allowed domains, and the mapping of the provider's groups to the tenant
// role, a ceiling and project grants. An omitted field keeps its value.
func (l *Local) SetSSOOptIn(ctx context.Context, ref string, in core.SetSSOOptInInput) (*core.SSOOptIn, error) {
	actor, err := l.authorize(ctx, authz.ActionSSOAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := ssoCeilingsAllowed(actor, in.CeilingMapping != nil && len(*in.CeilingMapping) > 0); err != nil {
		return nil, err
	}
	var out core.SSOOptIn
	err = l.write(ctx, actor, func(m *mutation) error {
		if err := l.requireInstanceSSO(ctx, m.tx); err != nil {
			return err
		}
		inst, err := lookupInstanceSSO(ctx, m.tx, ref)
		if core.IsKind(err, core.KindNotFound) {
			return core.NotFound("there is no instance provider %q", ref)
		}
		if err != nil {
			return err
		}
		existing, err := m.tx.GetSSOOptIn(ctx, inst.ID)
		if err != nil && !core.IsKind(err, core.KindNotFound) {
			return err
		}
		if existing == nil && !inst.Enabled {
			return core.Precondition("instance provider %q is switched off by the instance operator", inst.Key)
		}
		next, err := l.nextOptIn(ctx, m.tx, actor, *inst, existing, in)
		if err != nil {
			return err
		}
		if existing == nil {
			return l.createOptIn(ctx, m, actor, *inst, next, &out)
		}
		if existing.Enabled && !next.Instance.TenantEnabled {
			if err := l.keepAProvider(ctx, m.tx, existing.ID); err != nil {
				return err
			}
		}
		if err := m.tx.UpdateSSOProvider(ctx, &next); err != nil {
			return err
		}
		before := l.optInView(ctx, m.tx, actor, *inst, existing)
		after, err := m.tx.GetSSOOptIn(ctx, inst.ID)
		if err != nil {
			return err
		}
		out = l.optInView(ctx, m.tx, actor, *inst, after)
		return m.Record(auditSSOOptInMapping, eventSSOOptInChanged, subjectSSOProvider, next.ID, "",
			before, out, map[string]any{"key": inst.Key})
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// nextOptIn is the opt-in row the input asks for, checked: its project
// mapping resolved to projects the caller may grant on, and its roles and
// ceilings within the caller's own.
func (l *Local) nextOptIn(ctx context.Context, tx store.Tx, actor *core.Actor, inst core.InstanceSSOProvider,
	existing *core.SSOProvider, in core.SetSSOOptInInput,
) (core.SSOProvider, error) {
	next := core.SSOProvider{Key: inst.Key, Kind: inst.Kind, DisplayName: inst.DisplayName, Enabled: true,
		DefaultRole: core.RoleMember}
	if existing != nil {
		next = *existing
		next.Enabled = existing.Instance.TenantEnabled
	}
	next = in.Apply(next)
	next.ProjectMapping = slices.Clone(next.ProjectMapping)
	tenantEnabled := next.Enabled
	inst.Fill(&next)
	next.Enabled, next.Instance.TenantEnabled = tenantEnabled, tenantEnabled
	for i, mp := range next.ProjectMapping {
		ref := mp.Project
		if ref == "" {
			ref = mp.ProjectID
		}
		p, err := l.grantProject(ctx, tx, ref)
		if err != nil {
			return core.SSOProvider{}, core.OnField(err, "project_mapping")
		}
		if mp.Ceiling != "" {
			if err := levelsOnFor(actor, "project_mapping"); err != nil {
				return core.SSOProvider{}, err
			}
			if err := withinOwnCeiling(actor, p.ID, mp.Ceiling); err != nil {
				return core.SSOProvider{}, core.OnField(err, "project_mapping")
			}
		}
		next.ProjectMapping[i].Group = strings.TrimSpace(mp.Group)
		next.ProjectMapping[i].Project, next.ProjectMapping[i].ProjectID = p.Key, p.ID
	}
	next.Normalize()
	if err := next.Validate(); err != nil {
		return core.SSOProvider{}, err
	}
	if err := l.ssoRoleCeiling(ctx, actor, next); err != nil {
		return core.SSOProvider{}, err
	}
	return next, nil
}

// createOptIn writes a new opt-in row, refusing a key the tenant's own
// provider holds.
func (l *Local) createOptIn(ctx context.Context, m *mutation, actor *core.Actor, inst core.InstanceSSOProvider,
	next core.SSOProvider, out *core.SSOOptIn,
) error {
	switch _, err := m.tx.GetSSOProvider(ctx, inst.Key); {
	case err == nil:
		return core.OnField(core.Conflict("this tenant has its own provider %q; rename or remove it before opting "+
			"in to the instance provider of that key", inst.Key), "key")
	case !core.IsKind(err, core.KindNotFound):
		return err
	}
	next.ID = l.ids.New()
	if err := m.tx.CreateSSOProvider(ctx, &next); err != nil {
		return err
	}
	row, err := m.tx.GetSSOOptIn(ctx, inst.ID)
	if err != nil {
		return err
	}
	*out = l.optInView(ctx, m.tx, actor, inst, row)
	return m.Record(auditSSOOptIn, eventSSOOptInChanged, subjectSSOProvider, next.ID, "", nil, *out,
		map[string]any{"key": inst.Key})
}

// DeleteSSOOptIn opts this tenant out of an instance sign-in provider. Sign-ins
// through it stop at once; its links and recorded groups go, every role its
// mapping set returns to the role held before, and every ceiling and project
// grant it wrote is cleared. Values set by hand or by another source stay. The
// answer counts what was cleared. Allowed while the flag is off.
func (l *Local) DeleteSSOOptIn(ctx context.Context, ref string) (*core.SSOOptOut, error) {
	actor, err := l.authorize(ctx, authz.ActionSSOAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	return l.optOut(ctx, actor, ref, "")
}

// optOut opts the context's tenant out of an instance provider in one
// transaction, recording why when the operator removed the provider.
func (l *Local) optOut(ctx context.Context, actor *core.Actor, ref, reason string) (*core.SSOOptOut, error) {
	out := &core.SSOOptOut{}
	err := l.write(ctx, actor, func(m *mutation) error {
		inst, err := lookupInstanceSSO(ctx, m.tx, ref)
		if core.IsKind(err, core.KindNotFound) {
			return core.NotFound("there is no instance provider %q", ref)
		}
		if err != nil {
			return err
		}
		row, err := m.tx.GetSSOOptIn(ctx, inst.ID)
		if err != nil {
			return err
		}
		out.Key = inst.Key
		if row.Enabled {
			if err := l.keepAProvider(ctx, m.tx, row.ID); err != nil {
				return err
			}
		}
		if err := undoMapping(ctx, m.tx, actor, ssoCeilingSource(*row), out); err != nil {
			return err
		}
		before := l.optInView(ctx, m.tx, actor, *inst, row)
		if err := m.tx.DeleteSSOProvider(ctx, row.ID); err != nil {
			return err
		}
		payload := map[string]any{"key": inst.Key, "roles_restored": out.RolesRestored,
			"ceilings_cleared": out.CeilingsCleared, "grants_removed": out.GrantsRemoved}
		if reason != "" {
			payload["reason"] = reason
		}
		return m.Record(auditSSOOptOut, eventSSOOptInChanged, subjectSSOProvider, row.ID, "", before, nil, payload)
	})
	if err != nil {
		return nil, err
	}
	l.access.forget()
	return out, nil
}

// undoMapping puts back what a provider's mapping wrote: each member's role
// before the mapping took it over, no mapped ceiling, and none of its grants.
func undoMapping(ctx context.Context, tx store.Tx, actor *core.Actor, source string, out *core.SSOOptOut) error {
	members, err := tx.SourcedMembers(ctx, source)
	if err != nil {
		return err
	}
	for _, mem := range members {
		if mem.CeilingSource == source {
			if err := tx.SetMappedCeiling(ctx, mem.ActorID, "", ""); err != nil {
				return err
			}
			out.CeilingsCleared++
		}
		if mem.RoleSource != source {
			continue
		}
		base := mem.RoleBase
		if base == "" {
			base = mem.Role
		}
		if mem.Role == core.RoleAdmin && base != core.RoleAdmin {
			if err := keepsAnAdmin(ctx, tx, actor, mem.ActorID); err != nil {
				return err
			}
		}
		if err := setUserRole(ctx, tx, mem.ActorID, base); err != nil {
			return err
		}
		out.RolesRestored++
	}
	n, err := tx.DeleteGrantsFrom(ctx, source)
	out.GrantsRemoved = n
	return err
}

// setMappedRole gives a member the role a mapping maps, remembering the
// mapping as the role's source and, the first time a mapping takes the role
// over, the role it replaced.
func setMappedRole(ctx context.Context, tx store.Tx, actorID string, from, role core.Role, source string) error {
	had, base, err := tx.MemberRoleSource(ctx, actorID)
	if err != nil {
		return err
	}
	if had == "" {
		base = from
	}
	if err := setUserRole(ctx, tx, actorID, role); err != nil {
		return err
	}
	return tx.SetMemberRoleSource(ctx, actorID, source, base)
}

// applyProjectMapping makes the person's direct grants what the provider's
// project mapping gives their groups now: the highest role and ceiling per
// project. A grant put by hand or by another source is left as it is, and a
// grant this mapping wrote that their groups no longer give is removed. It
// answers the keys of the projects granted and ungranted.
func applyProjectMapping(ctx context.Context, tx store.Tx, actorID string, p core.SSOProvider, groups []string,
) (granted, removed []string, err error) {
	source := ssoCeilingSource(p)
	want := map[string]core.SSOProjectMapping{}
	for _, mp := range p.ProjectMapping {
		if !inGroups(groups, mp.Group) {
			continue
		}
		have, ok := want[mp.ProjectID]
		if !ok || mp.Role.Rank() > have.Role.Rank() {
			have.Role = mp.Role
		}
		if mp.Ceiling != "" && (have.Ceiling == "" || mp.Ceiling.Rank() > have.Ceiling.Rank()) {
			have.Ceiling = mp.Ceiling
		}
		have.ProjectID, have.Project = mp.ProjectID, mp.Project
		want[mp.ProjectID] = have
	}
	for id, w := range want {
		subject := grantSubjectOf(&core.ProjectGrant{ProjectID: id, ActorID: actorID})
		existing, err := tx.GetProjectGrant(ctx, id, subject)
		switch {
		case err == nil && (existing.Source != source || existing.Role == w.Role && existing.Ceiling == w.Ceiling):
			continue
		case err != nil && !core.IsKind(err, core.KindNotFound):
			return nil, nil, err
		}
		if _, err := tx.GetProject(ctx, id); core.IsKind(err, core.KindNotFound) {
			continue
		} else if err != nil {
			return nil, nil, err
		}
		if err := tx.PutProjectGrant(ctx, &core.ProjectGrant{ProjectID: id, ActorID: actorID, Role: w.Role,
			Ceiling: w.Ceiling, CreatedBy: actorID, Source: source}); err != nil {
			return nil, nil, err
		}
		granted = append(granted, w.Project)
	}
	have, err := tx.ActorGrantsFrom(ctx, actorID, source)
	if err != nil {
		return nil, nil, err
	}
	for _, g := range have {
		if _, keep := want[g.ProjectID]; keep {
			continue
		}
		g.ActorID = actorID
		if _, err := tx.DeleteProjectGrant(ctx, g.ProjectID, grantSubjectOf(&g)); err != nil {
			return nil, nil, err
		}
		removed = append(removed, g.ProjectID)
	}
	return granted, removed, nil
}

// inGroups reports whether a provider named group, ignoring case.
func inGroups(groups []string, group string) bool {
	for _, g := range groups {
		if strings.EqualFold(g, group) {
			return true
		}
	}
	return false
}
