// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/jedib0t/go-pretty/v6/table"
)

var depGraphHeader = table.Row{"LAYER", "REF", "STATUS", "WAITING", "WAITS ON", "TITLE"}

// renderDependencyGraph draws one row per task, upstream first, with the
// tasks each one waits on, and says when the graph was cut short.
func renderDependencyGraph(w io.Writer, p Painter, g *core.DependencyGraph) error {
	waitsOn := map[string][]string{}
	for _, e := range g.Edges {
		waitsOn[e.Task] = append(waitsOn[e.Task], e.DependsOn)
	}
	row := func(n core.DependencyNode) table.Row {
		layer := strconv.Itoa(n.Layer)
		if n.Ref == g.Root {
			layer = "this"
		}
		waiting := ""
		if n.Blocked {
			waiting = "yes"
		}
		return table.Row{layer, p.Ref(n.Ref), p.Status(n.Status), waiting,
			strings.Join(waitsOn[n.Ref], ", "), truncate(n.Title, 50)}
	}
	if err := renderRows(w, p, depGraphHeader, g.Nodes, row); err != nil {
		return err
	}
	if g.Truncated {
		_, err := fmt.Fprintf(w, "More tasks are connected; only the nearest %d are shown.\n", core.MaxDependencyGraphNodes)
		return err
	}
	return nil
}
