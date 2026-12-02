// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"cmp"
	"context"
	"slices"
	"strconv"
	"strings"

	"github.com/heliopsy/tix/internal/authz"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// DependencyGraph returns the dependency graph around a task; see core.Service.
func (l *Local) DependencyGraph(ctx context.Context, ref core.TaskRef) (*core.DependencyGraph, error) {
	actor, err := l.authorize(ctx, authz.ActionTaskRead, authz.Resource{})
	if err != nil {
		return nil, err
	}
	var out *core.DependencyGraph
	err = l.read(ctx, actor, func(tx store.Tx) error {
		root, err := liveTask(ctx, tx, ref)
		if err != nil {
			return err
		}
		if err := l.authorizeTask(ctx, authz.ActionTaskRead, root); err != nil {
			return err
		}
		w := &depWalk{l: l, tx: tx, nodes: map[string]*depNode{}, refused: map[string]bool{},
			deps: map[string][]core.Dependency{}, defs: map[string]core.WorkflowDefinition{}}
		out, err = w.run(ctx, root)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// depNode is one task the walk has taken into the graph, and which side of
// the root it was found on: -1 upstream, 0 the root, +1 downstream.
type depNode struct {
	task *core.Task
	side int
}

// depWalk collects the graph breadth first from the root, so a truncated
// graph keeps the tasks nearest the root on both sides.
//
// A task the caller cannot read is refused rather than drawn as a
// placeholder, and the walk does not pass through it: a placeholder would
// still tell the caller that a task exists there, and how many, which is the
// disclosure ListDependencies already avoids.
type depWalk struct {
	l         *Local
	tx        store.Tx
	nodes     map[string]*depNode
	order     []string
	refused   map[string]bool
	deps      map[string][]core.Dependency
	defs      map[string]core.WorkflowDefinition
	truncated bool
}

func (w *depWalk) run(ctx context.Context, root *core.Task) (*core.DependencyGraph, error) {
	w.take(root, 0)
	for i := 0; i < len(w.order); i++ {
		n := w.nodes[w.order[i]]
		if err := w.expand(ctx, n); err != nil {
			return nil, err
		}
	}
	edges, err := w.edges(ctx)
	if err != nil {
		return nil, err
	}
	return w.graph(ctx, root, edges)
}

func (w *depWalk) take(task *core.Task, side int) {
	w.nodes[task.ID] = &depNode{task: task, side: side}
	w.order = append(w.order, task.ID)
}

// expand follows a node's edges away from the root: what it waits on when it
// is upstream, what waits on it when it is downstream, and both for the root.
func (w *depWalk) expand(ctx context.Context, n *depNode) error {
	if n.side <= 0 {
		deps, err := w.dependencies(ctx, n.task.ID)
		if err != nil {
			return err
		}
		for _, d := range deps {
			if err := w.visit(ctx, d.DependsOn, -1); err != nil {
				return err
			}
		}
	}
	if n.side >= 0 {
		waiting, err := w.tx.ListDependents(ctx, n.task.ID, core.MaxDependencyGraphNodes+1)
		if err != nil {
			return err
		}
		if len(waiting) > core.MaxDependencyGraphNodes {
			w.truncated = true
		}
		for _, d := range waiting {
			if err := w.visit(ctx, d.TaskID, 1); err != nil {
				return err
			}
		}
	}
	return nil
}

// visit takes a task into the graph unless it is already there, was refused,
// or the graph is full.
func (w *depWalk) visit(ctx context.Context, id string, side int) error {
	if _, ok := w.nodes[id]; ok || w.refused[id] {
		return nil
	}
	if len(w.order) >= core.MaxDependencyGraphNodes {
		w.truncated = true
		return nil
	}
	task, err := w.tx.GetTask(ctx, core.TaskRef{ID: id})
	if err := ignoreNotFound(err); err != nil {
		return err
	}
	if task == nil || task.Deleted() || !w.readable(ctx, task) {
		w.refused[id] = true
		return nil
	}
	w.take(task, side)
	return nil
}

// ignoreNotFound drops a not found error, which for the walk means a task
// that went away between reading an edge and reading its far end.
func ignoreNotFound(err error) error {
	if core.IsKind(err, core.KindNotFound) {
		return nil
	}
	return err
}

// readable reports whether the caller may read a task the walk reached.
func (w *depWalk) readable(ctx context.Context, task *core.Task) bool {
	return w.l.authorizeTask(ctx, authz.ActionTaskRead, task) == nil
}

func (w *depWalk) dependencies(ctx context.Context, id string) ([]core.Dependency, error) {
	if deps, ok := w.deps[id]; ok {
		return deps, nil
	}
	deps, err := w.tx.ListDependencies(ctx, id)
	if err != nil {
		return nil, err
	}
	w.deps[id] = deps
	return deps, nil
}

// edges reads every dependency between two drawn tasks, including those the
// walk did not follow, such as a downstream task that also waits directly on
// an upstream one.
func (w *depWalk) edges(ctx context.Context) ([]core.DependencyEdge, error) {
	var out []core.DependencyEdge
	for _, id := range w.order {
		deps, err := w.dependencies(ctx, id)
		if err != nil {
			return nil, err
		}
		for _, d := range deps {
			if to, ok := w.nodes[d.DependsOn]; ok {
				out = append(out, core.DependencyEdge{Task: w.nodes[id].task.Ref, DependsOn: to.task.Ref})
			}
		}
	}
	slices.SortFunc(out, func(a, b core.DependencyEdge) int {
		if c := compareRefs(a.Task, b.Task); c != 0 {
			return c
		}
		return compareRefs(a.DependsOn, b.DependsOn)
	})
	return out, nil
}

func (w *depWalk) graph(ctx context.Context, root *core.Task, edges []core.DependencyEdge) (*core.DependencyGraph, error) {
	layers := depLayers(root.Ref, w.sides(), edges)
	out := &core.DependencyGraph{Root: root.Ref, Edges: edges, Truncated: w.truncated,
		Nodes: make([]core.DependencyNode, 0, len(w.order))}
	if out.Edges == nil {
		out.Edges = []core.DependencyEdge{}
	}
	for _, id := range w.order {
		t := w.nodes[id].task
		def, err := w.definition(ctx, t)
		if err != nil {
			return nil, err
		}
		out.Nodes = append(out.Nodes, core.DependencyNode{
			Ref: t.Ref, Title: t.Title, Status: t.Status, Category: def.CategoryOf(t.Status),
			Finished: def.IsTerminal(t.Status), Blocked: t.Blocked, Layer: layers[t.Ref],
		})
	}
	slices.SortFunc(out.Nodes, func(a, b core.DependencyNode) int {
		if c := cmp.Compare(a.Layer, b.Layer); c != 0 {
			return c
		}
		return compareRefs(a.Ref, b.Ref)
	})
	return out, nil
}

func (w *depWalk) sides() map[string]int {
	out := make(map[string]int, len(w.nodes))
	for _, n := range w.nodes {
		out[n.task.Ref] = n.side
	}
	return out
}

func (w *depWalk) definition(ctx context.Context, t *core.Task) (core.WorkflowDefinition, error) {
	if def, ok := w.defs[t.ProjectID]; ok {
		return def, nil
	}
	def, err := workflowForTask(ctx, w.tx, t)
	if err != nil {
		return core.WorkflowDefinition{}, err
	}
	w.defs[t.ProjectID] = def
	return def, nil
}

// depLayers places each task by the longest chain of edges between it and
// the root, negative upstream and positive downstream, so every edge points
// from a later layer to an earlier one and a drawing's arrows all run one way.
func depLayers(root string, sides map[string]int, edges []core.DependencyEdge) map[string]int {
	waiters := map[string][]string{}
	waitsOn := map[string][]string{}
	for _, e := range edges {
		waiters[e.DependsOn] = append(waiters[e.DependsOn], e.Task)
		waitsOn[e.Task] = append(waitsOn[e.Task], e.DependsOn)
	}
	out := map[string]int{root: 0}
	var depth func(ref string, side int, toward map[string][]string, seen map[string]bool) int
	depth = func(ref string, side int, toward map[string][]string, seen map[string]bool) int {
		if ref == root {
			return 0
		}
		if d, ok := out[ref]; ok {
			return d * side
		}
		if seen[ref] {
			return 0
		}
		seen[ref] = true
		best := 0
		for _, next := range toward[ref] {
			if next != root && sides[next] != side {
				continue
			}
			best = max(best, depth(next, side, toward, seen)+1)
		}
		out[ref] = best * side
		return best
	}
	for ref, side := range sides {
		switch side {
		case -1:
			depth(ref, -1, waiters, map[string]bool{})
		case 1:
			depth(ref, 1, waitsOn, map[string]bool{})
		}
	}
	return out
}

// compareRefs orders references by project key and then by number, so
// INFRA-9 sorts before INFRA-10.
func compareRefs(a, b string) int {
	ak, an := splitRef(a)
	bk, bn := splitRef(b)
	if c := strings.Compare(ak, bk); c != 0 {
		return c
	}
	if c := cmp.Compare(an, bn); c != 0 {
		return c
	}
	return strings.Compare(a, b)
}

func splitRef(ref string) (string, int64) {
	i := strings.LastIndexByte(ref, '-')
	if i < 0 {
		return ref, 0
	}
	n, err := strconv.ParseInt(ref[i+1:], 10, 64)
	if err != nil {
		return ref, 0
	}
	return ref[:i], n
}
