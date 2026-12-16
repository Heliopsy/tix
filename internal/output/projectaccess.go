// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"fmt"
	"io"

	"github.com/jedib0t/go-pretty/v6/table"

	"github.com/heliopsy/tix/internal/core"
)

// projectGrantHeader heads the grants of a project.
var projectGrantHeader = table.Row{"SUBJECT", "ROLE", "UPDATED"}

func (p Painter) projectGrantRow(g core.ProjectGrant) table.Row {
	return table.Row{g.Subject, string(g.Role), p.style.Format(g.UpdatedAt)}
}

// renderProjectAccess says whether a project is restricted above its grants,
// which the reflected fallback would print as a slice of structs.
func renderProjectAccess(w io.Writer, p Painter, a *core.ProjectAccess) error {
	if _, err := fmt.Fprintf(w, "Project %s restricted: %s\n", ShowKey(a.Project), yesNo(a.Restricted)); err != nil {
		return err
	}
	if len(a.Grants) == 0 {
		_, err := fmt.Fprintln(w, "No grants.")
		return err
	}
	return renderRows(w, p, projectGrantHeader, a.Grants, p.projectGrantRow)
}
