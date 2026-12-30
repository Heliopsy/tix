// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/outbox"
	"github.com/heliopsy/tix/internal/retention"
	"github.com/heliopsy/tix/internal/store"
	sqlb "github.com/heliopsy/tix/internal/store/sql"
)

// auditSortColumns are the orderings an audit listing accepts.
var auditSortColumns = map[string]bool{"seq": true, "occurred_at": true}

const defaultAuditSort = "seq"

// ListAudit returns one keyset-paginated page of audit entries plus the cursor
// that resumes the listing. A filter expression, project keys, task
// references, handles and free text are all resolved here and answered by the
// store whole, so a page and its cursor hold exactly what the filter selects.
func (l *Local) ListAudit(ctx context.Context, f core.AuditFilter) ([]core.AuditEntry, string, error) {
	actor, err := l.authorize(ctx, authz.ActionAuditRead, authz.Resource{})
	if err != nil {
		return nil, "", err
	}
	page, err := normalizeAuditPage(f.Page)
	if err != nil {
		return nil, "", err
	}
	if f, err = l.prepareAuditFilter(f); err != nil {
		return nil, "", err
	}
	f.Page = page
	f.HiddenProjectIDs = hiddenAuditProjects(actor)
	f.Ceilings = actor.Levels
	f.Sight = actor.Sight
	f.Display = f.Display || f.Fold

	var entries, ahead []core.AuditEntry
	loc := time.Local
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		if err := resolveAuditFilter(ctx, tx, actor.ID, &f); err != nil {
			return err
		}
		found, err := tx.ListAudit(ctx, f)
		if err != nil {
			return err
		}
		entries = found
		if !f.Fold {
			return nil
		}
		if loc, err = l.readerZone(ctx, tx, actor); err != nil {
			return err
		}
		if len(entries) < page.Limit {
			return nil
		}
		next := f
		next.Page = core.Page{Cursor: auditCursor(entries[len(entries)-1], page), Sort: page.Sort,
			Direction: page.Direction, Limit: foldReach}
		ahead, err = tx.ListAudit(ctx, next)
		return err
	}); err != nil {
		return nil, "", err
	}
	more := len(entries) >= page.Limit
	if f.Display {
		var err error
		if entries, more, err = l.displayAudit(ctx, actor, entries, ahead, more, f.Fold, loc); err != nil {
			return nil, "", err
		}
	}
	if !more {
		return entries, "", nil
	}
	return entries, auditCursor(entries[len(entries)-1], page), nil
}

// foldReach is how far past its limit a folded page reads to finish the run
// it would otherwise end inside. A longer run is cut there and goes on as a
// run of its own on the next page.
const foldReach = 100

// readerZone is where the caller's day ends, the zone they read dates in.
func (l *Local) readerZone(ctx context.Context, tx store.Tx, actor *core.Actor) (*time.Location, error) {
	settings, err := l.timeSettings(ctx, tx, actor)
	if err != nil {
		return nil, err
	}
	if settings.Effective.Timezone == "" {
		return time.Local, nil
	}
	if loc, err := time.LoadLocation(settings.Effective.Timezone); err == nil {
		return loc, nil
	}
	return time.Local, nil
}

// displayAudit fills in how each entry reads, with the lookups the web
// Activity screen makes. Tasks and projects are read under the audit scope the
// listing was authorized by, within the projects the caller can see: the
// entries' snapshots already hold what a row names, so a token that may read
// the log but not the task list still gets readable rows. Folding, it marks
// each run and takes from ahead, the entries after a full page, those that
// finish the page's last run, reporting whether the log goes on after them.
func (l *Local) displayAudit(ctx context.Context, actor *core.Actor, entries, ahead []core.AuditEntry,
	more, fold bool, loc *time.Location) ([]core.AuditEntry, bool, error) {
	projects, err := l.auditProjects(ctx, actor)
	if err != nil {
		return nil, false, err
	}
	page := activity.NewPage(ctx, auditReader{l, actor}, projects, append(slices.Clip(entries), ahead...))
	if fold && len(entries) > 0 && len(ahead) > 0 {
		runs := page.Runs(append(entries[len(entries)-1:len(entries):len(entries)], ahead...), loc)
		taken := len(runs[0]) - 1
		entries = append(entries, ahead[:taken]...)
		more = taken < len(ahead) || len(ahead) == foldReach
	} else if fold && more && len(ahead) == 0 {
		more = false
	}
	for i := range entries {
		d := page.Display(entries[i])
		entries[i].Display = &d
	}
	if fold {
		page.Fold(entries, loc)
	}
	return entries, more, nil
}

// auditProjects lists every project the caller can see, archived ones too.
func (l *Local) auditProjects(ctx context.Context, actor *core.Actor) ([]core.Project, error) {
	var out []core.Project
	f := core.ProjectFilter{IncludeArchived: true, HiddenIDs: actor.Projects.Hidden(),
		Page: core.Page{Limit: core.MaxPageLimit}}
	err := l.read(ctx, actor, func(tx store.Tx) error {
		for {
			normalized, err := projectPage(f)
			if err != nil {
				return err
			}
			batch, err := tx.ListProjects(ctx, normalized)
			if err != nil {
				return err
			}
			for _, p := range batch {
				if !actor.ScopedToProject() || p.ID == actor.ProjectID {
					out = append(out, p)
				}
			}
			next := nextProjectCursor(normalized.Page, batch)
			if next == "" {
				return nil
			}
			f.Page.Cursor = next
		}
	})
	return out, err
}

// auditReader is what a display reads through: the service itself, except
// that a task is read under the audit scope, hidden when its project is.
type auditReader struct {
	*Local
	actor *core.Actor
}

// GetTask reads a task the caller's audit log may name.
func (r auditReader) GetTask(ctx context.Context, ref core.TaskRef) (*core.Task, error) {
	var out *core.Task
	err := r.read(ctx, r.actor, func(tx store.Tx) error {
		task, err := visibleTask(ctx, tx, ref, r.actor.Levels, r.actor.Sight)
		out = task
		return err
	})
	return out, err
}

// auditActors names the actors ids identify from one directory listing, as
// GetActor would name each: any member may read who an actor is.
func auditActors(ctx context.Context, tx store.Tx, ids []string) ([]core.AuditActor, error) {
	r := &auditRefs{tx: tx}
	if err := r.listActors(ctx); err != nil {
		return nil, err
	}
	byID := make(map[string]core.Actor, len(r.all))
	for _, a := range r.all {
		byID[a.ID] = a
	}
	out := make([]core.AuditActor, 0, len(ids))
	for _, id := range ids {
		a, ok := byID[id]
		if !ok {
			out = append(out, core.AuditActor{ID: id, Name: core.FriendlyName(id)})
			continue
		}
		out = append(out, core.AuditActor{ID: id, Name: a.Handle, Handle: a.Handle, Kind: a.Kind,
			AvatarURL: activity.AvatarURL(a.ID, a.AvatarImage)})
	}
	return out, nil
}

// maxAuditFacetValues bounds the token names and actors a facets answer lists.
const maxAuditFacetValues = 500

// AuditFacets lists the audit vocabulary and the token names and actors the
// caller's visible part of the log holds.
func (l *Local) AuditFacets(ctx context.Context) (*core.AuditFacets, error) {
	actor, err := l.authorize(ctx, authz.ActionAuditRead, authz.Resource{})
	if err != nil {
		return nil, err
	}
	hidden := hiddenAuditProjects(actor)
	out := &core.AuditFacets{Kinds: core.AuditKinds(), Actions: core.AuditActions()}
	for _, k := range core.ViaKinds {
		out.Vias = append(out.Vias, core.AuditChoice{Value: string(k), Label: k.Label()})
	}
	for _, s := range core.AuditSources {
		out.Sources = append(out.Sources, core.AuditChoice{Value: string(s), Label: s.Label()})
	}
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		if out.Tokens, err = tx.ListAuditValues(ctx, "via_token", hidden, actor.Levels, actor.Sight, maxAuditFacetValues); err != nil {
			return err
		}
		ids, err := tx.ListAuditValues(ctx, "actor_id", hidden, actor.Levels, actor.Sight, maxAuditFacetValues)
		if err != nil {
			return err
		}
		out.Actors, err = auditActors(ctx, tx, ids)
		return err
	}); err != nil {
		return nil, err
	}
	sort.SliceStable(out.Actors, func(i, j int) bool {
		return strings.ToLower(out.Actors[i].Name) < strings.ToLower(out.Actors[j].Name)
	})
	activity.LocalizeFacets(activity.LanguageOf(ctx), out)
	return out, nil
}

// normalizeAuditPage clamps the page and rejects a cursor from another ordering.
func normalizeAuditPage(p core.Page) (core.Page, error) {
	if p.Sort == "" {
		p.Sort = defaultAuditSort
	}
	if !auditSortColumns[p.Sort] {
		return core.Page{}, core.Invalid("cannot sort audit entries by %q", p.Sort)
	}
	norm, err := p.Normalize()
	if err != nil {
		return core.Page{}, err
	}
	c, err := core.DecodeCursor(norm.Cursor)
	if err != nil {
		return core.Page{}, err
	}
	if err := c.CheckOrdering(norm.Sort, norm.Direction); err != nil {
		return core.Page{}, err
	}
	return norm, nil
}

// auditCursor encodes the position of the last entry on a page.
func auditCursor(e core.AuditEntry, p core.Page) string {
	seq := strconv.FormatInt(e.Seq, 10)
	value := seq
	if p.Sort == "occurred_at" {
		value = sqlb.TimeText(e.OccurredAt)
	}
	return core.Cursor{SortValue: value, ID: seq, Sort: p.Sort, Direction: p.Direction}.Encode()
}

// Subscribe streams committed events from the durable outbox. The returned
// channel closes when ctx is cancelled.
func (l *Local) Subscribe(ctx context.Context, f core.EventFilter) (<-chan core.Event, error) {
	actor, err := l.authorize(ctx, authz.ActionEventSubscribe, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if f.SinceSeq < 0 {
		return nil, core.Invalid("since_seq must not be negative")
	}
	if f.ProjectIDs, err = NarrowEventProjects(actor, f.ProjectIDs); err != nil {
		return nil, err
	}
	reader := &eventReader{local: l, actor: actor}
	if f.SinceSeq == 0 {
		latest, err := reader.Latest(ctx)
		if err != nil {
			return nil, err
		}
		f.SinceSeq = latest
	} else if err := reader.checkRetained(ctx, f.SinceSeq); err != nil {
		return nil, err
	}
	opts := []outbox.TailerOption{}
	if w, ok := l.store.(store.CommitWaker); ok {
		ch, err := w.WakeOnCommit(ctx, actor.TenantID)
		if err != nil {
			return nil, err
		}
		opts = append(opts, outbox.WithWake(ch))
	}
	src, err := outbox.NewTailer(reader, 0, 0, opts...).Subscribe(ctx, f)
	if err != nil {
		return nil, err
	}

	sub := subscribers.add(actor.TenantID, f.SinceSeq)
	out := make(chan core.Event)
	go func() {
		defer close(out)
		defer subscribers.remove(actor.TenantID, sub)
		for e := range src {
			if e.Type == core.EventProjectAccessChanged {
				actor = l.refreshProjects(ctx, actor)
			}
			inSight, err := l.eventsInSight(ctx, actor, []core.Event{e})
			if err != nil || actor.Projects.Hides(e.ProjectID) || actor.Levels.Hides(e.ProjectID, e.Level) || !inSight(e) {
				sub.advance(e.Seq)
				continue
			}
			e = l.confineOne(ctx, actor, e)
			select {
			case out <- e:
				sub.advance(e.Seq)
			case <-ctx.Done():
				return
			}
		}
	}()
	return out, nil
}

// eventReader adapts the store to the outbox tailer for one tenant.
type eventReader struct {
	local *Local
	actor *core.Actor
}

// ReadSince returns committed events after a sequence number.
func (r *eventReader) ReadSince(ctx context.Context, sinceSeq int64, limit int) ([]core.Event, error) {
	var out []core.Event
	err := r.local.read(ctx, r.actor, func(tx store.Tx) error {
		events, err := tx.ReadEvents(ctx, sinceSeq, limit)
		if err != nil {
			return err
		}
		out = events
		return nil
	})
	return out, err
}

// checkRetained refuses a resume cursor the retention sweep has already
// overtaken. Without it a subscriber resuming from a pruned position is handed
// the oldest surviving event as though nothing were missing, which is the one
// failure a cursor exists to prevent. The WebSocket path has always made this
// check; the direct path did not, so the same `tix watch --since` was gap-free
// against a server and silently lossy against a database file.
func (r *eventReader) checkRetained(ctx context.Context, sinceSeq int64) error {
	oldest, err := r.oldest(ctx)
	if err != nil {
		return err
	}
	return CheckCursorRetained(sinceSeq, oldest)
}

// oldest reports the lowest retained sequence number, or zero when the tenant
// has no events at all.
func (r *eventReader) oldest(ctx context.Context) (int64, error) {
	events, err := r.ReadSince(ctx, 0, 1)
	if err != nil || len(events) == 0 {
		return 0, err
	}
	return events[0].Seq, nil
}

// Latest returns the highest committed sequence number.
func (r *eventReader) Latest(ctx context.Context) (int64, error) {
	var seq int64
	err := r.local.read(ctx, r.actor, func(tx store.Tx) error {
		latest, err := tx.LatestEventSeq(ctx)
		if err != nil {
			return err
		}
		seq = latest
		return nil
	})
	return seq, err
}

// subscribers tracks the resume cursor of every live subscription in this
// process, because pruning must not remove an event one of them still needs.
var subscribers = newSubscriberRegistry()

// subscriber holds one live subscription's resume cursor.
type subscriber struct{ cursor atomic.Int64 }

func (s *subscriber) advance(seq int64) {
	for {
		cur := s.cursor.Load()
		if seq <= cur || s.cursor.CompareAndSwap(cur, seq) {
			return
		}
	}
}

func (s *subscriber) at() int64 { return s.cursor.Load() }

// subscriberRegistry groups live subscriptions by tenant.
type subscriberRegistry struct {
	mu       sync.Mutex
	byTenant map[string]map[*subscriber]struct{}
}

func newSubscriberRegistry() *subscriberRegistry {
	return &subscriberRegistry{byTenant: map[string]map[*subscriber]struct{}{}}
}

func (r *subscriberRegistry) add(tenantID string, cursor int64) *subscriber {
	s := &subscriber{}
	s.cursor.Store(cursor)
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.byTenant[tenantID] == nil {
		r.byTenant[tenantID] = map[*subscriber]struct{}{}
	}
	r.byTenant[tenantID][s] = struct{}{}
	return s
}

func (r *subscriberRegistry) remove(tenantID string, s *subscriber) {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.byTenant[tenantID], s)
	if len(r.byTenant[tenantID]) == 0 {
		delete(r.byTenant, tenantID)
	}
}

// floor returns the lowest resume cursor held by a live subscriber.
func (r *subscriberRegistry) floor(tenantID string) (int64, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	subs := r.byTenant[tenantID]
	if len(subs) == 0 {
		return 0, false
	}
	lowest := int64(-1)
	for s := range subs {
		if at := s.at(); lowest < 0 || at < lowest {
			lowest = at
		}
	}
	return lowest, true
}

// GetRetention returns the tenant's effective retention policy.
func (l *Local) GetRetention(ctx context.Context) (*core.RetentionPolicy, error) {
	actor, err := l.authorize(ctx, authz.ActionTenantAdmin, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var p core.RetentionPolicy
	if err := l.read(ctx, actor, func(tx store.Tx) error {
		stored, err := tx.GetRetention(ctx)
		if err != nil {
			return err
		}
		p = retention.Effective(*stored)
		return nil
	}); err != nil {
		return nil, err
	}
	p.TenantID = actor.TenantID
	return &p, nil
}

// PutRetention stores the tenant's retention policy. Windows left unset keep
// their current value, so changing one class never disturbs another.
func (l *Local) PutRetention(ctx context.Context, next core.RetentionPolicy) (*core.RetentionPolicy, error) {
	actor, err := l.authorize(ctx, authz.ActionRetentionWrite, authz.Resource{})
	if err != nil {
		return nil, err
	}
	if err := retention.Validate(next); err != nil {
		return nil, err
	}
	next.TenantID = actor.TenantID

	var merged core.RetentionPolicy
	err = l.write(ctx, actor, func(m *mutation) error {
		stored, err := m.tx.GetRetention(ctx)
		if err != nil {
			return err
		}
		before := retention.Effective(*stored)
		merged = retention.Effective(retention.Merge(before, next))
		if err := m.tx.PutRetention(ctx, &merged); err != nil {
			return err
		}
		return m.Audit("retention.update", "tenant", actor.TenantID, before, merged)
	})
	if err != nil {
		return nil, err
	}
	return &merged, nil
}

// viaNames renders the access channels for a message.
func viaNames() string {
	out := make([]string, len(core.ViaKinds))
	for i, k := range core.ViaKinds {
		out[i] = string(k)
	}
	return strings.Join(out, ", ")
}

// unknownAuditProject marks an audit entry about a task, comment or artifact
// whose project could not be found when entries began recording one, because
// the record was purged before. Only a reader who sees every project reads it.
const unknownAuditProject = "?"

// hiddenAuditProjects are the projects whose audit entries the reader may
// not see, with the entries whose project is unknown when there are any.
func hiddenAuditProjects(actor *core.Actor) []string {
	hidden := actor.Projects.Hidden()
	if actor.ScopedToProject() || len(hidden) == 0 {
		return hidden
	}
	return append(hidden, unknownAuditProject)
}
