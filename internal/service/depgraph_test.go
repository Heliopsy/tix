// SPDX-License-Identifier: AGPL-3.0-or-later

package service

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

// graphFixture names tasks by title so a test can describe a graph by its
// edges and read the answer back the same way.
type graphFixture struct {
	l     *Local
	ctx   context.Context
	scope core.TenantScope
	actor *core.Actor
	tasks map[string]*core.Task
}

func newGraphFixture(t *testing.T, titles ...string) *graphFixture {
	t.Helper()
	l, ctx, scope, actor, _ := newTaskFixture(t)
	f := &graphFixture{l: l, ctx: ctx, scope: scope, actor: actor, tasks: map[string]*core.Task{}}
	for _, title := range titles {
		f.tasks[title] = mustCreateTask(t, l, ctx, core.CreateTaskInput{Title: title, ProjectRef: "infra"})
	}
	return f
}

func (f *graphFixture) ref(title string) core.TaskRef { return core.TaskRef{ID: f.tasks[title].ID} }

// waits records edges given as "a>b", a waiting on b.
func (f *graphFixture) waits(t *testing.T, edges ...string) {
	t.Helper()
	for _, e := range edges {
		from, to, _ := strings.Cut(e, ">")
		if err := f.l.AddDependency(f.ctx, f.ref(from), f.ref(to)); err != nil {
			t.Fatalf("%s: %v", e, err)
		}
	}
}

func (f *graphFixture) graph(t *testing.T, ctx context.Context, title string) *core.DependencyGraph {
	t.Helper()
	g, err := f.l.DependencyGraph(ctx, f.ref(title))
	if err != nil {
		t.Fatalf("DependencyGraph(%s): %v", title, err)
	}
	return g
}

// describe renders a graph by title: each node as title@layer, each edge as
// a>b, both sorted.
func (f *graphFixture) describe(g *core.DependencyGraph) (nodes, edges []string) {
	title := map[string]string{}
	for name, task := range f.tasks {
		title[task.Ref] = name
	}
	for _, n := range g.Nodes {
		nodes = append(nodes, fmt.Sprintf("%s@%d", title[n.Ref], n.Layer))
	}
	for _, e := range g.Edges {
		edges = append(edges, title[e.Task]+">"+title[e.DependsOn])
	}
	slices.Sort(nodes)
	slices.Sort(edges)
	return nodes, edges
}

func TestDependencyGraphShapes(t *testing.T) {
	cases := []struct {
		name   string
		titles []string
		edges  []string
		root   string
		nodes  []string
		want   []string
	}{
		{
			name: "both directions", titles: []string{"a", "b", "c"},
			edges: []string{"a>b", "c>a"}, root: "a",
			nodes: []string{"a@0", "b@-1", "c@1"}, want: []string{"a>b", "c>a"},
		},
		{
			name: "chain upstream", titles: []string{"a", "b", "c", "d"},
			edges: []string{"a>b", "b>c", "c>d"}, root: "a",
			nodes: []string{"a@0", "b@-1", "c@-2", "d@-3"}, want: []string{"a>b", "b>c", "c>d"},
		},
		{
			name: "chain downstream", titles: []string{"a", "b", "c"},
			edges: []string{"b>a", "c>b"}, root: "a",
			nodes: []string{"a@0", "b@1", "c@2"}, want: []string{"b>a", "c>b"},
		},
		{
			name: "diamond placed by its longest chain", titles: []string{"a", "b", "c", "d"},
			edges: []string{"a>b", "a>c", "b>d", "c>b"}, root: "a",
			nodes: []string{"a@0", "b@-2", "c@-1", "d@-3"}, want: []string{"a>b", "a>c", "b>d", "c>b"},
		},
		{
			name: "a direct edge does not pull a task nearer", titles: []string{"x", "y", "r"},
			edges: []string{"r>x", "r>y", "y>x"}, root: "r",
			nodes: []string{"r@0", "x@-2", "y@-1"}, want: []string{"r>x", "r>y", "y>x"},
		},
		{
			name: "the same downstream", titles: []string{"x", "y", "r"},
			edges: []string{"x>r", "y>r", "x>y"}, root: "r",
			nodes: []string{"r@0", "x@2", "y@1"}, want: []string{"x>r", "x>y", "y>r"},
		},
		{
			name: "an edge the walk did not follow", titles: []string{"up", "root", "down"},
			edges: []string{"root>up", "down>root", "down>up"}, root: "root",
			nodes: []string{"down@1", "root@0", "up@-1"}, want: []string{"down>root", "down>up", "root>up"},
		},
		{
			name: "siblings are not part of it", titles: []string{"a", "b", "sibling", "other"},
			edges: []string{"a>b", "sibling>b", "other>sibling"}, root: "a",
			nodes: []string{"a@0", "b@-1"}, want: []string{"a>b"},
		},
		{
			name: "alone", titles: []string{"a", "b"}, root: "a",
			nodes: []string{"a@0"}, want: nil,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			f := newGraphFixture(t, tc.titles...)
			f.waits(t, tc.edges...)
			g := f.graph(t, f.ctx, tc.root)
			nodes, edges := f.describe(g)
			if !slices.Equal(nodes, tc.nodes) {
				t.Errorf("nodes = %v, want %v", nodes, tc.nodes)
			}
			if !slices.Equal(edges, tc.want) {
				t.Errorf("edges = %v, want %v", edges, tc.want)
			}
			if g.Root != f.tasks[tc.root].Ref || g.Truncated {
				t.Errorf("root = %q truncated = %v, want %q and whole", g.Root, g.Truncated, f.tasks[tc.root].Ref)
			}
		})
	}
}

func TestDependencyGraphNodesCarryStatus(t *testing.T) {
	f := newGraphFixture(t, "waiter", "done", "open")
	f.waits(t, "waiter>done", "waiter>open")
	for _, to := range []string{"doing", "done"} {
		if _, err := f.l.TransitionTask(f.ctx, f.ref("done"), core.TransitionInput{To: to}); err != nil {
			t.Fatalf("moving to %s: %v", to, err)
		}
	}
	g := f.graph(t, f.ctx, "waiter")
	byRef := map[string]core.DependencyNode{}
	for _, n := range g.Nodes {
		byRef[n.Ref] = n
	}
	waiter, done, open := byRef[f.tasks["waiter"].Ref], byRef[f.tasks["done"].Ref], byRef[f.tasks["open"].Ref]
	if !waiter.Blocked || waiter.Finished || waiter.Title != "waiter" {
		t.Errorf("waiter = %+v, want waiting and unfinished", waiter)
	}
	if !done.Finished || done.Category != core.CategoryDone || done.Status != "done" {
		t.Errorf("done = %+v, want finished in the done category", done)
	}
	if open.Finished || open.Blocked || open.Category != core.CategoryTodo {
		t.Errorf("open = %+v, want an open todo", open)
	}
}

func TestDependencyGraphLeavesOutDeletedTasks(t *testing.T) {
	f := newGraphFixture(t, "a", "gone", "beyond", "down")
	f.waits(t, "a>gone", "gone>beyond", "down>a")
	if err := f.l.DeleteTask(f.ctx, f.ref("gone"), core.DeleteTaskInput{}); err != nil {
		t.Fatalf("DeleteTask: %v", err)
	}
	nodes, edges := f.describe(f.graph(t, f.ctx, "a"))
	if want := []string{"a@0", "down@1"}; !slices.Equal(nodes, want) {
		t.Errorf("nodes = %v, want %v: a deleted task and what lies past it stay out", nodes, want)
	}
	if want := []string{"down>a"}; !slices.Equal(edges, want) {
		t.Errorf("edges = %v, want %v", edges, want)
	}
	if _, err := f.l.DependencyGraph(f.ctx, f.ref("gone")); !core.IsKind(err, core.KindNotFound) {
		t.Errorf("graph of a deleted task = %v, want not found", err)
	}
}

// A caller confined to one project sees neither the refs nor the existence of
// tasks elsewhere, and the walk does not reach back into its own project
// through them.
func TestDependencyGraphHidesWhatTheCallerCannotRead(t *testing.T) {
	f := newGraphFixture(t, "mine", "mine-too", "down")
	other := seedTaskProject(t, f.l, f.scope, "other")
	f.tasks["theirs"] = mustCreateTask(t, f.l, f.ctx, core.CreateTaskInput{Title: "theirs", ProjectRef: other.Key})
	f.waits(t, "mine>theirs", "theirs>mine-too", "down>mine")

	pinned := *f.actor
	pinned.ProjectID = f.tasks["mine"].ProjectID
	g := f.graph(t, taskContext(&pinned), "mine")
	nodes, edges := f.describe(g)
	if want := []string{"down@1", "mine@0"}; !slices.Equal(nodes, want) {
		t.Errorf("pinned nodes = %v, want %v", nodes, want)
	}
	if want := []string{"down>mine"}; !slices.Equal(edges, want) {
		t.Errorf("pinned edges = %v, want %v", edges, want)
	}
	for _, n := range g.Nodes {
		if n.Ref == f.tasks["theirs"].Ref {
			t.Errorf("the pinned graph names %s", n.Ref)
		}
	}

	nodes, _ = f.describe(f.graph(t, f.ctx, "mine"))
	if want := []string{"down@1", "mine-too@-2", "mine@0", "theirs@-1"}; !slices.Equal(nodes, want) {
		t.Errorf("unpinned nodes = %v, want %v", nodes, want)
	}

	if _, err := f.l.DependencyGraph(taskContext(&pinned), f.ref("theirs")); err == nil {
		t.Error("a pinned caller read the graph of a task in another project")
	}
	if _, err := f.l.DependencyGraph(t.Context(), f.ref("mine")); !core.IsKind(err, core.KindUnauthenticated) {
		t.Errorf("unauthenticated graph = %v", err)
	}
}

func TestDependencyGraphStopsAtTheCap(t *testing.T) {
	f := newGraphFixture(t, "root", "up")
	f.waits(t, "root>up")
	root := f.tasks["root"]
	fan := core.MaxDependencyGraphNodes + 20
	if err := f.l.store.Update(f.ctx, f.scope, func(tx store.Tx) error {
		for i := range fan {
			task := core.Task{ProjectID: root.ProjectID, Title: fmt.Sprintf("w%d", i), Status: "todo",
				Priority: core.PriorityNormal, CreatorActorID: f.actor.ID}
			if err := tx.CreateTask(f.ctx, &task); err != nil {
				return err
			}
			if err := tx.AddDependency(f.ctx, &core.Dependency{TaskID: task.ID, DependsOn: root.ID}); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding the fan: %v", err)
	}
	g := f.graph(t, f.ctx, "root")
	if len(g.Nodes) != core.MaxDependencyGraphNodes || !g.Truncated {
		t.Fatalf("nodes = %d truncated = %v, want %d and truncated", len(g.Nodes), g.Truncated, core.MaxDependencyGraphNodes)
	}
	refs := map[string]bool{}
	for _, n := range g.Nodes {
		refs[n.Ref] = true
	}
	if !refs[root.Ref] || !refs[f.tasks["up"].Ref] {
		t.Error("a cut graph must keep the root and its nearest upstream task")
	}
	for _, e := range g.Edges {
		if !refs[e.Task] || !refs[e.DependsOn] {
			t.Errorf("edge %s > %s names a task the graph does not hold", e.Task, e.DependsOn)
		}
	}
}

func TestCompareRefsOrdersByNumber(t *testing.T) {
	refs := []string{"infra-10", "ops-1", "infra-9", "infra-1"}
	slices.SortFunc(refs, compareRefs)
	if want := []string{"infra-1", "infra-9", "infra-10", "ops-1"}; !slices.Equal(refs, want) {
		t.Errorf("sorted = %v, want %v", refs, want)
	}
}
