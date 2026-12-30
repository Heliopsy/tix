// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

func levelBoard(t *testing.T, level core.AccessLevel) Model {
	t.Helper()
	m := New(Config{Access: fullAccess(), Actor: fullActor(), Environ: []string{"NO_COLOR=1"}, Now: func() time.Time {
		return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	}})
	m.width, m.height = 120, 40
	a := task("a", "todo", 1, core.PriorityNormal)
	a.Level = level
	m, _ = m.reduce(boardMsg{project: core.Project{ID: "p1", Key: "infra", Name: "Infrastructure"},
		workflow: testWorkflow(), tasks: []core.Task{a}})
	return m
}

func TestTheLevelPickerSetsTheLevel(t *testing.T) {
	m := levelBoard(t, core.LevelInternal)
	svc := newFakeService()
	m.svc = svc
	m, _ = m.reduce(pressKey("i"))
	if m.choice != choiceLevel || len(m.choices) != len(core.AccessLevels) {
		t.Fatalf("choice = %v choices = %+v", m.choice, m.choices)
	}
	m, cmd := m.reduce(pressKey("3"))
	if m.choice != choiceNone || cmd == nil {
		t.Fatalf("choice = %v cmd = %v", m.choice, cmd)
	}
	cmd()
	if len(svc.levels) != 1 || svc.levels[0].Level != core.LevelConfidential {
		t.Fatalf("levels set = %+v", svc.levels)
	}
}

func TestTheLevelPickerIsRefusedWhileLevelsAreOff(t *testing.T) {
	m := levelBoard(t, "")
	m.svc = newFakeService()
	m, _ = m.reduce(pressKey("i"))
	if m.choice != choiceNone || !strings.Contains(m.err, "levels are off") {
		t.Fatalf("choice = %v, err = %q", m.choice, m.err)
	}
}

func TestACardNotesOnlyTheSensitiveLevels(t *testing.T) {
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for level, want := range map[core.AccessLevel]bool{
		"": false, core.LevelPublic: false, core.LevelInternal: false,
		core.LevelConfidential: true, core.LevelRestricted: true,
	} {
		tk := task("a", "todo", 1, core.PriorityNormal)
		tk.Level = level
		if got := strings.Contains(CardMeta(tk, now, ""), string(level)) && level != ""; got != want {
			t.Errorf("a %q card notes its level: %v, want %v", level, got, want)
		}
	}
	if levelText(Theme{}, "") != "" || !strings.Contains(levelText(Theme{}, core.LevelPublic), "public") {
		t.Error("the detail view's level text is wrong")
	}
}
