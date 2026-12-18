// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"States a new task may start in": "États dans lesquels une nouvelle tâche peut commencer",
		"any state":                      "n’importe quel état",
		"Keys separated by commas, such as triage, todo. A task created in any other state is refused, so work reaches done through the transitions below rather than being added there. The list has to include the initial state. Leave it empty to let a new task start in any state.": "Des clés séparées par des virgules, comme triage, todo. Une tâche créée dans un autre état est refusée, afin que le travail atteigne terminé par les transitions ci-dessous plutôt que d’y être ajouté directement. La liste doit contenir l’état initial. Laissez-la vide pour qu’une nouvelle tâche puisse commencer dans n’importe quel état.",
		"new tasks start in %s":         "les nouvelles tâches commencent dans %s",
		"no such state in this project": "ce projet n’a pas cet état",
	})
}
