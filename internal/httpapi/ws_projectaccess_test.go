// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/heliopsy/tix/internal/core"
)

// grantScoper answers what a test says the actor may see in project p1.
type grantScoper struct{ revoked *atomic.Bool }

func (g grantScoper) ActorWithProjects(_ context.Context, actor *core.Actor) (*core.Actor, error) {
	out := *actor
	out.Projects = core.ProjectScopes{"p1": core.ProjectRoleViewer.Scopes()}
	if g.revoked.Load() {
		out.Projects = core.ProjectScopes{"p1": {}}
	}
	return &out, nil
}

func memberActor() *core.Actor {
	return &core.Actor{ID: "actor-1", TenantID: "tenant-1", Kind: core.ActorUser, Handle: "mo", Role: core.RoleMember}
}

func TestARemovedGrantClosesTheStreamBeforeTheNextEvent(t *testing.T) {
	ctx := context.Background()
	var revoked atomic.Bool
	f := newRevalidatingFixture(t, memberActor(), func() (*core.Actor, error) { return memberActor(), nil })
	f.stream.WithProjectScoper(grantScoper{revoked: &revoked})
	f.stream.pingInterval = time.Hour
	f.stream.recheckEvery = time.Hour

	c := f.dial(t, ctx)
	subscribeOK(t, ctx, c, "s1", core.EventFilter{})
	f.hub.Broadcast(core.Event{Seq: 1, TenantID: "tenant-1", Type: core.EventTaskCreated, ProjectID: "p1"})
	readCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	for {
		_, raw, err := c.Read(readCtx)
		if err != nil {
			t.Fatalf("the stream closed while the grant held: %v", err)
		}
		if strings.Contains(string(raw), `"type":"event"`) {
			break
		}
	}

	revoked.Store(true)
	f.hub.Broadcast(core.Event{Seq: 2, TenantID: "tenant-1", Type: core.EventProjectAccessChanged,
		SubjectType: "project_access", SubjectID: "p1", ProjectID: "p1"})
	f.hub.Broadcast(core.Event{Seq: 3, TenantID: "tenant-1", Type: core.EventTaskCreated, ProjectID: "p1"})
	for {
		_, raw, err := c.Read(readCtx)
		if err != nil {
			if websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
				t.Fatalf("close status = %v (err %v), want policy violation", websocket.CloseStatus(err), err)
			}
			return
		}
		if strings.Contains(string(raw), `"seq":3`) {
			t.Fatalf("an event of a project whose grant went was delivered: %s", raw)
		}
	}
}
