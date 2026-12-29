// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Feature flags: the screen, its messages and the activity words.
func init() {
	register(German, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Feature flags":              "Feature-Flags",
		"activity\x04a feature flag": "ein Feature-Flag",
		"activity\x04feature flags":  "Feature-Flags",
		"Feature flag set":           "Feature-Flag: setzen",
		"Feature flag unset":         "Feature-Flag: zurücksetzen",
		"Flags":                      "Flags",
		"Flag":                       "Flag",
		"Stage":                      "Stufe",
		"This tenant":                "Dieser Mandant",
		"Turn on":                    "Einschalten",
		"set for this tenant":        "für diesen Mandanten gesetzt",
		"Use the server default":     "Server-Standard verwenden",
		"This version of tix declares no feature flags yet.": "Diese Version von tix deklariert noch keine Feature-Flags.",
		"A feature flag turns a newer part of tix on or off for this tenant. The server sets a default for every tenant; a setting here overrides it until it is cleared.": "Ein Feature-Flag schaltet einen neueren Teil von tix für diesen Mandanten ein oder aus. Der Server legt für jeden Mandanten einen Standard fest; eine Einstellung hier überschreibt ihn, bis sie zurückgesetzt wird.",
		"experimental":            "experimentell",
		"beta":                    "Beta",
		"stable":                  "stabil",
		"feature flag turned on":  "Feature-Flag eingeschaltet",
		"feature flag turned off": "Feature-Flag ausgeschaltet",
		"feature flag follows the instance default": "Feature-Flag folgt dem Server-Standard",
	})
}
