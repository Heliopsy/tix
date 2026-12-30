// SPDX-License-Identifier: AGPL-3.0-or-later

package client

import (
	"context"
	"net/http"
	"net/url"
	"strconv"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/wire"
)

// CreateTask creates a task.
func (c *Client) CreateTask(ctx context.Context, in core.CreateTaskInput) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPost, wire.RouteTasks, nil, in)
}

// GetTask returns one task.
func (c *Client) GetTask(ctx context.Context, ref core.TaskRef) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodGet, taskPath(wire.RouteTask, ref), nil, nil)
}

// ListTasks returns one page of tasks.
func (c *Client) ListTasks(ctx context.Context, f core.TaskFilter) (core.TaskPage, error) {
	page, err := call[wire.Page[core.Task]](ctx, c, http.MethodGet, wire.RouteTasks, taskFilterQuery(f), nil)
	if err != nil {
		return core.TaskPage{}, err
	}
	out := core.TaskPage{Tasks: page.Items, NextCursor: page.NextCursor, TotalCapped: page.TotalCapped,
		Number: page.Page, Tally: page.Tally}
	if page.Total != nil {
		out.Total = *page.Total
	}
	return out, nil
}

// UpdateTask changes a task.
func (c *Client) UpdateTask(ctx context.Context, ref core.TaskRef, in core.UpdateTaskInput) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPatch, taskPath(wire.RouteTask, ref), nil, in)
}

// TransitionTask moves a task to a new status.
func (c *Client) TransitionTask(ctx context.Context, ref core.TaskRef, in core.TransitionInput) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPost, taskPath(wire.RouteTaskTransition, ref), nil, in)
}

// TransitionRoute walks a task through a route of states.
func (c *Client) TransitionRoute(ctx context.Context, ref core.TaskRef, in core.RouteInput) (*core.RouteResult, error) {
	return call[core.RouteResult](ctx, c, http.MethodPost, taskPath(wire.RouteTaskRoute, ref), nil, in)
}

// DeleteTask removes a task, soft by default.
func (c *Client) DeleteTask(ctx context.Context, ref core.TaskRef, in core.DeleteTaskInput) error {
	q := url.Values{}
	setBool(q, "hard", in.Hard)
	setBool(q, "cascade", in.Cascade)
	return callVoid(ctx, c, http.MethodDelete, taskPath(wire.RouteTask, ref), q, nil)
}

// PurgeTask permanently deletes a task in the trash.
func (c *Client) PurgeTask(ctx context.Context, ref core.TaskRef) error {
	return callVoid(ctx, c, http.MethodDelete, taskPath(wire.RouteTaskTrash, ref), nil, nil)
}

// RestoreTask undoes a soft delete.
func (c *Client) RestoreTask(ctx context.Context, ref core.TaskRef) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPost, taskPath(wire.RouteTaskRestore, ref), nil, nil)
}

// TrashStatus asks whether the tenant keeps deleted tasks.
func (c *Client) TrashStatus(ctx context.Context) (*core.TrashStatus, error) {
	return call[core.TrashStatus](ctx, c, http.MethodGet, wire.RouteTrash, nil, nil)
}

// MoveTask moves a task to another project.
func (c *Client) MoveTask(ctx context.Context, ref core.TaskRef, in core.MoveTaskInput) (*core.TaskMove, error) {
	return call[core.TaskMove](ctx, c, http.MethodPost, taskPath(wire.RouteTaskMove, ref), nil, in)
}

// CopyTask creates a copy of a task.
func (c *Client) CopyTask(ctx context.Context, ref core.TaskRef, in core.CopyTaskInput) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPost, taskPath(wire.RouteTaskCopy, ref), nil, in)
}

// BulkTasks applies one action to many tasks in one request.
func (c *Client) BulkTasks(ctx context.Context, in core.BulkTaskInput) (*core.BulkResult, error) {
	return call[core.BulkResult](ctx, c, http.MethodPost, wire.RouteTaskBulk, nil, in)
}

// TaskTree returns a task and its descendants.
func (c *Client) TaskTree(ctx context.Context, ref core.TaskRef, depth int) ([]core.Task, error) {
	q := url.Values{}
	if depth != 0 {
		q.Set("depth", strconv.Itoa(depth))
	}
	return listAll[core.Task](ctx, c, taskPath(wire.RouteTaskTree, ref), q)
}

// AddDependency records that ref waits for dependsOn.
func (c *Client) AddDependency(ctx context.Context, ref, dependsOn core.TaskRef) error {
	body := struct {
		DependsOn string `json:"depends_on"`
	}{DependsOn: dependsOn.String()}
	return callVoid(ctx, c, http.MethodPost, taskPath(wire.RouteTaskDeps, ref), nil, body)
}

// RemoveDependency drops a dependency edge.
func (c *Client) RemoveDependency(ctx context.Context, ref, dependsOn core.TaskRef) error {
	path := routePath(wire.RouteTaskDep, "ref", ref.String(), "dep", dependsOn.String())
	return callVoid(ctx, c, http.MethodDelete, path, nil, nil)
}

// ListDependencies returns a task's dependency edges.
func (c *Client) ListDependencies(ctx context.Context, ref core.TaskRef) ([]core.Dependency, error) {
	return listAll[core.Dependency](ctx, c, taskPath(wire.RouteTaskDeps, ref), nil)
}

// DependencyGraph returns the dependency graph around a task.
func (c *Client) DependencyGraph(ctx context.Context, ref core.TaskRef) (*core.DependencyGraph, error) {
	return call[core.DependencyGraph](ctx, c, http.MethodGet, taskPath(wire.RouteTaskDepGraph, ref), nil, nil)
}

// AddTag attaches a tag to a task.
func (c *Client) AddTag(ctx context.Context, ref core.TaskRef, tag string) error {
	body := struct {
		Name string `json:"name"`
	}{Name: tag}
	return callVoid(ctx, c, http.MethodPost, taskPath(wire.RouteTaskLabels, ref), nil, body)
}

// RemoveTag detaches a tag from a task.
func (c *Client) RemoveTag(ctx context.Context, ref core.TaskRef, tag string) error {
	path := routePath(wire.RouteTaskLabel, "ref", ref.String(), "name", tag)
	return callVoid(ctx, c, http.MethodDelete, path, nil, nil)
}

// StarTask sets the caller's own star on a task.
func (c *Client) StarTask(ctx context.Context, ref core.TaskRef) error {
	return callVoid(ctx, c, http.MethodPut, taskPath(wire.RouteTaskStar, ref), nil, nil)
}

// UnstarTask clears the caller's own star on a task.
func (c *Client) UnstarTask(ctx context.Context, ref core.TaskRef) error {
	return callVoid(ctx, c, http.MethodDelete, taskPath(wire.RouteTaskStar, ref), nil, nil)
}

// CheckTaskItem ticks or clears one checklist item of a task's description.
func (c *Client) CheckTaskItem(ctx context.Context, ref core.TaskRef, in core.CheckItemInput) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPost, taskPath(wire.RouteTaskChecklist, ref), nil, in)
}

// SnoozeTask hides a task from default listings until in.Until.
func (c *Client) SnoozeTask(ctx context.Context, ref core.TaskRef, in core.SnoozeInput) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPut, taskPath(wire.RouteTaskSnooze, ref), nil, in)
}

// SetTaskLevel changes a task's access level.
func (c *Client) SetTaskLevel(ctx context.Context, ref core.TaskRef, in core.TaskLevelInput) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodPut, taskPath(wire.RouteTaskLevel, ref), nil, in)
}

// UnsnoozeTask brings a snoozed task back now.
func (c *Client) UnsnoozeTask(ctx context.Context, ref core.TaskRef) (*core.Task, error) {
	return call[core.Task](ctx, c, http.MethodDelete, taskPath(wire.RouteTaskSnooze, ref), nil, nil)
}

// WakeSnoozed runs one wake pass and reports how many tasks woke.
func (c *Client) WakeSnoozed(ctx context.Context, limit int) (int, error) {
	body := struct {
		Limit int `json:"limit,omitempty"`
	}{Limit: limit}
	out, err := call[struct {
		Woken int `json:"woken"`
	}](ctx, c, http.MethodPost, wire.RouteSnoozeWake, nil, body)
	if err != nil {
		return 0, err
	}
	return out.Woken, nil
}

// ListTags returns the tenant's tags.
func (c *Client) ListTags(ctx context.Context) ([]core.Tag, error) {
	return listAll[core.Tag](ctx, c, wire.RouteLabels, nil)
}

// AddComment posts a comment on a task.
func (c *Client) AddComment(ctx context.Context, ref core.TaskRef, body string) (*core.Comment, error) {
	payload := struct {
		Body string `json:"body"`
	}{Body: body}
	return call[core.Comment](ctx, c, http.MethodPost, taskPath(wire.RouteTaskComments, ref), nil, payload)
}

// ListComments returns a task's comments.
func (c *Client) ListComments(ctx context.Context, ref core.TaskRef) ([]core.Comment, error) {
	return listAll[core.Comment](ctx, c, taskPath(wire.RouteTaskComments, ref), nil)
}

// EditComment rewrites a comment body.
func (c *Client) EditComment(ctx context.Context, id, body string) (*core.Comment, error) {
	payload := struct {
		Body string `json:"body"`
	}{Body: body}
	return call[core.Comment](ctx, c, http.MethodPatch, routePath(wire.RouteComment, "id", id), nil, payload)
}

// DeleteComment removes a comment.
func (c *Client) DeleteComment(ctx context.Context, id string) error {
	return callVoid(ctx, c, http.MethodDelete, routePath(wire.RouteComment, "id", id), nil, nil)
}

// AddReaction adds the caller's emoji reaction to a comment.
func (c *Client) AddReaction(ctx context.Context, id, emoji string) (*core.Comment, error) {
	return call[core.Comment](ctx, c, http.MethodPut, routePath(wire.RouteCommentReaction, "id", id, "emoji", emoji), nil, nil)
}

// RemoveReaction removes the caller's emoji reaction from a comment.
func (c *Client) RemoveReaction(ctx context.Context, id, emoji string) (*core.Comment, error) {
	return call[core.Comment](ctx, c, http.MethodDelete, routePath(wire.RouteCommentReaction, "id", id, "emoji", emoji), nil, nil)
}

// PutArtifact records structured output on a task.
func (c *Client) PutArtifact(ctx context.Context, ref core.TaskRef, in core.ArtifactInput) (*core.Artifact, error) {
	return call[core.Artifact](ctx, c, http.MethodPut, taskPath(wire.RouteTaskArtifacts, ref), nil, in)
}

// ListArtifacts returns a task's artifacts.
func (c *Client) ListArtifacts(ctx context.Context, ref core.TaskRef) ([]core.Artifact, error) {
	return listAll[core.Artifact](ctx, c, taskPath(wire.RouteTaskArtifacts, ref), nil)
}

// ArtifactLimits reads the bounds a new artifact blob is held to.
func (c *Client) ArtifactLimits(ctx context.Context) (*core.ArtifactLimits, error) {
	return call[core.ArtifactLimits](ctx, c, http.MethodGet, wire.RouteArtifactLimits, nil, nil)
}

func taskPath(pattern string, ref core.TaskRef) string {
	return routePath(pattern, "ref", ref.String())
}

func taskFilterQuery(f core.TaskFilter) url.Values {
	q := pageQuery(f.Page)
	if f.PageNumber > 0 {
		q.Set("page", strconv.Itoa(f.PageNumber))
	}
	setStrings(q, "project_id", f.ProjectIDs)
	setStrings(q, "project", f.ProjectKeys)
	setStrings(q, "status", f.Statuses)
	setStrings(q, "tag", f.Tags)
	setStrings(q, "assignee", f.AssigneeIDs)
	setStrings(q, "creator", f.CreatorIDs)
	setStrings(q, "claimed_by", f.ClaimedBy)
	setStrings(q, "not_project", f.Exclude.ProjectKeys)
	setStrings(q, "not_status", f.Exclude.Statuses)
	setStrings(q, "not_tag", f.Exclude.Tags)
	setStrings(q, "not_assignee", f.Exclude.AssigneeIDs)
	setStrings(q, "not_creator", f.Exclude.CreatorIDs)
	setStrings(q, "not_claimed_by", f.Exclude.ClaimedBy)
	for _, p := range f.Priorities {
		q.Add("priority", strconv.Itoa(int(p)))
	}
	for _, p := range f.Exclude.Priorities {
		q.Add("not_priority", strconv.Itoa(int(p)))
	}
	for _, l := range f.Levels {
		q.Add("level", string(l))
	}
	for _, l := range f.Exclude.Levels {
		q.Add("not_level", string(l))
	}
	for _, t := range f.Text {
		q.Add("text", t.String())
	}
	setTime(q, "due_before", f.DueBefore)
	setTime(q, "due_after", f.DueAfter)
	if f.ParentID != "" {
		q.Set("parent_id", f.ParentID)
	}
	setBool(q, "root_only", f.ParentIsNull)
	setTriState(q, "claimed", f.Claimed)
	setTriState(q, "starred", f.Starred)
	setTriState(q, "blocked", f.Blocked)
	setTriState(q, "recurring", f.Recurring)
	setTriState(q, "checklist", f.Checklist)
	setTriState(q, "checklist_open", f.ChecklistOpen)
	if f.Query != "" {
		q.Set("q", f.Query)
	}
	setJSON(q, "custom_fields", f.CustomFields)
	setBool(q, "include_deleted", f.IncludeDeleted)
	setTriState(q, "trashed", f.Trashed)
	setBool(q, "tally", f.Tally)
	switch {
	case f.Snoozed != core.Either:
		setTriState(q, "snoozed", f.Snoozed)
	case f.IncludeSnoozed:
		q.Set("snoozed", "any")
	}
	return q
}
