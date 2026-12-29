// SPDX-License-Identifier: AGPL-3.0-or-later

package postgres

import (
	"context"
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/store"
)

func TestFeatureOverridesRoundTripInOneTenant(t *testing.T) {
	ctx := context.Background()
	s, clk := newStore(t)
	acme := seed(t, s, clk, "acme")
	other := seed(t, s, clk, "other")
	put := func(f fixture, name core.Feature, on bool) {
		t.Helper()
		if err := s.Update(ctx, f.scope, func(tx store.Tx) error {
			return tx.PutFeatureOverride(ctx, &core.FeatureOverride{Name: name, Enabled: on, UpdatedBy: f.actor.ID})
		}); err != nil {
			t.Fatalf("putting %s: %v", name, err)
		}
	}
	list := func(f fixture) []core.FeatureOverride {
		t.Helper()
		var out []core.FeatureOverride
		if err := s.View(ctx, f.scope, func(tx store.Tx) error {
			var err error
			out, err = tx.ListFeatureOverrides(ctx)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		return out
	}

	put(acme, "beta-thing", true)
	put(acme, "alpha-thing", false)
	clk.Advance(time.Minute)
	put(acme, "beta-thing", false)
	got := list(acme)
	if len(got) != 2 || got[0].Name != "alpha-thing" || got[1].Name != "beta-thing" {
		t.Fatalf("overrides = %+v, want alpha-thing then beta-thing", got)
	}
	if got[1].Enabled || got[1].UpdatedBy != acme.actor.ID || got[1].UpdatedAt.Sub(clk.Now()).Abs() > time.Millisecond {
		t.Errorf("replaced override = %+v, want off by %s at %s", got[1], acme.actor.ID, clk.Now())
	}
	if theirs := list(other); len(theirs) != 0 {
		t.Errorf("another tenant reads %+v", theirs)
	}

	for _, want := range []bool{true, false} {
		var removed bool
		if err := s.Update(ctx, acme.scope, func(tx store.Tx) error {
			var err error
			removed, err = tx.DeleteFeatureOverride(ctx, "beta-thing")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if removed != want {
			t.Errorf("delete reported %v, want %v", removed, want)
		}
	}
	if got := list(acme); len(got) != 1 || got[0].Name != "alpha-thing" {
		t.Errorf("after delete = %+v", got)
	}
}
