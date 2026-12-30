// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The access explanation screen: the question, the verdict and the factors.
func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Access":                 "Zugriff",
		"Why can they see this?": "Warum sehen sie das?",
		"Ask whether a person, an agent or a token may read or change a task or project. The answer is the one the real request would get, with every grant, ceiling, mode and token setting that decided it.": "Fragen Sie, ob eine Person, ein Agent oder ein Token eine Aufgabe oder ein Projekt lesen oder ändern darf. Die Antwort ist die, die die echte Anfrage bekäme, mit jeder Berechtigung, Obergrenze, jedem Modus und jeder Token-Einstellung, die sie entschieden haben.",
		"The question":                      "Die Frage",
		"Who":                               "Wer",
		"you; or a handle, or token:NAME":   "Sie; oder ein Handle, oder token:NAME",
		"Task or project":                   "Aufgabe oder Projekt",
		"a task reference or a project key": "eine Aufgabenreferenz oder ein Projektschlüssel",
		"read":                              "lesen",
		"Explain":                           "Erklären",
		"Anybody explains themselves. Explaining somebody else needs a tenant admin, a manager of the project, or the agent's owner, and is recorded in the activity log.": "Jeder kann den eigenen Zugriff erklären. Den Zugriff anderer zu erklären braucht einen Tenant-Admin, einen Manager des Projekts oder den Besitzer des Agenten und wird im Aktivitätsprotokoll festgehalten.",
		"No answer":           "Keine Antwort",
		"The answer":          "Die Antwort",
		"token %s":            "Token %s",
		"Explained as %s.":    "Erklärt als %s.",
		"Refused by %s":       "Abgelehnt durch %s",
		"Would change it":     "Würde es ändern",
		"from %s":             "aus %s",
		"would change it: %s": "würde es ändern: %s",
		"verdict allowed":     "erlaubt",
		"verdict refused":     "abgelehnt",
		"verdict hidden":      "verborgen",
		"outcome allows":      "erlaubt",
		"outcome passes":      "besteht",
		"outcome refuses":     "lehnt ab",
		"outcome notes":       "vermerkt",
		"outcome off":         "aus",
	})
}
