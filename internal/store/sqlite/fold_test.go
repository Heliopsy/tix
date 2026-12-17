// SPDX-License-Identifier: AGPL-3.0-or-later

package sqlite

import (
	"context"
	"database/sql/driver"
	"encoding/json"
	"reflect"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/query"
	"github.com/heliopsy/tix/internal/store"
	"github.com/heliopsy/tix/internal/store/sqltest"
)

// SQLite's builtin LOWER and LIKE fold ASCII alone, so a Bulgarian task was
// found by the exact case it was written in and by no other. Free text, the
// weak and exact terms and the in-memory matcher must all fold it alike.
func TestSearchFoldsCaseBeyondASCII(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "fold")
	tasks := []core.Task{
		{Title: "Имейли за поемане", Body: "Прехвърляне на пощата"},
		{Title: "Deploy API", Body: "roll out the edge"},
		{Title: "50% готово_сега", Body: "literal wildcards"},
		{Title: "50 готовоXсега", Body: "decoy for the wildcards"},
	}
	if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
		for i := range tasks {
			tasks[i].ProjectID, tasks[i].Status = f.project.ID, "todo"
			tasks[i].Priority, tasks[i].CreatorActorID = core.PriorityNormal, f.actor.ID
			if err := tx.CreateTask(ctx, &tasks[i]); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("seeding: %v", err)
	}

	contains := func(field core.TextField, v string, negate bool) core.TaskFilter {
		return core.TaskFilter{Text: []core.TextTerm{{Field: field, Mode: core.MatchContains, Value: v, Negate: negate}}}
	}
	exact := func(field core.TextField, v string) core.TaskFilter {
		return core.TaskFilter{Text: []core.TextTerm{{Field: field, Mode: core.MatchExact, Value: v}}}
	}
	const bg = "Имейли за поемане"
	for _, c := range []struct {
		name   string
		filter core.TaskFilter
		want   []string
	}{
		{"query in the case it was written", core.TaskFilter{Query: "Имейли"}, []string{bg}},
		{"query in lower case", core.TaskFilter{Query: "имейли"}, []string{bg}},
		{"query in upper case", core.TaskFilter{Query: "ПОЕМАНЕ"}, []string{bg}},
		{"query in mixed case across words", core.TaskFilter{Query: "иМеЙлИ ЗА"}, []string{bg}},
		{"query reaches the body", core.TaskFilter{Query: "ПОЩАТА"}, []string{bg}},
		{"query in ASCII still ignores case", core.TaskFilter{Query: "DEPLOY"}, []string{"Deploy API"}},
		{"query percent sign is literal", core.TaskFilter{Query: "50%"}, []string{"50% готово_сега"}},
		{"query underscore is literal after folding", core.TaskFilter{Query: "ГОТОВО_СЕГА"}, []string{"50% готово_сега"}},
		{"weak title term", contains(core.TextTitle, "ПОЕМАНЕ", false), []string{bg}},
		{"weak body term", contains(core.TextBody, "пОщАтА", false), []string{bg}},
		{"weak any term", contains(core.TextAny, "прехвърляне", false), []string{bg}},
		{"negated weak term", contains(core.TextTitle, "имейли", true),
			[]string{"Deploy API", "50% готово_сега", "50 готовоXсега"}},
		{"weak term underscore is literal", contains(core.TextTitle, "готово_СЕГА", false), []string{"50% готово_сега"}},
		{"weak ASCII term", contains(core.TextAny, "EDGE", false), []string{"Deploy API"}},
		{"exact title term", exact(core.TextTitle, "ИМЕЙЛИ ЗА ПОЕМАНЕ"), []string{bg}},
		{"exact title term rejects a substring", exact(core.TextTitle, "имейли"), nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			var got []core.Task
			if err := s.View(ctx, f.scope, func(tx store.Tx) error {
				var err error
				got, err = tx.ListTasks(ctx, c.filter)
				return err
			}); err != nil {
				t.Fatalf("listing: %v", err)
			}
			want := sqltest.Sorted(c.want)
			if have := sqltest.Titles(got); !equalTitles(have, want) {
				t.Errorf("sqlite selected %v, want %v", have, want)
			}
			var matched []core.Task
			for _, task := range tasks {
				if query.Matches(c.filter, task, f.project.Key, clk.Now()) {
					matched = append(matched, task)
				}
			}
			if have := sqltest.Titles(matched); !equalTitles(have, want) {
				t.Errorf("query.Matches selected %v, want %v", have, want)
			}
		})
	}
}

// The activity screen's free text runs through the same fold as the task
// terms, over the recorded snapshots.
func TestAuditTextFoldsCaseBeyondASCII(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	f := seed(t, s, clk, "foldaudit")
	for action, title := range map[string]string{"bg.rename": "Имейли за поемане", "en.rename": "Deploy API"} {
		after, err := json.Marshal(map[string]string{"title": title})
		if err != nil {
			t.Fatal(err)
		}
		if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
			return tx.AppendAudit(ctx, &core.AuditEntry{
				ActorID: f.actor.ID, Action: action, SubjectType: "task", SubjectID: action,
				Source: core.SourceAPI, After: after,
			})
		}); err != nil {
			t.Fatalf("appending %s: %v", action, err)
		}
	}
	for _, c := range []struct {
		text string
		want []string
	}{
		{"Имейли", []string{"bg.rename"}},
		{"имейли", []string{"bg.rename"}},
		{"ПОЕМАНЕ", []string{"bg.rename"}},
		{"DEPLOY", []string{"en.rename"}},
		{"%", nil},
	} {
		t.Run(c.text, func(t *testing.T) {
			var actions []string
			for _, e := range listVia(t, s, f, core.AuditFilter{Text: c.text}) {
				actions = append(actions, e.Action)
			}
			if !sameSet(actions, c.want) {
				t.Errorf("selected %v, want %v", actions, c.want)
			}
		})
	}
}

func TestFoldLowersTextAndPassesTheRestThrough(t *testing.T) {
	for _, c := range []struct {
		in, want driver.Value
	}{
		{"ИМЕЙЛИ Äpfel", "имейли äpfel"},
		{[]byte("ПОЩА"), "поща"},
		{nil, nil},
		{int64(42), int64(42)},
		{1.5, 1.5},
	} {
		got, err := fold(nil, []driver.Value{c.in})
		if err != nil {
			t.Fatalf("fold(%v): %v", c.in, err)
		}
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("fold(%#v) = %#v, want %#v", c.in, got, c.want)
		}
	}
}
