// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"context"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// makeGlobalAdmin makes the account behind the fixture's "alice" a global
// admin.
func (f *fixture) makeGlobalAdmin() {
	f.t.Helper()
	ctx := context.Background()
	if err := f.store.Update(ctx, core.TenantScope{TenantID: f.tenantA.ID}, func(tx store.Tx) error {
		return tx.SetUserGlobalAdmin(ctx, f.actorA.UserID, true)
	}); err != nil {
		f.t.Fatalf("making alice a global admin: %v", err)
	}
}

func TestTheGlobalAdminEntryIsOfferedOnlyToAGlobalAdmin(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	if strings.Contains(nav(t, f.as("alice").page("/tasks")), `href="/admin/global"`) {
		t.Error("a tenant admin is offered the global admin area")
	}
	resp := f.as("alice").get("/admin/global")
	wantStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()

	f.makeGlobalAdmin()
	if !strings.Contains(nav(t, f.as("alice").page("/tasks")), `href="/admin/global"`) {
		t.Error("a global admin is not offered the global admin area")
	}
}

var copyValue = regexp.MustCompile(`<code id="initial-password-[a-z]">([^<]+)</code>`)

func TestCreatingATenantShowsItsGeneratedPasswordsOnce(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	b.page("/admin/global")

	resp := b.post("/admin/global/tenants", url.Values{
		"key": {"test"}, "name": {"Test"}, "admins": {"villy@z09.test\nicek@z09.test"},
	})
	wantStatus(t, resp, http.StatusSeeOther)
	_ = resp.Body.Close()

	shown := b.page("/admin/global")
	secret := between(t, shown, `<section class="secret"`, "</section>")
	values := copyValue.FindAllStringSubmatch(secret, -1)
	if len(values) != 2 {
		t.Fatalf("the screen shows %d passwords, want 2:\n%s", len(values), secret)
	}
	for _, email := range []string{"villy@z09.test", "icek@z09.test"} {
		if !strings.Contains(secret, email) {
			t.Errorf("the passwords are not labelled with %s", email)
		}
	}
	if !strings.Contains(secret, `data-copy-target="initial-password-a"`) {
		t.Error("the first password has no copy button")
	}

	again := b.page("/admin/global")
	for _, v := range values {
		if strings.Contains(again, v[1]) {
			t.Errorf("a reload shows the password for the second time")
		}
	}
	users := b.page("/admin/global/tenants/test")
	if !strings.Contains(users, "villy@z09.test") || !strings.Contains(users, `role-admin`) {
		t.Errorf("the new tenant's users screen does not show villy as admin")
	}
}

// seedMember writes an account with an actor and a membership in a tenant,
// as user administration does, so the account holds a handle there.
func (f *fixture) seedMember(tenantID, handle, email string) {
	f.t.Helper()
	ctx := context.Background()
	if err := f.store.Update(ctx, core.TenantScope{TenantID: tenantID}, func(tx store.Tx) error {
		user := core.User{Email: email}
		if err := tx.CreateUser(ctx, &user, ""); err != nil {
			return err
		}
		actor := core.Actor{Kind: core.ActorUser, Handle: handle, UserID: user.ID}
		if err := tx.CreateActor(ctx, &actor); err != nil {
			return err
		}
		return tx.AddMember(ctx, &core.Membership{ActorID: actor.ID, Role: core.RoleMember})
	}); err != nil {
		f.t.Fatalf("seeding %s: %v", email, err)
	}
}

// adminRow is the list item of one First admins row of the create tenant
// dialog: its input and the refusal drawn beneath it.
func adminRow(t *testing.T, page string, row int) string {
	t.Helper()
	form := formAt(t, page, "/admin/global/tenants")
	return between(t, form, `<input id="tenant-admins-`+strconv.Itoa(row)+`"`, "</li>")
}

// The First admins are one input per admin, each suggesting accounts, with
// Add another left for the script to reveal, and every filled row becomes an
// admin.
func TestTheCreateTenantDialogTakesOneAdminPerRow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	page := b.page("/admin/global?dialog=tenant-new")
	form := formAt(t, page, "/admin/global/tenants")
	if strings.Contains(form, "<textarea") {
		t.Error("the First admins are still one text area")
	}
	if n := strings.Count(form, `name="admins"`); n != 3 {
		t.Errorf("the dialog draws %d First admins rows, want 3", n)
	}
	for row := range 3 {
		if input := adminRow(t, page, row); !strings.Contains(input, `list="tenant-accounts"`) {
			t.Errorf("row %d does not suggest accounts: %s", row, input)
		}
	}
	adder := between(t, form, `<button type="button"`, "</button>")
	if !strings.Contains(adder, `data-addrow="tenant-admins"`) || !strings.Contains(adder, " hidden") ||
		!strings.Contains(adder, "Add another") {
		t.Errorf("Add another is missing, or shown before the script can honour it: %s", adder)
	}

	resp := b.post("/admin/global/tenants", url.Values{
		"key": {"test"}, "name": {"Test"}, "admins": {"villy@z09.test", "", "icek@z09.test"},
	})
	wantStatus(t, resp, http.StatusSeeOther)
	_ = resp.Body.Close()
	users := b.page("/admin/global/tenants/test")
	for _, email := range []string{"villy@z09.test", "icek@z09.test"} {
		if !strings.Contains(users, email) {
			t.Errorf("%s typed in its own row is not a user of the new tenant", email)
		}
	}
}

// The suggestions are every tenant's people: the address is what is sent, and
// the label says whose handle in which tenant it is.
func TestTheCreateTenantDialogSuggestsExistingAccounts(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	f.seedMember(f.tenantB.ID, "pax", "pax@other.test")
	page := f.as("alice").page("/admin/global")
	list := between(t, formAt(t, page, "/admin/global/tenants"), `<datalist id="tenant-accounts">`, "</datalist>")
	if !strings.Contains(list, `<option value="pax@other.test" label="pax · Other Ltd (other)">`) {
		t.Errorf("the suggestions do not offer pax of Other Ltd by address: %s", list)
	}
	if strings.Contains(page, "Suggestions list the first") {
		t.Error("the dialog says the suggestions are cut short when they are not")
	}
}

// A refused row comes back as it was typed with the refusal beneath it, and
// the rows around it come back too, unmarked.
func TestARefusedAdminRowIsDrawnAgainWithItsMessage(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	f.seedMember(f.tenantA.ID, "pax", "pax@acme.test")
	f.seedMember(f.tenantB.ID, "pax", "pax@other.test")
	b := f.as("alice")
	b.page("/admin/global")

	resp := b.post("/admin/global/tenants", url.Values{
		"key": {"test"}, "name": {"Test"}, "admins": {"villy@z09.test", "pax", ""},
	})
	wantStatus(t, resp, http.StatusBadRequest)
	page := body(t, resp)

	first := adminRow(t, page, 0)
	if !strings.Contains(first, `value="villy@z09.test"`) || strings.Contains(first, "aria-invalid") ||
		strings.Contains(first, "field-error") {
		t.Errorf("the first row is not drawn as typed and unrefused: %s", first)
	}
	refused := adminRow(t, page, 1)
	if !strings.Contains(refused, `value="pax"`) || !strings.Contains(refused, `aria-invalid="true"`) ||
		!strings.Contains(refused, `aria-describedby="admins-1-error"`) {
		t.Errorf("the refused row is not drawn as typed and marked invalid: %s", refused)
	}
	note := between(t, refused, `<p class="field-error" id="admins-1-error"`, "</p>")
	for _, match := range []string{"pax@acme.test (acme)", "pax@other.test (other)"} {
		if !strings.Contains(note, match) {
			t.Errorf("the refusal beneath the row does not name %s: %s", match, note)
		}
	}
	if third := adminRow(t, page, 2); !strings.Contains(third, `value=""`) {
		t.Errorf("the empty third row is not drawn again: %s", third)
	}
}

// An admin row that is not an address, or a handle nobody holds, is refused
// beneath that row. A refusal of the admins once landed under a field the
// dialog has no control for, so it came back unchanged and said nothing.
func TestATenantAdminThatIsNotAnAddressIsRefusedBesideTheField(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	b.page("/admin/global")

	for admins, want := range map[string]string{
		"villy":                  "no account has the handle villy; give an email address to create one",
		"Villy <villy@z09.test>": "is not an email address",
	} {
		resp := b.post("/admin/global/tenants", url.Values{
			"key": {"test"}, "name": {"Test"}, "admins": {admins},
		})
		wantStatus(t, resp, http.StatusBadRequest)
		row := adminRow(t, body(t, resp), 0)
		if !strings.Contains(row, `id="admins-0-error"`) || !strings.Contains(row, want) {
			t.Errorf("admins %q: the refusal %q is not shown beneath its row: %s", admins, want, row)
		}
		if !strings.Contains(row, `aria-invalid="true"`) {
			t.Errorf("admins %q: the row is not marked invalid: %s", admins, row)
		}
	}
}

func TestATenantAdminCannotUseTheGlobalAdminArea(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	b.page("/tasks")
	for path, form := range map[string]url.Values{
		"/admin/global/tenants":        {"key": {"test"}, "name": {"Test"}},
		"/admin/global/admins":         {"email": {"alice@acme.test"}},
		"/admin/global/users":          {"target": {"other"}, "email": {"x@other.test"}},
		"/admin/global/tenants/delete": {"target": {"other"}},
	} {
		resp := b.post(path, form)
		if resp.StatusCode == http.StatusSeeOther {
			t.Errorf("POST %s by a tenant admin succeeded", path)
		}
		if strings.Contains(readAll(t, resp), "taken from the signed-in session") {
			t.Errorf("POST %s was refused for naming a tenant, before the service decided", path)
		}
	}
	resp := b.get("/admin/global/tenants/other")
	wantStatus(t, resp, http.StatusForbidden)
	_ = resp.Body.Close()
}

func TestTheGlobalAdminScreenRenamesDeletesGrantsAndRevokes(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	b.page("/admin/global")

	for _, step := range []struct {
		path string
		form url.Values
	}{
		{"/admin/global/tenants/rename", url.Values{"target": {"other"}, "name": {"Renamed Ltd"}}},
		{"/admin/global/admins", url.Values{"email": {"alice@acme.test"}}},
	} {
		resp := b.post(step.path, step.form)
		wantStatus(t, resp, http.StatusSeeOther)
		_ = resp.Body.Close()
	}
	if !strings.Contains(b.page("/admin/global"), "Renamed Ltd") {
		t.Error("the renamed tenant is not listed under its new name")
	}

	refused := b.post("/admin/global/tenants/rename", url.Values{"target": {"other"}, "name": {""}})
	if refused.StatusCode == http.StatusSeeOther {
		t.Error("renaming a tenant to nothing was accepted")
	}
	_ = refused.Body.Close()
	unknown := b.post("/admin/global/admins", url.Values{"email": {"nobody@acme.test"}})
	if unknown.StatusCode == http.StatusSeeOther {
		t.Error("granting an unknown address was accepted")
	}
	_ = unknown.Body.Close()
	last := b.post("/admin/global/admins/revoke", url.Values{"email": {"alice@acme.test"}})
	if last.StatusCode == http.StatusSeeOther {
		t.Error("revoking the last global admin was accepted")
	}
	_ = last.Body.Close()

	deleted := b.post("/admin/global/tenants/delete", url.Values{"target": {"other"}})
	wantStatus(t, deleted, http.StatusSeeOther)
	_ = deleted.Body.Close()
	if strings.Contains(b.page("/admin/global"), "Renamed Ltd") {
		t.Error("the deleted tenant is still listed")
	}
}

func TestTheGlobalAdminManagesAnotherTenantsUsersInTheBrowser(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	b.page("/admin/global/tenants/other")

	created := b.post("/admin/global/users", url.Values{"target": {"other"}, "email": {"carol@other.test"},
		"password": {"correct-horse-battery"}, "role": {"viewer"}})
	wantStatus(t, created, http.StatusSeeOther)
	_ = created.Body.Close()

	page := b.page("/admin/global/tenants/other")
	id := userIDFor(t, page, "carol@other.test")

	refused := b.post("/admin/global/users", url.Values{"target": {"other"}, "email": {""}})
	if refused.StatusCode == http.StatusSeeOther {
		t.Error("a user with no address was created")
	}
	if body := readAll(t, refused); !strings.Contains(body, "Users of") {
		t.Error("the refusal did not draw the tenant's users screen again")
	}

	updated := b.post("/admin/global/users/update", url.Values{"target": {"other"}, "id": {id},
		"display_name": {"Carol"}, "role": {"admin"}})
	wantStatus(t, updated, http.StatusSeeOther)
	_ = updated.Body.Close()
	if got := selectedRole(t, b.page("/admin/global/tenants/other"), id); got != "admin" {
		t.Errorf("carol's role after the update is %q, want admin", got)
	}

	deleted := b.post("/admin/global/users/delete", url.Values{"target": {"other"}, "id": {id}})
	wantStatus(t, deleted, http.StatusSeeOther)
	_ = deleted.Body.Close()
	if strings.Contains(b.page("/admin/global/tenants/other"), "carol@other.test") {
		t.Error("the deleted user is still listed")
	}
	for path, form := range map[string]url.Values{
		"/admin/global/users/update": {"target": {"other"}, "id": {id}, "role": {"admin"}},
		"/admin/global/users/delete": {"target": {"other"}, "id": {id}},
	} {
		resp := b.post(path, form)
		if resp.StatusCode == http.StatusSeeOther {
			t.Errorf("POST %s for a deleted user succeeded", path)
		}
		_ = resp.Body.Close()
	}
}

func TestCredentialSecretsIgnoreAMangledCookie(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	b.page("/admin/global")
	for _, value := range []string{"!!!not-base64", "bm90LWpzb24"} {
		u, _ := url.Parse(f.server.URL + "/admin/global")
		b.client.Jar.SetCookies(u, []*http.Cookie{{Name: "tix_initial_credentials", Value: value, Path: "/admin/global"}})
		if strings.Contains(b.page("/admin/global"), `<section class="secret"`) {
			t.Errorf("a cookie holding %q drew a passwords section", value)
		}
	}
}

// A global admin adds a person who already has an account to another tenant
// from the tenant's users screen, and an address with no account is refused
// in the dialog.
func TestTheGlobalAdminAddsAnExistingPersonToATenant(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	form := formAt(t, b.page("/admin/global/tenants/other"), "/admin/global/members")
	for _, name := range []string{`name="email"`, `name="handle"`, `name="role"`, `name="target" value="other"`} {
		if !strings.Contains(form, name) {
			t.Errorf("the add-a-person form lacks %s:\n%s", name, form)
		}
	}

	added := b.post("/admin/global/members", url.Values{"target": {"other"}, "email": {"alice@acme.test"},
		"handle": {"alice"}, "role": {"admin"}})
	wantStatus(t, added, http.StatusSeeOther)
	_ = added.Body.Close()
	id := userIDFor(t, b.page("/admin/global/tenants/other"), "alice@acme.test")
	if id == f.actorA.ID {
		t.Errorf("alice's actor in the other tenant is her home actor %q; want one of its own", id)
	}

	refused := b.post("/admin/global/members", url.Values{"target": {"other"}, "email": {"nobody@acme.test"}})
	if refused.StatusCode == http.StatusSeeOther {
		t.Fatal("an address with no account was added")
	}
	if page := readAll(t, refused); !strings.Contains(page, "no account has the address") {
		t.Errorf("the refusal does not say the address has no account:\n%s", page)
	}
}

// The reader's own account log is a screen of its own, linked from settings,
// and a global admin reaches anybody's from the Global admin area.
func TestAccountHistoryIsReadableByThePersonAndAGlobalAdmin(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	added := b.post("/admin/global/members", url.Values{"target": {"other"}, "email": {"alice@acme.test"},
		"role": {"viewer"}})
	wantStatus(t, added, http.StatusSeeOther)
	_ = added.Body.Close()
	if settings := b.page("/settings"); !strings.Contains(settings, `href="/account"`) {
		t.Error("the settings screen does not link to the account's history")
	}
	own := b.page("/account")
	if !strings.Contains(own, "account.membership_added") || !strings.Contains(own, "other") {
		t.Errorf("alice's history does not show her membership of the other tenant:\n%s", own)
	}
	global := b.page("/admin/global")
	if !strings.Contains(global, `href="/admin/global/accounts/alice@acme.test"`) {
		t.Error("the Global admin area does not link to a global admin's history")
	}
	theirs := b.page("/admin/global/accounts/alice@acme.test")
	if !strings.Contains(theirs, "alice@acme.test") || !strings.Contains(theirs, "account.membership_added") {
		t.Errorf("the global admin's view of alice's history is wrong:\n%s", theirs)
	}
}

// listsUser reports whether a users screen draws anything for one actor: its
// row and its manage dialog both carry the identifier, and nothing else on
// the screen does.
func listsUser(page, id string) bool {
	return strings.Contains(page, `user-`+id+`"`)
}

// A person removed from a tenant keeps an actor there for history, which the
// users screens used to list as a user with no role. Removed from one tenant
// while still a member of another, they leave that tenant's screen and stay
// on the other's, whichever admin removed them.
func TestAPersonRemovedFromATenantLeavesItsUsersScreen(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.makeGlobalAdmin()
	b := f.as("alice")
	const pat = "pat@acme.test"
	created := b.post("/admin/users", url.Values{"email": {pat}, "password": {"correct-horse-battery"}, "role": {"member"}})
	wantStatus(t, created, http.StatusSeeOther)
	_ = created.Body.Close()
	home := userIDFor(t, b.page("/admin/users"), pat)
	add := func() string {
		t.Helper()
		added := b.post("/admin/global/members", url.Values{"target": {"other"}, "email": {pat}, "role": {"member"}})
		wantStatus(t, added, http.StatusSeeOther)
		_ = added.Body.Close()
		return userIDFor(t, b.page("/admin/global/tenants/other"), pat)
	}
	there := add()

	removed := b.post("/admin/global/users/delete", url.Values{"target": {"other"}, "id": {there}})
	wantStatus(t, removed, http.StatusSeeOther)
	_ = removed.Body.Close()
	if listsUser(b.page("/admin/global/tenants/other"), there) {
		t.Error("the other tenant's users screen still lists pat after a global admin removed her")
	}
	if !listsUser(b.page("/admin/users"), home) {
		t.Fatal("removing pat from the other tenant took her off her home tenant's users screen")
	}

	if again := add(); again != there {
		t.Errorf("re-adding pat gave her a new actor %q, want her old one %q", again, there)
	}
	removed = b.post("/admin/users/delete", url.Values{"id": {home}})
	wantStatus(t, removed, http.StatusSeeOther)
	_ = removed.Body.Close()
	if listsUser(b.page("/admin/users"), home) {
		t.Error("the users screen still lists pat after her tenant admin removed her")
	}
	if !listsUser(b.page("/admin/global/tenants/other"), there) {
		t.Error("removing pat at home took her off the other tenant's users screen")
	}
}
