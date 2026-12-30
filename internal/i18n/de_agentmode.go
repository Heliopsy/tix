// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Agent visibility modes: the mode names, the pickers and their messages.
func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Visibility":           "Sichtbarkeit",
		"Visibility of %s":     "Sichtbarkeit von %s",
		"visibility grant":     "nach Berechtigung",
		"visibility claimable": "nur übernehmbare",
		"visibility assigned":  "nur zugewiesene",
		"visibility saved":     "Sichtbarkeit gespeichert",
		"Sees only what this visibility mode allows": "Sieht nur, was dieser Sichtbarkeitsmodus erlaubt",
		"A visibility mode keeps the agent to a slice of what its grants and ceilings allow. Under either narrow mode it still sees the tasks it holds a claim on and the tasks it created.":                                                                                                            "Ein Sichtbarkeitsmodus beschränkt den Agenten auf einen Teil dessen, was seine Berechtigungen und Obergrenzen erlauben. In beiden engen Modi sieht er weiterhin die Aufgaben, die er übernommen hat, und die Aufgaben, die er angelegt hat.",
		"Grant sees whatever its grants and ceilings allow. Claimable sees only the tasks open to a claim right now, assigned only the tasks assigned to it. Under either narrow mode it also sees the tasks it holds a claim on and the tasks it created. An agent's mode and its token's both apply.": "„Nach Berechtigung“ sieht alles, was Berechtigungen und Obergrenzen erlauben. „Nur übernehmbare“ sieht nur die Aufgaben, die gerade übernommen werden können, „nur zugewiesene“ nur die ihm zugewiesenen. In beiden engen Modi sieht er auch die Aufgaben, die er übernommen oder angelegt hat. Der Modus des Agenten und der seines Tokens gelten beide.",
	})
}
