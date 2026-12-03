// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

const stillWaits = "default-3 is done but still waits on default-2 (todo)"

// waitingOnOpenWork leaves default-3 in doing, depending on default-2 in todo.
func waitingOnOpenWork(t *testing.T) *cli {
	t.Helper()
	c := newCLI(t)
	c.mustRun("task", "add", "first")
	c.mustRun("task", "add", "second")
	c.mustRun("task", "add", "third")
	c.mustRun("dep", "add", "default-3", "default-2")
	c.mustRun("task", "mv", "default-3", "doing")
	return c
}

func TestMovingToDoneNamesOpenDependenciesOnStderr(t *testing.T) {
	c := waitingOnOpenWork(t)
	got := c.mustRun("task", "mv", "default-3", "done")
	if !strings.Contains(got.err, stillWaits) {
		t.Fatalf("stderr does not name the open dependency:\n%s", got.err)
	}
	if strings.Contains(got.out, "still waits") {
		t.Errorf("the warning reached stdout:\n%s", got.out)
	}
}

func TestQuietMovingToDoneSaysNothing(t *testing.T) {
	c := waitingOnOpenWork(t)
	got := c.mustRun("task", "mv", "default-3", "done", "-q")
	if strings.Contains(got.err, "still waits") {
		t.Errorf("--quiet printed the warning:\n%s", got.err)
	}
}

func TestMovingToDoneCarriesOpenDependenciesInJSON(t *testing.T) {
	c := waitingOnOpenWork(t)
	got := c.mustRun("task", "mv", "default-3", "done", "-o", "json")
	var rows []struct {
		Ref              string `json:"ref"`
		Status           string `json:"status"`
		OpenDependencies []struct {
			Ref    string `json:"ref"`
			Title  string `json:"title"`
			Status string `json:"status"`
		} `json:"open_dependencies"`
	}
	if err := json.Unmarshal([]byte(got.out), &rows); err != nil {
		t.Fatalf("reading the outcome: %v\n%s", err, got.out)
	}
	if len(rows) != 1 || rows[0].Status != "ok" || len(rows[0].OpenDependencies) != 1 {
		t.Fatalf("outcome = %+v, want one ok row naming one open dependency", rows)
	}
	if dep := rows[0].OpenDependencies[0]; dep.Ref != "default-2" || dep.Title != "second" || dep.Status != "todo" {
		t.Errorf("open dependency = %+v, want default-2, second, todo", dep)
	}
}

func TestBulkMoveToDoneNamesOpenDependenciesPerTask(t *testing.T) {
	c := waitingOnOpenWork(t)
	c.mustRun("task", "mv", "default-1", "doing")
	got := c.mustRun("task", "bulk", "move", "default-3", "default-1", "--to", "done")
	if !strings.Contains(got.err, stillWaits) {
		t.Fatalf("stderr does not name the open dependency:\n%s", got.err)
	}
	if strings.Count(got.err, "still waits") != 1 {
		t.Errorf("want one warning, for default-3 only:\n%s", got.err)
	}
}

func TestMovingToCancelledNeverWarns(t *testing.T) {
	c := waitingOnOpenWork(t)
	got := c.mustRun("task", "mv", "default-3", "cancelled")
	if strings.Contains(got.err, "still waits") {
		t.Errorf("a cancelled move warned:\n%s", got.err)
	}
}
