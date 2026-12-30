// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

// Feature names one feature flag. Only names a FeatureRegistry declares
// exist; the service refuses any other.
type Feature string

// FeatureStage says how settled a flagged feature is.
type FeatureStage string

// Feature stages, least settled first.
const (
	FeatureExperimental FeatureStage = "experimental"
	FeatureBeta         FeatureStage = "beta"
	FeatureStable       FeatureStage = "stable"
)

// FeatureStages lists the stages a flag may declare.
var FeatureStages = []FeatureStage{FeatureExperimental, FeatureBeta, FeatureStable}

// FeatureFlag declares one flag: its name, what it turns on, whether it is on
// before anybody says otherwise, and how settled the feature behind it is.
type FeatureFlag struct {
	// Name is the flag's name, lowercase words joined by dashes.
	Name Feature `json:"name" yaml:"name"`
	// Description says what turning the flag on changes.
	Description string `json:"description" yaml:"description"`
	// Default is whether the flag is on where neither the server nor the
	// tenant says otherwise.
	Default bool `json:"default" yaml:"default"`
	// Stage is experimental, beta or stable.
	Stage FeatureStage `json:"stage" yaml:"stage"`
}

// FeatureRegistry is a fixed list of declared flags. The zero value declares
// none.
type FeatureRegistry struct {
	flags []FeatureFlag
}

// FeatureTaskAccessLevels gates task access levels and the ceilings that
// decide who reads them.
const FeatureTaskAccessLevels Feature = "task-access-levels"

// FeatureAgentVisibility gates visibility modes on agents and tokens, which
// keep them to the tasks they could claim or were assigned.
const FeatureAgentVisibility Feature = "agent-visibility"

// FeatureInstanceSSO gates opting a tenant in to sign-in providers the
// instance operator defines, each tenant keeping its own group mapping.
const FeatureInstanceSSO Feature = "instance-sso"

// Features is every flag the product declares. A step that puts a feature
// behind a flag adds its entry here, with a Feature constant beside it.
var Features = MustFeatureRegistry(
	FeatureFlag{
		Name: FeatureTaskAccessLevels,
		Description: "Task access levels: each task carries a level, and roles, grants and tokens a ceiling " +
			"that keeps tasks above it out of sight.",
		Default: false,
		Stage:   FeatureExperimental,
	},
	FeatureFlag{
		Name: FeatureAgentVisibility,
		Description: "Visibility modes: an agent or a token can be held to the tasks it could claim right now, " +
			"or to the tasks assigned to it, beside those it holds a claim on or created.",
		Default: false,
		Stage:   FeatureExperimental,
	},
	FeatureFlag{
		Name: FeatureInstanceSSO,
		Description: "Instance sign-in providers: a tenant opts in to a provider the instance operator defines " +
			"and maps its groups to the tenant's roles, ceilings and project grants.",
		Default: false,
		Stage:   FeatureExperimental,
	},
)

// featureName is the shape of a flag name: lowercase words joined by dashes.
func featureName(name Feature) bool {
	if name == "" || len(name) > 64 || strings.HasPrefix(string(name), "-") || strings.HasSuffix(string(name), "-") {
		return false
	}
	for _, r := range name {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') && r != '-' {
			return false
		}
	}
	return !strings.Contains(string(name), "--")
}

// NewFeatureRegistry checks and holds a list of flags: every name well formed
// and unique, every flag described and staged.
func NewFeatureRegistry(flags ...FeatureFlag) (FeatureRegistry, error) {
	seen := map[Feature]bool{}
	for _, f := range flags {
		switch {
		case !featureName(f.Name):
			return FeatureRegistry{}, fmt.Errorf("feature %q: a name is lowercase letters, digits and single dashes", f.Name)
		case seen[f.Name]:
			return FeatureRegistry{}, fmt.Errorf("feature %q is declared twice", f.Name)
		case strings.TrimSpace(f.Description) == "":
			return FeatureRegistry{}, fmt.Errorf("feature %q has no description", f.Name)
		case !slices.Contains(FeatureStages, f.Stage):
			return FeatureRegistry{}, fmt.Errorf("feature %q has stage %q, want one of experimental, beta, stable", f.Name, f.Stage)
		}
		seen[f.Name] = true
	}
	return FeatureRegistry{flags: slices.Clone(flags)}, nil
}

// MustFeatureRegistry is NewFeatureRegistry for a list fixed at compile time.
func MustFeatureRegistry(flags ...FeatureFlag) FeatureRegistry {
	r, err := NewFeatureRegistry(flags...)
	if err != nil {
		panic(err)
	}
	return r
}

// All returns the declared flags in declaration order.
func (r FeatureRegistry) All() []FeatureFlag { return slices.Clone(r.flags) }

// Lookup returns the flag a name declares.
func (r FeatureRegistry) Lookup(name Feature) (FeatureFlag, bool) {
	for _, f := range r.flags {
		if f.Name == name {
			return f, true
		}
	}
	return FeatureFlag{}, false
}

// Unknown returns the names the registry does not declare, in order.
func (r FeatureRegistry) Unknown(names []string) []string {
	var out []string
	for _, n := range names {
		if _, ok := r.Lookup(Feature(n)); !ok {
			out = append(out, n)
		}
	}
	return out
}

// FeatureSource says which layer decided a flag's value for a tenant.
type FeatureSource string

// Feature sources, the winning layer of three.
const (
	// FeatureFromDefault is the flag's declared default.
	FeatureFromDefault FeatureSource = "default"
	// FeatureFromInstance is the server's features.on or features.off.
	FeatureFromInstance FeatureSource = "instance"
	// FeatureFromTenant is the tenant's own override.
	FeatureFromTenant FeatureSource = "tenant"
)

// FeatureOverride is a tenant's stored choice for one flag.
type FeatureOverride struct {
	Name      Feature   `json:"name" yaml:"name"`
	Enabled   bool      `json:"enabled" yaml:"enabled"`
	UpdatedBy string    `json:"updated_by,omitempty" yaml:"updated_by,omitempty"`
	UpdatedAt time.Time `json:"updated_at" yaml:"updated_at"`
}

// TenantFeature is one declared flag as it stands for a tenant: what the code
// and the server say, what the tenant chose, and the result.
type TenantFeature struct {
	FeatureFlag `yaml:",inline"`
	// InstanceDefault is the value a tenant without an override gets: the
	// server's configuration when it names the flag, the declared default
	// otherwise.
	InstanceDefault bool `json:"instance_default" yaml:"instance_default"`
	// Override is the tenant's own choice, absent when it has made none.
	Override *bool `json:"override,omitempty" yaml:"override,omitempty"`
	// Enabled is whether the flag is on for the tenant.
	Enabled bool `json:"enabled" yaml:"enabled"`
	// Source names the layer Enabled comes from: default, instance or tenant.
	Source FeatureSource `json:"source" yaml:"source"`
	// UpdatedBy is the actor who set the override.
	UpdatedBy string `json:"updated_by,omitempty" yaml:"updated_by,omitempty"`
	// UpdatedAt is when the override was set.
	UpdatedAt *time.Time `json:"updated_at,omitempty" yaml:"updated_at,omitempty"`
}

// ResolveFeature decides a flag for a tenant from its instance default and
// the tenant's override, which is nil when there is none.
func ResolveFeature(f FeatureFlag, instance map[Feature]bool, override *FeatureOverride) TenantFeature {
	out := TenantFeature{FeatureFlag: f, InstanceDefault: f.Default, Enabled: f.Default, Source: FeatureFromDefault}
	if on, ok := instance[f.Name]; ok {
		out.InstanceDefault, out.Enabled, out.Source = on, on, FeatureFromInstance
	}
	if override != nil {
		on, at := override.Enabled, override.UpdatedAt
		out.Override, out.Enabled, out.Source = &on, on, FeatureFromTenant
		out.UpdatedBy, out.UpdatedAt = override.UpdatedBy, &at
	}
	return out
}

// SetTenantFeatureInput turns a flag on or off for a tenant.
type SetTenantFeatureInput struct {
	// Enabled turns the flag on for the tenant when true and off when false.
	Enabled bool `json:"enabled" yaml:"enabled"`
}
