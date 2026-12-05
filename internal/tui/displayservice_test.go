// SPDX-License-Identifier: AGPL-3.0-or-later

package tui

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/tui/displaygen"
)

// hostileTitle carries a colour, a link, a window title and a screen clear,
// each of which a terminal acts on if it arrives as written.
const hostileTitle = "\x1b[31mred\x1b]8;;https://evil.example\x07link\x1b]8;;\x07\x1b]0;pwned\x07\x1b[2Jend"

// TestTaskTextCannotDriveTheTerminal draws a board whose task title carries
// control sequences. With colour off the interface writes no escape of its
// own, so any escape in the frame came from the title.
func TestTaskTextCannotDriveTheTerminal(t *testing.T) {
	fake := newFakeService()
	fake.workflows = []core.Workflow{{ID: "w1", Key: "default", Definition: *testWorkflow()}}
	hostile := task("a", "todo", 1, core.PriorityNormal)
	hostile.Title = hostileTitle
	fake.tasks = []core.Task{hostile}
	m := New(Config{Access: fullAccess(), Actor: fullActor(), Service: fake, Environ: []string{"NO_COLOR=1"},
		Now: func() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }})
	m.width, m.height = 160, 40
	m = runCmd(t, m, m.loadBoard(core.Project{ID: "p1", Key: "infra", WorkflowID: "w1"}))
	frame := m.Frame()
	if strings.ContainsAny(frame, "\x1b\x07") {
		t.Fatalf("the frame carries the title's control sequences: %q", frame)
	}
	if !strings.Contains(frame, `\x1b[31mred`) {
		t.Fatalf("the title is not drawn with its escapes made visible:\n%s", frame)
	}
}

// TestTheEventStreamIsMadeSafeToDraw covers the one result a copy cannot
// sanitize: the stream is forwarded event by event.
func TestTheEventStreamIsMadeSafeToDraw(t *testing.T) {
	fake := newFakeService()
	svc := displaySafe(fake)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	in := make(chan core.Event, 1)
	fake.events = in
	out, err := svc.Subscribe(ctx, core.EventFilter{})
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	in <- core.Event{Payload: map[string]any{"title": hostileTitle}}
	got := <-out
	if title, _ := got.Payload["title"].(string); strings.ContainsAny(title, "\x1b\x07") {
		t.Fatalf("the event reached the interface as written: %q", title)
	}
}

// TestTheDisplayServiceIsGenerated fails while the committed wrapper differs
// from what the generator writes, so a method added to core.Service cannot
// reach the screen unsanitized.
func TestTheDisplayServiceIsGenerated(t *testing.T) {
	want, err := displaygen.Source()
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Base(displaygen.File))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(got, want) {
		t.Fatal("internal/tui/displayservice_gen.go is stale; run: go generate ./internal/tui")
	}
}

// TestAnErrorQuotingSomebodysTextIsDrawnSafely covers what the display service
// passes on unchanged: an error, which can quote a title.
func TestAnErrorQuotingSomebodysTextIsDrawnSafely(t *testing.T) {
	m := boardModel(t)
	m.err = "cannot move " + hostileTitle
	if bar := m.statusBar(); strings.ContainsAny(bar, "\x1b\x07") {
		t.Fatalf("the status bar carries the error's control sequences: %q", bar)
	}
}

// emptyService answers no method: a call that reaches it panics, which is how
// TestEveryDisplayMethodForwards tells a forwarded call from one answered by
// the wrapper itself.
type emptyService struct{ core.Service }

// TestEveryDisplayMethodForwards calls every method of the wrapper and
// requires each to reach the wrapped service.
func TestEveryDisplayMethodForwards(t *testing.T) {
	svc := reflect.ValueOf(displaySafe(emptyService{}))
	if svc.NumMethod() == 0 {
		t.Fatal("the display service has no methods")
	}
	for i := range svc.NumMethod() {
		name := svc.Type().Method(i).Name
		method := svc.Method(i)
		args := make([]reflect.Value, method.Type().NumIn())
		for j := range args {
			args[j] = reflect.Zero(method.Type().In(j))
		}
		if len(args) > 0 && method.Type().In(0) == reflect.TypeFor[context.Context]() {
			args[0] = reflect.ValueOf(context.Background())
		}
		reached := func() (reached bool) {
			defer func() { reached = recover() != nil }()
			if method.Type().IsVariadic() {
				method.CallSlice(args)
			} else {
				method.Call(args)
			}
			return false
		}()
		if !reached {
			t.Errorf("%s answered without asking the wrapped service", name)
		}
	}
}

// TestDisplaySafeKeepsNilAndWrapsOnce: a session without a service still has
// none, and wrapping twice copies every result twice for nothing.
func TestDisplaySafeKeepsNilAndWrapsOnce(t *testing.T) {
	if displaySafe(nil) != nil {
		t.Error("a nil service was wrapped")
	}
	once := displaySafe(newFakeService())
	if twice := displaySafe(once); twice != once {
		t.Error("a wrapped service was wrapped again")
	}
}
