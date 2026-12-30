// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Agent visibility modes: the mode names, the pickers and their messages.
func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Visibility":           "Visibilité",
		"Visibility of %s":     "Visibilité de %s",
		"visibility grant":     "selon les droits",
		"visibility claimable": "à prendre uniquement",
		"visibility assigned":  "assignées uniquement",
		"visibility saved":     "visibilité enregistrée",
		"Sees only what this visibility mode allows": "Ne voit que ce que ce mode de visibilité permet",
		"A visibility mode keeps the agent to a slice of what its grants and ceilings allow. Under either narrow mode it still sees the tasks it holds a claim on and the tasks it created.":                                                                                                            "Un mode de visibilité limite l'agent à une partie de ce que ses droits et ses plafonds permettent. Dans les deux modes restreints, il voit toujours les tâches qu'il a prises et celles qu'il a créées.",
		"Grant sees whatever its grants and ceilings allow. Claimable sees only the tasks open to a claim right now, assigned only the tasks assigned to it. Under either narrow mode it also sees the tasks it holds a claim on and the tasks it created. An agent's mode and its token's both apply.": "« Selon les droits » voit tout ce que les droits et les plafonds permettent. « À prendre uniquement » ne voit que les tâches qui peuvent être prises maintenant, « assignées uniquement » que celles qui lui sont assignées. Dans les deux modes restreints, il voit aussi les tâches qu'il a prises et celles qu'il a créées. Le mode de l'agent et celui de son jeton s'appliquent tous les deux.",
	})
}
