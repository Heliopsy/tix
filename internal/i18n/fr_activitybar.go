// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The Activity screen's filter bar: Add filter, the presets, the pills and
// the time window.
func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"(excluded)":                   "(exclu)",
		"(in force, choose to remove)": "(actif, choisir pour retirer)",
		"Add filter":                   "Ajouter un filtre",
		"Any time":                     "Toute période",
		"Custom range":                 "Période choisie",
		"Exclude":                      "Exclure",
		"Exclude %s":                   "Exclure %s",
		"Exclude instead":              "Exclure plutôt",
		"Filter activity":              "Filtrer l’activité",
		"Filter, for example actor:me kind:task since:7d": "Filtre, par exemple actor:me kind:task since:7d",
		"Include instead": "Inclure plutôt",
		"Last %s":         "Derniers %s",
		"Last 24 hours":   "Dernières 24 heures",
		"Last 30 days":    "30 derniers jours",
		"Last 7 days":     "7 derniers jours",
		"Last hour":       "Dernière heure",
		"Me":              "Moi",
		"Mine":            "Les miennes",
		"Nothing is shown until the filter reads. Fix the marked term, or start again.": "Rien ne s’affiche tant que le filtre n’est pas lisible. Corrigez le terme signalé ou recommencez.",
		"Nothing recorded yet.": "Rien d’enregistré pour l’instant.",
		"Only %s":               "Seulement %s",
		"People only":           "Personnes seulement",
		"Person":                "Personne",
		"Project %s":            "Projet %s",
		"Quick filters":         "Filtres rapides",
		"Search filters":        "Chercher un filtre",
		"Search people, projects, kinds, actions": "Chercher personnes, projets, types, actions",
		"Sections":                  "Sections",
		"Settings and integrations": "Réglages et intégrations",
		"Shift or Alt with Enter or a click excludes instead.": "Maj ou Alt avec Entrée ou un clic exclut à la place.",
		"Since %s":          "Depuis %s",
		"Stop excluding":    "Ne plus exclure",
		"Stop excluding %s": "Ne plus exclure %s",
		"Surface":           "Surface",
		"Term":              "Terme",
		"Terms are combined: actor:me kind:task action:task.* project:web via:api token:ci since:30d until:7d. The same key twice means either, different keys mean both, and a leading - excludes a term. Bare words match anywhere in the row, including people's names and a task's comments.": "Les termes se combinent : actor:me kind:task action:task.* project:web via:api token:ci since:30d until:7d. La même clé deux fois veut dire l’un ou l’autre, des clés différentes veulent dire les deux, et un - devant exclut un terme. Les mots seuls cherchent partout dans la ligne, noms des personnes et commentaires d’une tâche compris.",
		"Text":                                 "Texte",
		"The term at fault is marked.":         "Le terme en cause est signalé.",
		"This filter could not be applied: %s": "Ce filtre ne peut pas être appliqué : %s",
		"Times are in your time zone.":         "Les heures sont dans votre fuseau horaire.",
		"Try without %s":                       "Essayer sans %s",
		"Until":                                "Jusqu’à",
		"is":                                   "est",
		"is not":                               "n’est pas",
	})
}
