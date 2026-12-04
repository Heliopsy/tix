// SPDX-License-Identifier: AGPL-3.0-or-later

package sshd

import (
	"testing"
	"time"
)

func TestRateIntervalIsTheGapBetweenRefills(t *testing.T) {
	tests := []struct {
		perHour int
		want    time.Duration
	}{
		{60, time.Minute},
		{3600, time.Second},
		{0, time.Hour},
		{-1, time.Hour},
	}
	for _, tc := range tests {
		if got := rateInterval(tc.perHour); got != tc.want {
			t.Errorf("rateInterval(%d) = %v, want %v", tc.perHour, got, tc.want)
		}
	}
}
