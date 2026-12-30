// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"slices"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/query"
	"github.com/heliopsy/tix/internal/store"
)

// maxAuditActors bounds how many actors a free-text word is matched against
// by name. A tenant with more still matches every word in the snapshots.
const maxAuditActors = 2000

// prepareAuditFilter folds the filter expression into the structured filter
// and checks every closed vocabulary in it, before anything is read. A kind,
// a channel or a surface nothing records selects nothing, which reads as an
// empty log, so each is refused by name instead.
func (l *Local) prepareAuditFilter(f core.AuditFilter) (core.AuditFilter, error) {
	f.And = nil
	if f.Expr != "" {
		parsed, err := query.ParseActivity(f.Expr)
		if err != nil {
			return core.AuditFilter{}, err
		}
		expr, err := parsed.AuditFilter(l.clock.Now())
		if err != nil {
			return core.AuditFilter{}, err
		}
		f.And, f.Expr = &expr, ""
	}
	if text := strings.TrimSpace(f.Text); text != "" {
		f.Words = append(f.Words, core.AuditWord{Text: text})
	}
	f.Text = ""
	for g := &f; g != nil; g = g.And {
		if err := checkAuditVocabulary(*g); err != nil {
			return core.AuditFilter{}, err
		}
	}
	return f, nil
}

// checkAuditVocabulary refuses a kind, channel or surface nothing records,
// and a time window that ends before it starts.
func checkAuditVocabulary(f core.AuditFilter) error {
	kinds := append(append(slices.Clone(f.SubjectTypes), f.Exclude.SubjectTypes...), f.SubjectType)
	for _, kind := range kinds {
		if _, ok := core.AuditKindOf(kind); kind != "" && !ok {
			return core.Invalid("unknown kind %q; try one of %s", kind, strings.Join(core.AuditKindTypes(), ", "))
		}
	}
	for _, v := range append(slices.Clone(f.Vias), f.Exclude.Vias...) {
		if !v.Valid() {
			return core.Invalid("unknown access channel %q; try one of %s", v, viaNames())
		}
	}
	for _, s := range append(slices.Clone(f.Sources), f.Exclude.Sources...) {
		if _, err := query.ParseSource(string(s)); err != nil {
			return err
		}
	}
	if f.Since != nil && f.Until != nil && f.Until.Before(*f.Since) {
		return core.Invalid("the time window ends before it starts")
	}
	return nil
}

// auditRefs resolves the names an audit filter holds to what the store
// compares: project keys to identifiers, task references to identifiers,
// handles and "me" to actors, and each free-text word to the actors and the
// task it may also name. A project or task the reader cannot see is answered
// as one that does not exist.
type auditRefs struct {
	tx       store.Tx
	ceilings *core.LevelCeilings
	sight    *core.Sight
	me       string
	actors   map[string]string
	all      []core.Actor
	listed   bool
}

// resolveAuditFilter rewrites every reference in f, and in the filter it
// carries in And, in place.
func resolveAuditFilter(ctx context.Context, tx store.Tx, me string, f *core.AuditFilter) error {
	r := &auditRefs{tx: tx, me: me, actors: map[string]string{}, ceilings: f.Ceilings, sight: f.Sight}
	for g := f; g != nil; g = g.And {
		if err := r.resolve(ctx, g); err != nil {
			return err
		}
	}
	return nil
}

// resolve rewrites the references of one filter, not its And.
func (r *auditRefs) resolve(ctx context.Context, f *core.AuditFilter) error {
	tx := r.tx
	for _, list := range []*[]string{&f.ActorIDs, &f.Exclude.ActorIDs} {
		resolved, err := r.resolveActors(ctx, *list)
		if err != nil {
			return err
		}
		*list = resolved
	}
	for _, list := range []*[]string{&f.ProjectIDs, &f.Exclude.ProjectIDs} {
		resolved, err := resolveAuditProjects(ctx, tx, *list)
		if err != nil {
			return err
		}
		*list = resolved
	}
	for _, list := range []*[]string{&f.TaskIDs, &f.Exclude.TaskIDs} {
		resolved, err := resolveAuditTasks(ctx, tx, *list, r.ceilings, r.sight)
		if err != nil {
			return err
		}
		*list = resolved
	}
	for _, words := range [][]core.AuditWord{f.Words, f.Exclude.Words} {
		for i := range words {
			if err := r.resolveWord(ctx, &words[i]); err != nil {
				return err
			}
		}
	}
	return nil
}

// resolveActors binds "me" to the reader and resolves handles, refusing one
// that names nobody.
func (r *auditRefs) resolveActors(ctx context.Context, refs []string) ([]string, error) {
	bound := make([]string, 0, len(refs))
	for _, ref := range refs {
		ref = strings.TrimPrefix(strings.TrimSpace(ref), "@")
		if strings.EqualFold(ref, core.MeRef) && r.me != "" {
			ref = r.me
		}
		bound = append(bound, ref)
	}
	return resolveAssigneeRefs(ctx, r.tx, bound, r.actors)
}

// resolveAuditProjects resolves each project key or identifier.
func resolveAuditProjects(ctx context.Context, tx store.Tx, refs []string) ([]string, error) {
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		project, err := lookupProject(ctx, tx, ref)
		if err != nil {
			if core.IsKind(err, core.KindNotFound) {
				return nil, core.NotFound("no project with key or id %q", strings.TrimSpace(ref))
			}
			return nil, err
		}
		out = append(out, project.ID)
	}
	return out, nil
}

// resolveAuditTasks resolves each task reference or identifier. An
// identifier whose task is gone since is kept: its history outlives it.
func resolveAuditTasks(ctx context.Context, tx store.Tx, refs []string, ceilings *core.LevelCeilings,
	sight *core.Sight,
) ([]string, error) {
	out := make([]string, 0, len(refs))
	for _, ref := range refs {
		parsed, err := core.ParseTaskRef(ref)
		if err != nil {
			return nil, err
		}
		task, err := visibleTask(ctx, tx, parsed, ceilings, sight)
		switch {
		case err == nil:
			out = append(out, task.ID)
		case core.IsKind(err, core.KindNotFound) && parsed.IsID():
			out = append(out, parsed.ID)
		case core.IsKind(err, core.KindNotFound):
			return nil, core.NotFound("no task %q", strings.TrimSpace(ref))
		default:
			return nil, err
		}
	}
	return out, nil
}

// visibleTask loads a task the reader may see, answering one in a project
// kept from them, above their ceiling or out of their sight, as one that
// does not exist.
func visibleTask(ctx context.Context, tx store.Tx, ref core.TaskRef, ceilings *core.LevelCeilings,
	sight *core.Sight,
) (*core.Task, error) {
	task, err := tx.GetTask(ctx, ref)
	if err != nil {
		return nil, err
	}
	hidden, err := callerHides(ctx, tx, task.ProjectID)
	if err != nil {
		return nil, err
	}
	if hidden || ceilings.Hides(task.ProjectID, task.Level) || !sight.AdmitsTask(task) {
		return nil, core.NotFound("task %q", ref.String())
	}
	return task, nil
}

// resolveWord adds to a free-text word the actors whose handle or name holds
// it and the task it names when it reads as a task reference, so "raj" finds
// what raj did and "infra-5" finds that task's comments and artifacts too.
func (r *auditRefs) resolveWord(ctx context.Context, w *core.AuditWord) error {
	if ref, err := core.ParseTaskRef(w.Text); err == nil && !ref.IsID() {
		if task, err := visibleTask(ctx, r.tx, ref, r.ceilings, r.sight); err == nil {
			w.TaskIDs = append(w.TaskIDs, task.ID)
		} else if !core.IsKind(err, core.KindNotFound) {
			return err
		}
	}
	if err := r.listActors(ctx); err != nil {
		return err
	}
	needle := strings.ToLower(w.Text)
	for _, a := range r.all {
		if strings.Contains(strings.ToLower(a.Handle), needle) || strings.Contains(strings.ToLower(a.DisplayName), needle) {
			w.ActorIDs = append(w.ActorIDs, a.ID)
		}
	}
	return nil
}

// listActors reads the tenant's actors once, up to maxAuditActors of them.
func (r *auditRefs) listActors(ctx context.Context) error {
	if r.listed {
		return nil
	}
	r.listed = true
	page := core.Page{Limit: core.MaxPageLimit, Sort: actorSort}
	for len(r.all) < maxAuditActors {
		batch, err := r.tx.ListActors(ctx, page)
		if err != nil {
			return err
		}
		r.all = append(r.all, batch...)
		if len(batch) < page.Limit {
			return nil
		}
		page.Cursor = actorCursor(page, batch[len(batch)-1]).Encode()
	}
	return nil
}
