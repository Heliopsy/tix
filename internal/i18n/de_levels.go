// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Task access levels: the level names, the picker, the ceiling fields and
// their messages.
func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"public":                                "öffentlich",
		"internal":                              "intern",
		"confidential":                          "vertraulich",
		"restricted":                            "eingeschränkt",
		"Access level":                          "Zugriffsstufe",
		"Access levels":                         "Zugriffsstufen",
		"Ceiling":                               "Obergrenze",
		"Ceiling of %s":                         "Obergrenze von %s",
		"Ceiling of the %s role":                "Obergrenze der Rolle %s",
		"ceilings saved":                        "Obergrenzen gespeichert",
		"default level saved":                   "Standardstufe gespeichert",
		"handle":                                "Kürzel",
		"Level of new tasks":                    "Stufe neuer Aufgaben",
		"no cap":                                "keine Obergrenze",
		"no owner, public tasks only":           "kein Besitzer, nur öffentliche Aufgaben",
		"Only %s tasks":                         "Nur Aufgaben der Stufe %s",
		"owner saved":                           "Besitzer gespeichert",
		"Reaches tasks up to this access level": "Erreicht Aufgaben bis zu dieser Zugriffsstufe",
		"Save ceilings":                         "Obergrenzen speichern",
		"Save level":                            "Stufe speichern",
		"Set":                                   "Setzen",
		"Set level":                             "Stufe setzen",
		"Set owner":                             "Besitzer setzen",
		"their own":                             "ihre eigene",
		"the role's":                            "die der Rolle",
		"unchanged":                             "unverändert",
		"up to %s":                              "bis %s",
		"Send this endpoint the task events this member may see":                                                                                                                                                  "Diesem Endpunkt die Aufgabenereignisse senden, die dieses Mitglied sehen darf",
		"Registered before endpoints had owners, so it is sent events about public tasks only until it is given one.":                                                                                             "Registriert, bevor Endpunkte Besitzer hatten, daher erhält er nur Ereignisse zu öffentlichen Aufgaben, bis er einen bekommt.",
		"Add :level after the role, as in contractors=member:internal, to give the group an access level ceiling as well. A person gets the highest ceiling their groups map, at every sign-in.":                  "Hängen Sie :stufe an die Rolle an, etwa contractors=member:internal, um der Gruppe auch eine Zugriffsobergrenze zu geben. Eine Person erhält bei jeder Anmeldung die höchste Obergrenze ihrer Gruppen.",
		"An endpoint is sent the task events its owner may see. One with no owner was registered before owners were recorded and is sent events about public tasks only, until it is given one.":                  "Ein Endpunkt erhält die Aufgabenereignisse, die sein Besitzer sehen darf. Einer ohne Besitzer wurde registriert, bevor Besitzer erfasst wurden, und erhält nur Ereignisse zu öffentlichen Aufgaben, bis er einen bekommt.",
		"A new task in this project gets this level unless whoever creates it picks another, lowered to what they can read. A reader whose ceiling is below a task's level does not find the task at all.":        "Eine neue Aufgabe in diesem Projekt erhält diese Stufe, sofern ihr Ersteller keine andere wählt, abgesenkt auf das, was er lesen darf. Wer eine Obergrenze unter der Stufe einer Aufgabe hat, findet die Aufgabe gar nicht.",
		"The highest access level the grant reaches in this project. Their own keeps the ceiling the person or group has anyway, and granting again keeps the ceiling a grant holds.":                             "Die höchste Zugriffsstufe, die die Freigabe in diesem Projekt erreicht. „Ihre eigene“ behält die Obergrenze, die die Person oder Gruppe ohnehin hat, und eine erneute Freigabe behält die Obergrenze einer Freigabe.",
		"The highest task access level each role reaches. A member's own ceiling, set in the Members table, replaces their role's, and a project grant can set another in one project. Admins reach every level.": "Die höchste Zugriffsstufe auf Aufgaben, die jede Rolle erreicht. Die eigene Obergrenze eines Mitglieds, gesetzt in der Tabelle Mitglieder, ersetzt die seiner Rolle, und eine Projektfreigabe kann in einem Projekt eine andere setzen. Admins erreichen jede Stufe.",
		"The highest task access level this token reaches, below whatever its actor reaches. Pick one below your own to keep an agent to the ordinary work of a project.":                                         "Die höchste Zugriffsstufe auf Aufgaben, die dieses Token erreicht, unterhalb dessen, was sein Akteur erreicht. Wählen Sie eine unter Ihrer eigenen, um einen Agenten auf die gewöhnliche Arbeit eines Projekts zu beschränken.",
		"ceiling saved": "Obergrenze gespeichert",
	})
}
