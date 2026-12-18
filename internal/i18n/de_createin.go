// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"States a new task may start in": "Zustände, in denen eine neue Aufgabe beginnen darf",
		"any state":                      "jeder Zustand",
		"Keys separated by commas, such as triage, todo. A task created in any other state is refused, so work reaches done through the transitions below rather than being added there. The list has to include the initial state. Leave it empty to let a new task start in any state.": "Schlüssel durch Kommas getrennt, etwa triage, todo. Eine Aufgabe, die in einem anderen Zustand angelegt wird, wird abgelehnt, damit Arbeit über die Übergänge unten zu erledigt gelangt, statt dort angelegt zu werden. Die Liste muss den Anfangszustand enthalten. Leer lassen, damit eine neue Aufgabe in jedem Zustand beginnen darf.",
		"new tasks start in %s":         "neue Aufgaben beginnen in %s",
		"no such state in this project": "dieses Projekt hat keinen solchen Zustand",
	})
}
