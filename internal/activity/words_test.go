// SPDX-License-Identifier: AGPL-3.0-or-later

package activity_test

import (
	"context"
	"encoding/json"
	"html/template"
	"testing"

	"github.com/heliopsy/tix/internal/activity"
	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/i18n"
)

func bulgarian() context.Context { return activity.WithLanguage(context.Background(), i18n.Bulgarian) }

func TestEveryShippedLanguageHoldsEveryActivityWord(t *testing.T) {
	t.Parallel()
	for _, lang := range i18n.Languages()[1:] {
		for _, key := range activity.Keys() {
			if _, ok := i18n.Lookup(lang, key); !ok {
				t.Errorf("%s has no entry for %q", lang, key)
			}
		}
	}
}

func TestSentencesReadInTheReadersLanguage(t *testing.T) {
	t.Parallel()
	move := core.AuditEntry{Action: "task.transition",
		Before: json.RawMessage(`{"status":"todo"}`), After: json.RawMessage(`{"status":"done"}`)}
	plain := func(s string) string { return s }
	if got := activity.Sentence(i18n.Bulgarian, "raj", "X", false, []core.AuditEntry{move}, nil, plain); got != "raj премести X от todo в done" {
		t.Errorf("a move in Bulgarian = %q", got)
	}
	if got := activity.Sentence("xx", "raj", "X", false, []core.AuditEntry{{Action: "task.create"}}, nil, plain); got != "raj created X" {
		t.Errorf("a language tix does not ship = %q, want English", got)
	}

	page := activity.NewPage(bulgarian(), newDirectory(true), projects, nil)
	tokens := []core.AuditEntry{
		entry("a1", "token.create", "api_token", "x"), entry("a1", "token.create", "api_token", "y"),
	}
	if got := page.RunSentence("raj", plainSubject, tokens, template.HTMLEscapeString); got != "raj създаде 2 API токена" {
		t.Errorf("a run of tokens in Bulgarian = %q", got)
	}
	worked := []core.AuditEntry{
		comment("a1", "comment.create", "c1"), entry("a1", "task.update", "task", "t1"),
		entry("a1", "task.update", "task", "t1"),
	}
	if got := page.RunSentence("raj", plainSubject, worked, template.HTMLEscapeString); got != "raj коментира INFRA-5 и я обнови два пъти" {
		t.Errorf("a run on one task in Bulgarian = %q", got)
	}
	if got := page.Subject(core.AuditEntry{SubjectType: "project", SubjectID: "p1"}).Label; got != "проекта Infrastructure" {
		t.Errorf("a project in Bulgarian = %q", got)
	}
}

func TestDisplayFollowsTheContextsLanguage(t *testing.T) {
	t.Parallel()
	e := core.AuditEntry{ActorID: "a1", Action: "task.update", SubjectType: "task", SubjectID: "t1",
		Before: snapshot(t, map[string]any{"title": "a"}), After: snapshot(t, map[string]any{"title": "b"})}
	got := activity.NewPage(bulgarian(), newDirectory(false), projects, []core.AuditEntry{e}).Display(e)
	if got.Summary != "raj обнови заглавието на INFRA-5" || got.KindLabel != "Задачи" || got.Verb != "update" {
		t.Errorf("a Bulgarian display = %+v", got)
	}
	system := activity.NewPage(bulgarian(), newDirectory(false), projects, nil).
		Display(core.AuditEntry{Action: "task.update", SubjectType: "task", SubjectID: "t9"})
	if system.Summary != "Системата обнови задача" {
		t.Errorf("a system change in Bulgarian = %q", system.Summary)
	}
}

func TestLocalizeFacetsChangesWordsNotValues(t *testing.T) {
	t.Parallel()
	f := &core.AuditFacets{
		Kinds:   []core.AuditKind{{Type: "task", Label: "Tasks", Noun: "a task", Actions: []string{"task.snooze"}}},
		Actions: []core.AuditAction{{Value: "task.snooze", Label: "Task snooze", Kinds: []string{"task"}}},
		Sources: []core.AuditChoice{{Value: "tui", Label: "Terminal interface"}},
		Vias:    []core.AuditChoice{{Value: "web", Label: "Web"}},
	}
	activity.LocalizeFacets(i18n.Bulgarian, f)
	k, a, s := f.Kinds[0], f.Actions[0], f.Sources[0]
	if k.Type != "task" || k.Label != "Задачи" || k.Noun != "задача" || k.Actions[0] != "task.snooze" {
		t.Errorf("kind = %+v", k)
	}
	if a.Value != "task.snooze" || a.Label != "Задача: отлагане" {
		t.Errorf("action = %+v", a)
	}
	if s.Value != "tui" || s.Label != "Терминален интерфейс" {
		t.Errorf("source = %+v", s)
	}
	if got := activity.ActionLabel(i18n.Bulgarian, "task.snooze"); got != "Задача: отлагане" {
		t.Errorf("ActionLabel = %q", got)
	}
	activity.LocalizeFacets(i18n.Bulgarian, nil)
}

func TestLanguageOfFallsBackToEnglish(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		ctx  context.Context
		want string
	}{
		{context.Background(), i18n.English},
		{activity.WithLanguage(context.Background(), "xx"), i18n.English},
		{activity.WithLanguage(context.Background(), i18n.French), i18n.French},
	} {
		if got := activity.LanguageOf(tc.ctx); got != tc.want {
			t.Errorf("LanguageOf = %q, want %q", got, tc.want)
		}
	}
}
