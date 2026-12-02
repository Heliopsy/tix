// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"cmp"
	"fmt"
	"net/http"
	"slices"

	"github.com/heliopsy/tix/internal/core"
)

// The drawing's measurements, in SVG user units, which the page draws one
// to one with CSS pixels so the container can scroll a wide graph.
const (
	graphBoxW   = 220
	graphBoxH   = 60
	graphGapX   = 64
	graphGapY   = 16
	graphPad    = 12
	graphTitleN = 26
)

// graphBox is one task of the drawing, placed.
type graphBox struct {
	core.DependencyNode
	X, Y  int
	Root  bool
	Label string
	Class string
}

// Href is the task's screen.
func (b graphBox) Href() string { return RouteTasks + "/" + b.Ref }

// TextX, RefY, TitleY and StatusY place the box's three lines of text.
func (b graphBox) TextX() int   { return b.X + 10 }
func (b graphBox) RefY() int    { return b.Y + 18 }
func (b graphBox) TitleY() int  { return b.Y + 36 }
func (b graphBox) StatusY() int { return b.Y + 52 }

// graphArrow is one edge of the drawing, from the task waited on, on the
// left, to the task that waits, on the right.
type graphArrow struct {
	Path string
}

// graphEdgeRow is one edge of the text alternative.
type graphEdgeRow struct {
	Task, TaskTitle, DependsOn, DependsOnTitle string
}

// depGraphView is what the dependency graph screen renders.
type depGraphView struct {
	Task          core.Task
	Graph         *core.DependencyGraph
	Boxes         []graphBox
	Arrows        []graphArrow
	Edges         []graphEdgeRow
	Width, Height int
	BoxW, BoxH    int
}

// showDependencyGraph draws the graph of what a task waits on and what waits
// on it.
func (h *handler) showDependencyGraph(w http.ResponseWriter, r *http.Request) error {
	ref, err := taskRefOf(r)
	if err != nil {
		return err
	}
	task, err := h.svc.GetTask(r.Context(), ref)
	if err != nil {
		return err
	}
	graph, err := h.svc.DependencyGraph(r.Context(), ref)
	if err != nil {
		return err
	}
	data := layoutDependencyGraph(graph)
	data.Task = *task
	return h.render(w, r, "depgraph.html", "Dependency graph", data)
}

// layoutDependencyGraph places each task in its layer's column, upstream to
// the left, and orders each column by where its neighbours nearer the root
// sit, which keeps most arrows from crossing without a general layout pass.
func layoutDependencyGraph(g *core.DependencyGraph) depGraphView {
	v := depGraphView{Graph: g, BoxW: graphBoxW, BoxH: graphBoxH}
	if len(g.Nodes) == 0 {
		return v
	}
	columns := map[int][]core.DependencyNode{}
	lo, hi := 0, 0
	for _, n := range g.Nodes {
		columns[n.Layer] = append(columns[n.Layer], n)
		lo, hi = min(lo, n.Layer), max(hi, n.Layer)
	}
	near := map[string][]string{}
	titles := map[string]string{}
	for _, n := range g.Nodes {
		titles[n.Ref] = n.Title
	}
	for _, e := range g.Edges {
		near[e.Task] = append(near[e.Task], e.DependsOn)
		near[e.DependsOn] = append(near[e.DependsOn], e.Task)
		v.Edges = append(v.Edges, graphEdgeRow{Task: e.Task, TaskTitle: titles[e.Task],
			DependsOn: e.DependsOn, DependsOnTitle: titles[e.DependsOn]})
	}
	rank := map[string]float64{}
	place := func(layer, toward int) {
		col := columns[layer]
		key := map[string]float64{}
		for i, n := range col {
			key[n.Ref] = float64(i)
			var sum float64
			var count int
			for _, other := range near[n.Ref] {
				if r, ok := rank[other]; ok && layerOf(columns, layer+toward, other) {
					sum += r
					count++
				}
			}
			if count > 0 {
				key[n.Ref] = sum / float64(count)
			}
		}
		slices.SortStableFunc(col, func(a, b core.DependencyNode) int { return cmp.Compare(key[a.Ref], key[b.Ref]) })
		for i, n := range col {
			rank[n.Ref] = float64(i)
		}
	}
	place(0, 0)
	for layer := -1; layer >= lo; layer-- {
		place(layer, 1)
	}
	for layer := 1; layer <= hi; layer++ {
		place(layer, -1)
	}
	tallest := 0
	for _, col := range columns {
		tallest = max(tallest, len(col))
	}
	v.Width = graphPad*2 + (hi-lo+1)*graphBoxW + (hi-lo)*graphGapX
	v.Height = graphPad*2 + tallest*graphBoxH + (tallest-1)*graphGapY
	at := map[string]graphBox{}
	for layer := lo; layer <= hi; layer++ {
		col := columns[layer]
		offset := (tallest - len(col)) * (graphBoxH + graphGapY) / 2
		for i, n := range col {
			b := graphBox{DependencyNode: n, Root: n.Ref == g.Root, Label: truncateRunes(n.Title, graphTitleN),
				Class: categoryClass(n.Category),
				X:     graphPad + (layer-lo)*(graphBoxW+graphGapX),
				Y:     graphPad + offset + i*(graphBoxH+graphGapY)}
			at[n.Ref] = b
			v.Boxes = append(v.Boxes, b)
		}
	}
	for _, e := range g.Edges {
		from, to := at[e.DependsOn], at[e.Task]
		x1, y1 := from.X+graphBoxW, from.Y+graphBoxH/2
		x2, y2 := to.X-2, to.Y+graphBoxH/2
		bend := (x2 - x1) / 2
		v.Arrows = append(v.Arrows, graphArrow{
			Path: fmt.Sprintf("M%d %d C%d %d %d %d %d %d", x1, y1, x1+bend, y1, x2-bend, y2, x2, y2)})
	}
	return v
}

func layerOf(columns map[int][]core.DependencyNode, layer int, ref string) bool {
	return slices.ContainsFunc(columns[layer], func(n core.DependencyNode) bool { return n.Ref == ref })
}

// truncateRunes cuts a title to n runes, marking the cut with an ellipsis.
func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
