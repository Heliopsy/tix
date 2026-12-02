// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Dependency graph": "Abhängigkeitsgraph",
		"Every task this one waits on, through every step, is drawn to its left, and every task waiting on it to its right. An arrow runs from a task to the one waiting on it. Tasks you cannot read are left out.": "Jede Aufgabe, auf die diese wartet, über alle Stufen, steht links von ihr, und jede Aufgabe, die auf sie wartet, rechts. Ein Pfeil führt von einer Aufgabe zu der, die auf sie wartet. Aufgaben, die Sie nicht lesen dürfen, fehlen.",
		"Back to %s": "Zurück zu %s",
		"This task waits on nothing, and nothing waits on it.":                       "Diese Aufgabe wartet auf nichts, und nichts wartet auf sie.",
		"More tasks are connected than can be drawn; only the %d nearest are shown.": "Es hängen mehr Aufgaben zusammen, als gezeichnet werden können; nur die %d nächsten werden gezeigt.",
		"What this task waits on":                                                    "Worauf diese Aufgabe wartet",
		"What waits on this task":                                                    "Was auf diese Aufgabe wartet",
		"waiting":                                                                    "wartet",
		"Dependencies in the graph":                                                  "Abhängigkeiten im Graphen",
		"waits on":                                                                   "wartet auf",
		"Dependency graph of %s":                                                     "Abhängigkeitsgraph von %s",
		"Everything this task waits on and everything waiting on it":                 "Alles, worauf diese Aufgabe wartet, und alles, was auf sie wartet",
		"Graph": "Graph",
	})
}
