// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// People and access on a project's settings. A tenant is an espace.
		"People and access":            "Personnes et accès",
		"Add access":                   "Ajouter un accès",
		"Add access to %s":             "Ajouter un accès à %s",
		"Person or group":              "Personne ou groupe",
		"Restricted":                   "Restreint",
		"Save restriction":             "Enregistrer la restriction",
		"Save access":                  "Enregistrer l'accès",
		"Remove access":                "Retirer l'accès",
		"Remove the grant of %s":       "Retirer l'accès de %s",
		"Remove the grant of %s?":      "Retirer l'accès de %s ?",
		"access saved":                 "accès enregistré",
		"access removed":               "accès retiré",
		"project restricted":           "projet restreint",
		"project opened to the tenant": "projet ouvert à tout l'espace",
		"A handle, or group:NAME for every member of a group.":                                                               "Un identifiant, ou group:NOM pour chaque membre d'un groupe.",
		"Only tenant admins and the people and groups below see this project.":                                               "Seuls les administrateurs de l'espace et les personnes et groupes ci-dessous voient ce projet.",
		"Everybody in the tenant sees this project, with what their tenant role allows unless a grant below says otherwise.": "Tout l'espace voit ce projet, avec ce que permet le rôle de chacun dans l'espace, sauf si un accès ci-dessous en dispose autrement.",
		"Nobody holds a grant on this project. Everybody's tenant role applies.":                                             "Personne n'a d'accès propre à ce projet. Le rôle de chacun dans l'espace s'applique.",
		"%s goes back to what their tenant role allows in %s, or loses sight of it while the project is restricted.":         "%s retrouve ce que son rôle dans l'espace permet dans %s, ou ne le voit plus tant que le projet est restreint.",
		"A grant gives one person, or every member of a group, a role in this project in place of what their tenant role gives them here: none, viewer, member, maintainer or manager. A grant can raise a tenant viewer as well as narrow a member.": "Un accès donne à une personne, ou à chaque membre d'un groupe, un rôle dans ce projet à la place de celui que lui donne son rôle dans l'espace : none, viewer, member, maintainer ou manager. Un accès peut élever un lecteur de l'espace comme restreindre un membre.",
		"Only tenant admins and the people and groups holding a grant on a restricted project see it. Everybody else in the tenant no longer finds it in lists, searches or the sidebar.":                                                             "Seuls les administrateurs de l'espace et les personnes et groupes ayant un accès à un projet restreint le voient. Les autres membres de l'espace ne le trouvent plus dans les listes, les recherches ni la barre latérale.",
	})
}
