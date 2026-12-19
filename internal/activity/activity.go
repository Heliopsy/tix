// SPDX-License-Identifier: AGPL-3.0-or-later

// Package activity names, links and words audit entries the one way every
// surface shows them: the web Activity screen, and the display block an audit
// listing carries for the API, the command line and the mobile app.
package activity

import (
	"context"
	"net/url"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/i18n"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/wire"
)

// The web screens a subject links to, relative to the server. The web
// package's own routes are held equal to these by a test there.
const (
	RouteTasks     = "/tasks"
	RouteProjects  = "/projects"
	RouteWorkflows = "/workflows"
	RouteTenant    = "/admin/tenant"
	RouteUsers     = "/admin/users"
	RouteActivity  = "/activity"
)

// Reader is the reads naming a page of entries needs. Each is the service's
// own method, so what a reader may not see is refused there and the row falls
// back to naming the kind of record rather than failing.
type Reader interface {
	GetTask(ctx context.Context, ref core.TaskRef) (*core.Task, error)
	GetActor(ctx context.Context, id string) (*core.Actor, error)
	ListWorkflows(ctx context.Context) ([]core.Workflow, error)
	GetTenant(ctx context.Context, id string) (*core.Tenant, error)
	ListUsers(ctx context.Context, f core.UserFilter) ([]core.User, string, error)
}

// Subject is what an entry happened to, as a row shows it.
type Subject struct {
	// Label names the record: INFRA-5, "a comment on INFRA-5", "the project Web".
	Label string
	// Ref is the reference of the task the record is or hangs off.
	Ref string
	// Link is the web path of the record, empty when there is none to show.
	Link string
	// ProjectID is the project the record was found in, for its accent.
	ProjectID string
}

// Page holds every lookup one page of entries needs, made once per page
// rather than once per row: the tasks, actors, workflows, users and tenant
// its entries name, and the projects the caller passed in.
type Page struct {
	ctx       context.Context
	reader    Reader
	projects  map[string]core.Project
	workflows map[string]core.Workflow
	users     map[string]core.User
	tenant    string
	tasks     map[string]*core.Task
	actors    map[string]*core.Actor
	lang      string
}

// NewPage looks up what entries name. projects are the projects the reader
// can see; extraActors are further actors the caller will ask Actor about.
// The page words its rows in the language ctx carries (WithLanguage).
func NewPage(ctx context.Context, r Reader, projects []core.Project, entries []core.AuditEntry, extraActors ...string) *Page {
	p := &Page{
		ctx: ctx, reader: r, lang: LanguageOf(ctx),
		projects: make(map[string]core.Project, len(projects)),
		tasks:    map[string]*core.Task{},
		actors:   map[string]*core.Actor{},
	}
	for _, project := range projects {
		p.projects[project.ID] = project
	}
	kinds := map[string]bool{}
	for _, e := range entries {
		kinds[e.SubjectType] = true
		p.lookupActor(e.ActorID)
		if e.SubjectType == "session" || e.SubjectType == "membership" {
			p.lookupActor(e.SubjectID)
		}
	}
	for _, id := range extraActors {
		p.lookupActor(id)
	}
	if kinds["workflow"] {
		p.loadWorkflows()
	}
	if kinds["tenant"] {
		if tenant, err := r.GetTenant(ctx, ""); err == nil && tenant != nil {
			p.tenant = tenant.Name
		}
	}
	if kinds["user"] {
		p.loadUsers()
	}
	return p
}

func (p *Page) loadWorkflows() {
	workflows, err := p.reader.ListWorkflows(p.ctx)
	if err != nil {
		return
	}
	p.workflows = make(map[string]core.Workflow, len(workflows))
	for _, wf := range workflows {
		p.workflows[wf.ID] = wf
	}
}

func (p *Page) loadUsers() {
	users, _, err := p.reader.ListUsers(p.ctx, core.UserFilter{IncludeRemoved: true, Page: core.Page{Limit: core.MaxPageLimit}})
	if err != nil {
		return
	}
	p.users = make(map[string]core.User, len(users))
	for _, u := range users {
		p.users[u.ID] = u
	}
}

func (p *Page) lookupActor(id string) {
	if id == "" {
		return
	}
	if _, seen := p.actors[id]; seen {
		return
	}
	p.actors[id] = nil
	if actor, err := p.reader.GetActor(p.ctx, id); err == nil && actor != nil {
		p.actors[id] = actor
	}
}

// Actor is the actor an identifier names, nil when the reader cannot see it
// or it was not asked for.
func (p *Page) Actor(id string) *core.Actor { return p.actors[id] }

// ActorLabel is what a row calls an actor: its handle, or the generated name
// of an identifier that could not be read. Empty for no actor at all.
func (p *Page) ActorLabel(id string) string {
	if id == "" {
		return ""
	}
	if a := p.actors[id]; a != nil && a.Handle != "" {
		return a.Handle
	}
	return core.FriendlyName(id)
}

// AuditActor is an actor as a row or a picker shows it.
func (p *Page) AuditActor(id string) *core.AuditActor {
	if id == "" {
		return nil
	}
	out := &core.AuditActor{ID: id, Name: p.ActorLabel(id)}
	if a := p.actors[id]; a != nil {
		out.Handle, out.Kind = a.Handle, a.Kind
		out.AvatarURL = AvatarURL(a.ID, a.AvatarImage)
	}
	return out
}

// AvatarURL is the API path of an actor's picture, empty when it has none.
func AvatarURL(id, digest string) string {
	if digest == "" {
		return ""
	}
	return strings.Replace(wire.RouteActorAvatar, "{id}", url.PathEscape(id), 1) + "?" + url.Values{"v": {digest}}.Encode()
}

// Project is a project the reader can see, by identifier.
func (p *Page) Project(id string) (core.Project, bool) {
	project, ok := p.projects[id]
	return project, ok
}

// task loads one task, remembering it, and an unreadable one as absent.
func (p *Page) task(id string) *core.Task {
	if cached, seen := p.tasks[id]; seen {
		return cached
	}
	p.tasks[id] = nil
	if task, err := p.reader.GetTask(p.ctx, core.TaskRef{ID: id}); err == nil && task != nil {
		p.tasks[id] = task
	}
	return p.tasks[id]
}

// Subject names what an entry happened to and where it links. A task is shown
// by the reference people quote, a comment or an artifact through the task it
// hangs off with a fragment landing on the record, a project, workflow, user
// or the tenant by name, and a session or membership by the actor it belongs
// to. Anything the reader cannot look up names its kind (core.AuditKind.Noun)
// rather than an identifier nobody recognises.
func (p *Page) Subject(e core.AuditEntry) Subject {
	switch e.SubjectType {
	case "task":
		if e.SubjectID == "" {
			break
		}
		if task := p.task(e.SubjectID); task != nil && task.Ref != "" {
			ref := output.ShowRef(task.Ref)
			return Subject{Label: ref, Ref: ref, Link: RouteTasks + "/" + task.Ref, ProjectID: task.ProjectID}
		}
	case "comment", "artifact":
		if task := p.attachmentTask(e); task != nil && task.Ref != "" {
			ref := output.ShowRef(task.Ref)
			anchor := "#" + e.SubjectType + "-" + e.SubjectID
			return Subject{Label: say(p.lang, attachmentShapes[e.SubjectType], ref), Ref: ref,
				Link: RouteTasks + "/" + task.Ref + anchor, ProjectID: task.ProjectID}
		}
	case "project":
		if project, ok := p.projects[e.SubjectID]; ok && project.Name != "" {
			return Subject{Label: say(p.lang, "the project %s", project.Name), Link: RouteProjects + "/" + project.Key,
				ProjectID: e.SubjectID}
		}
	case "workflow":
		if wf, ok := p.workflows[e.SubjectID]; ok && wf.Name != "" {
			return Subject{Label: say(p.lang, "the workflow %s", wf.Name), Link: RouteWorkflows + "/" + wf.Key}
		}
	case "tenant":
		if p.tenant != "" {
			return Subject{Label: say(p.lang, "the tenant %s", p.tenant), Link: RouteTenant}
		}
	case "user":
		if u, ok := p.users[e.SubjectID]; ok {
			if name := userLabel(u); name != "" {
				return Subject{Label: say(p.lang, "the user %s", name), Link: RouteUsers + "#user-" + u.ID}
			}
		}
	case "session", "membership":
		if label := p.ActorLabel(e.SubjectID); label != "" {
			return Subject{Label: label, Link: RouteActivity + "?actor=" + url.QueryEscape(e.SubjectID)}
		}
	}
	return Subject{Label: Noun(p.lang, e.SubjectType)}
}

// attachmentShapes name a record that hangs off a task.
var attachmentShapes = map[string]string{"comment": "a comment on %s", "artifact": "an artifact on %s"}

// attachmentTask is the task a comment or artifact entry hangs off, read
// from the column the store keeps or, for an entry read some other way, from
// the entry's own snapshot.
func (p *Page) attachmentTask(e core.AuditEntry) *core.Task {
	id := e.TaskID
	if id == "" {
		id, _ = StringField(e.After, "task_id")
	}
	if id == "" {
		id, _ = StringField(e.Before, "task_id")
	}
	if id == "" {
		return nil
	}
	return p.task(id)
}

// entryTask is the task an entry is about or hangs off, if the reader can
// see it.
func (p *Page) entryTask(e core.AuditEntry) *core.Task {
	switch e.SubjectType {
	case "task":
		if e.SubjectID != "" {
			return p.task(e.SubjectID)
		}
	case "comment", "artifact":
		return p.attachmentTask(e)
	}
	if e.TaskID != "" {
		return p.task(e.TaskID)
	}
	return nil
}

// Noun names one record of a kind for a sentence in lang, or "a record" for
// a kind the service does not record.
func Noun(lang, subjectType string) string {
	if kind, ok := core.AuditKindOf(subjectType); ok {
		return word(lang, kind.Noun)
	}
	return word(lang, "a record")
}

// userLabel is what a user record is called: the name they gave, or their
// email when they gave none, never the account id.
func userLabel(u core.User) string {
	if u.DisplayName != "" {
		return u.DisplayName
	}
	return u.Email
}

// Display is one entry as a person reads it, alone rather than folded into a
// group of hops the way a screen draws a multi-step move.
func (p *Page) Display(e core.AuditEntry) core.AuditDisplay {
	subject := p.Subject(e)
	out := core.AuditDisplay{
		Verb:         Verb(e.Action),
		KindLabel:    e.SubjectType,
		SubjectLabel: subject.Label,
		SubjectRef:   subject.Ref,
		SubjectLink:  subject.Link,
		Actor:        p.AuditActor(e.ActorID),
	}
	if kind, ok := core.AuditKindOf(e.SubjectType); ok {
		out.KindLabel = i18n.T(p.lang, kind.Label)
	}
	projectID := e.ProjectID
	if projectID == "" {
		projectID = subject.ProjectID
	}
	if task := p.entryTask(e); task != nil && task.Ref != "" {
		out.Task = &core.AuditTask{ID: task.ID, Ref: output.ShowRef(task.Ref), Title: task.Title}
	}
	if project, ok := p.projects[projectID]; ok {
		out.Project = &core.AuditProject{ID: project.ID, Key: project.Key, Name: project.Name, Color: project.Color}
	}
	actor := p.ActorLabel(e.ActorID)
	if actor == "" {
		actor = word(p.lang, "The system")
	}
	out.Summary = Sentence(p.lang, actor, subject.Label, false, []core.AuditEntry{e}, ChangedFields(e), plain)
	return out
}

// plain renders a dynamic piece of a plain-text sentence as it is.
func plain(s string) string { return s }

// Actors are the actors the page could read, by identifier.
func (p *Page) Actors() map[string]*core.Actor {
	out := make(map[string]*core.Actor, len(p.actors))
	for id, a := range p.actors {
		if a != nil {
			out[id] = a
		}
	}
	return out
}
