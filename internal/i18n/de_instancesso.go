// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Instance sign-in providers: the screens, their messages and the activity words.
func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Instance sign-in providers":               "Anmeldeanbieter der Instanz",
		"activity\x04an instance sign-in provider": "einen Anmeldeanbieter der Instanz",
		"activity\x04instance sign-in providers":   "Anmeldeanbieter der Instanz",
		"SSO instance create":                      "Instanz-Anbieter: anlegen",
		"SSO instance update":                      "Instanz-Anbieter: aktualisieren",
		"SSO instance delete":                      "Instanz-Anbieter: löschen",
		"SSO instance opt in":                      "Instanz-Anbieter: beitreten",
		"SSO instance mapping":                     "Instanz-Anbieter: Gruppenzuordnung",
		"SSO instance opt out":                     "Instanz-Anbieter: austreten",
		"Add :level after the role, as in contractors=member:internal, to give the group an access level ceiling as well.": "Hängen Sie :Stufe an die Rolle an, etwa contractors=member:internal, um der Gruppe auch eine Obergrenze der Zugriffsstufe zu geben.",
		"Add an instance provider": "Instanz-Anbieter hinzufügen",
		"An OIDC or GitHub provider defined once for every tenant. A tenant with the instance-sso flag on opts in on its Single sign-on screen and maps the provider's groups to its own roles, ceilings and project grants.": "Ein OIDC- oder GitHub-Anbieter, einmal für alle Mandanten festgelegt. Ein Mandant mit eingeschaltetem Flag instance-sso tritt auf seiner Single-Sign-on-Seite bei und ordnet die Gruppen des Anbieters eigenen Rollen, Obergrenzen und Projektrechten zu.",
		"Edit the opt-in to %s":                      "Beitritt zu %s bearbeiten",
		"Every tenant configures its own providers.": "Jeder Mandant richtet seine eigenen Anbieter ein.",
		"Every tenant that opted in is opted out first: sign-ins through it stop, the roles its mappings set go back and the ceilings and project grants they wrote are cleared, each recorded in that tenant's audit log.": "Zuerst tritt jeder beigetretene Mandant aus: Anmeldungen darüber enden, die von den Zuordnungen gesetzten Rollen werden zurückgesetzt und die geschriebenen Obergrenzen und Projektrechte entfernt, jeweils im Prüfprotokoll des Mandanten vermerkt.",
		"Groups to project grants": "Gruppen zu Projektrechten",
		"Instance providers":       "Instanz-Anbieter",
		"No instance providers":    "Keine Instanz-Anbieter",
		"One group=project:role per line, for example eng=web:member, or eng=web:member:internal with a ceiling. A person in the group gets that grant on the project at every sign-in here, and loses it when they leave the group. A grant set by hand is never replaced.": "Eine Zeile Gruppe=Projekt:Rolle, etwa eng=web:member, oder eng=web:member:internal mit Obergrenze. Wer in der Gruppe ist, erhält dieses Recht am Projekt bei jeder Anmeldung hier und verliert es beim Verlassen der Gruppe. Ein von Hand gesetztes Recht wird nie ersetzt.",
		"One group=role per line, for example corp-admins=admin. A person in a mapped group gets the highest role mapped, at every sign-in here. A role set by hand is never replaced.":                                                                                      "Eine Zeile Gruppe=Rolle, etwa corp-admins=admin. Wer in einer zugeordneten Gruppe ist, erhält bei jeder Anmeldung hier die höchste zugeordnete Rolle. Eine von Hand gesetzte Rolle wird nie ersetzt.",
		"Opt in":         "Beitreten",
		"Opt in to %s":   "%s beitreten",
		"Opt out of %s":  "Aus %s austreten",
		"Opt out of %s?": "Aus %s austreten?",
		"Providers the instance operator defines once for every tenant. Opting in adds one as a Sign in with button here, and this tenant alone decides what its groups mean: roles, ceilings and project grants. No other tenant sees this tenant's opt-in or mapping.": "Anbieter, die der Betreiber der Instanz einmal für alle Mandanten festlegt. Ein Beitritt fügt hier eine Schaltfläche zum Anmelden hinzu, und nur dieser Mandant entscheidet, was die Gruppen bedeuten: Rollen, Obergrenzen und Projektrechte. Kein anderer Mandant sieht diesen Beitritt oder seine Zuordnung.",
		"Register this address as the redirect URL, and the same path on every tenant domain that will use the provider:":                                                                                                                                                "Tragen Sie diese Adresse als Weiterleitungs-URL ein, und denselben Pfad auf jeder Mandanten-Domain, die den Anbieter nutzt:",
		"Register this tenant's redirect URL with the provider too, if the instance operator has not:":                                                                                                                                                                   "Tragen Sie auch die Weiterleitungs-URL dieses Mandanten beim Anbieter ein, falls der Betreiber das nicht getan hat:",
		"Save opt-in": "Beitritt speichern",
		"Sealed with the server's key as soon as it is saved and never shown again, to tenants least of all. Leave it blank when editing to keep the stored one.": "Wird beim Speichern mit dem Schlüssel des Servers versiegelt und nie wieder angezeigt, Mandanten schon gar nicht. Beim Bearbeiten leer lassen, um das gespeicherte zu behalten.",
		"Second factor amr or acr values, comma separated": "amr- oder acr-Werte für den zweiten Faktor, durch Kommas getrennt",
		"Sign-ins through it stop at once. Every role its mapping set goes back to the role held before, and every ceiling and project grant it wrote is cleared. Roles, ceilings and grants set by hand stay.": "Anmeldungen darüber enden sofort. Jede von der Zuordnung gesetzte Rolle kehrt zur vorherigen zurück, und jede geschriebene Obergrenze und jedes Projektrecht wird entfernt. Von Hand gesetzte Rollen, Obergrenzen und Rechte bleiben.",
		"The instance operator has not defined any providers for tenants to opt in to.": "Der Betreiber der Instanz hat keine Anbieter festgelegt, denen Mandanten beitreten können.",
		"instance provider added":            "Instanz-Anbieter hinzugefügt",
		"instance provider opt-in saved":     "Beitritt gespeichert",
		"instance provider removed":          "Instanz-Anbieter entfernt",
		"instance provider saved":            "Instanz-Anbieter gespeichert",
		"not opted in":                       "nicht beigetreten",
		"opted in":                           "beigetreten",
		"opted out of the instance provider": "aus dem Instanz-Anbieter ausgetreten",
	})
}
