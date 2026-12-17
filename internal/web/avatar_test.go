// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"bytes"
	"context"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/auth"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/web"
)

// greenPNG is a small PNG in one colour.
func greenPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 40, 30))
	for i := 0; i < len(img.Pix); i += 4 {
		img.Pix[i+1], img.Pix[i+3] = 180, 255
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// postAvatar uploads a file to a picture form, as the browser does.
func (v *visitor) postAvatar(path, back, name string, file []byte) (*http.Response, string) {
	v.w.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	_ = mw.WriteField("csrf_token", web.FormToken(v.cookie(web.CSRFCookieName), v.cookie(auth.SessionCookieName)))
	if back != "" {
		_ = mw.WriteField("back", back)
	}
	part, _ := mw.CreateFormFile("avatar", name)
	_, _ = part.Write(file)
	_ = mw.Close()
	req, err := http.NewRequest(http.MethodPost, v.w.srv.URL+path, &buf)
	if err != nil {
		v.w.t.Fatal(err)
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := v.client.Do(req)
	if err != nil {
		v.w.t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, _ := io.ReadAll(resp.Body)
	return resp, string(raw)
}

// pictureForm is the upload form of the Picture controls on a page.
func pictureForm(t *testing.T, page string) string {
	t.Helper()
	return between(t, page, `<form class="setrow avatar-upload"`, "</form>")
}

// accountButton is the account menu button in the page's rail.
func accountButton(t *testing.T, page string) string {
	t.Helper()
	return between(t, page, `<button type="button" class="account-open"`, "</button>")
}

func TestSettingsSetAndRemoveYourPicture(t *testing.T) {
	w := newSwitchWorld(t)
	pat := w.visitor()
	pat.signIn("pat@example.test")
	id := w.patIDs["home"]
	upload := "/actors/" + id + "/avatar"

	_, page := pat.do(http.MethodGet, web.RouteSettings, nil)
	profile := between(t, page, `<section class="setgroup" id="profile">`, "</section>")
	if !strings.Contains(profile, `action="`+upload+`"`) || strings.Contains(profile, "Remove picture") {
		t.Fatalf("the profile section without a picture = %s, want the upload and no remove", profile)
	}
	if button := accountButton(t, page); strings.Contains(button, "<img") || !strings.Contains(button, `<span class="account-avatar" aria-hidden="true">`) {
		t.Fatalf("the account button without a picture = %s, want the monogram", button)
	}

	resp, page := pat.postAvatar(upload, "settings", "notes.txt", []byte("not a picture at all"))
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("a text file answered %d, want 400", resp.StatusCode)
	}
	form := pictureForm(t, page)
	if !strings.Contains(form, `class="field-error" id="avatar-error" role="alert">`) ||
		!strings.Contains(form, "not a PNG, JPEG or WebP") || !strings.Contains(form, `aria-invalid="true"`) {
		t.Fatalf("the refused upload's form = %s, want the reason beside the file control", form)
	}
	if !strings.Contains(between(t, page, `<section class="setgroup" id="profile">`, "</section>"), `id="avatar-error"`) {
		t.Fatal("the refusal is not in the profile section")
	}

	resp, _ = pat.postAvatar(upload, "settings", "me.png", greenPNG(t))
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != web.RouteSettings+"?flash=picture+saved#profile" {
		t.Fatalf("a good upload answered %d to %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	actor := w.actor("home", id)
	if actor.AvatarImage == "" {
		t.Fatal("the upload stored no picture")
	}
	src := "/actors/" + id + "/avatar?v=" + actor.AvatarImage
	_, page = pat.do(http.MethodGet, web.RouteSettings, nil)
	if form := pictureForm(t, page); !strings.Contains(form, `src="`+src+`" alt="pat"`) {
		t.Fatalf("the profile picture = %s, want the image named for pat", form)
	}
	if !strings.Contains(page, "Remove picture") {
		t.Fatal("a set picture offers no remove")
	}
	if button := accountButton(t, page); !strings.Contains(button, `<img class="account-avatar avatar-pic" src="`+src+`"`) {
		t.Fatalf("the account button = %s, want the picture", button)
	}

	resp, body := pat.do(http.MethodGet, src, nil)
	h := resp.Header
	if resp.StatusCode != http.StatusOK || h.Get("Content-Type") != "image/png" || h.Get("X-Content-Type-Options") != "nosniff" ||
		h.Get("ETag") != `"`+actor.AvatarImage+`"` || !strings.Contains(h.Get("Cache-Control"), "immutable") {
		t.Fatalf("the picture answered %d with %v", resp.StatusCode, h)
	}
	if cfg, err := png.DecodeConfig(strings.NewReader(body)); err != nil || cfg.Width != core.AvatarSide {
		t.Fatalf("the picture served is %dx%d (%v)", cfg.Width, cfg.Height, err)
	}

	resp, _ = pat.do(http.MethodPost, "/actors/"+id+"/avatar/remove", url.Values{"back": {"settings"}})
	if resp.StatusCode != http.StatusSeeOther {
		t.Fatalf("removing answered %d", resp.StatusCode)
	}
	_, page = pat.do(http.MethodGet, web.RouteSettings, nil)
	if button := accountButton(t, page); strings.Contains(button, "<img") {
		t.Fatalf("the account button after removing = %s, want the monogram", button)
	}
	if strings.Contains(page, "Remove picture") {
		t.Fatal("a removed picture still offers remove")
	}
}

func TestActorScreenOffersPictureControlsOnlyToWhoMayChangeThem(t *testing.T) {
	w := newSwitchWorld(t)
	shell := core.WithDirectStore(core.WithActor(context.Background(), core.SystemActor(w.home.ID)))
	mel, err := w.local.CreateTenantUser(shell, "home", core.CreateUserInput{Email: "mel@example.test", Password: switchPassword, Role: core.RoleMember})
	if err != nil {
		t.Fatal(err)
	}
	pat := w.visitor()
	pat.signIn("pat@example.test")
	member := w.visitor()
	member.signIn("mel@example.test")
	melPage := "/actors/" + mel.ID

	_, page := pat.do(http.MethodGet, melPage, nil)
	if !strings.Contains(pictureForm(t, page), `action="/actors/`+mel.ID+`/avatar"`) {
		t.Fatal("an admin on a member's screen is offered no picture upload")
	}
	resp, page := pat.postAvatar("/actors/"+mel.ID+"/avatar", "", "mel.txt", []byte("nope"))
	if resp.StatusCode != http.StatusBadRequest || !strings.Contains(pictureForm(t, page), "not a PNG, JPEG or WebP") {
		t.Fatalf("a refused upload on the actor screen answered %d without the reason in its form", resp.StatusCode)
	}
	resp, _ = pat.postAvatar("/actors/"+mel.ID+"/avatar", "", "mel.png", greenPNG(t))
	if resp.StatusCode != http.StatusSeeOther || resp.Header.Get("Location") != melPage+"?flash=picture+saved" {
		t.Fatalf("an admin's upload answered %d to %q", resp.StatusCode, resp.Header.Get("Location"))
	}
	digest := w.actor("home", mel.ID).AvatarImage

	patPage := "/actors/" + w.patIDs["home"]
	_, page = member.do(http.MethodGet, patPage, nil)
	if strings.Contains(page, "avatar-upload") || strings.Contains(page, "Remove picture") {
		t.Fatal("a member on an admin's screen is offered the picture controls")
	}
	_, page = member.do(http.MethodGet, melPage, nil)
	if form := pictureForm(t, page); !strings.Contains(form, `alt="mel"`) || !strings.Contains(form, "?v="+digest) {
		t.Fatalf("a member's own screen = %s, want the controls with the picture", form)
	}
	_, page = member.do(http.MethodGet, web.RouteActors, nil)
	if !strings.Contains(page, `<span class="actor-cell"><img class="avatar avatar-pic" src="/actors/`+mel.ID+`/avatar?v=`+digest+`" alt="mel"`) {
		t.Fatal("the directory does not draw mel's picture")
	}
	if !strings.Contains(page, `<span class="actor-cell"><span class="avatar" aria-hidden="true">`) {
		t.Fatal("the directory draws no monogram for the actors without a picture")
	}
	if resp, _ := member.postAvatar(patPage+"/avatar", "", "x.png", greenPNG(t)); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a member setting an admin's picture answered %d, want 403", resp.StatusCode)
	}
	if got := w.actor("home", w.patIDs["home"]).AvatarImage; got != "" {
		t.Fatalf("the refused upload stored %q", got)
	}
	if resp, _ := member.do(http.MethodPost, patPage+"/avatar/remove", url.Values{}); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("a member removing an admin's picture answered %d, want 403", resp.StatusCode)
	}

	if resp, _ := pat.do(http.MethodGet, "/actors/"+w.patIDs["test"]+"/avatar", nil); resp.StatusCode != http.StatusNotFound {
		t.Fatalf("an actor of another tenant answered %d, want 404", resp.StatusCode)
	}
}

// actor reads one actor of a tenant as that tenant's system actor would.
func (w *switchWorld) actor(tenantKey, id string) *core.Actor {
	w.t.Helper()
	tenant := w.home
	if tenantKey == "test" {
		tenant = w.test
	}
	shell := core.WithDirectStore(core.WithActor(context.Background(), core.SystemActor(tenant.ID)))
	a, err := w.local.GetActor(shell, id)
	if err != nil {
		w.t.Fatalf("reading %s: %v", id, err)
	}
	return a
}

func TestATaskDrawsItsPeoplesPicturesAndFallsBackToTheMonogram(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "pictured people")
	resp := b.post("/tasks/"+ref+"/comments", url.Values{"body": {"looking"}})
	_ = resp.Body.Close()
	resp = b.post("/tasks/"+ref, url.Values{"title": {"pictured people"}, "version": {"1"}, "assignee": {"alice"}})
	_ = resp.Body.Close()

	alice := core.WithActor(context.Background(), &f.actorA)
	actor, err := f.svc.SetActorAvatar(alice, "", core.AvatarFile{Data: greenPNG(t)})
	if err != nil {
		t.Fatal(err)
	}
	img := `<img class="avatar avatar-pic" src="/actors/` + f.actorA.ID + `/avatar?v=` + actor.AvatarImage + `" alt="alice"`
	page := b.page("/tasks/" + ref)
	if byline := between(t, page, `<p class="byline">`, "</p>"); !strings.Contains(byline, img) {
		t.Errorf("the comment byline = %s, want alice's picture", byline)
	}
	if assignee := between(t, page, `data-prop="assignee">`, "</dt>"); !strings.Contains(assignee, img) {
		t.Errorf("the assignee = %s, want alice's picture", assignee)
	}

	if err := f.svc.RemoveActorAvatar(alice, ""); err != nil {
		t.Fatal(err)
	}
	page = b.page("/tasks/" + ref)
	if byline := between(t, page, `<p class="byline">`, "</p>"); strings.Contains(byline, "<img") ||
		!strings.Contains(byline, `<span class="avatar" aria-hidden="true">A</span>`) {
		t.Errorf("the comment byline after removing = %s, want the monogram", byline)
	}
}
