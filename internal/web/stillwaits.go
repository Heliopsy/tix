// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"strings"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/i18n"
	"github.com/heliopsy/tix/internal/output"
)

// stillWaitsKey is the sentence a toast adds when a move to done left the task
// still waiting on open work. The move stands; this only says so.
const stillWaitsKey = "%s is %s but still waits on %s"

// stillWaits is that sentence in the reader's language, or nothing when the
// task waits on nothing open.
func stillWaits(lang, ref, status string, deps []core.OpenDependency) string {
	if len(deps) == 0 {
		return ""
	}
	parts := make([]string, len(deps))
	for i, d := range deps {
		parts[i] = output.ShowRef(d.Ref) + " (" + d.Status + ")"
	}
	return i18n.T(lang, stillWaitsKey, output.ShowRef(ref), status, strings.Join(parts, ", "))
}

// stillWaitsOf is stillWaits for the task a move answered.
func stillWaitsOf(lang string, task *core.Task) string {
	if task == nil {
		return ""
	}
	return stillWaits(lang, task.Ref, task.Status, task.OpenDependencies)
}

// withNotices adds sentences to a toast, each after the one before.
func withNotices(flash string, notices ...string) string {
	for _, n := range notices {
		if n != "" {
			flash += ". " + n
		}
	}
	return flash
}
