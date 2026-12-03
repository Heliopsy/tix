// SPDX-License-Identifier: AGPL-3.0-or-later

package server_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/httpapi"
	"github.com/heliopsy/tix/internal/wire"
)

// A token pinned to fin reads fin's events over the poll and the WebSocket,
// both replayed and live, while fin tasks are made to depend on a task in
// secret. Each event still arrives; none of them names the secret task.
func TestAPinnedTokenIsNotToldOtherProjectsTasksOverTheEventTransports(t *testing.T) {
	a := assemble(t, nil)
	if err := a.srv.Listen(); err != nil {
		t.Fatalf("listening: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() { done <- a.srv.Serve(ctx) }()
	defer func() {
		cancel()
		<-done
	}()

	svc, admin := a.conn.Service, a.conn.Context(ctx)
	var fin *core.Project
	for _, key := range []string{"fin", "secret"} {
		p, err := svc.CreateProject(admin, core.CreateProjectInput{Key: key, Name: key})
		if err != nil {
			t.Fatalf("creating %s: %v", key, err)
		}
		if key == "fin" {
			fin = p
		}
	}
	task := func(project, title string) *core.Task {
		t.Helper()
		created, err := svc.CreateTask(admin, core.CreateTaskInput{ProjectRef: project, Title: title})
		if err != nil {
			t.Fatalf("creating %s: %v", title, err)
		}
		return created
	}
	hidden := task("secret", "hush hush")
	first, second := task("fin", "first"), task("fin", "second")
	link := func(waiter *core.Task) {
		t.Helper()
		if err := svc.AddDependency(admin, core.TaskRef{ID: waiter.ID}, core.TaskRef{ID: hidden.ID}); err != nil {
			t.Fatalf("AddDependency: %v", err)
		}
	}
	tok, err := svc.CreateToken(admin, core.CreateTokenInput{Name: "fin-watch", ActorID: a.conn.Actor.ID,
		Scopes: []core.Scope{core.ScopeEventSubscribe}, ProjectID: fin.ID})
	if err != nil {
		t.Fatalf("minting a pinned token: %v", err)
	}
	bearer := "Bearer " + tok.Token
	cursor, err := svc.PollEvents(admin, core.EventPollInput{})
	if err != nil {
		t.Fatalf("taking a cursor: %v", err)
	}
	since := cursor.NextSeq
	link(first)

	wantClean := func(how string, e core.Event) {
		t.Helper()
		raw, _ := json.Marshal(e)
		for _, secret := range []string{hidden.Ref, hidden.ID} {
			if strings.Contains(string(raw), secret) {
				t.Errorf("%s names %s: %s", how, secret, raw)
			}
		}
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		"http://"+a.srv.Addr()+wire.RouteEventsPoll+"?since_seq="+strconv.FormatInt(since, 10), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set(wire.HeaderAuth, bearer)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("polling: %v", err)
	}
	var page core.EventPage
	err = json.NewDecoder(resp.Body).Decode(&page)
	_ = resp.Body.Close()
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("poll status %d: %v", resp.StatusCode, err)
	}
	polled := false
	for _, e := range page.Events {
		wantClean("the poll", e)
		polled = polled || (e.Type == core.EventDependencyAdded && e.SubjectID == first.ID)
	}
	if !polled {
		t.Errorf("the poll does not deliver dependency.added for %s: %+v", first.Ref, page.Events)
	}

	conn, wsResp, err := websocket.Dial(ctx, "ws://"+a.srv.Addr()+wire.RouteEvents,
		&websocket.DialOptions{HTTPHeader: http.Header{wire.HeaderAuth: {bearer}}})
	if wsResp != nil && wsResp.Body != nil {
		_ = wsResp.Body.Close()
	}
	if err != nil {
		t.Fatalf("dialling the event stream: %v", err)
	}
	defer func() { _ = conn.CloseNow() }()
	raw, _ := json.Marshal(httpapi.ClientMessage{Type: httpapi.MsgSubscribe, ID: "s1", SinceSeq: &since})
	if err := conn.Write(ctx, websocket.MessageText, raw); err != nil {
		t.Fatalf("subscribing: %v", err)
	}
	for _, want := range []struct {
		how    string
		waiter *core.Task
	}{{"the replayed stream", first}, {"the live stream", second}} {
		for {
			_, msg, err := conn.Read(ctx)
			if err != nil {
				t.Fatalf("reading %s: %v", want.how, err)
			}
			var m httpapi.ServerMessage
			if err := json.Unmarshal(msg, &m); err != nil {
				t.Fatalf("decoding %s: %v", msg, err)
			}
			if m.Type == httpapi.MsgError {
				t.Fatalf("%s: %+v", want.how, m.Error)
			}
			if m.Type != httpapi.MsgEvent {
				continue
			}
			wantClean(want.how, *m.Event)
			if m.Event.Type == core.EventDependencyAdded && m.Event.SubjectID == want.waiter.ID {
				break
			}
		}
		if want.waiter == first {
			link(second)
		}
	}
}
