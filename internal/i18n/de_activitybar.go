// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The Activity screen's filter bar: Add filter, the presets, the pills and
// the time window.
func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"(excluded)":                   "(ausgeschlossen)",
		"(in force, choose to remove)": "(aktiv, zum Entfernen wählen)",
		"Add filter":                   "Filter hinzufügen",
		"Any time":                     "Jederzeit",
		"Custom range":                 "Eigener Zeitraum",
		"Exclude":                      "Ausschließen",
		"Exclude %s":                   "%s ausschließen",
		"Exclude instead":              "Stattdessen ausschließen",
		"Filter activity":              "Aktivität filtern",
		"Filter, for example actor:me kind:task since:7d": "Filter, zum Beispiel actor:me kind:task since:7d",
		"Include instead": "Stattdessen einschließen",
		"Last %s":         "Letzte %s",
		"Last 24 hours":   "Letzte 24 Stunden",
		"Last 30 days":    "Letzte 30 Tage",
		"Last 7 days":     "Letzte 7 Tage",
		"Last hour":       "Letzte Stunde",
		"Me":              "Ich",
		"Mine":            "Meine",
		"Nothing is shown until the filter reads. Fix the marked term, or start again.": "Nichts wird angezeigt, solange der Filter nicht lesbar ist. Korrigieren Sie den markierten Begriff oder fangen Sie neu an.",
		"Nothing recorded yet.": "Noch nichts aufgezeichnet.",
		"Only %s":               "Nur %s",
		"People only":           "Nur Menschen",
		"Person":                "Person",
		"Project %s":            "Projekt %s",
		"Quick filters":         "Schnellfilter",
		"Search filters":        "Filter durchsuchen",
		"Search people, projects, kinds, actions": "Personen, Projekte, Arten, Aktionen suchen",
		"Sections":                  "Abschnitte",
		"Settings and integrations": "Einstellungen und Integrationen",
		"Shift or Alt with Enter or a click excludes instead.": "Umschalt oder Alt mit Eingabe oder Klick schließt stattdessen aus.",
		"Since %s":          "Seit %s",
		"Stop excluding":    "Nicht mehr ausschließen",
		"Stop excluding %s": "%s nicht mehr ausschließen",
		"Surface":           "Oberfläche",
		"Term":              "Begriff",
		"Terms are combined: actor:me kind:task action:task.* project:web via:api token:ci since:30d until:7d. The same key twice means either, different keys mean both, and a leading - excludes a term. Bare words match anywhere in the row, including people's names and a task's comments.": "Begriffe werden kombiniert: actor:me kind:task action:task.* project:web via:api token:ci since:30d until:7d. Derselbe Schlüssel zweimal bedeutet eines von beiden, verschiedene Schlüssel bedeuten beides, und ein vorangestelltes - schließt einen Begriff aus. Freie Wörter treffen überall in der Zeile, auch Namen von Personen und Kommentare einer Aufgabe.",
		"Text":                                 "Text",
		"The term at fault is marked.":         "Der fehlerhafte Begriff ist markiert.",
		"This filter could not be applied: %s": "Dieser Filter kann nicht angewendet werden: %s",
		"Times are in your time zone.":         "Zeiten gelten in Ihrer Zeitzone.",
		"Try without %s":                       "Ohne %s versuchen",
		"Until":                                "Bis",
		"is":                                   "ist",
		"is not":                               "ist nicht",
	})
}
