// SPDX-License-Identifier: AGPL-3.0-or-later

package server

import (
	"context"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

func TestTheEventLogReadsTaskFactsInsideTheTenant(t *testing.T) {
	if _, err := (eventLog{}).TaskFacts(context.Background(), "t", []string{"x"}); !core.IsKind(err, core.KindInternal) {
		t.Errorf("an event log without a store: %v, want internal", err)
	}
	st := testStore(t)
	ctx := context.Background()
	tenant := core.Tenant{Key: "acme", Name: "Acme"}
	if err := st.Unscoped(ctx, func(u store.UnscopedTx) error { return u.CreateTenant(ctx, &tenant) }); err != nil {
		t.Fatal(err)
	}
	facts, err := eventLog{store: st}.TaskFacts(ctx, tenant.ID, []string{"no-such-task"})
	if err != nil || len(facts) != 0 {
		t.Errorf("facts of an unknown task = %v (%v), want none", facts, err)
	}
}
