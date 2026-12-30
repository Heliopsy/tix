// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/heliopsy/tix/internal/core"
)

// initialCredentialsCookie carries the passwords a tenant creation generated
// to the screen that shows them once.
const initialCredentialsCookie = "tix_initial_credentials" // #nosec G101 -- a cookie name, not a credential

// globalRoutes are the global admin area: every tenant, the global admins,
// and the users of any tenant.
func (h *handler) globalRoutes() []route {
	return []route{
		get(RouteGlobal, "globaladmin.html", h.showGlobal, "ListTenants", "ListGlobalAdmins", "ListAccounts",
			"ListInstanceSSOProviders"),
		post(RouteGlobalSSO, h.createInstanceSSO, "CreateInstanceSSOProvider"),
		post(RouteGlobalSSOUpdate, h.updateInstanceSSO, "UpdateInstanceSSOProvider"),
		post(RouteGlobalSSODelete, h.deleteInstanceSSO, "DeleteInstanceSSOProvider"),
		post(RouteGlobalTenants, h.createTenant, "CreateTenant"),
		post(RouteGlobalTenantRename, h.renameTenant, "UpdateTenant"),
		post(RouteGlobalTenantDelete, h.deleteTenant, "DeleteTenant"),
		post(RouteGlobalAdmins, h.grantGlobalAdmin, "GrantGlobalAdmin"),
		post(RouteGlobalAdminRevoke, h.revokeGlobalAdmin, "RevokeGlobalAdmin"),
		get(RouteGlobalTenant, "globalusers.html", h.showGlobalUsers, "ListTenantUsers", "GetTenant", "ListTenantDomains"),
		post(RouteGlobalUsers, h.createGlobalUser, "CreateTenantUser"),
		post(RouteGlobalMembers, h.addGlobalMember, "AddTenantMember"),
		post(RouteGlobalUserUpdate, h.updateGlobalUser, "UpdateTenantUser"),
		post(RouteGlobalUserDelete, h.deleteGlobalUser, "DeleteTenantUser"),
		post(RouteGlobalDomain, h.updateGlobalDomain, "UpdateDomain"),
		get(RouteGlobalAccount, accountLogTemplate, h.showGlobalAccountLog, "GetAccountLogFor"),
	}
}

// globalView is what the global admin screen renders.
type globalView struct {
	Tenants []globalTenantRow
	Pager   pager
	Admins  []core.User
	// Credentials are the passwords the last tenant creation generated, shown
	// once and gone on the next load.
	Credentials []oneTimeSecret
	// Own is the reader's own tenant, which is marked and cannot be deleted
	// from here: doing that would end the reader's own access mid-click.
	Own string
	// AdminRows are the First admins inputs of the create tenant dialog.
	AdminRows []adminRow
	// MaxAdmins is how many rows Add another may grow the dialog to.
	MaxAdmins int
	// Accounts are the people the First admins inputs suggest, at most
	// accountSuggestions of them; AccountsCapped says there are more.
	Accounts       []core.TenantAccount
	AccountsCapped bool
	// Instances are the instance sign-in providers tenants may opt in to.
	Instances []core.InstanceSSOProvider
	// InstanceKinds are the kinds an instance provider may be.
	InstanceKinds []core.SSOKind
	// RedirectURL is the address to register with an instance provider.
	RedirectURL string
}

// AccountLimit is the most accounts the create tenant dialog suggests.
func (globalView) AccountLimit() int { return accountSuggestions }

// accountSuggestions bounds the accounts the create tenant dialog suggests.
// Past it the reader types the address or handle, which the service resolves.
const accountSuggestions = 200

// adminRowsDrawn is how many First admins rows a fresh dialog draws, which is
// as many as a reader without scripting can fill.
const adminRowsDrawn = 3

// adminRow is one First admins input: what was typed in it, and the field
// name a refusal about it is recorded under.
type adminRow struct {
	Index int
	Value string
}

// Field is the name a refusal about this row is recorded under.
func (a adminRow) Field() string { return adminRowField(a.Index) }

// adminRowField names the refusal of one First admins row.
func adminRowField(row int) string { return "admins-" + strconv.Itoa(row) }

// adminRowsOf is the dialog's rows: as typed after a refusal, empty ones
// included so each refusal stays beside its row, and never fewer than
// adminRowsDrawn.
func adminRowsOf(d dialogState) []adminRow {
	values := d.Values["admins"]
	out := make([]adminRow, 0, max(len(values), adminRowsDrawn))
	for i, v := range values {
		out = append(out, adminRow{Index: i, Value: v})
	}
	for i := len(out); i < adminRowsDrawn; i++ {
		out = append(out, adminRow{Index: i})
	}
	return out
}

// globalTenantRow is one tenant of the listing.
type globalTenantRow struct {
	Tenant core.Tenant
	Own    bool
}

// showGlobal renders every tenant and the global admins. A reader who is not
// a global admin is refused by ListGlobalAdmins, which the service decides.
func (h *handler) showGlobal(w http.ResponseWriter, r *http.Request) error {
	admins, err := h.svc.ListGlobalAdmins(r.Context())
	if err != nil {
		return err
	}
	size := h.rowsPerPage(r)
	read := func(cursor string, limit int) ([]core.Tenant, string, error) {
		return h.svc.ListTenants(r.Context(), core.Page{Cursor: cursor, Limit: limit})
	}
	pos, err := locate(r, size, walkOf(read))
	if err != nil {
		return err
	}
	tenants, next, err := read(pos.Cursor, size)
	if err != nil {
		return err
	}
	accounts, more, err := h.svc.ListAccounts(r.Context(), core.AccountFilter{Page: core.Page{Limit: accountSuggestions}})
	if err != nil {
		return err
	}
	instances, err := h.svc.ListInstanceSSOProviders(r.Context())
	if err != nil {
		return err
	}
	actor, _ := core.ActorFrom(r.Context())
	data := globalView{Instances: instances, InstanceKinds: core.SSOInstanceKinds,
		RedirectURL: baseURL(r) + RouteSSOCallback, Admins: admins, Pager: newPager(r, RouteGlobal, next, len(tenants), "tenants", SizeParam).counted(pos, size),
		Credentials: credentialSecrets(readOneTimeCookie(w, r, initialCredentialsCookie, RouteGlobal)),
		AdminRows:   adminRowsOf(dialogOf(r).For("tenant-new")), MaxAdmins: core.MaxTenantAdmins,
		Accounts: accounts, AccountsCapped: more != ""}
	for _, t := range tenants {
		row := globalTenantRow{Tenant: t, Own: actor != nil && t.ID == actor.TenantID}
		data.Tenants = append(data.Tenants, row)
	}
	return h.render(w, r, "globaladmin.html", "Global admin", data)
}

// credentialSecrets turns the cookie's value back into one secret per
// generated password, each with its own copy button.
func credentialSecrets(raw string) []oneTimeSecret {
	if raw == "" {
		return nil
	}
	body, err := base64.RawURLEncoding.DecodeString(raw)
	if err != nil {
		return nil
	}
	var rows [][3]string
	if json.Unmarshal(body, &rows) != nil {
		return nil
	}
	out := make([]oneTimeSecret, 0, len(rows))
	for i, row := range rows {
		out = append(out, oneTimeSecret{
			ID:      "initial-password-" + string(rune('a'+i)),
			Heading: row[0],
			Note:    row[1],
			Value:   row[2],
		})
	}
	return out
}

// credentialRows is the cookie's shape: email, handle and password, positional.
// The value lives for one redirect, so it carries no field names; it is the
// cookie's attributes, not its encoding, that keep it from leaking.
func credentialRows(creds []core.InitialCredential) [][3]string {
	out := make([][3]string, 0, len(creds))
	for _, c := range creds {
		out = append(out, [3]string{c.Email, c.Handle, c.Password})
	}
	return out
}

// adminsOf reads the first admins from the form's rows, each an address or a
// handle, and which row each came from. A row holding a pasted list, split by
// lines, commas or semicolons, gives one admin per entry.
func adminsOf(r *http.Request) ([]core.TenantAdminInput, []int) {
	split := strings.NewReplacer(",", "\n", ";", "\n")
	var out []core.TenantAdminInput
	var rows []int
	for row, value := range r.PostForm["admins"] {
		for _, entry := range strings.Split(split.Replace(value), "\n") {
			if entry = strings.TrimSpace(entry); entry != "" {
				out = append(out, core.TenantAdminInput{Email: entry})
				rows = append(rows, row)
			}
		}
	}
	return out, rows
}

// onAdminRow moves a refusal about one admin to the row it was typed in, so
// the dialog draws it there.
func onAdminRow(err error, rows []int) error {
	index, ok := core.IndexOf(err)
	if !ok || core.FieldOf(err) != "admins" || index < 0 || index >= len(rows) {
		return err
	}
	return core.OnField(err, adminRowField(rows[index]))
}

// createTenant creates a tenant with its first admins and hands the generated
// passwords to the next load of the screen, in a cookie that only that
// screen reads and that it clears as it reads it.
func (h *handler) createTenant(w http.ResponseWriter, r *http.Request) error {
	admins, rows := adminsOf(r)
	created, err := h.svc.CreateTenant(r.Context(), core.CreateTenantInput{
		Key: field(r, "key"), Name: field(r, "name"), Admins: admins,
	})
	if err != nil {
		return h.refuseIn(w, r, "tenant-new", RouteGlobal, onAdminRow(err, rows), h.showGlobal)
	}
	if len(created.InitialCredentials) > 0 {
		body, err := json.Marshal(credentialRows(created.InitialCredentials))
		if err != nil {
			return core.Internal("carrying the generated passwords: %v", err)
		}
		// #nosec G124 -- one-time value, HttpOnly, cleared by the screen that shows it
		http.SetCookie(w, oneTimeCookie(initialCredentialsCookie, RouteGlobal,
			base64.RawURLEncoding.EncodeToString(body), h.secureCookie(r)))
	}
	redirect(w, r, RouteGlobal, "tenant created")
	return nil
}

// Forms on these screens name the tenant they act on as "target". The
// "tenant" parameter is refused on every route, because a session's own
// tenant never comes from the request; this one is what a global admin is
// acting on, and the service decides whether they may.

// renameTenant changes any tenant's name.
func (h *handler) renameTenant(w http.ResponseWriter, r *http.Request) error {
	name := field(r, "name")
	key := field(r, "target")
	if _, err := h.svc.UpdateTenant(r.Context(), key, core.UpdateTenantInput{Name: &name}); err != nil {
		return h.refuseIn(w, r, "tenant-rename-"+key, RouteGlobal, err, h.showGlobal)
	}
	redirect(w, r, RouteGlobal, "tenant renamed")
	return nil
}

// deleteTenant soft deletes any tenant but the reader's own.
func (h *handler) deleteTenant(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteTenant(r.Context(), field(r, "target")); err != nil {
		return err
	}
	redirect(w, r, RouteGlobal, "tenant deleted")
	return nil
}

// grantGlobalAdmin makes a user a global admin.
func (h *handler) grantGlobalAdmin(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.svc.GrantGlobalAdmin(r.Context(), core.GlobalAdminInput{Email: field(r, "email")}); err != nil {
		return h.refuseIn(w, r, "global-grant", RouteGlobal, err, h.showGlobal)
	}
	redirect(w, r, RouteGlobal, "global admin granted")
	return nil
}

// revokeGlobalAdmin takes global admin away.
func (h *handler) revokeGlobalAdmin(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.RevokeGlobalAdmin(r.Context(), field(r, "email")); err != nil {
		return err
	}
	redirect(w, r, RouteGlobal, "global admin revoked")
	return nil
}

// globalUsersView is what the screen of one tenant's users renders.
type globalUsersView struct {
	Tenant core.Tenant
	Users  []userRow
	Roles  []core.Role
	Pager  pager
	// Domains are the tenant's hostnames, each with whether it is shared.
	Domains []core.Domain
}

// globalUsersPath is the users screen of one tenant.
func globalUsersPath(tenant string) string {
	return strings.Replace(RouteGlobalTenant, "{key}", url.PathEscape(tenant), 1)
}

// showGlobalUsers renders the users of the tenant named in the path.
func (h *handler) showGlobalUsers(w http.ResponseWriter, r *http.Request) error {
	key := strings.TrimSpace(r.PathValue("key"))
	size := h.rowsPerPage(r)
	read := func(cursor string, limit int) ([]core.TenantUser, string, error) {
		return h.svc.ListTenantUsers(r.Context(), key, core.UserFilter{Page: core.Page{Cursor: cursor, Limit: limit}})
	}
	pos, err := locate(r, size, walkOf(read))
	if err != nil {
		return err
	}
	users, next, err := read(pos.Cursor, size)
	if err != nil {
		return err
	}
	tenant, err := h.svc.GetTenant(r.Context(), key)
	if err != nil {
		return err
	}
	domains, err := h.svc.ListTenantDomains(r.Context(), tenant.Key)
	if err != nil {
		return err
	}
	data := globalUsersView{Tenant: *tenant, Roles: core.Roles, Domains: domains,
		Pager: newPager(r, globalUsersPath(tenant.Key), next, len(users), "users", SizeParam).counted(pos, size)}
	for _, u := range users {
		data.Users = append(data.Users, userRow{User: u.User, Role: u.Role})
	}
	return h.render(w, r, "globalusers.html", "Users of a tenant", data)
}

// createGlobalUser creates a user in the named tenant.
func (h *handler) createGlobalUser(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "target")
	in := core.CreateUserInput{
		Email:       field(r, "email"),
		Password:    r.PostFormValue("password"),
		DisplayName: field(r, "display_name"),
		Role:        core.Role(field(r, "role")),
	}
	if _, err := h.svc.CreateTenantUser(r.Context(), key, in); err != nil {
		return h.refuseIn(w, r, "user-new", globalUsersPath(key), err, h.showGlobalUsersFor(key))
	}
	redirect(w, r, globalUsersPath(key), "user created")
	return nil
}

// addGlobalMember adds an existing account to the named tenant.
func (h *handler) addGlobalMember(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "target")
	in := core.AddTenantMemberInput{
		Email:  field(r, "email"),
		Handle: field(r, "handle"),
		Role:   core.Role(field(r, "role")),
	}
	if _, err := h.svc.AddTenantMember(r.Context(), key, in); err != nil {
		return h.refuseIn(w, r, "member-add", globalUsersPath(key), err, h.showGlobalUsersFor(key))
	}
	redirect(w, r, globalUsersPath(key), "person added")
	return nil
}

// showGlobalUsersFor draws one tenant's users for a refused form, whose
// request carries the tenant in the body rather than the address.
func (h *handler) showGlobalUsersFor(key string) func(http.ResponseWriter, *http.Request) error {
	return func(w http.ResponseWriter, r *http.Request) error {
		r.SetPathValue("key", key)
		return h.showGlobalUsers(w, r)
	}
}

// updateGlobalUser changes a user of the named tenant.
func (h *handler) updateGlobalUser(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "target")
	in := core.UpdateUserInput{}
	if name, ok := sent(r, "display_name"); ok {
		in.DisplayName = &name
	}
	if role := field(r, "role"); role != "" {
		value := core.Role(role)
		in.Role = &value
	}
	disabled := checked(r, "disabled")
	in.Disabled = &disabled
	if _, err := h.svc.UpdateTenantUser(r.Context(), key, field(r, "id"), in); err != nil {
		return err
	}
	redirect(w, r, globalUsersPath(key), "user updated")
	return nil
}

// updateGlobalDomain marks or unmarks a domain of the named tenant as shared.
func (h *handler) updateGlobalDomain(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "target")
	shared := field(r, "shared") == "1"
	if _, err := h.svc.UpdateDomain(r.Context(), field(r, "hostname"), core.UpdateDomainInput{Shared: &shared}); err != nil {
		return err
	}
	if shared {
		redirect(w, r, globalUsersPath(key)+"#domains", "domain shared")
		return nil
	}
	redirect(w, r, globalUsersPath(key)+"#domains", "domain no longer shared")
	return nil
}

// deleteGlobalUser deletes a user of the named tenant.
func (h *handler) deleteGlobalUser(w http.ResponseWriter, r *http.Request) error {
	key := field(r, "target")
	if err := h.svc.DeleteTenantUser(r.Context(), key, field(r, "id")); err != nil {
		return err
	}
	redirect(w, r, globalUsersPath(key), "user deleted")
	return nil
}
