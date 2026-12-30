// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"sort"
	"strings"

	"github.com/heliopsy/tix/internal/core"
)

// optInRow is one instance provider on the Single sign-on screen, with the
// tenant's mapping as the dialog's boxes draw it.
type optInRow struct {
	core.SSOOptIn
	Mapping  string
	Projects string
}

// withOptIns adds the instance providers to the Single sign-on screen while
// the tenant has the flag on. The service decides; a refusal for the flag
// being off leaves the section out.
func (h *handler) withOptIns(r *http.Request, v *ssoView) error {
	list, err := h.svc.ListSSOOptIns(r.Context())
	switch {
	case core.IsKind(err, core.KindPrecondition):
		return nil
	case err != nil:
		return err
	}
	v.InstanceOn = true
	for _, o := range list {
		v.OptIns = append(v.OptIns, optInRow{SSOOptIn: o, Mapping: mappingText(o.RoleMapping, o.CeilingMapping),
			Projects: projectMappingText(o.ProjectMapping)})
	}
	return nil
}

// projectMappingText renders a project mapping one group=project:role per
// line, with :level after a mapping that carries a ceiling.
func projectMappingText(m []core.SSOProjectMapping) string {
	lines := make([]string, 0, len(m))
	for _, p := range m {
		line := p.Group + "=" + p.Project + ":" + string(p.Role)
		if p.Ceiling != "" {
			line += ":" + string(p.Ceiling)
		}
		lines = append(lines, line)
	}
	sort.Strings(lines)
	return strings.Join(lines, "\n")
}

// parseProjectMapping reads the project mapping box: one
// group=project:role or group=project:role:level per line.
func parseProjectMapping(raw string) ([]core.SSOProjectMapping, error) {
	out := []core.SSOProjectMapping{}
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		group, rest, ok := strings.Cut(line, "=")
		parts := strings.Split(rest, ":")
		if !ok || strings.TrimSpace(group) == "" || len(parts) < 2 || len(parts) > 3 {
			return nil, core.OnField(core.Invalid("project mapping line %q is not group=project:role", line),
				"project_mapping")
		}
		m := core.SSOProjectMapping{Group: strings.TrimSpace(group), Project: strings.TrimSpace(parts[0]),
			Role: core.ProjectRole(strings.TrimSpace(parts[1]))}
		if len(parts) == 3 {
			level, err := core.ParseAccessLevel(parts[2])
			if err != nil {
				return nil, core.OnField(err, "project_mapping")
			}
			m.Ceiling = level
		}
		out = append(out, m)
	}
	return out, nil
}

// setSSOOptIn opts the tenant in to an instance provider, or saves its
// opt-in, from the provider's dialog. Every setting the dialog draws is sent.
func (h *handler) setSSOOptIn(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "key")
	dialog := "sso-optin-" + key
	mapping, ceilings, err := parseMapping(r.PostFormValue("role_mapping"))
	if err != nil {
		return h.refuseIn(w, r, dialog, RouteSSO, err, h.showSSO)
	}
	projects, err := parseProjectMapping(r.PostFormValue("project_mapping"))
	if err != nil {
		return h.refuseIn(w, r, dialog, RouteSSO, err, h.showSSO)
	}
	flag := func(name string) *bool { v := checked(r, name); return &v }
	role := core.Role(field(r, "default_role"))
	domains := fieldList(r, "allowed_domains")
	in := core.SetSSOOptInInput{Enabled: flag("enabled"), AutoCreate: flag("auto_create"), TrustMFA: flag("trust_mfa"),
		DefaultRole: &role, AllowedDomains: &domains, RoleMapping: &mapping, ProjectMapping: &projects}
	if len(ceilings) > 0 || ceilingsOf(h.whoAmI(r)) != nil {
		in.CeilingMapping = &ceilings
	}
	if _, err := h.svc.SetSSOOptIn(r.Context(), key, in); err != nil {
		return h.refuseIn(w, r, dialog, RouteSSO, err, h.showSSO)
	}
	redirect(w, r, RouteSSO, "instance provider opt-in saved")
	return nil
}

// optOutSSO opts the tenant out of an instance provider from its confirm
// dialog.
func (h *handler) optOutSSO(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "key")
	if _, err := h.svc.DeleteSSOOptIn(r.Context(), key); err != nil {
		return h.refuseIn(w, r, "sso-optout-"+key, RouteSSO, err, h.showSSO)
	}
	redirect(w, r, RouteSSO, "opted out of the instance provider")
	return nil
}

// createInstanceSSO adds an instance provider from the global admin screen.
func (h *handler) createInstanceSSO(w http.ResponseWriter, r *http.Request) error {
	in := core.CreateInstanceSSOProviderInput{
		Key: field(r, "key"), Kind: core.SSOKind(field(r, "kind")), DisplayName: field(r, "display_name"),
		Disabled: !checked(r, "enabled"), AllowedDomains: fieldList(r, "allowed_domains"),
		Issuer: field(r, "issuer"), ClientID: field(r, "client_id"), ClientSecret: r.PostFormValue("client_secret"),
		Scopes: fieldList(r, "scopes"), EmailClaim: field(r, "email_claim"), NameClaim: field(r, "name_claim"),
		UsernameClaim: field(r, "username_claim"), GroupsClaim: field(r, "groups_claim"),
		MFAValues: fieldList(r, "mfa_values"), AllowedOrgs: fieldList(r, "allowed_orgs"),
		WebURL: field(r, "web_url"), APIURL: field(r, "api_url"),
	}
	if _, err := h.svc.CreateInstanceSSOProvider(r.Context(), in); err != nil {
		return h.refuseIn(w, r, "instance-sso-new", RouteGlobal, err, h.showGlobal)
	}
	redirect(w, r, RouteGlobal, "instance provider added")
	return nil
}

// updateInstanceSSO saves an instance provider's edit dialog; a blank secret
// keeps the stored one.
func (h *handler) updateInstanceSSO(w http.ResponseWriter, r *http.Request) error {
	id := field(r, "id")
	str := func(name string) *string { v := field(r, name); return &v }
	list := func(name string) *[]string { v := fieldList(r, name); return &v }
	enabled := checked(r, "enabled")
	in := core.UpdateInstanceSSOProviderInput{
		DisplayName: str("display_name"), Enabled: &enabled, AllowedDomains: list("allowed_domains"),
		ClientID: str("client_id"), Scopes: list("scopes"), MFAValues: list("mfa_values"),
		AllowedOrgs: list("allowed_orgs"),
	}
	if core.SSOKind(field(r, "kind")) == core.SSOKindGitHub {
		in.WebURL, in.APIURL = str("web_url"), str("api_url")
	} else {
		in.Issuer, in.EmailClaim, in.NameClaim = str("issuer"), str("email_claim"), str("name_claim")
		in.UsernameClaim, in.GroupsClaim = str("username_claim"), str("groups_claim")
	}
	if secret := r.PostFormValue("client_secret"); secret != "" {
		in.ClientSecret = &secret
	}
	if _, err := h.svc.UpdateInstanceSSOProvider(r.Context(), id, in); err != nil {
		return h.refuseIn(w, r, "instance-sso-edit-"+id, RouteGlobal, err, h.showGlobal)
	}
	redirect(w, r, RouteGlobal, "instance provider saved")
	return nil
}

// deleteInstanceSSO removes an instance provider from its confirm dialog.
func (h *handler) deleteInstanceSSO(w http.ResponseWriter, r *http.Request) error {
	id := field(r, "id")
	if err := h.svc.DeleteInstanceSSOProvider(r.Context(), id); err != nil {
		return h.refuseIn(w, r, "instance-sso-delete-"+id, RouteGlobal, err, h.showGlobal)
	}
	redirect(w, r, RouteGlobal, "instance provider removed")
	return nil
}

// instanceSSOFormView is what the settings an instance provider's new and
// edit dialogs share draw from.
type instanceSSOFormView struct {
	Dialog   dialogState
	ID       string
	Provider core.InstanceSSOProvider
}

// newInstanceSSOForm builds one dialog's shared settings: a listed
// provider's, or a new one's defaults when row is not one.
func newInstanceSSOForm(d dialogState, id string, row any) instanceSSOFormView {
	out := instanceSSOFormView{Dialog: d, ID: id, Provider: core.InstanceSSOProvider{Enabled: true}}
	if p, ok := row.(core.InstanceSSOProvider); ok {
		out.Provider = p
	}
	return out
}
