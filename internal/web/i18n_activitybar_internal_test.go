// SPDX-License-Identifier: AGPL-3.0-or-later

package web

func init() {
	labelSets = append(labelSets, func() []string {
		out := []string{"Mine", "People only", "Today", "This week", "Project %s", "Me", "Any time",
			"Since %s", "Until %s", "Last %s", "Custom range", "Term"}
		for _, l := range activityKeyLabels {
			if l[0] != "" {
				out = append(out, l[0])
			}
		}
		for _, g := range activityKindGroups {
			out = append(out, g.Label)
		}
		for _, a := range activityAges {
			out = append(out, a.Say)
		}
		for _, s := range (activityVocab{}).menu(activityQuery{}) {
			out = append(out, s.Label)
		}
		return out
	})
}
