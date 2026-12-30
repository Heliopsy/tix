// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import (
	"testing"
)

func TestAnInstanceProviderFillsAnOptInRow(t *testing.T) {
	in := CreateInstanceSSOProviderInput{Key: " Corp ", Kind: SSOKindOIDC, Issuer: " https://id.example.com ",
		ClientID: "tix", Scopes: []string{"openid", "openid"}, GroupsClaim: "roles", AllowedDomains: []string{"@Example.com"},
		MFAValues: []string{"mfa"}, AllowedOrgs: []string{"Acme"}, WebURL: "https://gh.example.com/",
		APIURL: "https://gh.example.com/api/v3/"}
	i := in.Provider()
	i.Normalize()
	if i.Key != "corp" || i.DisplayName != "corp" || !i.Enabled || i.Issuer != "https://id.example.com" ||
		len(i.Scopes) != 1 || i.AllowedDomains[0] != "example.com" || i.AllowedOrgs[0] != "acme" ||
		i.WebURL != "https://gh.example.com" {
		t.Fatalf("normalised instance provider = %+v", i)
	}
	i.ID, i.SealedSecret, i.SecretNonce, i.SecretHint, i.SecretSet = "i1", "sealed", "nonce", "abcd", true
	row := SSOProvider{ID: "row", Key: "corp", Enabled: true, RoleMapping: map[string]Role{"eng": RoleAdmin}}
	i.Fill(&row)
	if row.Issuer != i.Issuer || row.GroupsClaim != "roles" || row.SealedSecret != "sealed" || !row.Enabled ||
		row.Instance == nil || row.Instance.ID != "i1" || !row.Instance.TenantEnabled || row.RoleMapping["eng"] != RoleAdmin {
		t.Fatalf("filled row = %+v", row)
	}
	i.Enabled = false
	off := SSOProvider{Enabled: true}
	i.Fill(&off)
	if off.Enabled || !off.Instance.TenantEnabled {
		t.Errorf("the operator's switch off = %v, tenant %v; want off, the tenant's own kept", off.Enabled,
			off.Instance.TenantEnabled)
	}
	r := i.Redacted()
	if r.SealedSecret != "" || r.SecretNonce != "" || r.SecretHint != "" || !r.SecretSet {
		t.Errorf("redacted = %+v", r)
	}
}

func TestAnInstanceProviderIsValidatedAsATenantOneOfItsKind(t *testing.T) {
	ok := InstanceSSOProvider{Key: "corp", Kind: SSOKindOIDC, DisplayName: "Corp", Issuer: "https://id.example.com",
		ClientID: "tix"}
	if err := ok.Validate(); err != nil {
		t.Fatalf("a valid instance provider: %v", err)
	}
	for name, edit := range map[string]func(*InstanceSSOProvider){
		"saml":         func(i *InstanceSSOProvider) { i.Kind = SSOKindSAML },
		"no client":    func(i *InstanceSSOProvider) { i.ClientID = "" },
		"a bad key":    func(i *InstanceSSOProvider) { i.Key = "Bad Key" },
		"a bad issuer": func(i *InstanceSSOProvider) { i.Issuer = "not a url" },
	} {
		bad := ok
		edit(&bad)
		if err := bad.Validate(); !IsKind(err, KindInvalid) {
			t.Errorf("%s = %v, want invalid", name, err)
		}
	}
}

func TestInstanceInputsApplyOnlyWhatTheyName(t *testing.T) {
	name, on, issuer := "Corp ID", false, " https://new.example.com "
	scopes, domains := []string{"openid"}, []string{"example.com"}
	empty := ""
	i := UpdateInstanceSSOProviderInput{DisplayName: &name, Enabled: &on, Issuer: &issuer, Scopes: &scopes,
		AllowedDomains: &domains, ClientID: &empty, EmailClaim: &empty, NameClaim: &empty, UsernameClaim: &empty,
		GroupsClaim: &empty, MFAValues: &scopes, AllowedOrgs: &domains, WebURL: &empty, APIURL: &empty,
	}.Apply(InstanceSSOProvider{Key: "corp", DisplayName: "Corp", Enabled: true, ClientID: "tix"})
	if i.DisplayName != name || i.Enabled || i.Issuer != "https://new.example.com" || i.ClientID != "" ||
		len(i.Scopes) != 1 || len(i.AllowedDomains) != 1 || i.Key != "corp" {
		t.Errorf("applied = %+v", i)
	}
	kept := UpdateInstanceSSOProviderInput{}.Apply(InstanceSSOProvider{DisplayName: "Corp", ClientID: "tix"})
	if kept.DisplayName != "Corp" || kept.ClientID != "tix" {
		t.Errorf("an empty update changed %+v", kept)
	}

	role, yes := RoleViewer, true
	mapping := map[string]Role{"eng": RoleAdmin}
	ceilings := map[string]AccessLevel{"eng": LevelInternal}
	projects := []SSOProjectMapping{{Group: "eng", Project: "web", Role: ProjectRoleMember}}
	p := SetSSOOptInInput{Enabled: &on, AutoCreate: &yes, TrustMFA: &yes, DefaultRole: &role, AllowedDomains: &domains,
		RoleMapping: &mapping, CeilingMapping: &ceilings, ProjectMapping: &projects,
	}.Apply(SSOProvider{Enabled: true, DefaultRole: RoleMember})
	if p.Enabled || !p.AutoCreate || !p.TrustMFA || p.DefaultRole != RoleViewer || len(p.AllowedDomains) != 1 ||
		p.RoleMapping["eng"] != RoleAdmin || p.CeilingMapping["eng"] != LevelInternal || len(p.ProjectMapping) != 1 {
		t.Errorf("opt-in applied = %+v", p)
	}
	mapping["eng"] = RoleViewer
	if p.RoleMapping["eng"] != RoleAdmin {
		t.Error("the applied mapping shares the input's map")
	}
}

func TestAProjectMappingIsValidated(t *testing.T) {
	base := SSOProvider{Key: "corp", Kind: SSOKindOIDC, DisplayName: "Corp", ClientID: "tix",
		Issuer: "https://id.example.com", DefaultRole: RoleMember}
	for name, tc := range map[string]struct {
		m    SSOProjectMapping
		want bool
	}{
		"a member grant":   {SSOProjectMapping{Group: "eng", Project: "web", Role: ProjectRoleMember}, true},
		"with a ceiling":   {SSOProjectMapping{Group: "eng", Project: "web", Role: ProjectRoleManager, Ceiling: LevelInternal}, true},
		"no group":         {SSOProjectMapping{Project: "web", Role: ProjectRoleMember}, false},
		"no project":       {SSOProjectMapping{Group: "eng", Role: ProjectRoleMember}, false},
		"the role none":    {SSOProjectMapping{Group: "eng", Project: "web", Role: ProjectRoleNone}, false},
		"an unknown role":  {SSOProjectMapping{Group: "eng", Project: "web", Role: "boss"}, false},
		"an unknown level": {SSOProjectMapping{Group: "eng", Project: "web", Role: ProjectRoleMember, Ceiling: "secret"}, false},
	} {
		p := base
		p.ProjectMapping = []SSOProjectMapping{tc.m}
		err := p.Validate()
		if tc.want != (err == nil) {
			t.Errorf("%s: Validate = %v, want ok %v", name, err, tc.want)
		}
		if err != nil && FieldOf(err) != "project_mapping" {
			t.Errorf("%s: refused on %q, want project_mapping", name, FieldOf(err))
		}
	}
}
