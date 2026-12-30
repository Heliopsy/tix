// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"net/http"
	"net/url"
	"sync"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
)

// RouteActors is the directory screen: the people and the agents of this
// tenant, which is also what the assignee picker draws its handles from.
// RouteActor is one actor's screen, by identifier or handle,
// RouteActorOwner hands an agent to another person, and RouteActorHandle
// renames a person or an agent.
const (
	RouteActors      = "/actors"
	RouteActor       = "/actors/{id}"
	RouteActorOwner  = "/actors/{id}/owner"
	RouteActorHandle = "/actors/{id}/handle"
	// RouteActorVisibility holds an agent to a visibility mode.
	RouteActorVisibility = "/actors/{id}/visibility"
)

// actorRoutes are the directory and the actor screen.
func (h *handler) actorRoutes() []route {
	return append([]route{
		get(RouteActors, "actors.html", h.showActors, "ListActors"),
		post(RouteActors, h.createAgent, "CreateAgent", "ListActors"),
		get(RouteActor, "actor.html", h.showActor, "GetActor", "ListAudit", "GetTask", "ListProjects"),
		post(RouteActorOwner, h.setAgentOwner, "SetAgentOwner", "GetActor", "ListActors", "ListAudit", "GetTask",
			"ListProjects"),
		post(RouteActorVisibility, h.setAgentVisibility, "SetAgentVisibility", "GetActor", "ListActors", "ListAudit",
			"GetTask", "ListProjects"),
		post(RouteActorHandle, h.renameActor, "RenameActor", "GetActor", "ListActors", "ListAudit", "GetTask",
			"ListProjects"),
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
	// links. CanTokens is the tokens link alone, which an agent's owner is
	// offered as well.
	CanAudit       bool
	CanCredentials bool
	CanTokens      bool
	// Owner names the person who owns an agent, empty for a person and for
	// an agent only admins manage.
	Owner string
	// Transfer is the hand-over form, set for a reader who may give the agent
	// to somebody else.
	Transfer *agentTransfer
	// CanVisibility offers the visibility dialog, to the agent's owner or a
	// tenant admin while the tenant has agent visibility on.
	CanVisibility bool
	// CanExplain offers the explanation of the actor's access, to a tenant
	// admin, a project manager, or the agent's owner.
	CanExplain bool
	// CanRename offers the rename dialog, to a reader holding user:admin, on
	// any actor but tix's own.
	CanRename bool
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

// ExplainHref is the explanation screen asking about this actor.
func (v actorView) ExplainHref() string {
	subject := v.Target.Handle
	if subject == "" {
		subject = v.Target.ID
	}
	return explainHref(subject, "")
}

// TasksHref is the task list narrowed to this actor's work.
func (v actorView) TasksHref() string {
	return RouteTasks + "?" + url.Values{"q": {"assignee:" + v.Target.Handle}}.Encode()
}

// ActivityHref is the activity feed narrowed to this actor.
func (v actorView) ActivityHref() string {
	return activityQuery{Filter: actorTerm(v.Target.ID, v.Target.Handle)}.Href("")
}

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
	owns := ownsAgent(reader, target)
	data := actorView{Target: target,
		Self:           reader != nil && reader.ID == target.ID,
		CanAudit:       reader.HasScope(core.ScopeAuditRead),
		CanCredentials: reader.HasScope(core.ScopeTokenAdmin) && target.Kind != core.ActorSystem,
	}
	data.CanTokens = data.CanCredentials || owns
	if target.OwnerID != "" {
		data.Owner = h.resolveActors(r, target.OwnerID).Label(target.OwnerID)
	}
	if transferable(reader, target) {
		if data.Transfer, err = h.agentTransferFor(r, target); err != nil {
			return err
		}
	}
	data.CanRename = renamableBy(reader, target)
	if data.CanExplain, err = h.mayExplain(r, reader, target, owns); err != nil {
		return err
	}
	data.CanVisibility = visibilityOf(h.whoAmI(r)) != "" && mayChangeAgentMode(reader, target)
	if data.CanPair = data.CanTokens && target.Kind == core.ActorAgent; data.CanPair {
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
		feed, err := h.buildActivityViewFor(r, activityQuery{Filter: actorTerm(target.ID, target.Handle)}, "", actorRecentEntries)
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
	// CanCreate offers the New agent action, to a reader the service would
	// let create one.
	CanCreate bool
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
	reader, _ := core.ActorFrom(r.Context())
	return h.render(w, r, "actors.html", "Directory", actorsView{
		Actors: actors, Pager: newPager(r, RouteActors, next, len(actors), "actors", SizeParam).counted(pos, size),
		CanCreate: mayCreateAgent(reader)})
}

// agentNewDialog is the directory's New agent dialog.
const agentNewDialog = "agent-new"

// createAgent adds an agent the reader owns and opens its screen. A refusal
// the reader can fix comes back in the dialog with what they typed.
func (h *handler) createAgent(w http.ResponseWriter, r *http.Request) error {
	agent, err := h.svc.CreateAgent(r.Context(), core.CreateAgentInput{
		Handle: field(r, "handle"), DisplayName: field(r, "display_name"),
		Visibility: core.VisibilityMode(field(r, "visibility"))})
	if err != nil {
		return h.refuseIn(w, r, agentNewDialog, RouteActors, err, h.showActors)
	}
	redirect(w, r, actorPath(agent.ID), "agent created")
	return nil
}

// actorPath is the address of one actor's screen.
func actorPath(id string) string { return "/actors/" + url.PathEscape(id) }

// agentTransfer is the hand-over form on an agent's screen: the people it
// may go to, and whose it is now.
type agentTransfer struct {
	People  []core.Actor
	Current string
}

// agentTransferFor lists the people of the tenant an agent may be given to.
// The service decides who may own one; the list only spares the reader from
// typing a handle.
func (h *handler) agentTransferFor(r *http.Request, target *core.Actor) (*agentTransfer, error) {
	actors, _, err := h.allActors(r)
	if err != nil {
		return nil, err
	}
	out := &agentTransfer{Current: target.OwnerID}
	for _, a := range actors {
		if a.Kind == core.ActorUser {
			out.People = append(out.People, a)
		}
	}
	return out, nil
}

// setAgentOwner hands an agent to the person chosen, or to nobody, and draws
// its screen again.
func (h *handler) setAgentOwner(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	agent, err := h.svc.SetAgentOwner(r.Context(), id, core.SetAgentOwnerInput{Owner: field(r, "owner")})
	if err != nil {
		return h.refuseIn(w, r, agentTransferDialog, actorPath(id), err, h.showActor)
	}
	redirect(w, r, actorPath(agent.ID), "agent handed over")
	return nil
}

// renameActor gives the actor the handle typed and draws its screen again. A
// refusal comes back in the dialog with what was typed.
func (h *handler) renameActor(w http.ResponseWriter, r *http.Request) error {
	id := r.PathValue("id")
	actor, err := h.svc.RenameActor(r.Context(), id, core.RenameActorInput{Handle: field(r, "handle")})
	if err != nil {
		return h.refuseIn(w, r, actorRenameDialog, actorPath(id), err, h.showActor)
	}
	redirect(w, r, actorPath(actor.ID), "handle changed")
	return nil
}

// actorRenameDialog is the actor screen's rename dialog.
const actorRenameDialog = "actor-rename"

// renamableBy reports whether the actor screen offers renaming: to a reader
// holding user:admin, not pinned to a project, on anybody but tix's own
// actors, which the service refuses.
func renamableBy(reader, target *core.Actor) bool {
	return reader != nil && reader.HasScope(core.ScopeUserAdmin) && !reader.ScopedToProject() &&
		!core.KeepsItsHandle(target)
}

// agentTransferDialog is the agent screen's hand-over dialog.
const agentTransferDialog = "agent-transfer"

// speaksForSelf reports whether the reader's credential speaks for the person
// behind it: a session, or a token naming account:read that is not pinned to
// a project. The service asks the same before it lets anybody manage their
// own tokens or create an agent; this only decides what a screen offers.
func speaksForSelf(a *core.Actor) bool {
	return a != nil && (a.TokenID == "" || a.HasScope(core.ScopeAccountRead) && !a.ScopedToProject())
}

// mayIssueOwnToken reports whether a screen offers the reader a token of
// their own: anybody whose credential speaks for them, or holds token:admin.
func mayIssueOwnToken(a *core.Actor) bool {
	return a != nil && (speaksForSelf(a) || a.HasScope(core.ScopeTokenAdmin) && !a.ScopedToProject())
}

// mayCreateAgent reports whether the directory offers the New agent action.
func mayCreateAgent(a *core.Actor) bool {
	return a != nil && (a.HasScope(core.ScopeTokenAdmin) && !a.ScopedToProject() ||
		a.HasScope(core.ScopeTaskWrite) && speaksForSelf(a))
}

// ownsAgent reports whether the reader owns the agent.
func ownsAgent(reader, target *core.Actor) bool {
	return reader != nil && target.Kind == core.ActorAgent && target.OwnerID != "" &&
		target.OwnerID == reader.ID && speaksForSelf(reader)
}

// transferable reports whether the agent's screen offers handing it over.
func transferable(reader, target *core.Actor) bool {
	return reader != nil && reader.HasScope(core.ScopeTokenAdmin) && !reader.ScopedToProject() &&
		target.Kind == core.ActorAgent && target.Handle != core.SCIMAgentHandle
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
func actionVerb(action string) string { return activity.Verb(action) }
