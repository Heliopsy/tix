// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Task access levels: the level names, the picker, the ceiling fields and
// their messages.
func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"public":                                "public",
		"internal":                              "interne",
		"confidential":                          "confidentiel",
		"restricted":                            "restreint",
		"Access level":                          "Niveau d'accès",
		"Access levels":                         "Niveaux d'accès",
		"Ceiling":                               "Plafond",
		"Ceiling of %s":                         "Plafond de %s",
		"Ceiling of the %s role":                "Plafond du rôle %s",
		"ceilings saved":                        "plafonds enregistrés",
		"default level saved":                   "niveau par défaut enregistré",
		"handle":                                "identifiant",
		"Level of new tasks":                    "Niveau des nouvelles tâches",
		"no cap":                                "sans plafond",
		"no owner, public tasks only":           "sans propriétaire, tâches publiques seulement",
		"Only %s tasks":                         "Seulement les tâches %s",
		"owner saved":                           "propriétaire enregistré",
		"Reaches tasks up to this access level": "Atteint les tâches jusqu'à ce niveau d'accès",
		"Save ceilings":                         "Enregistrer les plafonds",
		"Save level":                            "Enregistrer le niveau",
		"Set":                                   "Définir",
		"Set level":                             "Définir le niveau",
		"Set owner":                             "Définir le propriétaire",
		"their own":                             "le leur",
		"the role's":                            "celui du rôle",
		"unchanged":                             "inchangé",
		"up to %s":                              "jusqu'à %s",
		"Send this endpoint the task events this member may see":                                                                                                                                                  "Envoyer à ce point de terminaison les événements de tâches que ce membre peut voir",
		"Registered before endpoints had owners, so it is sent events about public tasks only until it is given one.":                                                                                             "Enregistré avant que les points de terminaison aient un propriétaire, il ne reçoit donc que les événements des tâches publiques jusqu'à ce qu'on lui en donne un.",
		"Add :level after the role, as in contractors=member:internal, to give the group an access level ceiling as well. A person gets the highest ceiling their groups map, at every sign-in.":                  "Ajoutez :niveau après le rôle, par exemple contractors=member:internal, pour donner aussi au groupe un plafond d'accès. Une personne reçoit le plafond le plus haut de ses groupes, à chaque connexion.",
		"An endpoint is sent the task events its owner may see. One with no owner was registered before owners were recorded and is sent events about public tasks only, until it is given one.":                  "Un point de terminaison reçoit les événements des tâches que son propriétaire peut voir. Celui qui n'a pas de propriétaire a été enregistré avant que les propriétaires soient enregistrés et ne reçoit que les événements des tâches publiques, jusqu'à ce qu'on lui en donne un.",
		"A new task in this project gets this level unless whoever creates it picks another, lowered to what they can read. A reader whose ceiling is below a task's level does not find the task at all.":        "Une nouvelle tâche de ce projet reçoit ce niveau sauf si son créateur en choisit un autre, abaissé à ce qu'il peut lire. Un lecteur dont le plafond est sous le niveau d'une tâche ne la trouve pas du tout.",
		"The highest access level the grant reaches in this project. Their own keeps the ceiling the person or group has anyway, and granting again keeps the ceiling a grant holds.":                             "Le niveau d'accès le plus haut que l'attribution atteint dans ce projet. « Le leur » garde le plafond que la personne ou le groupe a de toute façon, et attribuer à nouveau garde le plafond d'une attribution.",
		"The highest task access level each role reaches. A member's own ceiling, set in the Members table, replaces their role's, and a project grant can set another in one project. Admins reach every level.": "Le niveau d'accès aux tâches le plus haut que chaque rôle atteint. Le plafond propre d'un membre, défini dans le tableau Membres, remplace celui de son rôle, et une attribution de projet peut en définir un autre dans un projet. Les administrateurs atteignent tous les niveaux.",
		"The highest task access level this token reaches, below whatever its actor reaches. Pick one below your own to keep an agent to the ordinary work of a project.":                                         "Le niveau d'accès aux tâches le plus haut que ce jeton atteint, sous ce qu'atteint son acteur. Choisissez-en un sous le vôtre pour cantonner un agent au travail ordinaire d'un projet.",
		"ceiling saved": "plafond enregistré",
	})
}
