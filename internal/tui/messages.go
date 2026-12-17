// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"fmt"
	"strings"

	"github.com/heliopsy/tix/internal/core"
)

// viewKind names one of the interface's screens.
type viewKind int

// Views.
const (
	viewProjects viewKind = iota
	viewBoard
	viewDetail
	viewHelp
	viewSettings
	viewActivity
	viewTenant
	viewStats
	viewProject
	viewHistory
	viewInbox
	viewMenu
	viewIntegrations
	viewPeople
	viewServer
	viewGlobal
	viewAccount
	viewTransfer
)

// actionKind names a board action whose result is reported back.
type actionKind int

// Board actions.
const (
	actionClaim actionKind = iota
	actionRelease
	actionTransition
	actionCreate
	actionUpdate
	actionComment
	actionTag
	actionUntag
	actionDepend
	actionUndepend
	actionEditComment
	actionDeleteComment
	actionReact
	actionUnreact
	actionDelete
	actionRenew
	actionReclaim
	actionNewProject
	actionEditProject
	actionArchiveProject
	actionDeleteProject
	actionPutField
	actionDeleteField
	actionRestore
	actionArtifact
	actionStar
	actionUnstar
	actionSnooze
	actionUnsnooze
	actionArrange
	actionCopy
	actionMove
	actionUseTemplate
	actionSaveTemplate
	actionRenameTemplate
	actionDeleteTemplate
	actionShowTemplate
	actionEditTenant
	actionAddDomain
	actionRemoveDomain
	actionAddMember
	actionRemoveMember
	actionSaveFilter
	actionCheck
	actionStarProject
	actionUnstarProject
	actionGrant
	actionUngrant
	actionRestrict
	actionUnrestrict
)

// actionLabels name each action in the present tense, for a refusal, and in
// the past tense, for the status bar.
var actionLabels = map[actionKind][2]string{
	actionClaim:         {"claim", "claimed"},
	actionRelease:       {"release", "released"},
	actionTransition:    {"transition", "transitioned"},
	actionCreate:        {"create the task", "created"},
	actionUpdate:        {"edit the task", "edited"},
	actionComment:       {"comment", "commented on"},
	actionTag:           {"tag", "tagged"},
	actionUntag:         {"untag", "untagged"},
	actionDepend:        {"add the dependency", "added a dependency to"},
	actionUndepend:      {"remove the dependency", "removed a dependency from"},
	actionEditComment:   {"edit the comment", "edited a comment on"},
	actionDeleteComment: {"delete the comment", "deleted a comment on"},
	actionReact:         {"react to the comment", "reacted to a comment on"},
	actionUnreact:       {"take back the reaction", "took back a reaction on"},
	actionDelete:        {"delete the task", "deleted"},
	actionRenew:         {"renew the lease", "renewed the lease on"},
	actionReclaim:       {"reclaim the lease", "reclaimed the lease on"},
	actionNewProject:    {"create the project", "created"},

	// The project screen's own actions. Their subject is a project or a field
	// definition rather than a task, so each carries its own sentence and the
	// generic name is only a fallback.
	actionEditProject:    {"edit the project", "edited"},
	actionArchiveProject: {"archive the project", "archived"},
	actionDeleteProject:  {"delete the project", "deleted"},
	actionPutField:       {"define the field", "defined"},
	actionDeleteField:    {"delete the field", "deleted"},

	actionRestore:  {"restore the task", "restored"},
	actionArtifact: {"record the artifact", "recorded an artifact on"},
	actionStar:     {"star the task", "starred"},
	actionCheck:    {"tick the checklist item", "updated the checklist of"},
	actionUnstar:   {"unstar the task", "unstarred"},
	actionSnooze:   {"snooze the task", "snoozed"},
	actionUnsnooze: {"unsnooze the task", "unsnoozed"},
	actionArrange:  {"arrange the board", "arranged the board"},
	actionCopy:     {"copy the task", "copied"},
	actionMove:     {"move the task", "moved"},

	actionUseTemplate:    {"create a task from the template", "created"},
	actionSaveTemplate:   {"save the template", "saved template"},
	actionRenameTemplate: {"rename the template", "renamed template"},
	actionDeleteTemplate: {"delete the template", "deleted template"},
	actionShowTemplate:   {"read the template", "read template"},

	// The tenant screen's own actions. Their subject is the tenant, a hostname
	// or a membership rather than a task, so each carries its own sentence and
	// the generic name is only a fallback.
	actionEditTenant:   {"edit the tenant", "edited"},
	actionAddDomain:    {"add the domain", "added domain"},
	actionRemoveDomain: {"remove the domain", "removed domain"},
	actionAddMember:    {"add the member", "added member"},
	actionRemoveMember: {"remove the member", "removed member"},

	actionSaveFilter: {"save the filter", "saved filter"},

	actionStarProject:   {"star the project", "starred"},
	actionUnstarProject: {"unstar the project", "unstarred"},

	actionGrant:      {"grant access", "granted"},
	actionUngrant:    {"remove the grant", "removed the grant of"},
	actionRestrict:   {"restrict the project", "restricted"},
	actionUnrestrict: {"open the project to the tenant", "opened"},
}

// Label renders an action for a message.
func (a actionKind) Label() string { return actionLabels[a][0] }

// Past renders an action for the status bar once it has succeeded.
func (a actionKind) Past() string { return actionLabels[a][1] }

// Mutates reports whether an action changes the task it names, so the detail
// view knows to fetch it again.
func (a actionKind) Mutates() bool {
	switch a {
	case actionClaim, actionRelease, actionRenew, actionShowTemplate:
		return false
	default:
		return true
	}
}

// ChangesTenant reports whether an action changes what the tenant screen
// shows, so the screen is read again rather than left stating what it used to
// be.
func (a actionKind) ChangesTenant() bool {
	switch a {
	case actionEditTenant, actionAddDomain, actionRemoveDomain, actionAddMember, actionRemoveMember:
		return true
	default:
		return false
	}
}

// ChangesSetup reports whether an action changes what the project screen shows,
// so the screen is read again rather than left stating what it used to be.
func (a actionKind) ChangesSetup() bool {
	switch a {
	case actionEditProject, actionArchiveProject, actionPutField, actionDeleteField,
		actionGrant, actionUngrant, actionRestrict, actionUnrestrict:
		return true
	default:
		return false
	}
}

// deletionPlanMsg carries what a project deletion would do, read before the
// reader is asked to agree to it.
type deletionPlanMsg struct {
	ref  string
	in   core.DeleteProjectInput
	plan core.ProjectDeletion
	err  error
}

// projectsMsg carries the project listing.
type projectsMsg struct {
	projects []core.Project
}

// boardMsg carries a project, its workflow and its tasks.
type boardMsg struct {
	project  core.Project
	workflow *core.WorkflowDefinition
	tasks    []core.Task
	prefs    []core.GroupPref
	paged    boardPage
}

// boardPage is where in a project's tasks one read of the board landed: the
// page number answered and the total the listing counted.
type boardPage struct {
	number int
	total  int
	capped bool
}

// pages is how many board reads the counted total fills.
func (p boardPage) pages() int { return core.PagesOf(p.total, core.MaxPageLimit) }

// Label is the board's position, "page 2/7", with a trailing + on a count
// that stopped at its cap. It is empty when the tasks fit one read.
func (p boardPage) Label() string {
	if p.pages() < 2 {
		return ""
	}
	label := fmt.Sprintf("page %d/%d", max(p.number, 1), p.pages())
	if p.capped {
		label += "+"
	}
	return label
}

// pageOf is the position a task page answered.
func pageOf(p core.TaskPage) boardPage {
	return boardPage{number: max(p.Number, 1), total: p.Total, capped: p.TotalCapped}
}

// tasksMsg carries a refreshed task listing for the open project.
type tasksMsg struct {
	tasks []core.Task
	// prefs is the reader's arrangement of the board, read with the tasks so
	// a change to it is drawn by the same reload. arranged is false when it
	// was not read, which leaves the arrangement already held in place.
	prefs    []core.GroupPref
	arranged bool
	paged    boardPage
}

// detailMsg carries everything the detail view shows.
type detailMsg struct {
	task      core.Task
	subtasks  []core.Task
	deps      []core.Dependency
	comments  []core.Comment
	fieldDefs []core.FieldDef
	artifacts []core.Artifact
	// lease is how long a claim on the task would hold, nil when unread.
	lease *core.LeaseGrant
	// actors maps an actor identifier to its handle, for every actor the
	// task or its comments name, so the detail view never has to show a raw
	// identifier for a lookup it already made.
	actors map[string]string
}

// projectMsg carries one project, the workflow it runs on, the custom fields
// its tasks carry and the workflows an edit could move it to. The workflow is
// separate from its error because a reader refused workflows still gets the rest
// of the screen.
type projectMsg struct {
	project   core.Project
	workflow  *core.Workflow
	fields    []core.FieldDef
	workflows []string
	// workflowErr is why the workflow is missing, which the screen says rather
	// than drawing a project that runs on nothing.
	workflowErr string
	// access is who may use the project beyond their tenant role, read only
	// when accessRead says the reader may ask; accessErr is why it is missing.
	access     *core.ProjectAccess
	accessRead bool
	accessErr  string
}

// tenantInfoMsg carries what the tenant screen states: the tenant itself, the
// tenants this session can see, the hostnames that resolve to it and the actors
// who belong to it. Each listing carries its own refusal, because the reads
// need three authorities and a reader refused one still gets the rest.
type tenantInfoMsg struct {
	tenant  *core.Tenant
	tenants []core.Tenant
	domains []core.Domain
	members []core.Membership
	handles map[string]string
	// memberships are the reader's own tenants, as whoami lists them.
	memberships []core.AccountMembership
	providers   []core.SSOProvider

	tenantErr  string
	tenantsErr string
	domainErr  string
	memberErr  string
	ssoErr     string
}

// eventMsg carries one event from the subscription. gen names the connection
// it was read from, so a switch to another tenant cannot be followed by an
// event the previous tenant's stream was already holding.
type eventMsg struct {
	event core.Event
	gen   int
}

// streamMsg reports the state of the event subscription.
type streamMsg struct {
	connected bool
	err       error
	events    <-chan core.Event
	gen       int
}

// reconnectMsg asks for a dropped subscription to be opened again.
type reconnectMsg struct{ gen int }

// tenantMsg reports the outcome of switching the session to another tenant.
// A failure carries the key that was asked for, so the refusal can name it.
type tenantMsg struct {
	key   string
	conn  TenantConn
	actor *core.Actor
	err   error
}

// actionMsg reports the outcome of a board action.
type actionMsg struct {
	kind  actionKind
	ref   core.TaskRef
	label string
	token string
	err   error

	// sentence is the status bar text a command already knows enough to write
	// for itself: an update names the fields it sent, a transition names the
	// states it moved between. It wins over kind.Past()+name() whenever it is
	// set, which is what lets "edited homelab-3" become "edited the title of
	// homelab-3" without every action needing its own sentence.
	sentence string

	// line is the quick-add line a create was typed as, so a refused create
	// reopens the prompt holding it.
	line string

	// released reports a move into a finished state that gave up the lease
	// this session held, so the session stops offering to renew or release it.
	released bool
}

// name is what an action calls its subject on screen. A task's identifier is
// what the service is addressed by; its ref is what a person recognises.
func (a actionMsg) name() string {
	if a.label != "" {
		return a.label
	}
	return a.ref.String()
}

// statusText is what the status bar shows once this action has succeeded:
// the action's own sentence when it built one, and the generic "past tense
// verb plus subject" otherwise.
func (a actionMsg) statusText() string {
	if a.sentence != "" {
		return a.sentence
	}
	return strings.TrimSpace(a.kind.Past() + " " + a.name())
}

// errMsg carries a failure to the interface.
type errMsg struct {
	err   error
	fatal bool
}

// statsMsg carries one statistics read back to the model.
type statsMsg struct {
	stats *core.Stats
	err   error
}

// tagsMsg carries the tenant's tags, which the tag form offers to pick from.
type tagsMsg struct {
	tags []core.Tag
	err  error
}

// templatesMsg carries the templates the board's project can use, which the
// template form offers to pick from.
type templatesMsg struct {
	templates []core.TaskTemplate
	err       error
}

// actorsMsg carries the tenant's directory, which the assignee form offers to
// pick from. The actors are carried whole rather than as labels, because the
// form offers a handle and the service takes an identifier.
type actorsMsg struct {
	actors []core.Actor
	err    error
}

// historyMsg carries one page of the durable log, the subject it was read for
// and the handles its actors resolved to. more reports that the log runs past
// the page, so a bounded listing is never drawn as the whole of one.
type historyMsg struct {
	subject HistorySubject
	entries []core.AuditEntry
	actors  map[string]string
	more    bool
	err     error
}
