// SPDX-License-Identifier: AGPL-3.0-or-later

package ratelimit

import (
	"testing"
	"time"

	"github.com/heliopsy/tix/internal/clock"
)

func TestTheBucketEmptiesAndRefills(t *testing.T) {
	clk := clock.NewFakeAt()
	l := New(clk, 10*time.Second, 3, 10)
	for i := range 3 {
		if wait := l.Take("a"); wait != 0 {
			t.Fatalf("take %d waited %s, want none within the burst", i, wait)
		}
	}
	if wait := l.Take("a"); wait != 10*time.Second {
		t.Fatalf("an empty bucket waits %s, want 10s", wait)
	}
	if wait := l.Take("b"); wait != 0 {
		t.Fatalf("another key waited %s, want none", wait)
	}
	if wait := l.Take(""); wait != 0 {
		t.Fatalf("the empty key waited %s, want none", wait)
	}
	clk.Advance(10 * time.Second)
	if wait := l.Take("a"); wait != 0 {
		t.Fatalf("after a refill the key waited %s", wait)
	}
}

func TestTheMapStaysBounded(t *testing.T) {
	clk := clock.NewFakeAt()
	l := New(clk, time.Hour, 1, 2)
	for _, k := range []string{"a", "b", "c", "d"} {
		l.Take(k)
		clk.Advance(time.Second)
	}
	if n := len(l.buckets); n > 2 {
		t.Fatalf("tracking %d keys, want at most 2", n)
	}
}
