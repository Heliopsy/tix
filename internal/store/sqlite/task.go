// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/id"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

var taskColumns = []string{
	"tasks.id", "tasks.tenant_id", "tasks.project_id", "tasks.seq", "tasks.parent_id",
	"tasks.title", "tasks.body", "tasks.status", "tasks.priority",
	"tasks.assignee_actor_id", "tasks.creator_actor_id",
	"tasks.due_at", "tasks.started_at", "tasks.completed_at",
	"tasks.claimed_by_actor_id", "tasks.claimed_at", "tasks.lease_expires_at", "tasks.claim_count",
	"tasks.lease_expired_at", "tasks.lease_expired_by",
	"tasks.recurrence", "tasks.recurrence_next_id", "tasks.copied_from_id", "tasks.lease",
	"tasks.snoozed_until", "tasks.snoozed_by",
	"tasks.custom_fields", "tasks.version", "tasks.created_at", "tasks.updated_at", "tasks.deleted_at",
	"tasks.access_level", "projects.key",
}

const projectJoin = "JOIN projects ON projects.id = tasks.project_id AND projects.tenant_id = tasks.tenant_id"

var taskSortColumns = map[string]string{
	core.SortUrgency:   "tasks.priority",
	core.SortCreatedAt: "tasks.created_at",
	core.SortUpdatedAt: "tasks.updated_at",
	core.SortPriority:  "tasks.priority",
	core.SortDueAt:     dueColumn,
	core.SortSeq:       "tasks.seq",
	core.SortTitle:     "tasks.title",
}

// dueColumn orders by due date with a task carrying no deadline coalesced to
// the distant future, so it sorts after every dated task rather than before
// or among them, which is what NULL-first or dialect-default NULL ordering
// would do. Ordering on the bare column also dropped undated rows outright,
// because a keyset predicate against NULL is NULL and so never true. It is
// the second key of the urgency ordering and the only key of the due-date
// ordering.
const dueColumn = "COALESCE(tasks.due_at, '" + sqlb.NoDueSentinel + "')"

// resolveTaskPage extends resolvePage with the second key the urgency
// ordering needs; every other task ordering has one sort key.
func resolveTaskPage(p core.Page) (pageSpec, error) {
	spec, err := resolvePage(p, core.SortUrgency, taskSortColumns)
	if err != nil {
		return pageSpec{}, err
	}
	if p.Sort == core.SortUrgency {
		spec.column2 = dueColumn
	}
	return spec, nil
}

// unclaimedPredicate reads a lease whose expiry has passed as unclaimed, so
// correctness never depends on the sweeper having run.
const unclaimedPredicate = "(tasks.claimed_by_actor_id IS NULL OR tasks.lease_expires_at IS NULL OR tasks.lease_expires_at <= ?)"

// awakePredicate reads a snooze whose time has passed as no snooze, so a task
// comes back on time whether or not the wake pass has run.
const awakePredicate = "(tasks.snoozed_until IS NULL OR tasks.snoozed_until <= ?)"

func scanTask(s scanner) (core.Task, error) {
	return scanTaskWith(s)
}

// scanTaskWith scans a task row followed by any extra columns the statement
// selected after the task's own, such as the reader's star.
func scanTaskWith(s scanner, extra ...any) (core.Task, error) {
	var (
		t            core.Task
		parent       sql.NullString
		assignee     sql.NullString
		due          sql.NullString
		started      sql.NullString
		completed    sql.NullString
		claimedBy    sql.NullString
		claimedAt    sql.NullString
		leaseExpires sql.NullString
		expiredAt    sql.NullString
		expiredBy    sql.NullString
		nextID       sql.NullString
		copiedFrom   sql.NullString
		leaseText    string
		snoozed      sql.NullString
		snoozedBy    sql.NullString
		custom       string
		created      sql.NullString
		updated      sql.NullString
		deleted      sql.NullString
		projectKey   string
		level        int
	)
	dests := []any{&t.ID, &t.TenantID, &t.ProjectID, &t.Seq, &parent,
		&t.Title, &t.Body, &t.Status, &t.Priority,
		&assignee, &t.CreatorActorID,
		&due, &started, &completed,
		&claimedBy, &claimedAt, &leaseExpires, &t.ClaimCount,
		&expiredAt, &expiredBy,
		&t.Recurrence, &nextID, &copiedFrom, &leaseText,
		&snoozed, &snoozedBy,
		&custom, &t.Version, &created, &updated, &deleted, &level, &projectKey}
	if err := s.Scan(append(dests, extra...)...); err != nil {
		return core.Task{}, mapErr(err, "scanning task")
	}

	t.ParentID = sqlb.Text(parent)
	t.AssigneeActorID = sqlb.Text(assignee)
	t.ClaimedByActorID = sqlb.Text(claimedBy)
	t.LeaseExpiredByActorID = sqlb.Text(expiredBy)
	t.RecurrenceNextID = sqlb.Text(nextID)
	t.CopiedFromID = sqlb.Text(copiedFrom)
	t.SnoozedByActorID = sqlb.Text(snoozedBy)
	t.Ref = projectKey + "-" + strconv.FormatInt(t.Seq, 10)
	t.Level = core.LevelAt(level)

	if err := sqlb.ParseJSON(custom, &t.CustomFields); err != nil {
		return core.Task{}, core.Internal("decoding custom fields of task %q", t.ID).Wrap(err)
	}

	var err error
	if t.Lease, err = sqlb.ScanDuration(leaseText, "task lease"); err != nil {
		return core.Task{}, err
	}
	if t.DueAt, err = sqlb.ScanNullTime(due); err != nil {
		return core.Task{}, err
	}
	if t.StartedAt, err = sqlb.ScanNullTime(started); err != nil {
		return core.Task{}, err
	}
	if t.CompletedAt, err = sqlb.ScanNullTime(completed); err != nil {
		return core.Task{}, err
	}
	if t.ClaimedAt, err = sqlb.ScanNullTime(claimedAt); err != nil {
		return core.Task{}, err
	}
	if t.LeaseExpiresAt, err = sqlb.ScanNullTime(leaseExpires); err != nil {
		return core.Task{}, err
	}
	if t.LeaseExpiredAt, err = sqlb.ScanNullTime(expiredAt); err != nil {
		return core.Task{}, err
	}
	if t.CreatedAt, err = sqlb.ScanTime(created); err != nil {
		return core.Task{}, err
	}
	if t.UpdatedAt, err = sqlb.ScanTime(updated); err != nil {
		return core.Task{}, err
	}
	if t.DeletedAt, err = sqlb.ScanNullTime(deleted); err != nil {
		return core.Task{}, err
	}
	if t.SnoozedUntil, err = sqlb.ScanNullTime(snoozed); err != nil {
		return core.Task{}, err
	}
	return t, nil
}

// CreateTask inserts a task, reserving its per-project number when unset.
func (t *tx) CreateTask(ctx context.Context, task *core.Task) error {
	if task.ID == "" {
		task.ID = id.New()
	}
	task.TenantID = t.scope.TenantID
	explicit := task.Seq != 0
	if task.Seq == 0 {
		seq, err := t.NextSeq(ctx, task.ProjectID)
		if err != nil {
			return err
		}
		task.Seq = seq
	}
	if task.Priority == 0 {
		task.Priority = core.PriorityNormal
	}
	if task.Version == 0 {
		task.Version = 1
	}
	now := t.store.clock.Now()
	if task.CreatedAt.IsZero() {
		task.CreatedAt = now
	}
	task.UpdatedAt = now

	custom, err := sqlb.JSONText(task.CustomFields, "{}")
	if err != nil {
		return core.Internal("encoding custom fields of task %q", task.ID).Wrap(err)
	}

	ins := t.insert("tasks").
		Set("id", task.ID).
		Set("project_id", task.ProjectID).
		Set("seq", task.Seq).
		Set("parent_id", sqlb.NullText(task.ParentID)).
		Set("title", task.Title).
		Set("body", task.Body).
		Set("status", task.Status).
		Set("priority", int(task.Priority)).
		Set("assignee_actor_id", sqlb.NullText(task.AssigneeActorID)).
		Set("creator_actor_id", task.CreatorActorID).
		Set("due_at", sqlb.NullTimeText(task.DueAt)).
		Set("started_at", sqlb.NullTimeText(task.StartedAt)).
		Set("completed_at", sqlb.NullTimeText(task.CompletedAt)).
		Set("claimed_by_actor_id", sqlb.NullText(task.ClaimedByActorID)).
		Set("claimed_at", sqlb.NullTimeText(task.ClaimedAt)).
		Set("lease_expires_at", sqlb.NullTimeText(task.LeaseExpiresAt)).
		Set("claim_count", task.ClaimCount).
		Set("custom_fields", custom).
		Set("recurrence", task.Recurrence).
		Set("recurrence_next_id", sqlb.NullText(task.RecurrenceNextID)).
		Set("lease", sqlb.DurationText(task.Lease)).
		Set("copied_from_id", sqlb.NullText(task.CopiedFromID)).
		Set("snoozed_until", sqlb.NullTimeText(task.SnoozedUntil)).
		Set("snoozed_by", sqlb.NullText(task.SnoozedByActorID)).
		Set("version", task.Version).
		Set("created_at", sqlb.TimeText(task.CreatedAt)).
		Set("updated_at", sqlb.TimeText(task.UpdatedAt)).
		Set("access_level", task.Level.Rank()).
		Set("deleted_at", sqlb.NullTimeText(task.DeletedAt))
	if _, err := t.execInsert(ctx, ins, "creating task %q", task.Title); err != nil {
		return err
	}
	if explicit {
		if err := t.raiseSeqCounter(ctx, task.ProjectID, task.Seq); err != nil {
			return err
		}
	}
	if task.Ref == "" {
		loaded, err := t.GetTask(ctx, core.TaskRef{ID: task.ID})
		if err != nil {
			return err
		}
		task.Ref = loaded.Ref
	}
	return nil
}

// nextSeqExpr advances a project's counter past both its own value and the
// highest number its tasks hold.
const nextSeqExpr = "MAX(seq_counter, COALESCE(" + highestSeq + ", 0)) + 1"

// raiseSeqCounter moves a project's counter up to seq when a task was written
// under a number of its own, as an import writes every task, so the next
// number reserved is above it.
func (t *tx) raiseSeqCounter(ctx context.Context, projectID string, seq int64) error {
	b := t.builder("projects").
		Where("projects.id = ?", projectID).
		Where("projects.seq_counter < ?", seq).
		Set("seq_counter", seq)
	_, err := t.execUpdate(ctx, b, "raising the task number counter of project %q", projectID)
	return err
}

// NextSeq reserves the next per-project task number by advancing the project's
// counter, which never moves backwards however many tasks are hard deleted. It
// also steps past the highest number any task of the project holds, trashed
// ones included, so a counter left behind by an older import cannot reissue one.
func (t *tx) NextSeq(ctx context.Context, projectID string) (int64, error) {
	b := t.builder("projects").
		Where("projects.id = ?", projectID).
		SetExpr("seq_counter", nextSeqExpr)
	q, args, err := b.UpdateQuery()
	if err != nil {
		return 0, err
	}
	var seq int64
	if err := t.ex.QueryRowContext(ctx, q+" RETURNING seq_counter", args...).Scan(&seq); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, core.NotFound("project %q", projectID)
		}
		return 0, mapErr(err, "reserving next task number for project %q", projectID)
	}
	return seq, nil
}

// GetTask returns one task addressed by identifier or by project reference.
func (t *tx) GetTask(ctx context.Context, ref core.TaskRef) (*core.Task, error) {
	if !ref.Valid() {
		return nil, core.Invalid("task reference addresses nothing")
	}
	b := t.builder("tasks").Select(taskColumns...).Join(projectJoin).Limit(1)
	if ref.IsID() {
		b.Where("tasks.id = ?", ref.ID)
	} else {
		b.Where("projects.key = ?", ref.ProjectKey).Where("tasks.seq = ?", ref.Seq)
	}
	q, args := b.SelectQuery()
	task, err := scanTask(t.ex.QueryRowContext(ctx, q, args...))
	if err != nil && !ref.IsID() && core.IsKind(err, core.KindNotFound) {
		task, err = t.taskByAlias(ctx, ref)
	}
	if err != nil {
		if core.IsKind(err, core.KindNotFound) {
			return nil, core.NotFound("task %q", ref.String())
		}
		return nil, err
	}
	out := []core.Task{task}
	if err := t.fillTaskRelations(ctx, out); err != nil {
		return nil, err
	}
	return &out[0], nil
}

// ListTasks returns tasks matching the filter, keyset paginated.
func (t *tx) ListTasks(ctx context.Context, f core.TaskFilter) ([]core.Task, error) {
	f, err := f.Validate()
	if err != nil {
		return nil, err
	}
	spec, err := resolveTaskPage(f.Page)
	if err != nil {
		return nil, err
	}

	b := t.builder("tasks").Select(sqlb.TaskColumns(taskColumns, f.OmitBody)...).Join(projectJoin)
	spec.ranked = sqlb.ApplyStars(b, f)
	if err := t.applyTaskFilter(b, f); err != nil {
		return nil, err
	}
	rows, err := t.query(ctx, spec.apply(b, "tasks.id"), "listing tasks")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []core.Task{}
	for rows.Next() {
		var extra []any
		var starred bool
		if spec.ranked {
			extra = append(extra, &starred)
		}
		v, err := scanTaskWith(rows, extra...)
		if err != nil {
			return nil, err
		}
		v.Starred = starred
		out = append(out, v)
	}
	if err := mapRowsErr(rows, "listing tasks"); err != nil {
		return nil, err
	}
	if err := t.fillTaskRelations(ctx, out); err != nil {
		return nil, err
	}
	return out, nil
}

// CountTasks counts the tasks a filter selects, up to limit; see store.TaskTx.
func (t *tx) CountTasks(ctx context.Context, f core.TaskFilter, limit int) (int, error) {
	f.Page, f.PageNumber = core.Page{}, 0
	f, err := f.Validate()
	if err != nil {
		return 0, err
	}
	b := t.builder("tasks").Join(projectJoin)
	if err := t.applyTaskFilter(b, f); err != nil {
		return 0, err
	}
	return t.countUpTo(ctx, b, limit, "counting tasks")
}

// TallyTasks counts the tasks a filter selects per project and status; see
// store.TaskTx.
func (t *tx) TallyTasks(ctx context.Context, f core.TaskFilter) ([]core.StateCount, error) {
	f.Page, f.PageNumber = core.Page{}, 0
	f, err := f.Validate()
	if err != nil {
		return nil, err
	}
	b := t.builder("tasks").Join(projectJoin)
	if err := t.applyTaskFilter(b, f); err != nil {
		return nil, err
	}
	q, args := b.GroupCountQuery("tasks.project_id", "tasks.status")
	rows, err := t.ex.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, mapErr(err, "tallying tasks")
	}
	defer func() { _ = rows.Close() }()
	var out []core.StateCount
	for rows.Next() {
		var c core.StateCount
		if err := rows.Scan(&c.ProjectID, &c.Status, &c.Count); err != nil {
			return nil, mapErr(err, "tallying tasks")
		}
		out = append(out, c)
	}
	return out, mapRowsErr(rows, "tallying tasks")
}

// SeekTask returns the n-th task of a filter's walk, without its body; see
// store.TaskTx. It is how a page number becomes a cursor without OFFSET: the
// walk is the listing's own keyset ordering, star rank included, read n rows
// deep, and n rows of descriptions would be read only to be dropped.
func (t *tx) SeekTask(ctx context.Context, f core.TaskFilter, n int) (*core.Task, error) {
	if n < 1 {
		return nil, nil
	}
	f.PageNumber = 0
	f, err := f.Validate()
	if err != nil {
		return nil, err
	}
	spec, err := resolveTaskPage(f.Page)
	if err != nil {
		return nil, err
	}
	spec.limit = n
	b := t.builder("tasks").Select(sqlb.TaskColumns(taskColumns, true)...).Join(projectJoin)
	spec.ranked = sqlb.ApplyStars(b, f)
	if err := t.applyTaskFilter(b, f); err != nil {
		return nil, err
	}
	rows, err := t.query(ctx, spec.apply(b, "tasks.id"), "seeking tasks")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	var last core.Task
	seen := 0
	for rows.Next() {
		var extra []any
		var starred bool
		if spec.ranked {
			extra = append(extra, &starred)
		}
		v, err := scanTaskWith(rows, extra...)
		if err != nil {
			return nil, err
		}
		v.Starred = starred
		last, seen = v, seen+1
	}
	if err := mapRowsErr(rows, "seeking tasks"); err != nil {
		return nil, err
	}
	if seen < n {
		return nil, nil
	}
	return &last, nil
}

func (t *tx) applyTaskFilter(b *sqlb.Builder, f core.TaskFilter) error {
	switch {
	case !f.ListsDeleted():
		b.Where("tasks.deleted_at IS NULL")
	case !f.ListsLive():
		b.Where("tasks.deleted_at IS NOT NULL")
	}
	if len(f.ProjectIDs) > 0 {
		b.WhereIn("tasks.project_id", f.ProjectIDs)
	}
	b.WhereNotIn("tasks.project_id", f.HiddenProjectIDs)
	b.WhereWithinCeilings("tasks.access_level", "tasks.project_id", f.Ceilings)
	b.WhereInSight("tasks.id", f.Sight, sightTime, false)
	if len(f.ProjectKeys) > 0 {
		b.WhereIn("projects.key", f.ProjectKeys)
	}
	if len(f.Statuses) > 0 {
		b.WhereIn("tasks.status", f.Statuses)
	}
	if len(f.AssigneeIDs) > 0 {
		b.WhereIn("tasks.assignee_actor_id", f.AssigneeIDs)
	}
	if len(f.CreatorIDs) > 0 {
		b.WhereIn("tasks.creator_actor_id", f.CreatorIDs)
	}
	if len(f.ClaimedBy) > 0 {
		b.WhereIn("tasks.claimed_by_actor_id", f.ClaimedBy)
	}
	if len(f.Priorities) > 0 {
		values := make([]string, len(f.Priorities))
		for i, p := range f.Priorities {
			values[i] = strconv.Itoa(int(p))
		}
		b.WhereIn("tasks.priority", values)
	}
	if len(f.Levels) > 0 {
		b.WhereIn("CAST(tasks.access_level AS TEXT)", sqlb.LevelRanks(f.Levels))
	}
	if len(f.Tags) > 0 {
		cond, args := taggedWithAny(f.Tags)
		b.Where("EXISTS "+cond, args...)
	}
	if f.DueBefore != nil {
		b.Where("tasks.due_at IS NOT NULL AND tasks.due_at <= ?", sqlb.TimeText(*f.DueBefore))
	}
	if f.DueAfter != nil {
		b.Where("tasks.due_at IS NOT NULL AND tasks.due_at >= ?", sqlb.TimeText(*f.DueAfter))
	}
	if f.ParentID != "" {
		b.Where("tasks.parent_id = ?", f.ParentID)
	}
	if f.ParentIsNull {
		rootOnly(b, f.RootWithin, f.HiddenProjectIDs, f.Ceilings, f.Sight)
	}
	switch f.Claimed {
	case core.Yes:
		b.Where("NOT "+unclaimedPredicate, t.now())
	case core.No:
		b.Where(unclaimedPredicate, t.now())
	case core.Either:
	}
	switch f.Snoozed {
	case core.Yes:
		b.Where("NOT "+awakePredicate, t.now())
	case core.No:
		b.Where(awakePredicate, t.now())
	case core.Either:
	}
	switch f.Recurring {
	case core.Yes:
		b.Where("tasks.recurrence <> ''")
	case core.No:
		b.Where("tasks.recurrence = ''")
	case core.Either:
	}
	sqlb.ApplyChecklist(b, "tasks.body", f.Checklist, f.ChecklistOpen)
	switch f.Blocked {
	case core.Yes:
		b.Where("EXISTS " + blockingSubquery)
	case core.No:
		b.Where("NOT EXISTS " + blockingSubquery)
	case core.Either:
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		like := sqlb.ContainsPattern(q)
		b.Where("("+b.FoldedLike("tasks.title")+" OR "+b.FoldedLike("tasks.body")+")", like, like)
	}
	applyTaskExclude(b, f.Exclude)
	if err := sqlb.ApplyTextTerms(b, f.Text, "tasks.title", "tasks.body"); err != nil {
		return err
	}
	for key, value := range f.CustomFields {
		if !validFieldKey(key) {
			return core.Invalid("custom field key %q contains unsupported characters", key)
		}
		b.Where("json_extract(tasks.custom_fields, '$."+key+"') = ?", value)
	}
	return nil
}

// applyTaskExclude removes the tasks the filter's negated terms name. An
// exclusion beats an inclusion of the same value, because the predicates are
// ANDed: "tag:ops -tag:ops" is deliberately empty rather than ambiguous.
func applyTaskExclude(b *sqlb.Builder, e core.TaskExclude) {
	b.WhereNotIn("projects.key", e.ProjectKeys)
	b.WhereNotIn("tasks.status", e.Statuses)
	b.WhereNotIn("tasks.assignee_actor_id", e.AssigneeIDs)
	b.WhereNotIn("tasks.creator_actor_id", e.CreatorIDs)
	b.WhereNotIn("tasks.claimed_by_actor_id", e.ClaimedBy)
	if len(e.Priorities) > 0 {
		values := make([]string, len(e.Priorities))
		for i, p := range e.Priorities {
			values[i] = strconv.Itoa(int(p))
		}
		b.WhereNotIn("tasks.priority", values)
	}
	if len(e.Levels) > 0 {
		b.WhereNotIn("CAST(tasks.access_level AS TEXT)", sqlb.LevelRanks(e.Levels))
	}
	if len(e.Tags) > 0 {
		cond, args := taggedWithAny(e.Tags)
		b.Where("NOT EXISTS "+cond, args...)
	}
}

// taggedWithAny renders the subquery matching a task carrying any of tags.
func taggedWithAny(tags []string) (string, []any) {
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(tags)), ", ")
	args := make([]any, 0, len(tags))
	for _, l := range tags {
		args = append(args, l)
	}
	return "(SELECT 1 FROM task_tags tl JOIN tags l" +
		" ON l.id = tl.tag_id AND l.tenant_id = tl.tenant_id" +
		" WHERE tl.tenant_id = tasks.tenant_id AND tl.task_id = tasks.id AND l.name IN (" + marks + "))", args
}

// blockingSubquery matches an unfinished task with at least one unfinished
// dependency. A finished or deleted task waits on nothing.
const blockingSubquery = `(SELECT 1 FROM task_deps d JOIN tasks dep
   ON dep.id = d.depends_on AND dep.tenant_id = d.tenant_id
 WHERE d.tenant_id = tasks.tenant_id AND d.task_id = tasks.id
   AND tasks.deleted_at IS NULL AND tasks.completed_at IS NULL
   AND dep.deleted_at IS NULL AND dep.completed_at IS NULL)`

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

// fillTaskRelations loads tags, dependencies and the blocked flag for a page
// of tasks in three statements rather than three per row.
func (t *tx) fillTaskRelations(ctx context.Context, tasks []core.Task) error {
	if len(tasks) == 0 {
		return nil
	}
	ids := make([]string, len(tasks))
	index := make(map[string]*core.Task, len(tasks))
	for i := range tasks {
		ids[i] = tasks[i].ID
		index[tasks[i].ID] = &tasks[i]
	}

	tags := t.builder("task_tags").
		Select("task_tags.task_id", "tags.name").
		Join("JOIN tags ON tags.id = task_tags.tag_id AND tags.tenant_id = task_tags.tenant_id").
		OrderBy("tags.name", core.Ascending)
	tags.WhereIn("task_tags.task_id", ids)
	if err := t.eachPair(ctx, tags, "loading task tags", func(taskID, name string) {
		if task := index[taskID]; task != nil {
			task.Tags = append(task.Tags, name)
		}
	}); err != nil {
		return err
	}

	deps := t.builder("task_deps").
		Select("task_deps.task_id", "task_deps.depends_on").
		OrderBy("task_deps.task_id", core.Ascending).
		OrderBy("task_deps.depends_on", core.Ascending)
	deps.WhereIn("task_deps.task_id", ids)
	if err := t.eachPair(ctx, deps, "loading task dependencies", func(taskID, dependsOn string) {
		if task := index[taskID]; task != nil {
			task.DependsOn = append(task.DependsOn, dependsOn)
		}
	}); err != nil {
		return err
	}

	blocked := t.builder("task_deps").
		Select("task_deps.task_id", "dp.key || '-' || CAST(dep.seq AS TEXT)").
		Join("JOIN tasks dep ON dep.id = task_deps.depends_on AND dep.tenant_id = task_deps.tenant_id").
		Join("JOIN projects dp ON dp.id = dep.project_id AND dp.tenant_id = dep.tenant_id").
		Where("dep.deleted_at IS NULL").
		Where("dep.completed_at IS NULL").
		OrderBy("dp.key", core.Ascending).
		OrderBy("dep.seq", core.Ascending)
	blocked.WhereIn("task_deps.task_id", ids)
	return t.eachPair(ctx, blocked, "loading blocked tasks", func(taskID, ref string) {
		if task := index[taskID]; task != nil && task.CompletedAt == nil && !task.Deleted() {
			task.Blocked = true
			task.WaitingOn = append(task.WaitingOn, ref)
		}
	})
}

// TaskHomes reports the project and reference of each of the given tasks.
func (t *tx) TaskHomes(ctx context.Context, taskIDs []string) (map[string]store.TaskHome, error) {
	out := make(map[string]store.TaskHome, len(taskIDs))
	if len(taskIDs) == 0 {
		return out, nil
	}
	b := t.builder("tasks").
		Select("tasks.id", "tasks.project_id", "p.key || '-' || CAST(tasks.seq AS TEXT)", "tasks.access_level").
		Join("JOIN projects p ON p.id = tasks.project_id AND p.tenant_id = tasks.tenant_id")
	b.WhereIn("tasks.id", taskIDs)
	rows, err := t.query(ctx, b, "reading task projects")
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var id string
		var home store.TaskHome
		var level int
		if err := rows.Scan(&id, &home.ProjectID, &home.Ref, &level); err != nil {
			return nil, mapErr(err, "reading task projects")
		}
		home.Level = core.LevelAt(level)
		out[id] = home
	}
	return out, mapRowsErr(rows, "reading task projects")
}

func (t *tx) eachPair(ctx context.Context, b *sqlb.Builder, what string, fn func(a, c string)) error {
	rows, err := t.query(ctx, b, "%s", what)
	if err != nil {
		return err
	}
	defer func() { _ = rows.Close() }()
	for rows.Next() {
		var a, c string
		if err := rows.Scan(&a, &c); err != nil {
			return mapErr(err, "%s", what)
		}
		fn(a, c)
	}
	return mapRowsErr(rows, what)
}

// UpdateTask writes a task's mutable fields and bumps its version.
func (t *tx) UpdateTask(ctx context.Context, task *core.Task) error {
	task.UpdatedAt = t.store.clock.Now()
	custom, err := sqlb.JSONText(task.CustomFields, "{}")
	if err != nil {
		return core.Internal("encoding custom fields of task %q", task.ID).Wrap(err)
	}

	b := t.builder("tasks").
		Where("tasks.id = ?", task.ID).
		Set("parent_id", sqlb.NullText(task.ParentID)).
		Set("title", task.Title).
		Set("body", task.Body).
		Set("status", task.Status).
		Set("priority", int(task.Priority)).
		Set("assignee_actor_id", sqlb.NullText(task.AssigneeActorID)).
		Set("due_at", sqlb.NullTimeText(task.DueAt)).
		Set("started_at", sqlb.NullTimeText(task.StartedAt)).
		Set("completed_at", sqlb.NullTimeText(task.CompletedAt)).
		Set("custom_fields", custom).
		Set("recurrence", task.Recurrence).
		Set("recurrence_next_id", sqlb.NullText(task.RecurrenceNextID)).
		Set("lease", sqlb.DurationText(task.Lease)).
		Set("updated_at", sqlb.TimeText(task.UpdatedAt)).
		SetExpr("version", "version + 1")
	n, err := t.execUpdate(ctx, b, "updating task %q", task.ID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("task %q", task.ID)
	}
	task.Version++
	return nil
}

// DeleteTask soft deletes a task, or removes it outright when hard is set.
func (t *tx) DeleteTask(ctx context.Context, taskID string, hard bool) error {
	if hard {
		b := t.builder("tasks").Where("tasks.id = ?", taskID)
		n, err := t.execDelete(ctx, b, "deleting task %q", taskID)
		if err != nil {
			return err
		}
		if n == 0 {
			return core.NotFound("task %q", taskID)
		}
		return nil
	}
	b := t.builder("tasks").
		Where("tasks.id = ?", taskID).
		Where("tasks.deleted_at IS NULL").
		Set("deleted_at", t.now()).
		Set("updated_at", t.now())
	n, err := t.execUpdate(ctx, b, "soft deleting task %q", taskID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("task %q", taskID)
	}
	return nil
}

// MoveTask puts a task, soft deleted or not, into another project under a new
// number and status, keeping its identifier and everything keyed by it.
func (t *tx) MoveTask(ctx context.Context, taskID, projectID string, seq int64, status string) error {
	b := t.builder("tasks").
		Where("tasks.id = ?", taskID).
		Set("project_id", projectID).
		Set("seq", seq).
		Set("status", status).
		Set("updated_at", t.now()).
		SetExpr("version", "version + 1")
	n, err := t.execUpdate(ctx, b, "moving task %q", taskID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("task %q", taskID)
	}
	return t.raiseSeqCounter(ctx, projectID, seq)
}

// RestoreTask clears a task's soft deletion.
func (t *tx) RestoreTask(ctx context.Context, taskID string) error {
	b := t.builder("tasks").
		Where("tasks.id = ?", taskID).
		Where("tasks.deleted_at IS NOT NULL").
		Set("deleted_at", nil).
		Set("updated_at", t.now())
	n, err := t.execUpdate(ctx, b, "restoring task %q", taskID)
	if err != nil {
		return err
	}
	if n == 0 {
		return core.NotFound("deleted task %q", taskID)
	}
	return nil
}

// Children returns a task's direct children.
func (t *tx) Children(ctx context.Context, parentID string) ([]core.Task, error) {
	b := t.builder("tasks").
		Select(taskColumns...).
		Join(projectJoin).
		Where("tasks.parent_id = ?", parentID).
		Where("tasks.deleted_at IS NULL").
		OrderBy("tasks.seq", core.Ascending)
	rows, err := t.query(ctx, b, "listing children of task %q", parentID)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	out := []core.Task{}
	for rows.Next() {
		v, err := scanTask(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	if err := mapRowsErr(rows, "listing children"); err != nil {
		return nil, err
	}
	return out, t.fillTaskRelations(ctx, out)
}

// rootOnly keeps the tasks with no parent, and, when within names the
// projects whose tasks count as parents, the tasks whose parent lies outside
// them: their reader cannot see that parent, so to them the task is a root.
func rootOnly(b *sqlb.Builder, within, hidden []string, ceilings *core.LevelCeilings, sight *core.Sight) {
	var cond string
	var args []any
	switch {
	case len(within) > 0:
		cond, args = " AND parent.project_id IN ("+marksFor(within)+")", argsFor(within)
	case len(hidden) > 0:
		cond, args = " AND parent.project_id NOT IN ("+marksFor(hidden)+")", argsFor(hidden)
	}
	if lc, la := sqlb.CeilingsPredicate("parent.access_level", "parent.project_id", ceilings); lc != "" {
		cond, args = cond+" AND "+lc, append(args, la...)
	}
	if sc, sa := sqlb.SightPredicate("parent.id", sight, sightTime, false); sc != "" {
		cond, args = cond+" AND "+sc, append(args, sa...)
	}
	if cond == "" {
		b.Where("tasks.parent_id IS NULL")
		return
	}
	b.Where("(tasks.parent_id IS NULL OR NOT EXISTS (SELECT 1 FROM tasks parent"+
		" WHERE parent.tenant_id = tasks.tenant_id AND parent.id = tasks.parent_id"+cond+"))", args...)
}

// marksFor is one placeholder per value, comma separated.
func marksFor(values []string) string {
	return strings.TrimSuffix(strings.Repeat("?, ", len(values)), ", ")
}

// argsFor is the values as query arguments.
func argsFor(values []string) []any {
	out := make([]any, 0, len(values))
	for _, v := range values {
		out = append(out, v)
	}
	return out
}
