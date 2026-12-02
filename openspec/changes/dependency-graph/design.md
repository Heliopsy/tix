# Design

## Walk

Breadth first from the root in both directions at once: upstream nodes are expanded through
`ListDependencies`, downstream nodes through the new `ListDependents`, the root through both. Breadth
first means a graph cut at the cap keeps the tasks nearest the root on both sides. Once the node set is
fixed, every edge between two drawn tasks is read, including ones the walk did not follow, such as a
downstream task that also waits directly on an upstream one.

## Layers

A node's layer is the longest chain of edges between it and the root, negative upstream and positive
downstream. Cycles are refused when an edge is added, so the graph is a DAG and every edge runs from a
lower layer to a higher one, which lets a drawing put all arrows the same way.

## Tasks the caller cannot read

They are dropped, not drawn as anonymous placeholders, and the walk does not pass through them. A
placeholder would still disclose that a task exists at that point and how many there are, which
`ListDependencies` already avoids. The cost is that a chain running through a task in another project
the caller cannot reach stops there.

## Web

A separate screen, `/tasks/REF/deps/graph`, rather than a dialog: the drawing needs the page's width, and
a link works without scripting and can be shared. The SVG is built in Go (positions, paths) and written by
the template, so there is no script and nothing the CSP has to allow. Colours come from the `cat-*` state
category classes, so every theme applies. Nodes are SVG links, reachable with Tab; a list of every edge
under the drawing is the text alternative. On a narrow screen only the drawing's container scrolls
sideways.

The button is drawn whenever the task screen is, since a task with only dependents has nothing in its
Dependencies list to hint at them.

## TUI

Exempt: the detail pane lists dependencies as text and has no room for a layered drawing. `tix dep graph`
covers the terminal.
