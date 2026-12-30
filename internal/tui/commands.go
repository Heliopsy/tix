// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/markdown"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/query"
)

// loadProjects lists the projects the caller can reach.
func (m Model) loadProjects() tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		projects, _, err := svc.ListProjects(ctx, core.ProjectFilter{})
		if err != nil {
			return errMsg{err: err}
		}
		return projectsMsg{projects: projects}
	}
}

// loadBoard opens a project, its workflow and its tasks.
func (m Model) loadBoard(p core.Project) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	page := m.paged.number
	if p.ID != m.project.ID {
		page = 1
	}
	svc, ctx, filter, arranges := m.svc, m.ctx, m.taskFilterAt(p.Key, page), m.arranges()
	return func() tea.Msg {
		def, err := workflowOf(ctx, svc, p)
		if err != nil {
			return errMsg{err: err}
		}
		page, err := listByColumn(ctx, svc, filter, def)
		if err != nil {
			return errMsg{err: err}
		}
		prefs, _ := readArrangement(ctx, svc, p.Key, arranges)
		return boardMsg{project: p, workflow: def, tasks: page.Tasks, prefs: prefs, paged: pageOf(page)}
	}
}

// listByColumn reads the board one column at a time, each column paged on its
// own, so a column is never empty because its tasks sit on another page of a
// listing the columns share. Page n is page n of every column; the board has
// as many pages as its longest column needs. Tasks in a state the workflow no
// longer has are read with the first page. Without a workflow it reads the
// filter as one listing.
func listByColumn(ctx context.Context, svc core.Service, filter core.TaskFilter, def *core.WorkflowDefinition) (core.TaskPage, error) {
	if def == nil || len(def.States) == 0 {
		return svc.ListTasks(ctx, filter)
	}
	asked := make(map[string]bool, len(filter.Statuses))
	for _, s := range filter.Statuses {
		asked[s] = true
	}
	out := core.TaskPage{Number: max(filter.PageNumber, 1)}
	keys := make([]string, 0, len(def.States))
	for _, state := range def.States {
		keys = append(keys, state.Key)
		if len(asked) > 0 && !asked[state.Key] {
			continue
		}
		f := filter
		f.Statuses = []string{state.Key}
		page, err := svc.ListTasks(ctx, f)
		if err != nil {
			return core.TaskPage{}, err
		}
		if page.Number == f.PageNumber {
			out.Tasks = append(out.Tasks, page.Tasks...)
		}
		if page.Total > out.Total {
			out.Total, out.TotalCapped = page.Total, page.TotalCapped
		}
	}
	if out.Number == 1 {
		stray := filter
		stray.Exclude.Statuses = append(append([]string(nil), stray.Exclude.Statuses...), keys...)
		page, err := svc.ListTasks(ctx, stray)
		if err != nil {
			return core.TaskPage{}, err
		}
		out.Tasks = append(out.Tasks, page.Tasks...)
	}
	return out, nil
}

// workflowOf finds the workflow definition a project runs on.
func workflowOf(ctx context.Context, svc core.Service, p core.Project) (*core.WorkflowDefinition, error) {
	flows, err := svc.ListWorkflows(ctx)
	if err != nil {
		return nil, err
	}
	for _, w := range flows {
		if w.ID == p.WorkflowID {
			def := w.Definition
			return &def, nil
		}
	}
	return nil, core.NotFound("project %q references workflow %q, which is not readable", p.Key, p.WorkflowID)
}

// loadTasks refreshes the open project's tasks under the active filter.
func (m Model) loadTasks() tea.Cmd {
	if m.svc == nil || m.project.ID == "" {
		return nil
	}
	svc, ctx, filter, key, arranges, def := m.svc, m.ctx, m.taskFilterAt(m.project.Key, m.paged.number), m.project.Key, m.arranges(), m.workflow
	return func() tea.Msg {
		page, err := listByColumn(ctx, svc, filter, def)
		if err != nil {
			return errMsg{err: err}
		}
		prefs, arranged := readArrangement(ctx, svc, key, arranges)
		return tasksMsg{tasks: page.Tasks, prefs: prefs, arranged: arranged, paged: pageOf(page)}
	}
}

// taskFilter scopes the active filter to one project, read from its first page.
func (m Model) taskFilter(key string) core.TaskFilter { return m.taskFilterAt(key, 1) }

// taskFilterAt is taskFilter read from page number page.
func (m Model) taskFilterAt(key string, page int) core.TaskFilter {
	f := m.filter
	if len(f.ProjectKeys) == 0 {
		f.ProjectKeys = []string{key}
	}
	f.Page.Limit = core.MaxPageLimit
	f.Page.Cursor = ""
	f.PageNumber = max(page, 1)
	return f
}

// loadDetail gathers everything the detail view shows about one task.
func (m Model) loadDetail() tea.Cmd {
	task, ok := TaskAt(m.columns, m.sel)
	if !ok {
		return nil
	}
	return m.detailFor(core.TaskRef{ID: task.ID})
}

// detailFor gathers everything the detail view shows about one task.
func (m Model) detailFor(ref core.TaskRef) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, projectRef := m.svc, m.ctx, m.project.Key
	return func() tea.Msg {
		full, err := svc.GetTask(ctx, ref)
		if err != nil {
			return errMsg{err: err}
		}
		out := detailMsg{task: *full}
		if tree, err := svc.TaskTree(ctx, ref, 1); err == nil {
			out.subtasks = childrenOf(tree, full.ID)
		}
		out.deps, _ = svc.ListDependencies(ctx, ref)
		out.comments, _ = svc.ListComments(ctx, ref)
		out.fieldDefs, _ = svc.ListFieldDefs(ctx, projectRef)
		out.artifacts, _ = svc.ListArtifacts(ctx, ref)
		out.lease, _ = svc.TaskLease(ctx, ref)
		out.actors = resolveActors(ctx, svc, actorIDs(*full, out.comments))
		return out
	}
}

// actorIDs collects the distinct, non-empty actor identifiers a detail view
// needs a handle for.
func actorIDs(t core.Task, comments []core.Comment) []string {
	seen := map[string]bool{}
	var ids []string
	add := func(id string) {
		if id == "" || seen[id] {
			return
		}
		seen[id] = true
		ids = append(ids, id)
	}
	add(t.AssigneeActorID)
	add(t.CreatorActorID)
	add(t.ClaimedByActorID)
	for _, c := range comments {
		add(c.AuthorActorID)
	}
	return ids
}

// resolveActors looks up each actor's handle. A lookup that fails, or an
// actor the tenant no longer has, is simply left out: the detail view falls
// back to a short identifier for that one actor rather than losing the rest
// of the task over one bad lookup.
func resolveActors(ctx context.Context, svc core.Service, ids []string) map[string]string {
	out := make(map[string]string, len(ids))
	for _, id := range ids {
		actor, err := svc.GetActor(ctx, id)
		if err != nil || actor == nil || actor.Handle == "" {
			continue
		}
		out[id] = actor.Handle
	}
	return out
}

// childrenOf keeps only the direct children of a task from a tree listing.
func childrenOf(tree []core.Task, parent string) []core.Task {
	out := make([]core.Task, 0, len(tree))
	for _, t := range tree {
		if t.ParentID == parent {
			out = append(out, t)
		}
	}
	return out
}

// claim takes a lease on the selected task.
func (m Model) claim() tea.Cmd {
	task, ok := m.selectedTask()
	if !ok || m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		claim, err := svc.ClaimTask(ctx, ref, core.ClaimInput{})
		if err != nil {
			return actionMsg{kind: actionClaim, ref: ref, label: label, err: err}
		}
		return actionMsg{kind: actionClaim, ref: ref, label: label, token: claim.LeaseToken}
	}
}

// releaseCmd gives up the lease this session holds on a task.
func (m Model) releaseCmd(task core.Task) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, token, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, m.leases[task.ID], output.ShowRef(task.Ref)
	return func() tea.Msg {
		err := svc.ReleaseLease(ctx, ref, token, core.ReleaseInput{})
		return actionMsg{kind: actionRelease, ref: ref, label: label, err: err}
	}
}

// transition moves the selected task along a route, which is one state or
// several separated by core.RouteSep.
//
// The sentence comes back off the result rather than being written here,
// because a route can stop part way: saying what was asked for would report a
// journey the task never finished.
func (m Model) transition(route string) tea.Cmd {
	task, ok := m.selectedTask()
	if !ok || m.svc == nil {
		return nil
	}
	steps, err := core.ParseRoute(route)
	if err != nil {
		return func() tea.Msg { return actionMsg{kind: actionTransition, label: output.ShowRef(task.Ref), err: err} }
	}
	svc, ctx, ref, label, from := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref), task.Status
	in := core.RouteInput{Route: steps, LeaseToken: m.leases[task.ID]}
	return func() tea.Msg {
		result, err := svc.TransitionRoute(ctx, ref, in)
		msg := actionMsg{kind: actionTransition, ref: ref, label: label, err: err}
		if err == nil {
			msg.sentence = routeSentence(label, from, result)
			msg.released = in.LeaseToken != "" && result.Task != nil && result.Task.ClaimedByActorID == ""
		}
		return msg
	}
}

// routeSentence says what the move actually did. A single hop reads the way it
// always read; a route names the states it went through, and one that stopped
// part way says where it got to rather than where it was asked to go. A move
// to done that left the task waiting on open work says so after it.
func routeSentence(label, from string, r *core.RouteResult) string {
	sentence := journeySentence(label, from, r)
	if r.Task != nil && !r.Partial() {
		if waits := core.StillWaitsOn(label, r.Task.Status, shownDependencies(r.Task.OpenDependencies)); waits != "" {
			sentence += "; " + waits
		}
	}
	return sentence
}

// shownDependencies writes open dependencies' references the way the TUI
// writes every other reference.
func shownDependencies(deps []core.OpenDependency) []core.OpenDependency {
	out := make([]core.OpenDependency, len(deps))
	for i, d := range deps {
		d.Ref = output.ShowRef(d.Ref)
		out[i] = d
	}
	return out
}

// journeySentence is the part of routeSentence that says where the task went.
func journeySentence(label, from string, r *core.RouteResult) string {
	journey := strings.Join(append([]string{from}, r.Applied...), " \u2192 ")
	switch {
	case len(r.Applied) == 0:
		return "did not move " + label + ": could not move to " + r.Stopped
	case r.Partial():
		return "moved " + label + " " + journey + ", then stopped: could not move to " + r.Stopped
	case len(r.Applied) == 1:
		return "moved " + label + " from " + from + " to " + r.Applied[0]
	default:
		return "moved " + label + " " + journey + ", one step at a time"
	}
}

// subscribe follows the event stream from a sequence, reporting every event.
func (m Model) subscribe(since int64) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, gen := m.svc, m.ctx, m.gen
	return func() tea.Msg {
		events, err := svc.Subscribe(ctx, core.EventFilter{SinceSeq: since})
		if err != nil {
			return streamMsg{err: err, gen: gen}
		}
		return streamMsg{connected: true, events: events, gen: gen}
	}
}

// nextEvent waits for one more event from an open subscription, tagged with
// the connection it belongs to.
func nextEvent(events <-chan core.Event, gen int) tea.Cmd {
	return func() tea.Msg {
		event, ok := <-events
		if !ok {
			return streamMsg{gen: gen}
		}
		return eventMsg{event: event, gen: gen}
	}
}

// reconnect waits before opening a dropped subscription again.
func reconnect(gen int) tea.Cmd {
	return tea.Tick(time.Second, func(time.Time) tea.Msg { return reconnectMsg{gen: gen} })
}

// createTask creates a task from a parsed quick-add line. The line travels
// with the answer, so a refusal can put it back in the prompt as typed.
func (m Model) createTask(in core.CreateTaskInput, line string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		task, err := svc.CreateTask(ctx, in)
		if err != nil {
			return actionMsg{kind: actionCreate, err: err, line: line}
		}
		return actionMsg{kind: actionCreate, ref: core.TaskRef{ID: task.ID}, label: output.ShowRef(task.Ref)}
	}
}

// updateTask applies one field change to a task.
func (m Model) updateTask(task core.Task, in core.UpdateTaskInput) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	sentence := updateSentence(label, in)
	return func() tea.Msg {
		_, err := svc.UpdateTask(ctx, ref, in)
		return actionMsg{kind: actionUpdate, ref: ref, label: label, sentence: sentence, err: err}
	}
}

// setLevel changes the task's access level.
func (m Model) setLevel(task core.Task, level core.AccessLevel) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		_, err := svc.SetTaskLevel(ctx, ref, core.TaskLevelInput{Level: level})
		return actionMsg{kind: actionUpdate, ref: ref, label: label, sentence: label + " is now " + string(level), err: err}
	}
}

// updatedFields names the UpdateTaskInput fields this edit set, in a fixed
// order, using the same keys internal/output.FieldLabel knows so the status
// bar and the CLI's own event line never name a field two different ways.
func updatedFields(in core.UpdateTaskInput) []string {
	var fields []string
	if in.Title != nil {
		fields = append(fields, "title")
	}
	if in.Body != nil {
		fields = append(fields, "body")
	}
	if in.Priority != nil {
		fields = append(fields, "priority")
	}
	if in.AssigneeActorID != nil {
		fields = append(fields, "assignee_actor_id")
	}
	if in.DueAt != nil {
		fields = append(fields, "due_at")
	}
	if in.ParentRef != nil {
		fields = append(fields, "parent_ref")
	}
	if in.CustomFields != nil {
		fields = append(fields, "custom_fields")
	}
	if in.Tags != nil {
		fields = append(fields, "tags")
	}
	return fields
}

// updateSentence is the status bar text for a task edit: which field or
// fields it touched, and, for the single most common single-field edit
// besides the title, the value it set. Naming every field this way rather
// than every value is the same summary the CLI's own watch line and the
// activity view use (internal/output.SummariseFields) for a multi-field
// edit -- precise about what changed, silent about the values, so a
// five-field edit is still one short phrase.
func updateSentence(ref string, in core.UpdateTaskInput) string {
	fields := updatedFields(in)
	if len(fields) == 0 {
		return "edited " + ref
	}
	if len(fields) == 1 && fields[0] == "priority" && in.Priority != nil {
		return "set the priority of " + ref + " to P" + priorityDigit(*in.Priority)
	}
	return "edited " + output.SummariseFields(fields) + " of " + ref
}

// comment records a comment on a task.
func (m Model) comment(task core.Task, body string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		_, err := svc.AddComment(ctx, ref, body)
		return actionMsg{kind: actionComment, ref: ref, label: label, err: err}
	}
}

// tag attaches a tag to a task.
func (m Model) tag(task core.Task, name string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		return actionMsg{kind: actionTag, ref: ref, label: label, err: svc.AddTag(ctx, ref, name)}
	}
}

// checkItem flips one checklist item of a task's description, against the
// version the reader is looking at.
func (m Model) checkItem(task core.Task, text string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	ref, label := core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	n, err := strconv.Atoi(strings.TrimSpace(text))
	items := markdown.Items(task.Body)
	if err != nil || n < 1 || n > len(items) {
		err := core.Invalid("checklist item %q must be a number from 1 to %d", text, len(items))
		return func() tea.Msg { return actionMsg{kind: actionCheck, ref: ref, label: label, err: err} }
	}
	svc, ctx := m.svc, m.ctx
	in := core.CheckItemInput{Item: n, Done: !items[n-1], Version: task.Version}
	return func() tea.Msg {
		_, err := svc.CheckTaskItem(ctx, ref, in)
		return actionMsg{kind: actionCheck, ref: ref, label: label, err: err}
	}
}

// untag detaches a tag from a task.
func (m Model) untag(task core.Task, name string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		return actionMsg{kind: actionUntag, ref: ref, label: label, err: svc.RemoveTag(ctx, ref, name)}
	}
}

// depend records that a task waits on another, named the way the CLI names it.
func (m Model) depend(task core.Task, on string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	target, err := core.ParseTaskRef(on)
	if err != nil {
		return func() tea.Msg { return actionMsg{kind: actionDepend, ref: ref, label: label, err: err} }
	}
	return func() tea.Msg {
		return actionMsg{kind: actionDepend, ref: ref, label: label, err: svc.AddDependency(ctx, ref, target)}
	}
}

// reloadDetail fetches an open task again after it has been changed.
func (m Model) reloadDetail(task core.Task) tea.Cmd {
	return m.detailFor(core.TaskRef{ID: task.ID})
}

// claimNext takes a lease on the next task the queue offers.
func (m Model) claimNext() tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	in := core.ClaimNextInput{ProjectRefs: []string{m.project.Key}}
	return func() tea.Msg {
		claim, err := svc.ClaimNext(ctx, in)
		if err != nil {
			return actionMsg{kind: actionClaim, err: err}
		}
		ref, label := core.TaskRef{}, ""
		if claim.Task != nil {
			ref.ID, label = claim.Task.ID, output.ShowRef(claim.Task.Ref)
		}
		return actionMsg{kind: actionClaim, ref: ref, label: label, token: claim.LeaseToken}
	}
}

// renew extends the lease this session holds on a task.
func (m Model) renew(task core.Task) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, token, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, m.leases[task.ID], output.ShowRef(task.Ref)
	return func() tea.Msg {
		_, err := svc.RenewLease(ctx, ref, token, 0)
		return actionMsg{kind: actionRenew, ref: ref, label: label, err: err}
	}
}

// reclaim ends the lease another worker holds on a task.
func (m Model) reclaim(task core.Task) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		_, err := svc.ForceReclaim(ctx, ref, core.ForceReclaimInput{})
		return actionMsg{kind: actionReclaim, ref: ref, label: label, err: err}
	}
}

// deleteTask removes the task the reader agreed to remove, as far as they said
// it should reach.
func (m Model) deleteTask(c Confirm) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, c.ref, c.label
	in := core.DeleteTaskInput{Hard: c.hard, Cascade: c.cascade}
	sentence := "deleted " + label
	if note := DeleteNote(c.hard, c.cascade); note != "" {
		sentence += " " + note
	}
	return func() tea.Msg {
		err := svc.DeleteTask(ctx, ref, in)
		return actionMsg{kind: actionDelete, ref: ref, label: label, sentence: sentence, err: err}
	}
}

// deleteComment removes one comment from the open task's thread.
func (m Model) deleteComment(c Confirm) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label, id := m.svc, m.ctx, c.ref, c.label, c.commentID
	return func() tea.Msg {
		return actionMsg{kind: actionDeleteComment, ref: ref, label: label,
			err: svc.DeleteComment(ctx, id)}
	}
}

// editComment rewrites the selected comment.
func (m Model) editComment(body string) tea.Cmd {
	comment, ok := m.selectedComment()
	if !ok || m.svc == nil {
		return nil
	}
	task, _ := m.selectedTask()
	svc, ctx, ref, label, id := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref), comment.ID
	return func() tea.Msg {
		_, err := svc.EditComment(ctx, id, body)
		return actionMsg{kind: actionEditComment, ref: ref, label: label, err: err}
	}
}

// react toggles the reader's emoji on the selected comment: it adds one not
// there yet and takes back one the reader already left.
func (m Model) react(emoji string) tea.Cmd {
	comment, ok := m.selectedComment()
	if !ok || m.svc == nil {
		return nil
	}
	task, _ := m.selectedTask()
	svc, ctx, ref, label, id := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref), comment.ID
	emoji = strings.TrimSpace(emoji)
	act, kind := svc.AddReaction, actionReact
	if reacted(comment, emoji, m.actorID()) {
		act, kind = svc.RemoveReaction, actionUnreact
	}
	return func() tea.Msg {
		_, err := act(ctx, id, emoji)
		return actionMsg{kind: kind, ref: ref, label: label, err: err}
	}
}

// reacted reports whether actorID already left emoji on the comment.
func reacted(c core.Comment, emoji, actorID string) bool {
	for _, r := range c.Reactions {
		if r.Emoji == emoji {
			return slices.Contains(r.ActorIDs, actorID)
		}
	}
	return false
}

// undepend drops one of the tasks a task waits on, named the way the detail
// view lists it.
func (m Model) undepend(task core.Task, on string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	target, err := core.ParseTaskRef(on)
	if err != nil {
		return func() tea.Msg { return actionMsg{kind: actionUndepend, ref: ref, label: label, err: err} }
	}
	sentence := "removed the dependency on " + output.ShowRef(on) + " from " + label
	return func() tea.Msg {
		return actionMsg{kind: actionUndepend, ref: ref, label: label, sentence: sentence,
			err: svc.RemoveDependency(ctx, ref, target)}
	}
}

// loadTags lists the tags the tenant has, for the tag form to offer.
func (m Model) loadTags() tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		tags, err := svc.ListTags(ctx)
		return tagsMsg{tags: tags, err: err}
	}
}

// tagNames is the tag listing as the names a form offers.
func tagNames(tags []core.Tag) []string {
	out := make([]string, 0, len(tags))
	for _, t := range tags {
		out = append(out, t.Name)
	}
	return out
}

// dependencyRefs are the tasks a task waits on, as the form offers them.
func dependencyRefs(deps []core.Dependency) []string {
	out := make([]string, 0, len(deps))
	for _, d := range deps {
		if d.DependsOnRef != "" {
			out = append(out, d.DependsOnRef)
			continue
		}
		out = append(out, d.DependsOn)
	}
	return out
}

// loadProject reads one project, the workflow its tasks move through and the
// custom fields they carry.
//
// The project is fetched rather than taken from the listing the screen was
// opened from: it is the only read that answers "this project, now", which is
// what a screen that edits and archives one has to show. The workflow is fetched
// by the identifier the project carries, which GetWorkflow accepts as readily as
// a key, so the state machine costs one read rather than a listing of every
// workflow the tenant has.
//
// Only the project itself is fatal. The workflow, the field definitions and the
// alternatives an edit could move to each need an authority the project does not,
// so a reader refused one of them gets the rest of the screen and a line saying
// what is missing.
func (m Model) loadProject(ref string) tea.Cmd {
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx, mayAccess := m.svc, m.ctx, m.mayPerform("GetProjectAccess")
	return func() tea.Msg {
		project, err := svc.GetProject(ctx, ref)
		if err != nil {
			return errMsg{err: err}
		}
		if project == nil {
			return errMsg{err: core.NotFound("project %q", ref)}
		}
		out := projectMsg{project: *project}
		if flow, err := svc.GetWorkflow(ctx, project.WorkflowID); err == nil && flow != nil {
			out.workflow = flow
		} else if err != nil {
			out.workflowErr = err.Error()
		}
		out.fields, _ = svc.ListFieldDefs(ctx, project.Key)
		out.workflows = workflowKeys(svc, ctx)
		if mayAccess {
			readAccess(svc, ctx, &out, project.Key)
		}
		return out
	}
}

// workflowKeys are the workflows an edit could move a project to. A reader who
// may not list them is offered no workflow row rather than an empty one.
func workflowKeys(svc core.Service, ctx context.Context) []string {
	flows, err := svc.ListWorkflows(ctx)
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(flows))
	for _, w := range flows {
		out = append(out, w.Key)
	}
	sort.Strings(out)
	return out
}

// updateProject changes one attribute of the project the setup screen is on.
func (m Model) updateProject(in core.UpdateProjectInput, attribute string) tea.Cmd {
	ref := m.setupRef()
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	sentence := "set the " + attribute + " of project " + output.ShowKey(ref)
	return func() tea.Msg {
		_, err := svc.UpdateProject(ctx, ref, in)
		return actionMsg{kind: actionEditProject, label: output.ShowKey(ref), sentence: sentence, err: err}
	}
}

// archiveProject hides the project the reader agreed to hide.
func (m Model) archiveProject(ref string) tea.Cmd {
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		return actionMsg{kind: actionArchiveProject, label: output.ShowKey(ref),
			sentence: "archived project " + output.ShowKey(ref), err: svc.ArchiveProject(ctx, ref)}
	}
}

// planProjectDeletion reads what deleting a project would do with its tasks,
// so the confirmation can state it.
func (m Model) planProjectDeletion(ref string, in core.DeleteProjectInput) tea.Cmd {
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		plan, err := svc.PlanProjectDeletion(ctx, ref, in)
		msg := deletionPlanMsg{ref: ref, in: in, err: err}
		if plan != nil {
			msg.plan = *plan
		}
		return msg
	}
}

// deleteProject destroys the project the reader agreed to destroy, doing
// with its tasks what the reader chose.
func (m Model) deleteProject(ref string, in core.DeleteProjectInput, note string) tea.Cmd {
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		_, err := svc.DeleteProject(ctx, ref, in)
		return actionMsg{kind: actionDeleteProject, label: output.ShowKey(ref),
			sentence: "deleted project " + output.ShowKey(ref) + " " + note, err: err}
	}
}

// putFieldDef writes a custom field definition on the open project.
func (m Model) putFieldDef(in core.FieldDefInput) tea.Cmd {
	ref := m.setupRef()
	if m.svc == nil || ref == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	sentence := "defined field " + in.Key + " on " + output.ShowKey(ref) + " as " + string(in.Type)
	if in.Required {
		sentence += ", required"
	}
	return func() tea.Msg {
		_, err := svc.PutFieldDef(ctx, ref, in)
		return actionMsg{kind: actionPutField, label: in.Key, sentence: sentence, err: err}
	}
}

// deleteFieldDef removes the custom field definition the reader agreed to remove.
func (m Model) deleteFieldDef(ref, fieldKey string) tea.Cmd {
	if m.svc == nil || ref == "" || fieldKey == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		return actionMsg{kind: actionDeleteField, label: fieldKey,
			sentence: "deleted field " + fieldKey + " from " + output.ShowKey(ref),
			err:      svc.DeleteFieldDef(ctx, ref, fieldKey)}
	}
}

// loadActors lists the tenant's directory, for the assignee form to offer. It
// is one page: a picker cycled one press at a time is unusable well before the
// page limit, and the page is the newest end of a directory that rarely fills
// one.
func (m Model) loadActors() tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		actors, _, err := svc.ListActors(ctx, core.Page{Limit: core.DefaultPageLimit})
		return actorsMsg{actors: actors, err: err}
	}
}

// copyTask copies a task and names the copy on the status bar, since the copy
// may land in a project the board is not showing.
func (m Model) copyTask(task core.Task, in core.CopyTaskInput) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		copied, err := svc.CopyTask(ctx, ref, in)
		msg := actionMsg{kind: actionCopy, ref: ref, label: label, err: err}
		if err == nil {
			msg.sentence = "copied " + label + " to " + output.ShowRef(copied.Ref)
		}
		return msg
	}
}

// moveTask moves a task to another project and names its new reference on the
// status bar, with the status it starts in when it could not keep its own.
func (m Model) moveTask(task core.Task, in core.MoveTaskInput) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		moved, err := svc.MoveTask(ctx, ref, in)
		msg := actionMsg{kind: actionMove, ref: ref, label: label, err: err}
		if err == nil {
			msg.sentence = "moved " + label + " to " + output.ShowRef(moved.Task.Ref)
			if !moved.StatusKept {
				msg.sentence += ", now " + moved.Task.Status
			}
		}
		return msg
	}
}

// loadTemplates lists the templates the board's project can use, for the
// template form to offer.
func (m Model) loadTemplates() tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, project := m.svc, m.ctx, m.project.Key
	return func() tea.Msg {
		templates, _, err := svc.ListTemplates(ctx, core.TemplateFilter{ProjectRef: project,
			Page: core.Page{Limit: core.MaxPageLimit}})
		return templatesMsg{templates: templates, err: err}
	}
}

// useTemplate creates a task from a template and names it on the status bar.
func (m Model) useTemplate(name string, in core.UseTemplateInput) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		task, err := svc.UseTemplate(ctx, name, in)
		msg := actionMsg{kind: actionUseTemplate, label: name, err: err}
		if err == nil {
			msg.ref, msg.sentence = core.TaskRef{ID: task.ID}, "created "+output.ShowRef(task.Ref)+" from "+name
		}
		return msg
	}
}

// showTemplate reads one template and states it on the status bar.
func (m Model) showTemplate(name string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		tpl, err := svc.GetTemplate(ctx, name)
		msg := actionMsg{kind: actionShowTemplate, label: name, err: err}
		if err == nil {
			msg.sentence = TemplateSummary(*tpl)
		}
		return msg
	}
}

// renameTemplate gives a template a new name.
func (m Model) renameTemplate(name, to string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		_, err := svc.UpdateTemplate(ctx, name, core.UpdateTemplateInput{Name: &to})
		return actionMsg{kind: actionRenameTemplate, label: name, err: err,
			sentence: "renamed template " + name + " to " + to}
	}
}

// deleteTemplate removes a template the reader agreed to delete.
func (m Model) deleteTemplate(name string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		return actionMsg{kind: actionDeleteTemplate, label: name, err: svc.DeleteTemplate(ctx, name)}
	}
}

// saveTemplate keeps a task as a template.
func (m Model) saveTemplate(task core.Task, in core.SaveTemplateInput) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		tpl, err := svc.SaveTemplate(ctx, in)
		msg := actionMsg{kind: actionSaveTemplate, ref: ref, label: label, err: err}
		if err == nil {
			msg.sentence = "saved " + label + " as template " + tpl.Name
		}
		return msg
	}
}

// restore brings a deleted task back.
func (m Model) restore(task core.Task) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		_, err := svc.RestoreTask(ctx, ref)
		return actionMsg{kind: actionRestore, ref: ref, label: label, err: err}
	}
}

// snooze hides a task until the time the reader typed, read in the local zone
// the way the CLI reads it.
func (m Model) snooze(task core.Task, when string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label, style := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref), m.timeStyle
	until, err := query.ParseUntil(when, m.now(), style.Location())
	return func() tea.Msg {
		if err != nil {
			return actionMsg{kind: actionSnooze, ref: ref, label: label, err: err}
		}
		_, err := svc.SnoozeTask(ctx, ref, core.SnoozeInput{Until: until})
		return actionMsg{kind: actionSnooze, ref: ref, label: label, err: err,
			sentence: "snoozed " + label + " until " + style.Format(until)}
	}
}

// unsnooze brings a snoozed task back now.
func (m Model) unsnooze(task core.Task) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	return func() tea.Msg {
		_, err := svc.UnsnoozeTask(ctx, ref)
		return actionMsg{kind: actionUnsnooze, ref: ref, label: label, err: err}
	}
}

// toggleStar sets the reader's own star on a task, or clears it when the task
// already carries one.
func (m Model) toggleStar(task core.Task) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	call, kind := svc.StarTask, actionStar
	if task.Starred {
		call, kind = svc.UnstarTask, actionUnstar
	}
	return func() tea.Msg {
		return actionMsg{kind: kind, ref: ref, label: label, err: call(ctx, ref)}
	}
}

// toggleProjectStar sets the reader's own star on a project, or clears it when
// the project already carries one.
func (m Model) toggleProjectStar(p core.Project) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, key, label := m.svc, m.ctx, p.Key, output.ShowKey(p.Key)
	call, kind := svc.StarProject, actionStarProject
	if p.Starred {
		call, kind = svc.UnstarProject, actionUnstarProject
	}
	return func() tea.Msg {
		return actionMsg{kind: kind, label: label, err: call(ctx, key)}
	}
}

// putArtifact records structured output on a task.
func (m Model) putArtifact(task core.Task, in core.ArtifactInput) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, ref, label := m.svc, m.ctx, core.TaskRef{ID: task.ID}, output.ShowRef(task.Ref)
	sentence := "recorded " + string(in.Kind) + " artifact " + in.Name + " on " + label
	return func() tea.Msg {
		_, err := svc.PutArtifact(ctx, ref, in)
		return actionMsg{kind: actionArtifact, ref: ref, label: label, sentence: sentence, err: err}
	}
}

// loadHistory reads one page of the durable log for a subject, resolving the
// actors it names to handles the way the detail view does, so a history line
// says who rather than which identifier.
func (m Model) loadHistory(subject HistorySubject) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		entries, next, err := svc.ListAudit(ctx, subject.Filter())
		if err != nil {
			return historyMsg{subject: subject, err: err}
		}
		return historyMsg{
			subject: subject, entries: entries, more: next != "",
			actors: resolveActors(ctx, svc, auditActorIDs(entries)),
		}
	}
}

// loadTenantInfo reads everything the tenant screen states, in one command.
//
// None of the four reads is fatal. They need three authorities between them, so
// a reader refused one gets the other three and a line saying what is missing,
// rather than a screen that fails to open over a listing they were never going
// to see.
func (m Model) loadTenantInfo() tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, key := m.svc, m.ctx, m.tenantKey
	return func() tea.Msg {
		out := tenantInfoMsg{}
		if tenant, err := svc.GetTenant(ctx, key); err != nil {
			out.tenantErr = err.Error()
		} else {
			out.tenant = tenant
		}
		if tenants, _, err := svc.ListTenants(ctx, core.Page{Limit: core.DefaultPageLimit}); err != nil {
			out.tenantsErr = err.Error()
		} else {
			out.tenants = tenants
		}
		if who, err := svc.WhoAmI(ctx); err == nil {
			out.memberships = who.Memberships
		}
		if domains, err := svc.ListDomains(ctx); err != nil {
			out.domainErr = err.Error()
		} else {
			out.domains = domains
		}
		if providers, err := svc.ListSSOProviders(ctx); err != nil {
			out.ssoErr = err.Error()
		} else {
			out.providers = providers
		}
		if members, err := svc.ListMembers(ctx); err != nil {
			out.memberErr = err.Error()
		} else {
			out.members = members
			out.handles = resolveActors(ctx, svc, memberActorIDs(members))
		}
		return out
	}
}

// memberActorIDs collects the distinct, non-empty actors a membership listing
// names.
func memberActorIDs(members []core.Membership) []string {
	seen := map[string]bool{}
	var ids []string
	for _, m := range members {
		if m.ActorID == "" || seen[m.ActorID] {
			continue
		}
		seen[m.ActorID] = true
		ids = append(ids, m.ActorID)
	}
	return ids
}

// updateTenant changes one attribute of the tenant this session is pinned to.
func (m Model) updateTenant(in core.UpdateTenantInput, attribute string) tea.Cmd {
	if m.svc == nil {
		return nil
	}
	svc, ctx, key := m.svc, m.ctx, m.tenantKey
	sentence := "set the " + attribute + " of tenant " + key
	return func() tea.Msg {
		_, err := svc.UpdateTenant(ctx, key, in)
		return actionMsg{kind: actionEditTenant, label: key, sentence: sentence, err: err}
	}
}

// addDomain maps a hostname to this tenant. The domain carries no certificate
// of its own: a certificate is a pair of paths on the server, which no control
// here can gather, and DomainNote says where they are set instead.
func (m Model) addDomain(hostname string) tea.Cmd {
	if m.svc == nil || hostname == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		_, err := svc.AddDomain(ctx, core.AddDomainInput{Hostname: hostname, CertMode: core.CertNone})
		return actionMsg{kind: actionAddDomain, label: hostname,
			sentence: "added domain " + hostname + "; " + DomainNote, err: err}
	}
}

// removeDomain unmaps the hostname the reader agreed to unmap.
func (m Model) removeDomain(hostname string) tea.Cmd {
	if m.svc == nil || hostname == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		return actionMsg{kind: actionRemoveDomain, label: hostname,
			sentence: "removed domain " + hostname, err: svc.RemoveDomain(ctx, hostname)}
	}
}

// addMember gives an actor a membership of this tenant.
func (m Model) addMember(actorID, label string, role core.Role) tea.Cmd {
	if m.svc == nil || actorID == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		_, err := svc.AddMember(ctx, actorID, role)
		return actionMsg{kind: actionAddMember, label: label,
			sentence: "added member " + label + " as " + string(role), err: err}
	}
}

// removeMember takes away the membership the reader agreed to take away.
func (m Model) removeMember(actorID, label string) tea.Cmd {
	if m.svc == nil || actorID == "" {
		return nil
	}
	svc, ctx := m.svc, m.ctx
	return func() tea.Msg {
		return actionMsg{kind: actionRemoveMember, label: label,
			sentence: "removed member " + label, err: svc.RemoveMember(ctx, actorID)}
	}
}

// auditActorIDs collects the distinct, non-empty actors a history page names.
func auditActorIDs(entries []core.AuditEntry) []string {
	seen := map[string]bool{}
	var ids []string
	for _, e := range entries {
		if e.ActorID == "" || seen[e.ActorID] {
			continue
		}
		seen[e.ActorID] = true
		ids = append(ids, e.ActorID)
	}
	return ids
}
