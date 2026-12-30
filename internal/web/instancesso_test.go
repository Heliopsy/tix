// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/sso/ssotest"
)

// addInstanceProvider makes alice a global admin and adds instance provider
// corp through the global admin screen.
func addInstanceProvider(t *testing.T, f *fixture) *ssotest.OIDC {
	t.Helper()
	f.makeGlobalAdmin()
	idp := ssotest.NewOIDC(t, f.clock.Now)
	resp := f.as("alice").post("/admin/global/sso", url.Values{
		"key": {"corp"}, "kind": {"oidc"}, "display_name": {"Corp ID"}, "issuer": {idp.Issuer()},
		"client_id": {idp.ClientID}, "client_secret": {idp.ClientSecret}, "enabled": {"1"},
	})
	wantStatus(t, resp, http.StatusSeeOther)
	return idp
}

// instanceRow is one instance provider's row of the global admin screen.
func instanceRow(t *testing.T, page, key string) string {
	t.Helper()
	return between(t, page, `<li class="recrow" id="instance-`+key+`"`, "</li>")
}

func TestTheGlobalAdminScreenAddsEditsAndRemovesAnInstanceProvider(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	idp := addInstanceProvider(t, f)
	admin := f.as("alice")
	page := admin.page("/admin/global")
	row := instanceRow(t, page, "corp")
	if !strings.Contains(row, "Corp ID") || !strings.Contains(row, idp.Issuer()) || !strings.Contains(row, "secret set") {
		t.Fatalf("the instance provider's row:\n%s", row)
	}
	if strings.Contains(page, idp.ClientSecret) {
		t.Error("the screen shows the client secret")
	}
	form := between(t, page, `action="/admin/global/sso/update">`, `</form>`)
	id := between(t, form, `name="id" value="`, `"`)
	saved := admin.post("/admin/global/sso/update", url.Values{"id": {id}, "kind": {"oidc"},
		"display_name": {"Corporate"}, "issuer": {idp.Issuer()}, "client_id": {idp.ClientID}, "enabled": {"1"}})
	wantStatus(t, saved, http.StatusSeeOther)
	if row := instanceRow(t, admin.page("/admin/global"), "corp"); !strings.Contains(row, "Corporate") {
		t.Errorf("the rename did not land:\n%s", row)
	}
	bad := admin.post("/admin/global/sso", url.Values{"key": {"okta"}, "kind": {"saml"}})
	if bad.StatusCode != http.StatusBadRequest {
		t.Errorf("a saml instance provider = %d, want 400", bad.StatusCode)
	}
	_ = bad.Body.Close()
	wantStatus(t, admin.post("/admin/global/sso/delete", url.Values{"id": {id}}), http.StatusSeeOther)
	if strings.Contains(admin.page("/admin/global"), `id="instance-corp"`) {
		t.Error("the instance provider is still listed after its removal")
	}
}

func TestATenantOptsInAndOutOnTheSingleSignOnScreen(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	addInstanceProvider(t, f)
	admin := f.as("alice")
	if strings.Contains(admin.page("/admin/sso"), `id="instance-providers"`) {
		t.Fatal("the instance providers section is drawn while the flag is off")
	}
	wantStatus(t, admin.post("/admin/features/set", url.Values{"name": {"instance-sso"}, "enabled": {"on"}}),
		http.StatusSeeOther)
	section := between(t, admin.page("/admin/sso"), `<section id="instance-providers"`, `</section>`)
	if !strings.Contains(section, "Corp ID") || !strings.Contains(section, "not opted in") ||
		!strings.Contains(section, "sso-optin-corp") {
		t.Fatalf("the section before opting in:\n%s", section)
	}
	refused := admin.post("/admin/sso/instance", url.Values{"key": {"corp"}, "project_mapping": {"nonsense"}})
	if refused.StatusCode != http.StatusBadRequest {
		t.Errorf("a malformed project mapping = %d, want 400", refused.StatusCode)
	}
	_ = refused.Body.Close()
	wantStatus(t, admin.post("/admin/sso/instance", url.Values{"key": {"corp"}, "enabled": {"1"},
		"default_role": {"member"}, "role_mapping": {"corp-admins=admin"},
		"project_mapping": {"eng=infra:member"}}), http.StatusSeeOther)
	row := between(t, admin.page("/admin/sso"), `id="optin-corp"`, `</li>`)
	if !strings.Contains(row, "corp-admins=admin") || !strings.Contains(row, "eng=infra:member") ||
		!strings.Contains(row, "opted in") || strings.Contains(row, "not opted in") {
		t.Fatalf("the opted-in row:\n%s", row)
	}
	if login := f.as("").page("/login"); !strings.Contains(login, "Sign in with Corp ID") {
		t.Errorf("the sign-in screen does not offer the instance provider:\n%s", login)
	}
	wantStatus(t, admin.post("/admin/sso/instance/opt-out", url.Values{"key": {"corp"}}), http.StatusSeeOther)
	if row := between(t, admin.page("/admin/sso"), `id="optin-corp"`, `</li>`); !strings.Contains(row, "not opted in") {
		t.Errorf("the row after opting out:\n%s", row)
	}
	if strings.Contains(f.as("").page("/login"), "Sign in with Corp ID") {
		t.Error("the sign-in screen still offers the provider after the opt-out")
	}
}
