// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The access explanation screen: the question, the verdict and the factors.
func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Access":                 "Accès",
		"Why can they see this?": "Pourquoi le voient-ils ?",
		"Ask whether a person, an agent or a token may read or change a task or project. The answer is the one the real request would get, with every grant, ceiling, mode and token setting that decided it.": "Demandez si une personne, un agent ou un jeton peut lire ou modifier une tâche ou un projet. La réponse est celle que la vraie requête obtiendrait, avec chaque droit, plafond, mode et réglage de jeton qui l'a décidée.",
		"The question":                      "La question",
		"Who":                               "Qui",
		"you; or a handle, or token:NAME":   "vous ; ou un identifiant, ou token:NOM",
		"Task or project":                   "Tâche ou projet",
		"a task reference or a project key": "une référence de tâche ou une clé de projet",
		"read":                              "lecture",
		"Explain":                           "Expliquer",
		"Anybody explains themselves. Explaining somebody else needs a tenant admin, a manager of the project, or the agent's owner, and is recorded in the activity log.": "Chacun peut expliquer son propre accès. Expliquer celui de quelqu'un d'autre demande un administrateur du tenant, un responsable du projet ou le propriétaire de l'agent, et est consigné dans le journal d'activité.",
		"No answer":           "Pas de réponse",
		"The answer":          "La réponse",
		"token %s":            "jeton %s",
		"Explained as %s.":    "Expliqué comme %s.",
		"Refused by %s":       "Refusé par %s",
		"Would change it":     "Le changerait",
		"from %s":             "depuis %s",
		"would change it: %s": "le changerait : %s",
		"verdict allowed":     "autorisé",
		"verdict refused":     "refusé",
		"verdict hidden":      "masqué",
		"outcome allows":      "autorise",
		"outcome passes":      "passe",
		"outcome refuses":     "refuse",
		"outcome notes":       "note",
		"outcome off":         "désactivé",
	})
}
