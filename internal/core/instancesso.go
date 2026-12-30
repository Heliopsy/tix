// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"maps"
	"slices"
	"strings"
	"time"
)

// SSOInstanceKinds are the kinds an instance provider may be. SAML is left
// to tenant providers: its metadata refresh writes the provider row.
var SSOInstanceKinds = []SSOKind{SSOKindOIDC, SSOKindGitHub}

// InstanceSSOProvider is a sign-in provider the instance operator defines
// once and tenants opt into. It holds the protocol and the client; what the
// provider's groups mean stays with each tenant.
type InstanceSSOProvider struct {
	// ID is the instance provider's identifier.
	ID string `json:"id" yaml:"id"`
	// Key is the provider's short name, used as its key in every tenant that
	// opts in.
	Key string `json:"key" yaml:"key"`
	// Kind is the protocol: oidc or oauth_github.
	Kind SSOKind `json:"kind" yaml:"kind"`
	// DisplayName is the name on the "Sign in with" button.
	DisplayName string `json:"display_name" yaml:"display_name"`
	// Enabled reports whether tenants may opt in and sign in through it.
	Enabled bool `json:"enabled" yaml:"enabled"`
	// AllowedDomains restricts sign-in to emails at these domains in every
	// tenant; empty is any.
	AllowedDomains []string `json:"allowed_domains,omitempty" yaml:"allowed_domains,omitempty"`
	// Issuer is the OIDC issuer, whose discovery document is read.
	Issuer string `json:"issuer,omitempty" yaml:"issuer,omitempty"`
	// ClientID is the client registered with the provider.
	ClientID string `json:"client_id" yaml:"client_id"`
	// Scopes are the OAuth scopes requested.
	Scopes []string `json:"scopes,omitempty" yaml:"scopes,omitempty"`
	// EmailClaim, NameClaim, UsernameClaim and GroupsClaim name the ID token
	// claims read; empty is email, name, preferred_username and groups.
	EmailClaim    string `json:"email_claim,omitempty" yaml:"email_claim,omitempty"`
	NameClaim     string `json:"name_claim,omitempty" yaml:"name_claim,omitempty"`
	UsernameClaim string `json:"username_claim,omitempty" yaml:"username_claim,omitempty"`
	GroupsClaim   string `json:"groups_claim,omitempty" yaml:"groups_claim,omitempty"`
	// MFAValues are the amr or acr values a tenant trusting the provider's
	// second factor accepts.
	MFAValues []string `json:"mfa_values,omitempty" yaml:"mfa_values,omitempty"`
	// AllowedOrgs restricts a GitHub provider to members of these organisations.
	AllowedOrgs []string `json:"allowed_orgs,omitempty" yaml:"allowed_orgs,omitempty"`
	// WebURL and APIURL point a GitHub provider at GitHub Enterprise Server.
	WebURL string `json:"web_url,omitempty" yaml:"web_url,omitempty"`
	APIURL string `json:"api_url,omitempty" yaml:"api_url,omitempty"`
	// SecretSet reports that a client secret is stored.
	SecretSet bool `json:"secret_set" yaml:"secret_set"`
	// SecretHint is the stored secret's last four characters, for a long one.
	SecretHint string `json:"secret_hint,omitempty" yaml:"secret_hint,omitempty"`
	// SealedSecret and SecretNonce are the sealed secret. Never serialised.
	SealedSecret string `json:"-" yaml:"-"`
	SecretNonce  string `json:"-" yaml:"-"`
	// RedirectURL is the address to register with the provider, when the
	// server knows its public address.
	RedirectURL string    `json:"redirect_url,omitempty" yaml:"redirect_url,omitempty"`
	CreatedAt   time.Time `json:"created_at" yaml:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" yaml:"updated_at"`
}

// Redacted is the provider with nothing of its secret but whether one is set.
func (i InstanceSSOProvider) Redacted() InstanceSSOProvider {
	i.SealedSecret, i.SecretNonce, i.SecretHint, i.RedirectURL = "", "", "", ""
	return i
}

// Provider is the instance provider as a provider of no tenant, for the
// validation and protocol code every provider shares.
func (i InstanceSSOProvider) Provider() SSOProvider {
	p := SSOProvider{ID: i.ID, Key: i.Key, Kind: i.Kind, DisplayName: i.DisplayName, Enabled: i.Enabled,
		DefaultRole: RoleMember}
	i.Fill(&p)
	p.AllowedDomains = slices.Clone(i.AllowedDomains)
	return p
}

// Fill gives an opt-in row the instance provider's settings: the protocol,
// the button, the secret, and its switch, which turns the row off with it.
func (i InstanceSSOProvider) Fill(p *SSOProvider) {
	own := p.Enabled
	p.Kind, p.DisplayName = i.Kind, i.DisplayName
	p.Enabled = own && i.Enabled
	p.Issuer, p.ClientID, p.Scopes = i.Issuer, i.ClientID, slices.Clone(i.Scopes)
	p.EmailClaim, p.NameClaim, p.UsernameClaim, p.GroupsClaim = i.EmailClaim, i.NameClaim, i.UsernameClaim, i.GroupsClaim
	p.MFAValues, p.AllowedOrgs = slices.Clone(i.MFAValues), slices.Clone(i.AllowedOrgs)
	p.WebURL, p.APIURL = i.WebURL, i.APIURL
	p.SealedSecret, p.SecretNonce, p.SecretHint, p.SecretSet = i.SealedSecret, i.SecretNonce, i.SecretHint, i.SecretSet
	p.Instance = &SSOInstanceLink{ID: i.ID, Key: i.Key, AllowedDomains: slices.Clone(i.AllowedDomains),
		TenantEnabled: own}
}

// SSOInstanceLink names the instance provider a tenant's provider row
// opted in to.
type SSOInstanceLink struct {
	// ID is the instance provider's identifier.
	ID string `json:"id" yaml:"id"`
	// Key is the instance provider's key.
	Key string `json:"key" yaml:"key"`
	// AllowedDomains are the instance's own allowed domains, which apply
	// beside the tenant's.
	AllowedDomains []string `json:"allowed_domains,omitempty" yaml:"allowed_domains,omitempty"`
	// TenantEnabled is the tenant's own switch; the provider is on only
	// while the instance operator's is on too.
	TenantEnabled bool `json:"tenant_enabled" yaml:"tenant_enabled"`
}

// SSOProjectMapping gives the people in a group a direct grant on a project
// at every sign-in through the provider.
type SSOProjectMapping struct {
	// Group is the group, matched ignoring case.
	Group string `json:"group" yaml:"group"`
	// Project is the project's key.
	Project string `json:"project" yaml:"project"`
	// ProjectID is the project's identifier, which the mapping is kept by.
	ProjectID string `json:"project_id,omitempty" yaml:"project_id,omitempty"`
	// Role is the project role the grant gives.
	Role ProjectRole `json:"role" yaml:"role"`
	// Ceiling is the grant's access level ceiling; empty keeps the person's
	// own. Refused while levels are off.
	Ceiling AccessLevel `json:"ceiling,omitempty" yaml:"ceiling,omitempty"`
}

// CreateInstanceSSOProviderInput configures a new instance provider.
type CreateInstanceSSOProviderInput struct {
	// Key is the provider's short name: lowercase letters, digits and dashes.
	Key string `json:"key"`
	// Kind is oidc or oauth_github.
	Kind SSOKind `json:"kind"`
	// DisplayName is the name on the sign-in button; empty is the key.
	DisplayName string `json:"display_name,omitempty"`
	// Disabled creates the provider switched off.
	Disabled bool `json:"disabled,omitempty"`
	// AllowedDomains restricts sign-in to emails at these domains.
	AllowedDomains []string `json:"allowed_domains,omitempty"`
	// Issuer is the OIDC issuer.
	Issuer string `json:"issuer,omitempty"`
	// ClientID is the client registered with the provider.
	ClientID string `json:"client_id,omitempty"`
	// ClientSecret is the client's secret. It is sealed and never returned.
	ClientSecret string `json:"client_secret,omitempty"`
	// Scopes are the OAuth scopes requested.
	Scopes []string `json:"scopes,omitempty"`
	// EmailClaim names the claim read as the email.
	EmailClaim string `json:"email_claim,omitempty"`
	// NameClaim names the claim read as the display name.
	NameClaim string `json:"name_claim,omitempty"`
	// UsernameClaim names the claim read as the handle.
	UsernameClaim string `json:"username_claim,omitempty"`
	// GroupsClaim names the claim read as the groups.
	GroupsClaim string `json:"groups_claim,omitempty"`
	// MFAValues are the amr or acr values that count as a second factor.
	MFAValues []string `json:"mfa_values,omitempty"`
	// AllowedOrgs restricts a GitHub provider to these organisations.
	AllowedOrgs []string `json:"allowed_orgs,omitempty"`
	// WebURL is a GitHub Enterprise Server address.
	WebURL string `json:"web_url,omitempty"`
	// APIURL is a GitHub Enterprise Server API address.
	APIURL string `json:"api_url,omitempty"`
}

// Provider returns the instance provider the input describes, the secret
// excepted.
func (in CreateInstanceSSOProviderInput) Provider() InstanceSSOProvider {
	i := InstanceSSOProvider{
		Key: strings.ToLower(strings.TrimSpace(in.Key)), Kind: in.Kind,
		DisplayName: strings.TrimSpace(in.DisplayName), Enabled: !in.Disabled,
		AllowedDomains: slices.Clone(in.AllowedDomains),
		Issuer:         strings.TrimSpace(in.Issuer), ClientID: strings.TrimSpace(in.ClientID),
		Scopes:     slices.Clone(in.Scopes),
		EmailClaim: strings.TrimSpace(in.EmailClaim), NameClaim: strings.TrimSpace(in.NameClaim),
		UsernameClaim: strings.TrimSpace(in.UsernameClaim), GroupsClaim: strings.TrimSpace(in.GroupsClaim),
		MFAValues: slices.Clone(in.MFAValues), AllowedOrgs: slices.Clone(in.AllowedOrgs),
		WebURL: strings.TrimSpace(in.WebURL), APIURL: strings.TrimSpace(in.APIURL),
	}
	if i.DisplayName == "" {
		i.DisplayName = i.Key
	}
	return i
}

// UpdateInstanceSSOProviderInput changes an instance provider; an omitted
// field is unchanged.
type UpdateInstanceSSOProviderInput struct {
	// DisplayName is the name on the sign-in button.
	DisplayName *string `json:"display_name,omitempty"`
	// Enabled switches the provider on or off in every tenant.
	Enabled *bool `json:"enabled,omitempty"`
	// AllowedDomains replaces the allowed email domains; empty clears them.
	AllowedDomains *[]string `json:"allowed_domains,omitempty"`
	// Issuer is the OIDC issuer.
	Issuer *string `json:"issuer,omitempty"`
	// ClientID is the client registered with the provider.
	ClientID *string `json:"client_id,omitempty"`
	// ClientSecret replaces the stored secret; empty clears it.
	ClientSecret *string `json:"client_secret,omitempty"`
	// Scopes replaces the requested scopes; empty is the default.
	Scopes *[]string `json:"scopes,omitempty"`
	// EmailClaim names the claim read as the email.
	EmailClaim *string `json:"email_claim,omitempty"`
	// NameClaim names the claim read as the display name.
	NameClaim *string `json:"name_claim,omitempty"`
	// UsernameClaim names the claim read as the handle.
	UsernameClaim *string `json:"username_claim,omitempty"`
	// GroupsClaim names the claim read as the groups.
	GroupsClaim *string `json:"groups_claim,omitempty"`
	// MFAValues replaces the amr or acr values that count as a second factor.
	MFAValues *[]string `json:"mfa_values,omitempty"`
	// AllowedOrgs replaces the allowed GitHub organisations.
	AllowedOrgs *[]string `json:"allowed_orgs,omitempty"`
	// WebURL is a GitHub Enterprise Server address.
	WebURL *string `json:"web_url,omitempty"`
	// APIURL is a GitHub Enterprise Server API address.
	APIURL *string `json:"api_url,omitempty"`
}

// Apply returns i with the input's fields set, the secret excepted.
func (in UpdateInstanceSSOProviderInput) Apply(i InstanceSSOProvider) InstanceSSOProvider {
	setS := func(dst *string, v *string) {
		if v != nil {
			*dst = strings.TrimSpace(*v)
		}
	}
	setL := func(dst *[]string, v *[]string) {
		if v != nil {
			*dst = slices.Clone(*v)
		}
	}
	setS(&i.DisplayName, in.DisplayName)
	if in.Enabled != nil {
		i.Enabled = *in.Enabled
	}
	setL(&i.AllowedDomains, in.AllowedDomains)
	setS(&i.Issuer, in.Issuer)
	setS(&i.ClientID, in.ClientID)
	setL(&i.Scopes, in.Scopes)
	setS(&i.EmailClaim, in.EmailClaim)
	setS(&i.NameClaim, in.NameClaim)
	setS(&i.UsernameClaim, in.UsernameClaim)
	setS(&i.GroupsClaim, in.GroupsClaim)
	setL(&i.MFAValues, in.MFAValues)
	setL(&i.AllowedOrgs, in.AllowedOrgs)
	setS(&i.WebURL, in.WebURL)
	setS(&i.APIURL, in.APIURL)
	return i
}

// Normalize tidies the provider the way a tenant provider is tidied.
func (i *InstanceSSOProvider) Normalize() {
	p := i.Provider()
	p.Normalize()
	i.AllowedDomains, i.Scopes, i.MFAValues, i.AllowedOrgs = p.AllowedDomains, p.Scopes, p.MFAValues, p.AllowedOrgs
	i.WebURL, i.APIURL = p.WebURL, p.APIURL
}

// Validate checks the provider as a tenant provider of its kind is checked,
// refusing a kind an instance provider may not be.
func (i InstanceSSOProvider) Validate() error {
	if !slices.Contains(SSOInstanceKinds, i.Kind) {
		return OnField(Invalid("an instance provider is oidc or oauth_github, not %q; a saml provider is "+
			"configured per tenant", i.Kind), "kind")
	}
	return i.Provider().Validate()
}

// SSOOptIn is one instance provider as a tenant sees it: what the operator
// set that the tenant needs to know, and the tenant's own opt-in and mapping.
type SSOOptIn struct {
	// Key is the instance provider's key, also its key in the tenant.
	Key string `json:"key" yaml:"key"`
	// Kind is the protocol: oidc or oauth_github.
	Kind SSOKind `json:"kind" yaml:"kind"`
	// DisplayName is the name on the sign-in button.
	DisplayName string `json:"display_name" yaml:"display_name"`
	// Issuer is the OIDC issuer.
	Issuer string `json:"issuer,omitempty" yaml:"issuer,omitempty"`
	// InstanceDomains are the domains the operator admits; empty is any.
	InstanceDomains []string `json:"instance_domains,omitempty" yaml:"instance_domains,omitempty"`
	// OptedIn reports whether the tenant has opted in.
	OptedIn bool `json:"opted_in" yaml:"opted_in"`
	// ProviderID is the tenant's provider row for the opt-in, the source its
	// mapping writes as sso:ID.
	ProviderID string `json:"provider_id,omitempty" yaml:"provider_id,omitempty"`
	// Enabled reports whether the tenant offers the provider at sign-in.
	Enabled bool `json:"enabled" yaml:"enabled"`
	// AutoCreate creates an account for a verified email nobody holds.
	AutoCreate bool `json:"auto_create" yaml:"auto_create"`
	// DefaultRole is the role a created person gets when no group maps.
	DefaultRole Role `json:"default_role,omitempty" yaml:"default_role,omitempty"`
	// TrustMFA skips the tenant's second factor when the provider asserts one.
	TrustMFA bool `json:"trust_mfa" yaml:"trust_mfa"`
	// AllowedDomains are the tenant's own allowed domains, beside the
	// instance's.
	AllowedDomains []string `json:"allowed_domains,omitempty" yaml:"allowed_domains,omitempty"`
	// RoleMapping maps a group to a tenant role.
	RoleMapping map[string]Role `json:"role_mapping,omitempty" yaml:"role_mapping,omitempty"`
	// CeilingMapping maps a group to a member ceiling.
	CeilingMapping map[string]AccessLevel `json:"ceiling_mapping,omitempty" yaml:"ceiling_mapping,omitempty"`
	// ProjectMapping maps a group to direct project grants.
	ProjectMapping []SSOProjectMapping `json:"project_mapping,omitempty" yaml:"project_mapping,omitempty"`
	// RedirectURL is the address to register with the provider for this
	// tenant, when the server knows it.
	RedirectURL string `json:"redirect_url,omitempty" yaml:"redirect_url,omitempty"`
}

// SetSSOOptInInput opts a tenant in to an instance provider, or changes its
// opt-in; an omitted field keeps its value, or its default on opting in.
type SetSSOOptInInput struct {
	// Enabled offers the provider at sign-in; on by default.
	Enabled *bool `json:"enabled,omitempty"`
	// AutoCreate creates an account for a verified email nobody holds.
	AutoCreate *bool `json:"auto_create,omitempty"`
	// DefaultRole is the role a created person gets; member by default.
	DefaultRole *Role `json:"default_role,omitempty"`
	// TrustMFA skips the tenant's second factor when the provider asserts one.
	TrustMFA *bool `json:"trust_mfa,omitempty"`
	// AllowedDomains replaces the tenant's own allowed domains.
	AllowedDomains *[]string `json:"allowed_domains,omitempty"`
	// RoleMapping replaces the group to role mapping.
	RoleMapping *map[string]Role `json:"role_mapping,omitempty"`
	// CeilingMapping replaces the group to ceiling mapping.
	CeilingMapping *map[string]AccessLevel `json:"ceiling_mapping,omitempty"`
	// ProjectMapping replaces the group to project grant mapping.
	ProjectMapping *[]SSOProjectMapping `json:"project_mapping,omitempty"`
}

// Apply returns p with the input's fields set.
func (in SetSSOOptInInput) Apply(p SSOProvider) SSOProvider {
	setB := func(dst *bool, v *bool) {
		if v != nil {
			*dst = *v
		}
	}
	setB(&p.Enabled, in.Enabled)
	setB(&p.AutoCreate, in.AutoCreate)
	setB(&p.TrustMFA, in.TrustMFA)
	if in.DefaultRole != nil {
		p.DefaultRole = *in.DefaultRole
	}
	if in.AllowedDomains != nil {
		p.AllowedDomains = slices.Clone(*in.AllowedDomains)
	}
	if in.RoleMapping != nil {
		p.RoleMapping = maps.Clone(*in.RoleMapping)
	}
	if in.CeilingMapping != nil {
		p.CeilingMapping = maps.Clone(*in.CeilingMapping)
	}
	if in.ProjectMapping != nil {
		p.ProjectMapping = slices.Clone(*in.ProjectMapping)
	}
	return p
}

// SSOOptOut reports what opting out of an instance provider cleared.
type SSOOptOut struct {
	// Key is the provider opted out of.
	Key string `json:"key" yaml:"key"`
	// RolesRestored counts the members whose mapped role went back to the
	// one they held before.
	RolesRestored int `json:"roles_restored" yaml:"roles_restored"`
	// CeilingsCleared counts the member ceilings the mapping wrote.
	CeilingsCleared int `json:"ceilings_cleared" yaml:"ceilings_cleared"`
	// GrantsRemoved counts the project grants the mapping wrote.
	GrantsRemoved int `json:"grants_removed" yaml:"grants_removed"`
}
