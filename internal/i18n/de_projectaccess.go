// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// People and access on a project's settings.
		"People and access":            "Personen und Zugriff",
		"Add access":                   "Zugriff hinzufügen",
		"Add access to %s":             "Zugriff auf %s hinzufügen",
		"Person or group":              "Person oder Gruppe",
		"Restricted":                   "Eingeschränkt",
		"Save restriction":             "Einschränkung speichern",
		"Save access":                  "Zugriff speichern",
		"Remove access":                "Zugriff entfernen",
		"Remove the grant of %s":       "Freigabe für %s entfernen",
		"Remove the grant of %s?":      "Freigabe für %s entfernen?",
		"access saved":                 "Zugriff gespeichert",
		"access removed":               "Zugriff entfernt",
		"project restricted":           "Projekt eingeschränkt",
		"project opened to the tenant": "Projekt für den ganzen Mandanten geöffnet",
		"A handle, or group:NAME for every member of a group.":                                                               "Ein Handle, oder group:NAME für jedes Mitglied einer Gruppe.",
		"Only tenant admins and the people and groups below see this project.":                                               "Nur Mandantenadmins und die Personen und Gruppen unten sehen dieses Projekt.",
		"Everybody in the tenant sees this project, with what their tenant role allows unless a grant below says otherwise.": "Alle im Mandanten sehen dieses Projekt, mit dem, was ihre Mandantenrolle erlaubt, sofern eine Freigabe unten nichts anderes sagt.",
		"Nobody holds a grant on this project. Everybody's tenant role applies.":                                             "Niemand hat eine Freigabe für dieses Projekt. Es gilt jeweils die Mandantenrolle.",
		"%s goes back to what their tenant role allows in %s, or loses sight of it while the project is restricted.":         "%s erhält wieder, was die Mandantenrolle in %s erlaubt, oder sieht es nicht mehr, solange das Projekt eingeschränkt ist.",
		"A grant gives one person, or every member of a group, a role in this project in place of what their tenant role gives them here: none, viewer, member, maintainer or manager. A grant can raise a tenant viewer as well as narrow a member.": "Eine Freigabe gibt einer Person oder jedem Mitglied einer Gruppe eine Rolle in diesem Projekt anstelle dessen, was ihre Mandantenrolle hier gibt: none, viewer, member, maintainer oder manager. Eine Freigabe kann einen Betrachter des Mandanten erweitern wie auch ein Mitglied einschränken.",
		"Only tenant admins and the people and groups holding a grant on a restricted project see it. Everybody else in the tenant no longer finds it in lists, searches or the sidebar.":                                                             "Ein eingeschränktes Projekt sehen nur Mandantenadmins und die Personen und Gruppen mit einer Freigabe darauf. Alle anderen im Mandanten finden es nicht mehr in Listen, Suchen oder der Seitenleiste.",
	})
}
