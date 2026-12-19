// SPDX-License-Identifier: AGPL-3.0-or-later

package web

import "github.com/heliopsy/tix/internal/activity"

func init() {
	labelSets = append(labelSets, activity.Keys)
}
