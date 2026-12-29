// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Feature flags: the screen, its messages and the activity words.
func init() {
	register(French, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Feature flags":              "Drapeaux de fonctionnalité",
		"activity\x04a feature flag": "un drapeau de fonctionnalité",
		"activity\x04feature flags":  "drapeaux de fonctionnalité",
		"Feature flag set":           "Drapeau de fonctionnalité : définition",
		"Feature flag unset":         "Drapeau de fonctionnalité : effacement",
		"Flags":                      "Drapeaux",
		"Flag":                       "Drapeau",
		"Stage":                      "Stade",
		"This tenant":                "Cet espace",
		"Turn on":                    "Activer",
		"set for this tenant":        "défini pour cet espace",
		"Use the server default":     "Utiliser la valeur du serveur",
		"This version of tix declares no feature flags yet.": "Cette version de tix ne déclare encore aucun drapeau de fonctionnalité.",
		"A feature flag turns a newer part of tix on or off for this tenant. The server sets a default for every tenant; a setting here overrides it until it is cleared.": "Un drapeau de fonctionnalité active ou désactive une partie plus récente de tix pour cet espace. Le serveur fixe une valeur par défaut pour chaque espace ; un réglage ici la remplace jusqu’à ce qu’il soit effacé.",
		"experimental":            "expérimental",
		"beta":                    "bêta",
		"stable":                  "stable",
		"feature flag turned on":  "drapeau activé",
		"feature flag turned off": "drapeau désactivé",
		"feature flag follows the instance default": "le drapeau suit la valeur du serveur",
	})
}
