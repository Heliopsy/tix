// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"net/http"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// avatarBodyLimit is the most a picture upload may send: the base64 form of
// the largest picture, plus room for its name, type and the JSON around them.
const avatarBodyLimit = (core.MaxAvatarBytes+2)/3*4 + 64<<10

// avatarLimitRefusal answers a picture upload over avatarBodyLimit.
const avatarLimitRefusal = "a picture may be at most 1 MiB"

// actorRef reads the actor of a picture route, wire.ActorSelf becoming the
// empty reference the service reads as the caller.
func actorRef(r *http.Request) string {
	ref := r.PathValue("id")
	if ref == wire.ActorSelf {
		return ""
	}
	return ref
}

// handleSetActorAvatar uploads an actor's picture.
func (rt *Router) handleSetActorAvatar(w http.ResponseWriter, r *http.Request) {
	var in core.AvatarFile
	if !readJSON(w, r, &in) {
		return
	}
	actor, err := rt.cfg.Service.SetActorAvatar(r.Context(), actorRef(r), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, actor)
}

// handleRemoveActorAvatar removes an actor's picture.
func (rt *Router) handleRemoveActorAvatar(w http.ResponseWriter, r *http.Request) {
	if err := rt.cfg.Service.RemoveActorAvatar(r.Context(), actorRef(r)); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleGetActorAvatar answers with an actor's picture, as the PNG itself.
func (rt *Router) handleGetActorAvatar(w http.ResponseWriter, r *http.Request) {
	img, err := rt.cfg.Service.GetActorAvatar(r.Context(), actorRef(r))
	if err != nil {
		WriteError(w, err)
		return
	}
	writeIcon(w, r, img.Digest, img.ContentType, img.Data)
}
