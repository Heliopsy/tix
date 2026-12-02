// SPDX-License-Identifier: AGPL-3.0-or-later

package web_test

import (
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

// dependsOn makes one task wait on another through the task screen's form.
func dependsOn(t *testing.T, b *browser, waiting, on string) {
	t.Helper()
	resp := b.post("/tasks/"+waiting+"/deps", url.Values{"depends_on": {on}})
	if resp.StatusCode >= http.StatusBadRequest {
		t.Fatalf("%s waiting on %s answered %d", waiting, on, resp.StatusCode)
	}
}

// depsHead is the Dependencies heading row of the task screen, nothing else.
func depsHead(t *testing.T, page string) string {
	t.Helper()
	section := elementByID(t, page, "section", "dependencies")
	_, rest, ok := strings.Cut(section, `<div class="tsec-head">`)
	if !ok {
		t.Fatal("the Dependencies section has no heading row")
	}
	head, _, _ := strings.Cut(rest, "</div>")
	return head
}

var graphNodeRE = regexp.MustCompile(`(?s)<a class="dg-node ([^"]*)" href="([^"]*)" data-ref="([^"]*)".*?<rect x="(\d+)"`)

// graphNode is one box of the drawn graph.
type graphNode struct {
	Class, Href string
	X           int
}

// graphNodes reads the boxes of the drawing, and only the drawing, by ref.
func graphNodes(t *testing.T, page string) map[string]graphNode {
	t.Helper()
	_, rest, ok := strings.Cut(page, `<svg class="dg"`)
	if !ok {
		t.Fatal("the page draws no graph")
	}
	svg, _, _ := strings.Cut(rest, "</svg>")
	out := map[string]graphNode{}
	for _, m := range graphNodeRE.FindAllStringSubmatch(svg, -1) {
		x, _ := strconv.Atoi(m[4])
		out[m[3]] = graphNode{Class: m[1], Href: m[2], X: x}
	}
	return out
}

func TestTheDependenciesHeadingOpensTheGraph(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	first := b.createTask("infra", "lay the cable")
	waiting := b.createTask("infra", "light the room")
	dependsOn(t, b, waiting, first)

	for _, ref := range []string{first, waiting} {
		head := depsHead(t, b.page("/tasks/"+ref))
		if !strings.Contains(head, `href="/tasks/`+ref+`/deps/graph"`) {
			t.Errorf("the Dependencies heading of %s does not link to its graph: %s", ref, head)
		}
	}
}

func TestTheGraphDrawsBothSidesAndListsTheEdges(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	up := b.createTask("infra", "lay the cable")
	mid := b.createTask("infra", "light the room")
	down := b.createTask("infra", "open the hall")
	dependsOn(t, b, mid, up)
	dependsOn(t, b, down, mid)

	page := b.page("/tasks/" + mid + "/deps/graph")
	nodes := graphNodes(t, page)
	if len(nodes) != 3 {
		t.Fatalf("the drawing holds %d tasks, want 3: %v", len(nodes), nodes)
	}
	for ref, n := range nodes {
		if n.Href != "/tasks/"+ref {
			t.Errorf("%s links to %q", ref, n.Href)
		}
		if !strings.Contains(n.Class, "cat-todo") {
			t.Errorf("%s is not coloured by its state category: %q", ref, n.Class)
		}
	}
	if !(nodes[up].X < nodes[mid].X && nodes[mid].X < nodes[down].X) {
		t.Errorf("columns = %d, %d, %d, want what it waits on left of it and what waits on it right",
			nodes[up].X, nodes[mid].X, nodes[down].X)
	}
	if !strings.Contains(nodes[mid].Class, "is-root") || strings.Contains(nodes[up].Class, "is-root") {
		t.Errorf("only the task asked about is highlighted: %v", nodes)
	}

	list := elementByID(t, page, "h2", "depgraph-edges-title")
	_, after, _ := strings.Cut(page, list)
	items, _, _ := strings.Cut(after, "</ul>")
	for _, pair := range [][2]string{{mid, up}, {down, mid}} {
		if !strings.Contains(items, `href="/tasks/`+pair[0]+`"`) || !strings.Contains(items, `href="/tasks/`+pair[1]+`"`) {
			t.Errorf("the edge list does not name %s waiting on %s", pair[0], pair[1])
		}
	}
	if strings.Count(items, "<li>") != 2 {
		t.Errorf("the edge list holds %d edges, want 2", strings.Count(items, "<li>"))
	}
}

func TestTheGraphOfALoneTaskSaysSoAndLeadsBack(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	b := f.as("alice")
	ref := b.createTask("infra", "lay the cable")
	page := b.page("/tasks/" + ref + "/deps/graph")
	if strings.Contains(page, `<svg class="dg"`) {
		t.Error("a task with no dependencies either way still draws a graph")
	}
	_, empty, _ := strings.Cut(page, `<p class="empty quiet">`)
	empty, _, _ = strings.Cut(empty, "</p>")
	if empty != "This task waits on nothing, and nothing waits on it." {
		t.Error("a lone task's graph does not say why it is empty")
	}
	_, back, ok := strings.Cut(page, `<p class="backlink">`)
	back, _, _ = strings.Cut(back, "</p>")
	if !ok || !strings.Contains(back, `href="/tasks/`+ref+`"`) {
		t.Errorf("the graph does not lead back to its task: %s", back)
	}
}
