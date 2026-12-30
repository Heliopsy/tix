// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"mime"
	"net/http"
	"net/url"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
)

// taskRoutes are the task list, detail and attachment screens.
func (h *handler) taskRoutes() []route {
	return []route{
		get(RouteTasks, "tasks.html", h.showTasks, "ListTasks", "ListProjects", "ListTags", "ListGroupPrefs", "ListSavedFilters",
			"ListTemplates", "TrashStatus"),
		post(RouteTasks, h.createTask, "CreateTask"),
		post(RouteTasksBulk, h.bulkTasks, "BulkTasks"),
		getFile(RouteTasksCSV, h.exportTasksCSV, "ListTasks", "ListProjects"),
		get(RouteQuickAdd, "tasks.html", h.previewQuickAdd, "GetProject", "ListActors"),
		// The live fragments render through the same template sets, and the
		// same blocks, the full screens do, so they are bound to the same
		// template files here even though each executes one named block
		// rather than the whole page. See showTasksLive and showTaskLive.
		get(RouteTasksLive, "tasks.html", h.showTasksLive, "ListTasks", "ListProjects", "ListTags"),
		get(RouteTask, "task.html", h.showTask, "GetTask", "TaskTree",
			"ListDependencies", "ListComments", "ListArtifacts", "ListFieldDefs", "GetActor", "TaskLease",
			"ArtifactLimits"),
		get(RouteTaskLive, "task.html", h.showTaskLive, "GetTask", "TaskTree",
			"ListDependencies", "ListComments", "ListArtifacts", "ListFieldDefs", "GetActor", "TaskLease",
			"ArtifactLimits"),
		get(RouteTaskHistory, "task.html", h.showTaskHistory, "GetTask", "ListAudit", "GetActor"),
		get(RouteTaskTree, "task.html", h.showTaskTree, "TaskTree"),
		post(RouteTask, h.updateTask, "UpdateTask"),
		post(RouteTaskMove, h.transitionTask, "TransitionRoute"),
		post(RouteTaskComplete, h.completeTask, "TransitionTask"),
		post(RouteTaskPriority, h.setPriority, "UpdateTask"),
		post(RouteTaskAssign, h.assignTask, "UpdateTask", "GetTask"),
		post(RouteTaskDue, h.setDue, "UpdateTask", "GetTask"),
		post(RouteTaskDelete, h.deleteTask, "DeleteTask"),
		post(RouteTaskRestore, h.restoreTask, "RestoreTask"),
		post(RouteTaskPurge, h.purgeTask, "PurgeTask"),
		post(RouteTaskReclaim, h.reclaimTask, "ForceReclaim"),
		post(RouteTaskDeps, h.addDependency, "AddDependency"),
		post(RouteTaskDepDel, h.removeDependency, "RemoveDependency"),
		get(RouteTaskDepGraph, "depgraph.html", h.showDependencyGraph, "GetTask", "DependencyGraph"),
		post(RouteTaskTags, h.addTag, "AddTag"),
		post(RouteTaskTagDel, h.removeTag, "RemoveTag"),
		get(RouteTaskCopy, "taskcopy.html", h.showCopyTask, "GetTask", "ListProjects"),
		post(RouteTaskCopy, h.copyTask, "CopyTask"),
		get(RouteTaskRehome, "taskmove.html", h.showMoveTask, "GetTask", "ListProjects"),
		post(RouteTaskRehome, h.moveTask, "MoveTask"),
		post(RouteTaskStar, h.starTask, "StarTask"),
		post(RouteTaskUnstar, h.unstarTask, "UnstarTask"),
		post(RouteTaskSnooze, h.snoozeTask, "SnoozeTask"),
		post(RouteTaskUnsnooze, h.unsnoozeTask, "UnsnoozeTask"),
		post(RouteTaskLevel, h.setTaskLevel, "SetTaskLevel"),
		post(RouteTaskComments, h.addComment, "AddComment"),
		post(RouteTaskChecklist, h.checkItem, "CheckTaskItem"),
		post(RouteMarkdownPreview, h.previewMarkdown, "UpdateTask", "AddComment", "EditComment"),
		post(RouteCommentEdit, h.editComment, "EditComment"),
		post(RouteCommentDel, h.deleteComment, "DeleteComment"),
		post(RouteCommentReact, h.reactComment, "AddReaction"),
		post(RouteCommentUnreact, h.unreactComment, "RemoveReaction"),
		post(RouteTaskArts, h.putArtifact, "PutArtifact"),
		getFile(RouteTaskArtFile, h.downloadArtifact, "ListArtifacts"),
	}
}

// fieldValue pairs a custom field definition with the task's value for it.
type fieldValue struct {
	Def   core.FieldDef
	Value string
}

// depRow is one task this task waits for, named the way people name a task.
//
// The listing showed the raw identifier the dependency record carries, so a
// reader saw "01M3C5T2XS0HA98WP9SSTY4604" directly above a field placeholdered
// "infra-2", and the screen contradicted itself about what identifies a task.
// ID stays on the row's title and in the remove form, since that is what the
// service takes back.
type depRow struct {
	ID     string
	Ref    string
	Title  string
	Status string
}

// Label is what the row shows: the reference, or the bare identifier for a
// task this reader may not read, so a dependency they cannot open is still
// visible as one rather than vanishing from the list.
func (d depRow) Label() string {
	if d.Ref != "" {
		return d.Ref
	}
	return shortID(d.ID)
}

// Href is where the row links, empty when the task could not be resolved.
func (d depRow) Href() string {
	if d.Ref == "" {
		return ""
	}
	return RouteTasks + "/" + d.Ref
}

// historyRow is one audit entry with the fields it changed.
type historyRow struct {
	Entry   core.AuditEntry
	Changed []string
}

// taskView is what the task detail screen renders.
type taskView struct {
	Task       core.Task
	ProjectKey string
	// Project is the task's project, named in the Project row the way the
	// reader's pickers name it; nil until attachProject has read it.
	Project  *core.Project
	Fields   []fieldValue
	Subtasks []core.Task
	// Tree is the subtask tree the Subtasks section draws.
	Tree         subtaskTree
	Dependencies []depRow
	Comments     []core.Comment
	Artifacts    []core.Artifact
	History      []historyGroup
	// Raw is the raw entry dialog the address asks for, drawn open.
	Raw *rawEntry
	// HistoryCursor is where the history drawn starts, empty for the newest
	// changes, and HistoryNext where the next older page starts, empty once
	// the oldest change is drawn.
	HistoryCursor string
	HistoryNext   string
	Names         actorNames
	Routes        []flowRoute
	// Workflow is the task's project's workflow, which decides what its
	// three dots menu offers; HaveWorkflow is false when it could not be read.
	Workflow     core.WorkflowDefinition
	HaveWorkflow bool
	// Renaming draws the title field open, where a menu's Rename leads
	// without scripting.
	Renaming      bool
	Priorities    []priorityChoice
	ArtifactKinds []core.ArtifactKind
	// ArtifactLimits are what a file attached here is held to, stated beside
	// the file input; nil when they could not be read.
	ArtifactLimits *core.ArtifactLimits
	CanWrite       bool
	CanComment     bool
	// ViewerID is the reader, whose own reactions are drawn pressed.
	ViewerID string
	// CanModerate is the reader's authority to delete somebody else's
	// comment.
	CanModerate bool
	CanDelete   bool
	CanAudit    bool
	// CanReclaim is the reader's authority to end somebody else's lease. The
	// control is drawn only when a lease is live, so the field alone does not
	// decide whether it appears.
	CanReclaim bool
	// CanLevel is the reader's authority to change the task's access level,
	// a project manager's or a tenant admin's. The picker shows only while
	// the tenant has levels on.
	CanLevel bool
	// CanExplain offers the explanation of who may see the task, to a
	// manager of its project or a tenant admin, who may explain anybody's
	// access to it.
	CanExplain bool

	// BodyHTML is the description drawn from its Markdown, and CommentHTML
	// each comment's body by comment id. See markdown.go.
	BodyHTML    template.HTML
	CommentHTML map[string]template.HTML

	// Live is what keeps this screen current while it is open. See live.go.
	Live liveScreen

	// Successor is the reference of the occurrence this task spawned when it
	// was finished, empty when it has none or the reader cannot see it.
	Successor string
	// SuccessorDue is when that occurrence is due, when it has a date.
	SuccessorDue *time.Time
	// NextDue is when the next occurrence would fall due were this task
	// finished now, for a repeating task that has not spawned one yet.
	NextDue *time.Time
	// LastOccurrence says the rule has run out: finishing this task creates
	// no further one.
	LastOccurrence bool

	// Lease is how long a claim on the task would hold and which level says
	// so, nil when it could not be read.
	Lease *core.LeaseGrant

	// Parent is the task this one is a subtask of, when the reader can see it.
	Parent *core.Task

	// CopiedFrom is the task this one was copied from, when the copy kept the
	// link and the reader can still see the source.
	CopiedFrom *core.Task

	// Back is the listing the reader came from, carried in the link they
	// followed. A task opened from a filtered list used to strand them: the
	// only ways out were the browser's back button and the sidebar, and the
	// sidebar goes to the unfiltered list. It falls back to the plain task
	// list so the link is always there rather than appearing and vanishing.
	Back string

	// BackLabel names where Back goes, so the link says where it leads
	// rather than promising "the list" and arriving at a board.
	BackLabel string

	// Handoff is the text that hands this task to a coding agent.
	Handoff handoffView

	// Share is the header's Share menu.
	Share shareView
}

// backTo resolves where this screen's back link points.
//
// The listing travels in the link the reader followed, and goes through the
// same check as every other redirect target, so a crafted next cannot send
// them off site. A link that carried none -- a board card, a flash, a
// subtask -- or a reload after saving, which redirects to the bare task
// address, is answered from the referring page: a listing is returned to as
// it was, and this same screen hands on the next it was opened with. Saving
// a tag used to drop the reader's filter from the back link for that reason.
func backTo(r *http.Request) string {
	if next := r.URL.Query().Get("next"); next != "" {
		return backTarget(next)
	}
	ref := r.Referer()
	if ref == "" {
		return RouteTasks
	}
	u, err := url.Parse(ref)
	if err != nil || u.IsAbs() && u.Host != r.Host {
		return RouteTasks
	}
	if u.Path == RouteTasks+"/"+r.PathValue("ref") {
		if next := u.Query().Get("next"); next != "" {
			return backTarget(next)
		}
		return RouteTasks
	}
	if isListing(u.Path) {
		return withoutFlash(u.Path, u.Query())
	}
	return RouteTasks
}

// backTarget is a next value made safe, or the task list where it was not.
func backTarget(next string) string {
	if back := safeNext(next); back != RouteProjects || strings.HasPrefix(next, RouteProjects) {
		return back
	}
	return RouteTasks
}

// isListing reports whether a path is a screen that lists tasks: the task
// list, or one project's board.
func isListing(path string) bool {
	if path == RouteTasks {
		return true
	}
	key, ok := strings.CutPrefix(path, RouteProjects+"/")
	return ok && key != "" && !strings.Contains(key, "/")
}

// backLabel names a back target in the words its own screen uses.
func backLabel(back string) string {
	path, _, _ := strings.Cut(back, "?")
	if key, ok := strings.CutPrefix(path, RouteProjects+"/"); ok && isListing(path) {
		return "Back to the " + key + " board"
	}
	switch path {
	case RouteTasks:
		return "Back to tasks"
	case RouteActivity:
		return "Back to activity"
	case RouteStats:
		return "Back to statistics"
	}
	return "Back"
}

// nextOccurrence is when a repeating task's next occurrence would fall due
// were it finished at now, and whether its rule has run out instead. It asks
// the same rule the service applies on completion, so the screen cannot
// promise a date the completion would not produce. A task that does not
// repeat, or has already been finished, has neither.
func nextOccurrence(t core.Task, now time.Time) (*time.Time, bool) {
	if t.Recurrence == "" || t.CompletedAt != nil {
		return nil, false
	}
	rule, err := core.ParseRecurrence(t.Recurrence)
	if err != nil {
		return nil, false
	}
	next, ok := rule.Next(t.DueAt, now)
	if !ok {
		return nil, true
	}
	return &next, false
}

// actorIDs lists every actor the screen names, so one pass over the directory
// covers the whole page rather than one lookup per element.
func (v taskView) actorIDs() []string {
	out := []string{v.Task.CreatorActorID, v.Task.AssigneeActorID,
		v.Task.ClaimedByActorID, v.Task.LeaseExpiredByActorID, v.Task.SnoozedByActorID}
	for _, c := range v.Comments {
		out = append(out, c.AuthorActorID)
		for _, r := range c.Reactions {
			out = append(out, r.ActorIDs...)
		}
	}
	for _, g := range v.History {
		for _, h := range g.Hops {
			out = append(out, h.Entry.ActorID)
		}
	}
	return out
}

// showTask renders one task with every section attached to it.
func (h *handler) showTask(w http.ResponseWriter, r *http.Request) error {
	data, err := h.buildTaskView(r)
	if err != nil {
		return err
	}
	if redirectOldRef(w, r, r.PathValue("ref"), &data.Task) {
		return nil
	}
	return h.render(w, r, "task.html", output.ShowRef(data.Task.Ref), data)
}

// showTaskLive renders only the regions a live update replaces -- the status
// line, the comments and the history -- from the same view and the same
// blocks the whole screen is built from.
//
// The edit forms are not among them. Replacing a form the reader may be
// halfway through is the one thing this must not do, and the version field
// those forms carry is the task's optimistic lock: a save made against a
// version somebody else has moved past is refused by the service, which is
// the correct answer, not a silent overwrite with a version this page
// quietly replaced.
func (h *handler) showTaskLive(w http.ResponseWriter, r *http.Request) error {
	data, err := h.buildTaskView(r)
	if err != nil {
		return err
	}
	if redirectOldRef(w, r, r.PathValue("ref"), &data.Task) {
		return nil
	}
	return h.renderFragment(w, r, "task.html", "task-live", data.Task.Ref, data)
}

// buildTaskView answers one request for a task screen, for the page and for
// its live fragment alike.
func (h *handler) buildTaskView(r *http.Request) (taskView, error) {
	ref, err := core.ParseTaskRef(r.PathValue("ref"))
	if err != nil {
		return taskView{}, err
	}
	task, err := h.svc.GetTask(r.Context(), ref)
	if err != nil {
		return taskView{}, err
	}
	actor, err := core.RequireActor(r.Context())
	if err != nil {
		return taskView{}, err
	}

	data := taskView{
		Task:          *task,
		ProjectKey:    ref.ProjectKey,
		Priorities:    priorityChoices,
		ArtifactKinds: core.ArtifactKinds,
		CanWrite:      actor.HasScope(core.ScopeTaskWrite),
		CanComment:    actor.HasScope(core.ScopeCommentWrite),
		ViewerID:      actor.ID,
		CanModerate:   !actor.ScopedToProject() && actor.HasScope(core.ScopeTenantAdmin),
		CanDelete:     actor.HasScope(core.ScopeTaskDelete),
		CanReclaim:    actor.HasScope(core.ScopeTaskReclaim),
		CanLevel:      actor.HasScope(core.ScopeProjectWrite),
		CanExplain:    actor.HasScope(core.ScopeProjectWrite),
		CanAudit:      actor.HasScope(core.ScopeAuditRead),
		Back:          backTo(r),
		Renaming:      r.URL.Query().Get(RenameParam) != "",
	}
	data.BackLabel = backLabel(data.Back)
	data.Handoff = newHandoff(r, *task)
	data.Share = newShare(r, *task)
	if err := h.attachRelations(r, ref, &data); err != nil {
		return taskView{}, err
	}
	if err := h.attachProject(r, ref, &data); err != nil {
		return taskView{}, err
	}
	if data.CanAudit {
		if err := h.attachHistory(r, task.ID, historyCursorFrom(r), &data); err != nil {
			return taskView{}, err
		}
	}
	if task.RecurrenceNextID != "" {
		if next, err := h.svc.GetTask(r.Context(), core.TaskRef{ID: task.RecurrenceNextID}); err == nil {
			data.Successor = next.Ref
			data.SuccessorDue = next.DueAt
		}
	} else {
		data.NextDue, data.LastOccurrence = nextOccurrence(*task, time.Now())
	}
	if grant, err := h.svc.TaskLease(r.Context(), core.TaskRef{ID: task.ID}); err == nil {
		data.Lease = grant
	}
	if task.ParentID != "" {
		if parent, err := h.svc.GetTask(r.Context(), core.TaskRef{ID: task.ParentID}); err == nil {
			data.Parent = parent
		}
	}
	if task.CopiedFromID != "" {
		if source, err := h.svc.GetTask(r.Context(), core.TaskRef{ID: task.CopiedFromID}); err == nil {
			data.CopiedFrom = source
		}
	}
	data.Names = h.resolveActors(r, data.actorIDs()...)
	data.attachRaw(r)
	h.renderProse(r, &data, data.Task.Ref+"-")
	data.Live = h.liveTask(data.Task)
	return data, nil
}

// attachRelations loads the subtasks, dependencies, comments and artifacts.
func (h *handler) attachRelations(r *http.Request, ref core.TaskRef, data *taskView) error {
	_, tree, err := h.loadSubtaskTree(r, ref)
	if err != nil {
		return err
	}
	data.Tree = tree
	for _, n := range tree.Nodes {
		data.Subtasks = append(data.Subtasks, n.Task)
	}
	deps, err := h.svc.ListDependencies(r.Context(), ref)
	if err != nil {
		return err
	}
	data.Dependencies = namedDependencies(deps)
	if data.Comments, err = h.svc.ListComments(r.Context(), ref); err != nil {
		return err
	}
	data.Artifacts, err = h.svc.ListArtifacts(r.Context(), ref)
	if err != nil {
		return err
	}
	data.ArtifactLimits, _ = h.svc.ArtifactLimits(r.Context())
	return nil
}

// namedDependencies turns each dependency into the reference and title a
// reader recognises, which ListDependencies fills in. A row the service could
// not name keeps its identifier and gains no link.
func namedDependencies(deps []core.Dependency) []depRow {
	out := make([]depRow, 0, len(deps))
	for _, d := range deps {
		out = append(out, depRow{ID: d.DependsOn, Ref: d.DependsOnRef, Title: d.DependsOnTitle, Status: d.DependsOnStatus})
	}
	return out
}

// attachProject loads the workflow targets and the custom field definitions.
func (h *handler) attachProject(r *http.Request, ref core.TaskRef, data *taskView) error {
	key := ref.ProjectKey
	if key == "" {
		return nil
	}
	project, err := h.svc.GetProject(r.Context(), key)
	if err != nil {
		return err
	}
	data.ProjectKey, data.Project = project.Key, project
	data.followProjectRole(r, project)
	workflow, err := h.workflowOf(r, project)
	if err != nil {
		return err
	}
	data.Routes = flowRoutes(workflow.Definition, data.Task.Status)
	data.Workflow, data.HaveWorkflow = workflow.Definition, true

	defs, err := h.svc.ListFieldDefs(r.Context(), project.Key)
	if err != nil {
		return err
	}
	for _, def := range defs {
		data.Fields = append(data.Fields, fieldValue{
			Def: def, Value: renderFieldValue(data.Task.CustomFields[def.Key])})
	}
	return nil
}

// followProjectRole decides the task's controls from the reader's role in its
// project, which a grant may set above or below the tenant role.
func (data *taskView) followProjectRole(r *http.Request, project *core.Project) {
	has := readerHasScope(withProjectRole(r, project))
	data.CanWrite = has(core.ScopeTaskWrite)
	data.CanComment = has(core.ScopeCommentWrite)
	data.CanDelete = has(core.ScopeTaskDelete)
	data.CanReclaim = has(core.ScopeTaskReclaim)
	data.CanLevel = has(core.ScopeProjectWrite)
	data.CanExplain = has(core.ScopeProjectWrite)
}

// ExplainHref is the explanation screen asking about this task.
func (data taskView) ExplainHref() string { return explainHref("", data.Task.Ref) }

// renderFieldValue renders a custom field value as text.
func renderFieldValue(value any) string {
	if value == nil {
		return ""
	}
	if s, ok := value.(string); ok {
		return s
	}
	return fmt.Sprintf("%v", value)
}

// HistoryParam carries, on the task screen's own address, where the history
// it draws starts. It is the Show older control's link without JavaScript.
const HistoryParam = "history"

// maxChainLookahead bounds how many older hops one history page reaches past
// its size to keep a multi-hop move on one row. A workflow path is a handful
// of states, so a chain longer than this is split rather than read whole.
const maxChainLookahead = 32

// historyCursorFrom reads the history position the task screen's address
// carries. A cursor this listing did not issue is dropped rather than failing
// the whole screen, which then draws the newest changes.
func historyCursorFrom(r *http.Request) string {
	raw := r.URL.Query().Get(HistoryParam)
	c, err := core.DecodeCursor(raw)
	if err != nil || c.CheckOrdering("seq", core.Descending) != nil {
		return ""
	}
	return raw
}

// showTaskHistory renders one older page of a task's history as table rows,
// with the control for the page after it, which Show older appends in place.
func (h *handler) showTaskHistory(w http.ResponseWriter, r *http.Request) error {
	ref, err := core.ParseTaskRef(r.PathValue("ref"))
	if err != nil {
		return err
	}
	task, err := h.svc.GetTask(r.Context(), ref)
	if err != nil {
		return err
	}
	actor, err := core.RequireActor(r.Context())
	if err != nil {
		return err
	}
	data := taskView{Task: *task, ProjectKey: ref.ProjectKey, CanAudit: actor.HasScope(core.ScopeAuditRead)}
	if data.CanAudit {
		if err := h.attachHistory(r, task.ID, r.URL.Query().Get(CursorParam), &data); err != nil {
			return err
		}
	}
	data.Names = h.resolveActors(r, data.actorIDs()...)
	return h.renderFragment(w, r, "task.html", "task-history-page", data.Task.Ref, data)
}

// attachHistory loads one page of the audit entries recorded against the task,
// starting at cursor, and folds a multi-hop workflow walk (completeTask, in
// tasks.go) into a single row per user action. See groupHistory for the rule
// that decides what chains, and historyPage for how a page boundary keeps it.
func (h *handler) attachHistory(r *http.Request, taskID, cursor string, data *taskView) error {
	entries, next, err := h.historyPage(r.Context(), taskID, cursor)
	if err != nil {
		if core.IsKind(err, core.KindForbidden) {
			data.CanAudit = false
			return nil
		}
		return err
	}
	data.HistoryCursor, data.HistoryNext = cursor, next
	// entries arrive newest first; chaining reads left to right in time, so
	// it runs oldest first and the result is reversed back to newest first.
	rows := make([]historyRow, len(entries))
	for i, entry := range entries {
		rows[len(entries)-1-i] = historyRow{Entry: entry, Changed: changedFields(entry)}
	}
	groups := groupHistory(rows)
	data.History = make([]historyGroup, len(groups))
	for i, g := range groups {
		data.History[len(groups)-1-i] = g
	}
	return nil
}

// historyPage reads one screen of a task's audit entries, newest first, and
// the cursor of the page after it.
//
// It then looks one entry past the page. An older entry that chains into the
// page's oldest is a hop of the same move, so it joins this page rather than
// opening the next one, where it would read as a separate, partial move; the
// look repeats until a hop does not chain. An empty look means the page was
// the last, so no Show older control promises a page that holds nothing,
// which the store's cursor alone cannot tell on a page that was exactly full.
func (h *handler) historyPage(ctx context.Context, taskID, cursor string) ([]core.AuditEntry, string, error) {
	filter := func(cursor string, limit int) core.AuditFilter {
		return core.AuditFilter{SubjectType: "task", SubjectID: taskID, Page: core.Page{
			Cursor: cursor, Sort: "seq", Direction: core.Descending, Limit: limit,
		}}
	}
	entries, next, err := h.svc.ListAudit(ctx, filter(cursor, h.pageSize))
	if err != nil {
		return nil, "", err
	}
	for range maxChainLookahead + 1 {
		if next == "" || len(entries) == 0 {
			break
		}
		older, after, err := h.svc.ListAudit(ctx, filter(next, 1))
		if err != nil {
			return nil, "", err
		}
		if len(older) == 0 {
			next = ""
			break
		}
		if !chainsInto(older[0], entries[len(entries)-1]) {
			break
		}
		entries, next = append(entries, older[0]), after
	}
	return entries, next, nil
}

// chainsInto reports whether newer is the next hop of the move older began,
// by the same rule groupHistory applies.
func chainsInto(older, newer core.AuditEntry) bool {
	open := []historyGroup{{Hops: []historyRow{{Entry: older}}}}
	return continuesChain(open, historyRow{Entry: newer})
}

// HistoryOlderHref is the task screen drawing the next older page of history,
// the Show older control's destination without JavaScript.
func (v taskView) HistoryOlderHref() string {
	return v.taskHref() + "?" + url.Values{HistoryParam: {v.HistoryNext}}.Encode() + "#history"
}

// HistoryOlderRows is the fragment of table rows Show older appends in place.
func (v taskView) HistoryOlderRows() string {
	return strings.Replace(RouteTaskHistory, "{ref}", url.PathEscape(v.Task.Ref), 1) +
		"?" + url.Values{CursorParam: {v.HistoryNext}}.Encode()
}

// historyHere is the task screen at the page of history it draws.
func (v taskView) historyHere() string {
	if v.HistoryCursor == "" {
		return v.taskHref()
	}
	return v.taskHref() + "?" + url.Values{HistoryParam: {v.HistoryCursor}}.Encode()
}

// RawOpener is the Raw control of one history row, a link to the task screen
// with the row's dialog open. prefix and inDialog are those of the task
// dialog when the screen is drawn in one.
func (v taskView) RawOpener(g historyGroup, prefix string, inDialog bool) rawOpener {
	return newRawOpener(v.historyHere(), prefix, g, inDialog)
}

// attachRaw draws the raw entry dialog the request names, when it names a
// row of the history on this screen.
func (v *taskView) attachRaw(r *http.Request) {
	prefix := ""
	if dialogRequest(r) {
		prefix = "dlg-"
	}
	open := dialogOf(r).Open
	seq, ok := rawGroupID(open, prefix)
	if !ok {
		return
	}
	if g, found := findRawGroup(v.History, seq); found {
		v.Raw = newRawEntry(open, v.historyHere(), g, v.Names, v.Task.Ref+" "+v.Task.Title, v.taskHref())
	}
}

// TabForced reports whether the address names something only the History tab
// shows, an older page of it or a raw entry, so that tab opens whatever the
// browser last chose.
func (v taskView) TabForced() bool { return v.HistoryCursor != "" || v.Raw != nil }

// InitialTab is the activity tab drawn selected before any script runs.
func (v taskView) InitialTab() string {
	if v.TabForced() {
		return "history"
	}
	return "comments"
}

// HistoryNewestHref is the task screen drawing the newest changes again.
func (v taskView) HistoryNewestHref() string { return v.taskHref() + "#history" }

// ActivityHref is the Activity screen narrowed to this task, its comments
// and its artifacts.
func (v taskView) ActivityHref() string {
	return activityQuery{Filter: "task:" + output.ShowRef(v.Task.Ref)}.Href("")
}

// taskHref is the task screen's own address.
func (v taskView) taskHref() string { return RouteTasks + "/" + url.PathEscape(v.Task.Ref) }

// changedFields names the fields one audit entry altered.
func changedFields(entry core.AuditEntry) []string { return activity.ChangedFields(entry) }

// equalJSON compares two decoded values by their encoded form.
func equalJSON(a, b any) bool {
	left, errLeft := json.Marshal(a)
	right, errRight := json.Marshal(b)
	if errLeft != nil || errRight != nil {
		return false
	}
	return string(left) == string(right)
}

// taskRefOf parses the reference in the request path.
func taskRefOf(r *http.Request) (core.TaskRef, error) {
	return core.ParseTaskRef(r.PathValue("ref"))
}

// taskPath is the detail screen of the task in the request path, still
// carrying the listing its back link returns to. Every save on that screen
// redirects here, and a bare address would have reset the back link to the
// plain task list after the first tag or comment.
func taskPath(r *http.Request) string {
	path := RouteTasks + "/" + r.PathValue("ref")
	if back := backTo(r); back != RouteTasks {
		return path + "?next=" + url.QueryEscape(back)
	}
	return path
}

// updateTask saves the detail screen's edit form.
func (h *handler) updateTask(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	version, err := intField(r, "version")
	if err != nil {
		return err
	}
	custom, err := h.typedCustomFields(r, ref)
	if err != nil {
		return err
	}
	title := field(r, "title")
	in := core.UpdateTaskInput{Title: &title, Version: version, CustomFields: custom}
	// Named or not, as for custom fields and the repeat rule: both forms on
	// the task screen name these, and a listing renaming a task in place
	// names only the title, which must not clear the description with it.
	if _, named := r.PostForm["body"]; named {
		body := prose(r, "body")
		in.Body = &body
	}
	if _, named := r.PostForm["assignee"]; named {
		assignee := field(r, "assignee")
		in.AssigneeActorID = &assignee
	}
	priority, err := priorityField(r, "priority")
	if err != nil {
		return err
	}
	if priority != 0 {
		in.Priority = &priority
	}
	if _, named := r.PostForm["due_at"]; named {
		due, err := dateField(field(r, "due_at"), "due_at", h.readerNow(r), h.readerStyle(r).DateOrder())
		if err != nil {
			return err
		}
		in.DueAt = &due
	}
	if _, named := r.PostForm["repeat"]; named {
		rule := field(r, "repeat")
		in.Recurrence = &rule
	}
	if in.Lease, err = namedDuration(r, "lease"); err != nil {
		return err
	}
	if _, err := h.svc.UpdateTask(r.Context(), ref, in); err != nil {
		return err
	}
	h.afterTransition(w, r, ref, "task saved", "")
	return nil
}

// typedCustomFields reads the custom field inputs and converts each one to the
// type its definition declares, because a form submits only text.
//
// A key the form did not submit is left out, and the service leaves the stored
// value alone; a key it submitted blank is carried through as nil, which is
// how mergeTaskFields is asked to clear a field. The editor renders an input
// for every definition the project has, so a browser submitting that form
// names every field and the two cases cannot be confused; a caller naming a
// subset changes only the subset it named.
func (h *handler) typedCustomFields(r *http.Request, ref core.TaskRef) (map[string]any, error) {
	submitted := customFieldsFrom(r)
	if len(submitted) == 0 || ref.ProjectKey == "" {
		return submitted, nil
	}
	defs, err := h.svc.ListFieldDefs(r.Context(), ref.ProjectKey)
	if err != nil {
		return nil, err
	}
	out := make(map[string]any, len(submitted))
	for _, def := range defs {
		raw, ok := submitted[def.Key]
		if !ok {
			continue
		}
		value, err := coerceField(def, fmt.Sprintf("%v", raw))
		if err != nil {
			return nil, err
		}
		out[def.Key] = value
	}
	return out, nil
}

// coerceField converts one submitted text value to its declared type. A blank
// value is nil, which clears the field rather than storing an empty one.
func coerceField(def core.FieldDef, raw string) (any, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, nil
	}
	switch def.Type {
	case core.FieldInt:
		n, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return nil, core.Invalid("%s must be a whole number", def.Label)
		}
		return n, nil
	case core.FieldFloat:
		n, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return nil, core.Invalid("%s must be a number", def.Label)
		}
		return n, nil
	case core.FieldBool:
		switch strings.ToLower(raw) {
		case "1", "true", "yes", "on":
			return true, nil
		case "0", "false", "no", "off":
			return false, nil
		default:
			return nil, core.Invalid("%s must be true or false", def.Label)
		}
	case core.FieldJSON:
		var decoded any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			return nil, core.Invalid("%s must be valid json", def.Label)
		}
		return decoded, nil
	default:
		return raw, nil
	}
}

// customFieldsFrom reads the custom field inputs the detail form carries.
func customFieldsFrom(r *http.Request) map[string]any {
	out := map[string]any{}
	for name, values := range r.PostForm {
		if len(values) == 0 || len(name) <= len("field.") || name[:len("field.")] != "field." {
			continue
		}
		out[name[len("field."):]] = values[0]
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// transitionTask applies a state change from the detail screen or a listing.
func (h *handler) transitionTask(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	steps, err := transitionSteps(r)
	if err != nil {
		return err
	}
	in := core.RouteInput{Route: steps, Comment: field(r, "comment")}
	result, err := h.svc.TransitionRoute(r.Context(), ref, in)
	if err != nil {
		return err
	}
	flash := withNotices(result.Sentence(), stillWaitsOf(langOf(r), result.Task))
	h.afterTransition(w, r, ref, flash, h.routeBack(r, ref, result))
	return nil
}

// routeBack is the route that undoes a move, when the task's own workflow
// has one: the toast offers it as Undo. A move whose way back the workflow
// does not allow offers nothing, rather than an Undo that is refused.
func (h *handler) routeBack(r *http.Request, ref core.TaskRef, result *core.RouteResult) string {
	if result == nil || len(result.Applied) == 0 || ref.ProjectKey == "" {
		return ""
	}
	project, err := h.svc.GetProject(r.Context(), ref.ProjectKey)
	if err != nil {
		return ""
	}
	workflow, err := h.workflowOf(r, project)
	if err != nil {
		return ""
	}
	return undoRoute(workflow.Definition, result.Status(), result.From)
}

// undoRoute finds the route from one state back to another in a workflow.
func undoRoute(def core.WorkflowDefinition, from, to string) string {
	if from == to {
		return ""
	}
	for _, route := range core.Routes(def, from) {
		if route.To.Key == to {
			return route.Value()
		}
	}
	return ""
}

// transitionSteps reads the states this submission asks for, in order. Every
// menu submits a whole route; a form that carries one state, such as the
// board's drag target, submits it as a route of one.
func transitionSteps(r *http.Request) ([]string, error) {
	if route := field(r, "route"); route != "" {
		return core.ParseRoute(route)
	}
	to := field(r, "to")
	if to == "" {
		return nil, core.Invalid("no state to move to")
	}
	return []string{to}, nil
}

// afterTransition returns the reader where they were working. A move made from
// a listing returns to that listing, on the row it was made from; one made
// from the detail screen stays there. Without this the list could offer the
// control but always threw the reader onto the task screen afterwards.
func (h *handler) afterTransition(w http.ResponseWriter, r *http.Request, ref core.TaskRef, flash, undo string) {
	if next := field(r, "next"); next != "" {
		redirectTo(w, r, withUndo(r, safeNext(next), ref.String(), undo), "t-"+ref.String(), flash)
		return
	}
	redirect(w, r, withUndo(r, flashRef(taskPath(r), refIfUndo(ref, undo)), ref.String(), undo), flash)
}

// UndoRestore is the undo a soft delete offers: restoring the task.
const UndoRestore = "restore"

// FlashUndoParam carries what reverses the action a flash reports.
const FlashUndoParam = "flashundo"

// FlashSigParam carries the MAC that shows the server wrote the undo.
const FlashSigParam = "flashsig"

// withUndo adds the undo a toast offers to a redirect target, signed for this
// browser and session over the task it names, so an address built by anyone
// else draws no Undo.
func withUndo(r *http.Request, target, ref, undo string) string {
	if undo == "" {
		return target
	}
	sep := "?"
	if strings.Contains(target, "?") {
		sep = "&"
	}
	return target + sep + FlashUndoParam + "=" + url.QueryEscape(undo) +
		"&" + FlashSigParam + "=" + undoSig(r, ref, undo)
}

// undoSig is the MAC of one undo and the task it names, keyed by the value
// this request's forms carry, which no other browser or session shares.
func undoSig(r *http.Request, ref, undo string) string {
	key, _ := r.Context().Value(csrfKey{}).(string)
	mac := hmac.New(sha256.New, []byte(key))
	_, _ = mac.Write([]byte("tix-undo\x00" + ref + "\x00" + undo))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// signedUndo returns the undo a request's address offers when the server
// signed it for this browser, and "" otherwise.
func signedUndo(r *http.Request) string {
	q := r.URL.Query()
	undo := q.Get(FlashUndoParam)
	if undo == "" {
		return ""
	}
	if key, _ := r.Context().Value(csrfKey{}).(string); key == "" {
		return ""
	}
	want := undoSig(r, q.Get("flashref"), undo)
	if !hmac.Equal([]byte(q.Get(FlashSigParam)), []byte(want)) {
		return ""
	}
	return undo
}

// refIfUndo names the task only when there is an undo to offer for it, since
// the Undo form posts to that task.
func refIfUndo(ref core.TaskRef, undo string) string {
	if undo == "" {
		return ""
	}
	return ref.String()
}

// deleteTask soft deletes a task.
func (h *handler) deleteTask(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	in := core.DeleteTaskInput{Hard: checked(r, "hard"), Cascade: checked(r, "cascade")}
	if !in.Hard {
		if asked, err := h.askBeforePermanentDelete(w, r, []string{ref.String()}, backTo(r)); asked || err != nil {
			return err
		}
	}
	if err := h.svc.DeleteTask(r.Context(), ref, in); err != nil {
		return err
	}
	if in.Hard || checked(r, confirmParam) {
		redirect(w, r, backTo(r), "task deleted permanently")
		return nil
	}
	redirect(w, r, withUndo(r, flashRef(backTo(r), ref.String()), ref.String(), UndoRestore), "task deleted")
	return nil
}

// restoreTask brings a soft deleted task back.
func (h *handler) restoreTask(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	if _, err := h.svc.RestoreTask(r.Context(), ref); err != nil {
		return err
	}
	h.afterTransition(w, r, ref, "task restored", "")
	return nil
}

// purgeTask permanently deletes a task in the trash. Only the confirm
// dialog on a trash row posts here.
func (h *handler) purgeTask(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	if err := h.svc.PurgeTask(r.Context(), ref); err != nil {
		return err
	}
	back := backTo(r)
	if next := field(r, "next"); next != "" {
		back = safeNext(next)
	}
	redirect(w, r, back, "task deleted permanently")
	return nil
}

// reclaimTask ends the lease another worker holds. The screen offers it only
// beside a live lease, and only to a reader holding task:reclaim, but the
// service decides both again: an affordance the template hides is not a check.
func (h *handler) reclaimTask(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	in := core.ForceReclaimInput{Reason: field(r, "reason")}
	if _, err := h.svc.ForceReclaim(r.Context(), ref, in); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "lease reclaimed")
	return nil
}

// addDependency records that the task waits for another.
func (h *handler) addDependency(w http.ResponseWriter, r *http.Request) error {
	ref, dep, err := refPair(r)
	if err != nil {
		return err
	}
	if err := h.svc.AddDependency(r.Context(), ref, dep); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "dependency added")
	return nil
}

// removeDependency drops a dependency edge.
func (h *handler) removeDependency(w http.ResponseWriter, r *http.Request) error {
	ref, dep, err := refPair(r)
	if err != nil {
		return err
	}
	if err := h.svc.RemoveDependency(r.Context(), ref, dep); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "dependency removed")
	return nil
}

// refPair parses the task in the path and the task the form names.
func refPair(r *http.Request) (core.TaskRef, core.TaskRef, error) {
	ref, err := taskRefOf(r)
	if err != nil {
		return core.TaskRef{}, core.TaskRef{}, err
	}
	dep, err := core.ParseTaskRef(field(r, "depends_on"))
	if err != nil {
		return core.TaskRef{}, core.TaskRef{}, err
	}
	return ref, dep, nil
}

// addTag attaches a tag to the task.
func (h *handler) addTag(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	tag := field(r, "tag")
	undo := ""
	if before, err := h.svc.GetTask(r.Context(), ref); err == nil && !slices.Contains(before.Tags, tag) {
		undo = undoUntagPrefix + tag
	}
	if err := h.svc.AddTag(r.Context(), ref, tag); err != nil {
		return err
	}
	h.afterTransition(w, r, ref, "tag added", undo)
	return nil
}

// removeTag detaches a tag from the task.
func (h *handler) removeTag(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	tag := field(r, "tag")
	undo := ""
	if before, err := h.svc.GetTask(r.Context(), ref); err == nil && slices.Contains(before.Tags, tag) {
		undo = undoTagPrefix + tag
	}
	if err := h.svc.RemoveTag(r.Context(), ref, tag); err != nil {
		return err
	}
	h.afterTransition(w, r, ref, "tag removed", undo)
	return nil
}

// starTask sets the reader's own star on a task and returns them to the screen
// the button was on.
func (h *handler) starTask(w http.ResponseWriter, r *http.Request) error {
	return h.toggleStar(w, r, h.svc.StarTask, "starred ", true)
}

// unstarTask clears the reader's own star on a task.
func (h *handler) unstarTask(w http.ResponseWriter, r *http.Request) error {
	return h.toggleStar(w, r, h.svc.UnstarTask, "unstarred ", false)
}

// toggleStar applies one star call and sends the reader back where they were,
// at the row they pressed. safeNext refuses anything but a relative path, and
// its projects fallback is replaced by the task's own screen.
func (h *handler) toggleStar(w http.ResponseWriter, r *http.Request, call func(context.Context, core.TaskRef) error, verb string, star bool) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	undo := ""
	if before, err := h.svc.GetTask(r.Context(), ref); err == nil && before.Starred != star {
		undo = undoUnstarPrefix
		if !star {
			undo = undoStarPrefix
		}
	}
	if err := call(r.Context(), ref); err != nil {
		return err
	}
	back := safeNext(field(r, "next"))
	if back == RouteProjects && field(r, "next") != RouteProjects {
		back = taskPath(r)
	}
	redirectToUndo(w, r, back, "t-"+ref.String(), verb+ref.String(), undo)
	return nil
}

// addComment posts a comment on the task.
func (h *handler) addComment(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	if _, err := h.svc.AddComment(r.Context(), ref, prose(r, "body")); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "comment added")
	return nil
}

// editComment rewrites one comment.
func (h *handler) editComment(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.svc.EditComment(r.Context(), field(r, "id"), prose(r, "body")); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "comment edited")
	return nil
}

// deleteComment removes one comment.
func (h *handler) deleteComment(w http.ResponseWriter, r *http.Request) error {
	if err := h.svc.DeleteComment(r.Context(), field(r, "id")); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "comment deleted")
	return nil
}

// reactComment adds the reader's emoji reaction to one comment.
func (h *handler) reactComment(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.svc.AddReaction(r.Context(), field(r, "id"), field(r, "emoji")); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "reaction added")
	return nil
}

// unreactComment removes the reader's emoji reaction from one comment.
func (h *handler) unreactComment(w http.ResponseWriter, r *http.Request) error {
	if _, err := h.svc.RemoveReaction(r.Context(), field(r, "id"), field(r, "emoji")); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "reaction removed")
	return nil
}

// QuickReactions are the emoji the add-reaction picker offers in one press.
var QuickReactions = []string{"👍", "👎", "❤️", "🎉", "😄", "😕", "👀", "🚀"}

// MayEditComment reports whether the reader may rewrite a comment, which only
// its author may, since it stays attributed to them.
func (v taskView) MayEditComment(c core.Comment) bool {
	return v.CanComment && c.AuthorActorID == v.ViewerID
}

// MayDeleteComment reports whether the reader may delete a comment: its
// author, or a tenant admin.
func (v taskView) MayDeleteComment(c core.Comment) bool {
	return v.MayEditComment(c) || (v.CanComment && v.CanModerate)
}

// Reacted reports whether the reader is among a reaction's actors.
func (v taskView) Reacted(r core.Reaction) bool {
	return slices.Contains(r.ActorIDs, v.ViewerID)
}

// Reactors names everyone behind a reaction, for its tooltip.
func (v taskView) Reactors(r core.Reaction) string {
	names := make([]string, len(r.ActorIDs))
	for i, id := range r.ActorIDs {
		names[i] = v.Names.Label(id)
	}
	return strings.Join(names, ", ")
}

// QuickReactions are the emoji the picker offers.
func (v taskView) QuickReactions() []string { return QuickReactions }

// putArtifact attaches structured output to the task.
func (h *handler) putArtifact(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	in := core.ArtifactInput{
		Kind:    core.ArtifactKind(field(r, "kind")),
		Name:    field(r, "name"),
		Payload: pairs(field(r, "payload")),
	}
	if err := attachedFile(r, &in); err != nil {
		return err
	}
	if _, err := h.svc.PutArtifact(r.Context(), ref, in); err != nil {
		return err
	}
	redirect(w, r, taskPath(r), "artifact attached")
	return nil
}

// attachedFile reads the artifact form's file, if one was chosen, into the
// blob. Its type is the browser's, or the extension's when the browser sent
// none; the service decides whether it is accepted.
func attachedFile(r *http.Request, in *core.ArtifactInput) error {
	if r.MultipartForm == nil || len(r.MultipartForm.File["file"]) == 0 {
		return nil
	}
	part := r.MultipartForm.File["file"][0]
	if part.Size == 0 && part.Filename == "" {
		return nil
	}
	f, err := part.Open()
	if err != nil {
		return core.Invalid("the attached file could not be read: %v", err)
	}
	defer func() { _ = f.Close() }()
	if in.Blob, err = io.ReadAll(f); err != nil {
		return core.Invalid("the attached file could not be read: %v", err)
	}
	in.ContentType = part.Header.Get("Content-Type")
	if t := mime.TypeByExtension(filepath.Ext(part.Filename)); t != "" &&
		(in.ContentType == "" || in.ContentType == core.UntypedArtifact) {
		in.ContentType = t
	}
	if in.Name == "" {
		in.Name = filepath.Base(part.Filename)
	}
	return nil
}

// downloadArtifact answers an artifact's blob as a file to save, never as a
// page: whatever type it claims, it is sent as an attachment, nosniff, under
// a policy that runs nothing, so an HTML or SVG file cannot act on the site.
func (h *handler) downloadArtifact(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	list, err := h.svc.ListArtifacts(r.Context(), ref)
	if err != nil {
		return err
	}
	i := slices.IndexFunc(list, func(a core.Artifact) bool { return a.ID == r.PathValue("id") })
	if i < 0 || len(list[i].Blob) == 0 {
		return core.NotFound("artifact file %q", r.PathValue("id"))
	}
	a := list[i]
	contentType := core.UntypedArtifact
	if media := core.ArtifactMediaType(a.ContentType); media != "" {
		contentType = media
	}
	name := a.Name
	if name == "" {
		name = "artifact-" + a.ID
	}
	return writeAttachment(w, contentType, name, bytes.NewReader(a.Blob))
}
