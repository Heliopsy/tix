// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import (
	"testing"

	"github.com/heliopsy/tix/internal/activity"
)

// The API's display links and the Activity screen's are built by one
// package, which cannot import this one, so it keeps its own copy of the
// paths. They must stay the screens this package serves.
func TestActivityLinksAreTheWebRoutes(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct{ name, shared, web string }{
		{"tasks", activity.RouteTasks, RouteTasks},
		{"projects", activity.RouteProjects, RouteProjects},
		{"workflows", activity.RouteWorkflows, RouteWorkflows},
		{"tenant", activity.RouteTenant, RouteTenant},
		{"users", activity.RouteUsers, RouteUsers},
		{"activity", activity.RouteActivity, RouteActivity},
	} {
		if tc.shared != tc.web {
			t.Errorf("activity links %s to %q, the web serves it at %q", tc.name, tc.shared, tc.web)
		}
	}
}
