// SPDX-License-Identifier: AGPL-3.0-or-later

package httpapi

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/service"
)

// factsReader answers fixed task facts and counts its reads.
type factsReader struct {
	facts map[string]core.SightFacts
	reads int
}

func (r *factsReader) EventHomes(context.Context, string, []core.Event) (map[string]service.EventHome, error) {
	return nil, nil
}

func (r *factsReader) TaskFacts(context.Context, string, []string) (map[string]core.SightFacts, error) {
	r.reads++
	return r.facts, nil
}

func TestTheHubHoldsANarrowedConnectionToItsSight(t *testing.T) {
	reader := &factsReader{facts: map[string]core.SightFacts{
		"mine":   {AssigneeID: "actor-t1"},
		"theirs": {AssigneeID: "someone"},
	}}
	h := NewHub()
	h.SetEventHomes(reader)
	narrowed := testActor("t1")
	narrowed.Sight = core.NewSight("t1", narrowed.ID, core.VisibilityAssigned)
	plain := testActor("t1")
	agent, person := newConn(narrowed, 8), newConn(plain, 8)
	for _, c := range []*wsConn{agent, person} {
		liveSub(c, "s1", core.EventFilter{})
		h.Register(c)
	}
	for i, task := range []string{"mine", "theirs", "gone", ""} {
		h.Broadcast(core.Event{Seq: int64(i + 1), TenantID: "t1", Type: core.EventTaskUpdated, TaskID: task})
	}
	if len(person.send) != 4 {
		t.Errorf("a connection no mode narrows got %d events, want 4", len(person.send))
	}
	var got []int64
	for len(agent.send) > 0 {
		got = append(got, (<-agent.send).Event.Seq)
	}
	if len(got) != 2 || got[0] != 1 || got[1] != 4 {
		t.Errorf("the assigned connection got events %v, want 1 and 4", got)
	}
	if reader.reads != 3 {
		t.Errorf("the hub read facts %d times, want once per task event", reader.reads)
	}
}
