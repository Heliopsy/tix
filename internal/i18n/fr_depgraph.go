// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Dependency graph": "Graphe des dépendances",
		"Every task this one waits on, through every step, is drawn to its left, and every task waiting on it to its right. An arrow runs from a task to the one waiting on it. Tasks you cannot read are left out.": "Chaque tâche que celle-ci attend, à travers toutes les étapes, est dessinée à sa gauche, et chaque tâche qui l’attend à sa droite. Une flèche va d’une tâche vers celle qui l’attend. Les tâches que vous ne pouvez pas lire sont omises.",
		"Back to %s": "Retour à %s",
		"This task waits on nothing, and nothing waits on it.":                       "Cette tâche n’attend rien, et rien ne l’attend.",
		"More tasks are connected than can be drawn; only the %d nearest are shown.": "Plus de tâches sont liées qu’il n’est possible d’en dessiner ; seules les %d plus proches sont affichées.",
		"What this task waits on":                                                    "Ce que cette tâche attend",
		"What waits on this task":                                                    "Ce qui attend cette tâche",
		"waiting":                                                                    "en attente",
		"Dependencies in the graph":                                                  "Dépendances du graphe",
		"waits on":                                                                   "attend",
		"Dependency graph of %s":                                                     "Graphe des dépendances de %s",
		"Everything this task waits on and everything waiting on it":                 "Tout ce que cette tâche attend et tout ce qui l’attend",
		"Graph": "Graphe",
	})
}
