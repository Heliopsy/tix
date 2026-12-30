// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"context"
	"encoding/json"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/output"
	"github.com/heliopsy/tix/internal/quickadd"
	"github.com/heliopsy/tix/internal/wire"
)

// CommentRequest carries a comment body.
type CommentRequest struct {
	// Body is the comment text, Markdown.
	Body string `json:"body"`
}

// TagRequest carries a tag name.
type TagRequest struct {
	// Name is the tag to attach; it is created on first use.
	Name string `json:"name"`
}

// CreateTaskRequest is the body of a create. Parse reads Title as a quick-add
// line, relative dates counted in UTC since the API knows no reader's zone.
type CreateTaskRequest struct {
	core.CreateTaskInput
	// Parse reads Title as a quick-add line such as "Fix login !high #auth
	// @raj due:fri", with relative dates counted in UTC.
	Parse bool `json:"parse,omitempty"`
}

// DependencyRequest names the task a task waits for.
type DependencyRequest struct {
	// DependsOn is the reference of the task to wait for, such as "OPS-12".
	DependsOn string `json:"depends_on"`
}

// registerTaskRoutes binds tasks and everything attached to them.
func (rt *Router) registerTaskRoutes() {
	rt.mux.HandleFunc("GET "+wire.RouteTasks, rt.handleListTasks)
	rt.mux.HandleFunc("POST "+wire.RouteTasks, rt.handleCreateTask)
	rt.mux.HandleFunc("GET "+wire.RouteTask, rt.handleGetTask)
	rt.mux.HandleFunc("PATCH "+wire.RouteTask, rt.handleUpdateTask)
	rt.mux.HandleFunc("DELETE "+wire.RouteTask, rt.handleDeleteTask)
	rt.mux.HandleFunc("POST "+wire.RouteTaskTransition, rt.handleTransitionTask)
	rt.mux.HandleFunc("POST "+wire.RouteTaskRoute, rt.handleTransitionRoute)
	rt.mux.HandleFunc("POST "+wire.RouteTaskRestore, rt.handleRestoreTask)
	rt.mux.HandleFunc("DELETE "+wire.RouteTaskTrash, rt.handlePurgeTask)
	rt.mux.HandleFunc("GET "+wire.RouteTaskTree, rt.handleTaskTree)
	rt.mux.HandleFunc("POST "+wire.RouteTaskCopy, rt.handleCopyTask)
	rt.mux.HandleFunc("POST "+wire.RouteTaskMove, rt.handleMoveTask)
	rt.mux.HandleFunc("POST "+wire.RouteTaskBulk, rt.handleBulkTasks)
	rt.mux.HandleFunc("GET "+wire.RouteTrash, rt.handleTrashStatus)

	rt.mux.HandleFunc("GET "+wire.RouteTaskDeps, rt.handleListDependencies)
	rt.mux.HandleFunc("POST "+wire.RouteTaskDeps, rt.handleAddDependency)
	rt.mux.HandleFunc("DELETE "+wire.RouteTaskDep, rt.handleRemoveDependency)
	rt.mux.HandleFunc("GET "+wire.RouteTaskDepGraph, rt.handleDependencyGraph)

	rt.mux.HandleFunc("GET "+wire.RouteTaskLabels, rt.handleTaskLabels)
	rt.mux.HandleFunc("POST "+wire.RouteTaskLabels, rt.handleAddLabel)
	rt.mux.HandleFunc("DELETE "+wire.RouteTaskLabel, rt.handleRemoveLabel)
	rt.mux.HandleFunc("GET "+wire.RouteLabels, rt.handleListLabels)
	rt.mux.HandleFunc("PUT "+wire.RouteTaskStar, rt.handleStar)
	rt.mux.HandleFunc("DELETE "+wire.RouteTaskStar, rt.handleUnstar)
	rt.mux.HandleFunc("POST "+wire.RouteTaskChecklist, rt.handleCheckItem)
	rt.mux.HandleFunc("PUT "+wire.RouteTaskSnooze, rt.handleSnooze)
	rt.mux.HandleFunc("PUT "+wire.RouteTaskLevel, rt.handleSetTaskLevel)
	rt.mux.HandleFunc("DELETE "+wire.RouteTaskSnooze, rt.handleUnsnooze)
	rt.mux.HandleFunc("POST "+wire.RouteSnoozeWake, rt.handleWakeSnoozed)

	rt.mux.HandleFunc("GET "+wire.RouteTaskComments, rt.handleListComments)
	rt.mux.HandleFunc("POST "+wire.RouteTaskComments, rt.handleAddComment)
	rt.mux.HandleFunc("PATCH "+wire.RouteComment, rt.handleEditComment)
	rt.mux.HandleFunc("DELETE "+wire.RouteComment, rt.handleDeleteComment)
	rt.mux.HandleFunc("PUT "+wire.RouteCommentReaction, rt.handleAddReaction)
	rt.mux.HandleFunc("DELETE "+wire.RouteCommentReaction, rt.handleRemoveReaction)

	rt.mux.HandleFunc("GET "+wire.RouteTaskArtifacts, rt.handleListArtifacts)
	rt.mux.HandleFunc("GET "+wire.RouteArtifactLimits, rt.handleArtifactLimits)
	rt.mux.HandleFunc("PUT "+wire.RouteTaskArtifacts, rt.handlePutArtifact)
	rt.mux.HandleFunc("GET "+wire.RouteTaskAudit, rt.handleTaskAudit)
}

// handleListTasks returns a page of tasks.
func (rt *Router) handleListTasks(w http.ResponseWriter, r *http.Request) {
	f, err := taskFilterFrom(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	page, err := rt.cfg.Service.ListTasks(r.Context(), f)
	if err != nil {
		WriteError(w, err)
		return
	}
	if wantsCSV(r) {
		rt.writeTaskCSV(w, r, page)
		return
	}
	total := page.Total
	writePage(w, r, wire.Page[core.Task]{Items: page.Tasks, NextCursor: page.NextCursor,
		Total: &total, TotalCapped: page.TotalCapped, Page: page.Number, Tally: page.Tally})
}

// wantsCSV reports whether the client asked for the listing as CSV, by the
// format parameter or by its Accept header.
func wantsCSV(r *http.Request) bool {
	if strings.EqualFold(r.URL.Query().Get("format"), "csv") {
		return true
	}
	return strings.Contains(strings.ToLower(r.Header.Get(wire.HeaderAccept)), wire.ContentCSV)
}

// writeTaskCSV answers one page of tasks as CSV. The page has no envelope, so
// the next cursor travels in a header.
func (rt *Router) writeTaskCSV(w http.ResponseWriter, r *http.Request, page core.TaskPage) {
	names := map[string]string{}
	for _, t := range page.Tasks {
		id := t.AssigneeActorID
		if id == "" {
			continue
		}
		if _, done := names[id]; done {
			continue
		}
		names[id] = ""
		if actor, err := rt.cfg.Service.GetActor(r.Context(), id); err == nil {
			names[id] = actor.Handle
		}
	}
	w.Header().Set(wire.HeaderContentType, wire.ContentCSV+"; charset=utf-8")
	if page.NextCursor != "" {
		w.Header().Set(wire.HeaderNextCursor, page.NextCursor)
	}
	w.WriteHeader(http.StatusOK)
	out := output.NewTaskCSV(w, output.TaskCSVColumns, names)
	for _, t := range page.Tasks {
		if err := out.Write(t); err != nil {
			return
		}
	}
	_ = out.Close()
}

// handleBulkTasks applies one action to many tasks. A batch where some tasks
// were refused is still a 200: the outcomes say which.
func (rt *Router) handleBulkTasks(w http.ResponseWriter, r *http.Request) {
	var in core.BulkTaskInput
	if !readJSON(w, r, &in) {
		return
	}
	result, err := rt.cfg.Service.BulkTasks(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, result)
}

// taskFilterFrom builds a task filter from the query string.
func taskFilterFrom(r *http.Request) (core.TaskFilter, error) {
	page, err := pageFrom(r)
	if err != nil {
		return core.TaskFilter{}, err
	}
	q := r.URL.Query()
	f := core.TaskFilter{
		ProjectKeys:    q["project"],
		ProjectIDs:     q["project_id"],
		Statuses:       q["status"],
		Tags:           q["tag"],
		AssigneeIDs:    q["assignee"],
		CreatorIDs:     q["creator"],
		ClaimedBy:      q["claimed_by"],
		ParentID:       q.Get("parent_id"),
		ParentIsNull:   boolParam(r, "root_only"),
		Claimed:        triState(q.Get("claimed")),
		Starred:        triState(q.Get("starred")),
		Blocked:        triState(q.Get("blocked")),
		Recurring:      triState(q.Get("recurring")),
		Checklist:      triState(q.Get("checklist")),
		ChecklistOpen:  triState(q.Get("checklist_open")),
		Query:          q.Get("q"),
		IncludeDeleted: boolParam(r, "include_deleted"),
		Trashed:        triState(q.Get("trashed")),
		Tally:          boolParam(r, "tally"),
		Page:           page,
	}
	if raw := q.Get("page"); raw != "" {
		n, err := strconv.Atoi(raw)
		if err != nil || n < 1 {
			return core.TaskFilter{}, core.Invalid("page %q is not a page number from 1", raw)
		}
		f.PageNumber = n
	}
	if f.Snoozed, f.IncludeSnoozed, err = snoozedParam(q.Get("snoozed")); err != nil {
		return core.TaskFilter{}, err
	}
	if f.Priorities, err = priorities(q["priority"]); err != nil {
		return core.TaskFilter{}, err
	}
	if f.Levels, err = levels(q["level"]); err != nil {
		return core.TaskFilter{}, err
	}
	if f.Exclude, err = excludeFrom(q); err != nil {
		return core.TaskFilter{}, err
	}
	if f.Text, err = textTermsFrom(q[TextTermParam]); err != nil {
		return core.TaskFilter{}, err
	}
	if f.DueBefore, err = timeParam(q.Get("due_before")); err != nil {
		return core.TaskFilter{}, err
	}
	if f.DueAfter, err = timeParam(q.Get("due_after")); err != nil {
		return core.TaskFilter{}, err
	}
	if f.CustomFields, err = customFieldsFrom(q); err != nil {
		return core.TaskFilter{}, err
	}
	return f.Validate()
}

// NegatedPrefix marks the excluding form of a list parameter, so "?not_tag=ops"
// is the wire spelling of the filter expression's "-tag:ops".
const NegatedPrefix = "not_"

// TextTermParam carries one explicit title or body predicate per value, each
// spelled the way the filter expression spells it: "title~api", "-body~legacy".
// One repeated parameter rather than a parameter per field and mode keeps the
// negated weak match expressible without six more names.
const TextTermParam = "text"

// excludeFrom reads the negated list parameters.
func excludeFrom(q url.Values) (core.TaskExclude, error) {
	e := core.TaskExclude{
		ProjectKeys: q[NegatedPrefix+"project"],
		Statuses:    q[NegatedPrefix+"status"],
		Tags:        q[NegatedPrefix+"tag"],
		AssigneeIDs: q[NegatedPrefix+"assignee"],
		CreatorIDs:  q[NegatedPrefix+"creator"],
		ClaimedBy:   q[NegatedPrefix+"claimed_by"],
	}
	var err error
	if e.Priorities, err = priorities(q[NegatedPrefix+"priority"]); err != nil {
		return core.TaskExclude{}, err
	}
	if e.Levels, err = levels(q[NegatedPrefix+"level"]); err != nil {
		return core.TaskExclude{}, err
	}
	return e, nil
}

// levels parses a repeated access level parameter.
func levels(raws []string) ([]core.AccessLevel, error) {
	var out []core.AccessLevel
	for _, raw := range raws {
		l, err := core.ParseAccessLevel(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, nil
}

// priorities parses a repeated priority parameter.
func priorities(raws []string) ([]core.Priority, error) {
	var out []core.Priority
	for _, raw := range raws {
		n, err := strconv.Atoi(raw)
		if err != nil {
			return nil, core.Invalid("priority %q is not a number", raw)
		}
		out = append(out, core.Priority(n))
	}
	return out, nil
}

// textTermsFrom parses the repeated text term parameter.
func textTermsFrom(raws []string) ([]core.TextTerm, error) {
	var out []core.TextTerm
	for _, raw := range raws {
		term, err := core.ParseTextTerm(raw)
		if err != nil {
			return nil, err
		}
		out = append(out, term)
	}
	return out, nil
}

// FieldFilterPrefix starts a parameter field.KEY that keeps tasks whose custom
// field KEY holds the value, as in field.severity=high. A value that parses as
// JSON is matched as that scalar, so 3 is a number and "3" a string.
const FieldFilterPrefix = "field."

// FieldFilterParam carries custom field filters as one typed JSON object, which
// is how a machine client keeps a numeric field numeric.
const FieldFilterParam = "custom_fields"

// customFieldsFrom reads custom field filters from the query string. A key given
// both as an object entry and as a shorthand parameter takes the shorthand.
func customFieldsFrom(q url.Values) (map[string]any, error) {
	out := map[string]any{}
	if raw := strings.TrimSpace(q.Get(FieldFilterParam)); raw != "" {
		var decoded map[string]any
		if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
			return nil, core.Invalid("%s must be a JSON object", FieldFilterParam)
		}
		for key, value := range decoded {
			if err := putFieldFilter(out, key, value); err != nil {
				return nil, err
			}
		}
	}
	for param, values := range q {
		key, ok := strings.CutPrefix(param, FieldFilterPrefix)
		if !ok {
			continue
		}
		if len(values) != 1 {
			return nil, core.Invalid("custom field filter %q takes one value", key)
		}
		if err := putFieldFilter(out, key, fieldFilterValue(values[0])); err != nil {
			return nil, err
		}
	}
	if len(out) == 0 {
		return nil, nil
	}
	return out, nil
}

// putFieldFilter records one filter, refusing a key the store cannot address
// and a value it cannot compare.
func putFieldFilter(out map[string]any, key string, value any) error {
	if !validFieldKey(key) {
		return core.Invalid("custom field key %q must hold only letters, digits, underscores and dashes", key)
	}
	switch value.(type) {
	case string, bool, float64:
		out[key] = value
		return nil
	default:
		return core.Invalid("custom field filter %q takes a string, number or boolean", key)
	}
}

// fieldFilterValue types a shorthand value as the JSON scalar it spells, so that
// a number filters a number and a quoted number filters a string. Anything that
// is not JSON at all stays the string it was typed as.
func fieldFilterValue(raw string) any {
	var decoded any
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		return raw
	}
	return decoded
}

// validFieldKey mirrors what the stores accept in a JSON path.
func validFieldKey(s string) bool {
	if s == "" {
		return false
	}
	for _, c := range s {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9', c == '_', c == '-':
		default:
			return false
		}
	}
	return true
}

// triState reads an optional boolean filter.
func triState(v string) core.TriState {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "true", "1", "yes":
		return core.Yes
	case "false", "0", "no":
		return core.No
	default:
		return core.Either
	}
}

// snoozedParam reads snoozed=true, false or any. Absent leaves the service's
// default, which hides snoozed tasks.
func snoozedParam(v string) (core.TriState, bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "":
		return core.Either, false, nil
	case "any", "all":
		return core.Either, true, nil
	}
	if t := triState(v); t != core.Either {
		return t, false, nil
	}
	return core.Either, false, core.Invalid("snoozed must be true, false or any, not %q", v)
}

// timeParam reads an optional RFC 3339 timestamp.
func timeParam(v string) (*time.Time, error) {
	if strings.TrimSpace(v) == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, v)
	if err != nil {
		return nil, core.Invalid("timestamp %q must be RFC 3339", v)
	}
	return &t, nil
}

// handleCreateTask creates a task.
func (rt *Router) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req CreateTaskRequest
	if !readJSON(w, r, &req) {
		return
	}
	in := req.CreateTaskInput
	if req.Parse {
		parsed, err := quickadd.Parse(in.Title, time.Now().UTC())
		if err == nil {
			in, err = parsed.Apply(in)
		}
		if err != nil {
			WriteError(w, err)
			return
		}
	}
	task, err := rt.cfg.Service.CreateTask(r.Context(), in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, task)
}

// handleGetTask returns one task, addressed by identifier or human ref.
func (rt *Router) handleGetTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	task, err := rt.cfg.Service.GetTask(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handleUpdateTask changes one task.
func (rt *Router) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.UpdateTaskInput
	if !readJSON(w, r, &in) {
		return
	}
	task, err := rt.cfg.Service.UpdateTask(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handleCheckItem ticks or clears one checklist item of a task's description.
func (rt *Router) handleCheckItem(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.CheckItemInput
	if !readJSON(w, r, &in) {
		return
	}
	task, err := rt.cfg.Service.CheckTaskItem(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handleDeleteTask soft deletes a task, or removes it when hard is asked for.
func (rt *Router) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	in := core.DeleteTaskInput{Hard: boolParam(r, "hard"), Cascade: boolParam(r, "cascade")}
	if err := rt.cfg.Service.DeleteTask(r.Context(), ref, in); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleTransitionTask moves a task to a new status.
func (rt *Router) handleTransitionTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.TransitionInput
	if !readJSON(w, r, &in) {
		return
	}
	task, err := rt.cfg.Service.TransitionTask(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handleTransitionRoute walks a task through a route of states, one ordinary
// transition per hop.
//
// A route that stops halfway is 200 with the result saying where it stopped,
// not an error envelope: the hops that landed are real, and reporting only the
// failure would leave the caller with a task in a state nobody chose.
func (rt *Router) handleTransitionRoute(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.RouteInput
	if !readJSON(w, r, &in) {
		return
	}
	result, err := rt.cfg.Service.TransitionRoute(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, result)
}

// handleRestoreTask undeletes a task.
func (rt *Router) handleRestoreTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	task, err := rt.cfg.Service.RestoreTask(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handlePurgeTask permanently deletes a task in the trash.
func (rt *Router) handlePurgeTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := rt.cfg.Service.PurgeTask(r.Context(), ref); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleTrashStatus answers whether the tenant keeps deleted tasks.
func (rt *Router) handleTrashStatus(w http.ResponseWriter, r *http.Request) {
	status, err := rt.cfg.Service.TrashStatus(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, status)
}

// handleCopyTask copies a task and answers with the copy.
func (rt *Router) handleCopyTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.CopyTaskInput
	if !readOptionalJSON(w, r, &in) {
		return
	}
	task, err := rt.cfg.Service.CopyTask(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, task)
}

// handleMoveTask moves a task to another project and answers with what moved.
func (rt *Router) handleMoveTask(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.MoveTaskInput
	if !readJSON(w, r, &in) {
		return
	}
	moved, err := rt.cfg.Service.MoveTask(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, moved)
}

// handleTaskTree returns a task and its descendants.
func (rt *Router) handleTaskTree(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	depth := 0
	if raw := r.URL.Query().Get("depth"); raw != "" {
		depth, err = strconv.Atoi(raw)
		if err != nil {
			WriteError(w, core.Invalid("depth %q is not a number", raw))
			return
		}
	}
	tasks, err := rt.cfg.Service.TaskTree(r.Context(), ref, depth)
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, tasks, "")
}

// handleListDependencies returns the tasks a task waits for.
func (rt *Router) handleListDependencies(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	deps, err := rt.cfg.Service.ListDependencies(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, deps, "")
}

// handleDependencyGraph returns the dependency graph around a task.
func (rt *Router) handleDependencyGraph(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	g, err := rt.cfg.Service.DependencyGraph(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, g)
}

// handleAddDependency makes a task wait for another.
func (rt *Router) handleAddDependency(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in DependencyRequest
	if !readJSON(w, r, &in) {
		return
	}
	dep, err := core.ParseTaskRef(in.DependsOn)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := rt.cfg.Service.AddDependency(r.Context(), ref, dep); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleRemoveDependency drops a dependency edge.
func (rt *Router) handleRemoveDependency(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	dep, err := core.ParseTaskRef(r.PathValue("dep"))
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := rt.cfg.Service.RemoveDependency(r.Context(), ref, dep); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleTaskLabels returns the tags attached to one task.
func (rt *Router) handleTaskLabels(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	task, err := rt.cfg.Service.GetTask(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, task.Tags, "")
}

// handleAddLabel attaches a tag to a task.
func (rt *Router) handleAddLabel(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in TagRequest
	if !readJSON(w, r, &in) {
		return
	}
	if err := rt.cfg.Service.AddTag(r.Context(), ref, in.Name); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleRemoveLabel detaches a tag from a task.
func (rt *Router) handleRemoveLabel(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := rt.cfg.Service.RemoveTag(r.Context(), ref, r.PathValue("name")); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleStar sets the caller's own star on a task.
func (rt *Router) handleStar(w http.ResponseWriter, r *http.Request) {
	rt.starAction(w, r, rt.cfg.Service.StarTask)
}

// handleUnstar clears the caller's own star on a task.
func (rt *Router) handleUnstar(w http.ResponseWriter, r *http.Request) {
	rt.starAction(w, r, rt.cfg.Service.UnstarTask)
}

func (rt *Router) starAction(w http.ResponseWriter, r *http.Request, fn func(context.Context, core.TaskRef) error) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := fn(r.Context(), ref); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleSetTaskLevel changes a task's access level.
func (rt *Router) handleSetTaskLevel(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.TaskLevelInput
	if !readJSON(w, r, &in) {
		return
	}
	task, err := rt.cfg.Service.SetTaskLevel(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handleSnooze hides a task until the time the body names.
func (rt *Router) handleSnooze(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.SnoozeInput
	if !readJSON(w, r, &in) {
		return
	}
	task, err := rt.cfg.Service.SnoozeTask(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handleUnsnooze brings a snoozed task back now.
func (rt *Router) handleUnsnooze(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	task, err := rt.cfg.Service.UnsnoozeTask(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, task)
}

// handleWakeSnoozed runs one wake pass on demand.
func (rt *Router) handleWakeSnoozed(w http.ResponseWriter, r *http.Request) {
	var in SweepRequest
	if !readOptionalJSON(w, r, &in) {
		return
	}
	woken, err := rt.cfg.Service.WakeSnoozed(r.Context(), in.Limit)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, WakeResult{Woken: woken})
}

// handleListLabels returns every tag in the resolved tenant.
func (rt *Router) handleListLabels(w http.ResponseWriter, r *http.Request) {
	tags, err := rt.cfg.Service.ListTags(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, tags, "")
}

// handleListComments returns a task's comments.
func (rt *Router) handleListComments(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	comments, err := rt.cfg.Service.ListComments(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, comments, "")
}

// handleAddComment adds a comment to a task.
func (rt *Router) handleAddComment(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in CommentRequest
	if !readJSON(w, r, &in) {
		return
	}
	comment, err := rt.cfg.Service.AddComment(r.Context(), ref, in.Body)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, comment)
}

// handleEditComment rewrites a comment.
func (rt *Router) handleEditComment(w http.ResponseWriter, r *http.Request) {
	var in CommentRequest
	if !readJSON(w, r, &in) {
		return
	}
	comment, err := rt.cfg.Service.EditComment(r.Context(), r.PathValue("id"), in.Body)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, comment)
}

// handleDeleteComment removes a comment.
func (rt *Router) handleDeleteComment(w http.ResponseWriter, r *http.Request) {
	if err := rt.cfg.Service.DeleteComment(r.Context(), r.PathValue("id")); err != nil {
		WriteError(w, err)
		return
	}
	writeNoContent(w)
}

// handleAddReaction adds the caller's emoji reaction to a comment.
func (rt *Router) handleAddReaction(w http.ResponseWriter, r *http.Request) {
	rt.reactionAction(w, r, rt.cfg.Service.AddReaction)
}

// handleRemoveReaction removes the caller's emoji reaction from a comment.
func (rt *Router) handleRemoveReaction(w http.ResponseWriter, r *http.Request) {
	rt.reactionAction(w, r, rt.cfg.Service.RemoveReaction)
}

func (rt *Router) reactionAction(w http.ResponseWriter, r *http.Request,
	act func(context.Context, string, string) (*core.Comment, error)) {
	comment, err := act(r.Context(), r.PathValue("id"), r.PathValue("emoji"))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, comment)
}

// handleListArtifacts returns a task's artifacts.
func (rt *Router) handleListArtifacts(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	artifacts, err := rt.cfg.Service.ListArtifacts(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, artifacts, "")
}

// handleArtifactLimits reports the bounds a new artifact blob is held to.
func (rt *Router) handleArtifactLimits(w http.ResponseWriter, r *http.Request) {
	limits, err := rt.cfg.Service.ArtifactLimits(r.Context())
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, limits)
}

// handlePutArtifact records structured output on a task.
func (rt *Router) handlePutArtifact(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	var in core.ArtifactInput
	if !readJSON(w, r, &in) {
		return
	}
	artifact, err := rt.cfg.Service.PutArtifact(r.Context(), ref, in)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, artifact)
}

// handleTaskAudit returns the audit trail of one task.
func (rt *Router) handleTaskAudit(w http.ResponseWriter, r *http.Request) {
	ref, err := taskRef(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	task, err := rt.cfg.Service.GetTask(r.Context(), ref)
	if err != nil {
		WriteError(w, err)
		return
	}
	f, err := auditFilterFrom(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	f.SubjectType = "task"
	f.SubjectID = task.ID
	entries, next, err := rt.cfg.Service.ListAudit(r.Context(), f)
	if err != nil {
		WriteError(w, err)
		return
	}
	writeList(w, r, entries, next)
}
