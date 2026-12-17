// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/heliopsy/tix/internal/core"
)

// RouteActors is the directory screen: the people and the agents of this
// tenant, which is also what the assignee picker draws its handles from.
// RouteActor is one actor's screen, by identifier or handle.
const (
	RouteActors = "/actors"
	RouteActor  = "/actors/{id}"
)

// actorRoutes are the directory and the actor screen.
func (h *handler) actorRoutes() []route {
	return append([]route{
		get(RouteActors, "actors.html", h.showActors, "ListActors"),
		get(RouteActor, "actor.html", h.showActor, "GetActor", "ListAudit", "GetTask", "ListProjects"),
	}, h.avatarRoutes()...)
}

// actorRecentEntries is how many audit entries the actor screen asks for.
const actorRecentEntries = 20

// actorView is what the actor screen renders. It embeds the activity feed's
// view so the shared activity-rows block draws the recent entries exactly as
// the feed draws them.
type actorView struct {
	activityView
	Target *core.Actor
	// Self is the reader's own screen.
	Self bool
	// CanAudit and CanCredentials say whether the reader holds audit:read
	// and token:admin, which decide the activity list and the credential
	// links.
	CanAudit       bool
	CanCredentials bool
	// CanPair offers pairing the mobile app as this actor, a service
	// account, with the token form's fields.
	CanPair bool
	Picker  scopePicker
	Expiry  []tokenExpiry
	Form    tokenForm
	// Picture is the actor's picture controls, set when the reader may
	// change it.
	Picture *avatarForm
}

// Avatar is the actor drawn beside its heading.
func (v actorView) Avatar() avatarView {
	return newAvatar(v.Target.ID, v.Target.AvatarImage, actorLabel(v.Target), "avatar actor-avatar")
}

// actorLabel is what an actor is called: its name, or its handle.
func actorLabel(a *core.Actor) string {
	switch {
	case a.DisplayName != "":
		return a.DisplayName
	case a.Handle != "":
		return a.Handle
	default:
		return core.FriendlyName(a.ID)
	}
}

// TasksHref is the task list narrowed to this actor's work.
func (v actorView) TasksHref() string {
	return RouteTasks + "?" + url.Values{"q": {"assignee:" + v.Target.Handle}}.Encode()
}

// ActivityHref is the activity feed narrowed to this actor.
func (v actorView) ActivityHref() string { return activityQuery{Actor: v.Target.ID}.Href("") }

// TokensHref and KeysHref are the credential screens filtered to this actor.
func (v actorView) TokensHref() string {
	return RouteTokens + "?" + url.Values{"actor": {v.Target.ID}}.Encode()
}

// KeysHref is the SSH key screen filtered to this actor.
func (v actorView) KeysHref() string {
	return RouteSSHKeys + "?" + url.Values{"actor": {v.Target.ID}}.Encode()
}

// showActor renders one actor: who it is, where its work and credentials are,
// and what it did last. GetActor answers naming fields only, so nothing here
// says what the actor may do.
func (h *handler) showActor(w http.ResponseWriter, r *http.Request) error {
	return h.renderActor(w, r, r.PathValue("id"), http.StatusOK, "")
}

// renderActor draws one actor's screen, with a refused picture's reason
// beside its file control when there is one.
func (h *handler) renderActor(w http.ResponseWriter, r *http.Request, id string, status int, avatarError string) error {
	target, err := h.svc.GetActor(r.Context(), id)
	if err != nil {
		return err
	}
	reader, _ := core.ActorFrom(r.Context())
	data := actorView{Target: target,
		Self:           reader != nil && reader.ID == target.ID,
		CanAudit:       reader.HasScope(core.ScopeAuditRead),
		CanCredentials: reader.HasScope(core.ScopeTokenAdmin) && target.Kind != core.ActorSystem,
	}
	if data.CanPair = data.CanCredentials && target.Kind == core.ActorAgent; data.CanPair {
		data.Form, data.Expiry = newTokenForm(), tokenExpiryChoices
		if d := dialogOf(r).For(actorPairDialog); d.Refused() {
			data.Form.Scopes = nil
			for _, s := range d.Values["scopes"] {
				data.Form.Scopes = append(data.Form.Scopes, core.Scope(s))
			}
			data.Form.Name, data.Form.Expiry = d.Value("name"), d.Value("expires")
			data.Form.RequireClaim = d.Value("require_claim") != ""
		}
		data.Picker = newScopePicker(reader, data.Form.Scopes)
	}
	if mayChangeAvatar(reader, target) {
		data.Picture = &avatarForm{Avatar: data.Avatar(), Error: avatarError, CSRF: csrfFrom(r)}
	}
	if data.CanAudit {
		feed, err := h.buildActivityViewFor(r, activityQuery{Actor: target.ID}, "", actorRecentEntries)
		if err != nil {
			return err
		}
		data.activityView = feed
	}
	title := target.Handle
	if title == "" {
		title = core.FriendlyName(target.ID)
	}
	return h.renderStatus(w, r, status, "actor.html", title, data)
}

// actorsView is what the directory screen renders.
type actorsView struct {
	Actors []core.Actor
	Pager  pager
}

// showActors renders this tenant's directory.
func (h *handler) showActors(w http.ResponseWriter, r *http.Request) error {
	size := h.rowsPerPage(r)
	read := func(cursor string, limit int) ([]core.Actor, string, error) {
		return h.svc.ListActors(r.Context(), core.Page{Cursor: cursor, Limit: limit})
	}
	pos, err := locate(r, size, walkOf(read))
	if err != nil {
		return err
	}
	actors, next, err := read(pos.Cursor, size)
	if err != nil {
		return err
	}
	return h.render(w, r, "actors.html", "Directory", actorsView{
		Actors: actors, Pager: newPager(r, RouteActors, next, len(actors), "actors", SizeParam).counted(pos, size)})
}

// actorNames labels the actor identifiers one screen shows. A handle is used
// wherever the directory holds one, because a name someone chose beats any
// name a machine can invent. Everything else falls back to a generated name,
// which is stable and pronounceable but means nothing beyond telling two rows
// apart. Either way the identifier stays on the element as its title.
type actorNames struct {
	labels    map[string]string
	pictures  map[string]string
	directory func() []string
}

// Avatar is one actor drawn as its picture, or as the monogram of its label.
func (n actorNames) Avatar(id string) avatarView {
	return newAvatar(id, n.pictures[id], n.Label(id), "avatar")
}

// Label returns the words to show for one actor identifier.
func (n actorNames) Label(id string) string {
	if id == "" {
		return ""
	}
	if handle := n.labels[id]; handle != "" {
		return handle
	}
	return core.FriendlyName(id)
}

// Handles lists every handle this tenant holds, in the order the directory
// returns them, for the pickers a form offers. Agents are in it: they are
// actors without a user, and work is assigned to them as often as to people.
func (n actorNames) Handles() []string {
	if n.directory == nil {
		return nil
	}
	return n.directory()
}

// resolveActors looks up the handles of the actors a screen names. An
// identifier the caller may not resolve, or that names nothing, is simply
// absent, so the screen falls back to its generated name rather than failing
// over a label.
func (h *handler) resolveActors(r *http.Request, ids ...string) actorNames {
	out := actorNames{labels: make(map[string]string, len(ids)), pictures: make(map[string]string, len(ids)),
		directory: h.actorHandles(r)}
	for _, id := range ids {
		if id == "" {
			continue
		}
		if _, seen := out.labels[id]; seen {
			continue
		}
		out.labels[id] = ""
		actor, err := h.svc.GetActor(r.Context(), id)
		if err != nil || actor == nil {
			continue
		}
		out.labels[id] = actor.Handle
		out.pictures[id] = actor.AvatarImage
	}
	return out
}

// actorHandles defers the directory listing to the first screen that asks for
// it, so the screens that only label the actors they name never pay for it. A
// listing that fails leaves the picker empty rather than losing the page: the
// field it decorates takes a typed identifier either way.
func (h *handler) actorHandles(r *http.Request) func() []string {
	var (
		once    sync.Once
		handles []string
	)
	return func() []string {
		once.Do(func() {
			actors, _, err := h.svc.ListActors(r.Context(), core.Page{Limit: core.MaxPageLimit})
			if err != nil {
				return
			}
			for _, a := range actors {
				if a.Handle != "" {
					handles = append(handles, a.Handle)
				}
			}
		})
		return handles
	}
}

// shortID abbreviates an identifier that names a record rather than a person,
// so a row stays readable while the full value remains on its title.
func shortID(id string) string {
	if len(id) <= 12 {
		return id
	}
	return id[:4] + "…" + id[len(id)-4:]
}

// actionVerb reduces an audit action or event type to the kind of change it
// records, so the feed can mark a creation apart from a deletion without
// enumerating every action the product will ever record.
func actionVerb(action string) string {
	_, verb, found := strings.Cut(action, ".")
	if !found {
		verb = action
	}
	switch {
	case strings.HasPrefix(verb, "creat"), strings.HasPrefix(verb, "add"),
		strings.HasPrefix(verb, "restor"), strings.HasPrefix(verb, "import"):
		return "create"
	case strings.HasPrefix(verb, "delet"), strings.HasPrefix(verb, "remov"),
		strings.HasPrefix(verb, "revok"), strings.HasPrefix(verb, "prun"),
		strings.HasPrefix(verb, "archiv"):
		return "delete"
	case strings.HasPrefix(verb, "updat"), strings.HasPrefix(verb, "edit"),
		strings.HasPrefix(verb, "transition"), strings.HasPrefix(verb, "put"),
		strings.HasPrefix(verb, "mov"):
		return "update"
	// A lease running out is the one entry nobody performed, and the only one
	// that records work being dropped rather than done. It read as "other",
	// the same mark a history gives an action this build has no opinion on.
	case strings.HasPrefix(verb, "expir"), strings.HasPrefix(verb, "lease_expir"):
		return "expire"
	default:
		return "other"
	}
}
