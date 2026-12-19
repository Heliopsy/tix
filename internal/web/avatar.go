// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"io"
	"net/http"
	"net/url"

	"github.com/heliopsy/tix/internal/core"
)

// RouteActorAvatar is an actor's picture, and the form that sets it.
// RouteActorAvatarRemove removes it.
const (
	RouteActorAvatar       = "/actors/{id}/avatar"
	RouteActorAvatarRemove = "/actors/{id}/avatar/remove"
)

// avatarField is the file part a picture form uploads.
const avatarField = "avatar"

// avatarBack names the screen a picture form returns to: Settings when it is
// this value, the actor screen otherwise.
const avatarBackSettings = "settings"

// avatarFormLimit bounds a picture form: the largest picture and the few
// fields beside it. A bigger file is still refused by the service with its own
// message; this only stops a body far past it from being read.
const avatarFormLimit = core.MaxAvatarBytes + 64<<10

// avatarFormRefusal answers a picture form over avatarFormLimit.
const avatarFormRefusal = "a picture may be at most 1 MiB"

// AvatarRoutes are the mux patterns of the routes that upload a picture, so
// the server's body limit makes room for one.
func AvatarRoutes() []string { return []string{http.MethodPost + " " + RouteActorAvatar} }

// avatarRoutes are the picture itself and the two forms that change it.
func (h *handler) avatarRoutes() []route {
	return []route{
		getFile(RouteActorAvatar, h.showActorAvatar, "GetActorAvatar"),
		post(RouteActorAvatar, h.setActorAvatar, "SetActorAvatar"),
		post(RouteActorAvatarRemove, h.removeActorAvatar, "RemoveActorAvatar"),
	}
}

// avatarView is one actor drawn as its picture, or as its monogram when it has
// none, at the size and shape the class gives either.
type avatarView struct {
	ID     string
	Digest string
	Label  string
	Class  string
	// Decorative is true where the name is written beside the picture, so
	// the picture carries no text of its own and a screen reader reads the
	// name once.
	Decorative bool
}

// newAvatar is the template constructor of avatarView.
func newAvatar(id, digest, label, class string) avatarView {
	return avatarView{ID: id, Digest: digest, Label: label, Class: class}
}

// besideName is the avatar drawn next to the name it pictures.
func besideName(a avatarView) avatarView {
	a.Decorative = true
	return a
}

// Alt is the picture's text alternative: the name, or nothing beside it.
func (a avatarView) Alt() string {
	if a.Decorative {
		return ""
	}
	return a.Label
}

// Src is the picture's address, cacheable for good because it names the
// digest.
func (a avatarView) Src() string {
	return avatarSrc(a.ID, a.Digest)
}

// avatarSrc is the address of one actor's picture.
func avatarSrc(id, digest string) string {
	return "/actors/" + url.PathEscape(id) + "/avatar?" + url.Values{"v": {digest}}.Encode()
}

// avatarForm is the Picture controls for one actor: its picture, the upload
// and, while it has one, the remove button.
type avatarForm struct {
	Avatar avatarView
	// Back is avatarBackSettings on the settings screen.
	Back  string
	Error string
	CSRF  string
}

// Action is where the upload posts.
func (f avatarForm) Action() string { return "/actors/" + url.PathEscape(f.Avatar.ID) + "/avatar" }

// RemoveAction is where the remove button posts.
func (f avatarForm) RemoveAction() string {
	return "/actors/" + url.PathEscape(f.Avatar.ID) + "/avatar/remove"
}

// showActorAvatar answers with an actor's picture.
func (h *handler) showActorAvatar(w http.ResponseWriter, r *http.Request) error {
	img, err := h.svc.GetActorAvatar(r.Context(), r.PathValue("id"))
	if err != nil {
		return err
	}
	return writeIconImage(w, r, img.Digest, img.ContentType, img.Data)
}

// setActorAvatar uploads an actor's picture from the settings screen or the
// actor screen, and draws that screen again with the reason beside the file
// control when it is refused.
func (h *handler) setActorAvatar(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	file, err := uploadedAvatar(r)
	if err == nil {
		_, err = h.svc.SetActorAvatar(r.Context(), id, file)
	}
	if err != nil {
		return h.refuseAvatar(w, r, id, err)
	}
	redirect(w, r, avatarBack(r, id), "picture saved")
	return nil
}

// removeActorAvatar removes an actor's picture.
func (h *handler) removeActorAvatar(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	if err := h.svc.RemoveActorAvatar(r.Context(), id); err != nil {
		return h.refuseAvatar(w, r, id, err)
	}
	redirect(w, r, avatarBack(r, id), "picture removed")
	return nil
}

// avatarBack is the screen a picture form returns to.
func avatarBack(r *http.Request, id string) string {
	if field(r, "back") == avatarBackSettings {
		return RouteSettings + "#profile"
	}
	return actorHref(id)
}

// refuseAvatar draws the screen the form was on again, with the refusal
// beside the file control. A refusal that is not about the picture, such as
// a forbidden one, is the ordinary error screen.
func (h *handler) refuseAvatar(w http.ResponseWriter, r *http.Request, id string, err error) error {
	kind := core.KindOf(err)
	if kind != core.KindInvalid {
		return err
	}
	message := safeMessage(err, kind)
	if field(r, "back") == avatarBackSettings {
		calendar, readErr := h.calendarFor(r)
		if readErr != nil {
			return readErr
		}
		return h.renderSettingsWith(w, r, kind.HTTPStatus(), calendar, h.notifications(r, channelForm{}, nil),
			func(v *settingsView) { v.Profile.AvatarError = message })
	}
	return h.renderActor(w, r, id, kind.HTTPStatus(), message)
}

// uploadedAvatar reads the picture a form uploaded. A file past the limit is
// read one byte over it, so the service refuses it with its own message.
func uploadedAvatar(r *http.Request) (core.AvatarFile, error) {
	if r.MultipartForm == nil {
		return core.AvatarFile{}, core.InvalidAvatar("choose an image file to upload")
	}
	file, header, err := r.FormFile(avatarField)
	if err != nil {
		return core.AvatarFile{}, core.InvalidAvatar("choose an image file to upload")
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, core.MaxAvatarBytes+1))
	if err != nil {
		return core.AvatarFile{}, core.InvalidAvatar("the picture could not be read")
	}
	return core.AvatarFile{Name: header.Filename, ContentType: header.Header.Get("Content-Type"), Data: data}, nil
}

// avatarOf is the digest of an actor's picture, empty for none or no actor.
func avatarOf(a *core.Actor) string {
	if a == nil {
		return ""
	}
	return a.AvatarImage
}

// mayChangeAvatar reports whether the reader may change the picture of the
// actor: their own, or anybody's with user:admin. The service decides; this
// only decides whether the controls are offered.
func mayChangeAvatar(reader, target *core.Actor) bool {
	if reader == nil || target == nil || target.Kind == core.ActorSystem || reader.ScopedToProject() {
		return false
	}
	if reader.ID == target.ID {
		return reader.HasScope(core.ScopeTaskRead)
	}
	return reader.HasScope(core.ScopeUserAdmin)
}
