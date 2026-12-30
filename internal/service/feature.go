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

// Audit actions and the event a feature flag change records.
const (
	auditFeatureSet     = "feature_flag.set"
	auditFeatureUnset   = "feature_flag.unset"
	auditFeatureSubject = "feature_flag"

	eventFeatureChanged core.EventType = "feature_flag.changed"
)

// featureTenant returns the context a feature flag call runs in: the
// caller's own for an empty reference or one naming their tenant, and for
// any other the caller standing in that tenant as its admin, which only a
// global admin may do.
func (l *Local) featureTenant(ctx context.Context, ref string) (context.Context, *core.Actor, error) {
	actor, err := core.RequireActor(ctx)
	if err != nil {
		return nil, nil, err
	}
	inner := ctx
	if strings.TrimSpace(ref) != "" {
		own := false
		if err := l.read(ctx, actor, func(tx store.Tx) error {
			_, err := reachTenant(ctx, tx, actor, ref, false)
			own = err == nil
			if core.IsKind(err, core.KindNotFound) {
				return nil
			}
			return err
		}); err != nil {
			return nil, nil, err
		}
		if !own {
			if inner, err = l.inTenant(ctx, ref); err != nil {
				return nil, nil, err
			}
		}
	}
	actor, err = l.authorize(inner, authz.ActionFeatureAdmin, authz.Resource{})
	if err != nil {
		return nil, nil, err
	}
	return inner, actor, nil
}

// declaredFeature returns the flag a name declares, refusing any other.
func (l *Local) declaredFeature(name core.Feature) (core.FeatureFlag, error) {
	f, ok := l.features.Lookup(core.Feature(strings.TrimSpace(string(name))))
	if !ok {
		return core.FeatureFlag{}, core.Invalid("feature %q is not a feature flag this server knows", name).
			WithDetail(core.DetailField, "name")
	}
	return f, nil
}

// tenantFeatures resolves every declared flag for the transaction's tenant.
func (l *Local) tenantFeatures(ctx context.Context, tx store.Tx) ([]core.TenantFeature, error) {
	overrides, err := tx.ListFeatureOverrides(ctx)
	if err != nil {
		return nil, err
	}
	byName := make(map[core.Feature]*core.FeatureOverride, len(overrides))
	for i := range overrides {
		byName[overrides[i].Name] = &overrides[i]
	}
	flags := l.features.All()
	out := make([]core.TenantFeature, 0, len(flags))
	for _, f := range flags {
		out = append(out, core.ResolveFeature(f, l.featureDefaults, byName[f.Name]))
	}
	return out, nil
}

// tenantFeature resolves one declared flag for the transaction's tenant.
func (l *Local) tenantFeature(ctx context.Context, tx store.Tx, name core.Feature) (core.TenantFeature, error) {
	all, err := l.tenantFeatures(ctx, tx)
	if err != nil {
		return core.TenantFeature{}, err
	}
	for _, f := range all {
		if f.Name == name {
			return f, nil
		}
	}
	return core.TenantFeature{}, core.NotFound("feature %q", name)
}

// featureOn reports whether a flag is on for the transaction's tenant. It is
// the one question the rest of the service asks of feature flags; reading
// inside the caller's transaction means a write that branches on a flag sees
// the same answer as the check before it. An undeclared flag is off.
func (l *Local) featureOn(ctx context.Context, tx store.Tx, name core.Feature) (bool, error) {
	if _, ok := l.features.Lookup(name); !ok {
		return false, nil
	}
	f, err := l.tenantFeature(ctx, tx, name)
	if err != nil {
		return false, err
	}
	return f.Enabled, nil
}

// featuresOn returns the sorted names of the flags on for the transaction's
// tenant, which WhoAmI hands to clients.
func (l *Local) featuresOn(ctx context.Context, tx store.Tx) ([]core.Feature, error) {
	if len(l.features.All()) == 0 {
		return nil, nil
	}
	all, err := l.tenantFeatures(ctx, tx)
	if err != nil {
		return nil, err
	}
	var out []core.Feature
	for _, f := range all {
		if f.Enabled {
			out = append(out, f.Name)
		}
	}
	slices.Sort(out)
	return out, nil
}

// ListTenantFeatures lists every declared flag as it stands for a tenant.
func (l *Local) ListTenantFeatures(ctx context.Context, ref string) ([]core.TenantFeature, error) {
	inner, actor, err := l.featureTenant(ctx, ref)
	if err != nil {
		return nil, err
	}
	var out []core.TenantFeature
	err = l.read(inner, actor, func(tx store.Tx) error {
		out, err = l.tenantFeatures(inner, tx)
		return err
	})
	return out, err
}

// SetTenantFeature overrides a declared flag for a tenant.
func (l *Local) SetTenantFeature(ctx context.Context, ref string, name core.Feature, in core.SetTenantFeatureInput) (*core.TenantFeature, error) {
	inner, actor, err := l.featureTenant(ctx, ref)
	if err != nil {
		return nil, err
	}
	flag, err := l.declaredFeature(name)
	if err != nil {
		return nil, err
	}
	defer l.access.forget()
	var out core.TenantFeature
	err = l.write(inner, actor, func(m *mutation) error {
		before, err := l.tenantFeature(inner, m.tx, flag.Name)
		if err != nil {
			return err
		}
		if err := m.tx.PutFeatureOverride(inner, &core.FeatureOverride{
			Name: flag.Name, Enabled: in.Enabled, UpdatedBy: actor.ID,
		}); err != nil {
			return err
		}
		if out, err = l.tenantFeature(inner, m.tx, flag.Name); err != nil {
			return err
		}
		return m.Record(auditFeatureSet, eventFeatureChanged, auditFeatureSubject, string(flag.Name), "",
			featureState(before), featureState(out), map[string]any{"name": string(flag.Name), "enabled": out.Enabled})
	})
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// UnsetTenantFeature clears a tenant's override of a flag. A name the code
// no longer declares may still be cleared, so a stale override can be tidied.
func (l *Local) UnsetTenantFeature(ctx context.Context, ref string, name core.Feature) error {
	inner, actor, err := l.featureTenant(ctx, ref)
	if err != nil {
		return err
	}
	name = core.Feature(strings.TrimSpace(string(name)))
	_, declared := l.features.Lookup(name)
	defer l.access.forget()
	return l.write(inner, actor, func(m *mutation) error {
		var before, after any
		if declared {
			b, err := l.tenantFeature(inner, m.tx, name)
			if err != nil {
				return err
			}
			before = featureState(b)
		}
		removed, err := m.tx.DeleteFeatureOverride(inner, name)
		if err != nil {
			return err
		}
		if !declared && !removed {
			_, err := l.declaredFeature(name)
			return err
		}
		if !removed {
			return nil
		}
		if declared {
			a, err := l.tenantFeature(inner, m.tx, name)
			if err != nil {
				return err
			}
			after = featureState(a)
		}
		return m.Record(auditFeatureUnset, eventFeatureChanged, auditFeatureSubject, string(name), "",
			before, after, map[string]any{"name": string(name)})
	})
}

// featureAudit is what an audit entry keeps of a flag: whether it was on,
// and why.
type featureAudit struct {
	Name     core.Feature       `json:"name"`
	Enabled  bool               `json:"enabled"`
	Source   core.FeatureSource `json:"source"`
	Override *bool              `json:"override,omitempty"`
}

func featureState(f core.TenantFeature) featureAudit {
	return featureAudit{Name: f.Name, Enabled: f.Enabled, Source: f.Source, Override: f.Override}
}
