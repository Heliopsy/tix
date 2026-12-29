// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Feature flags: the screen, its messages and the activity words.
func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Feature flags":              "Флагове на функции",
		"activity\x04a feature flag": "флаг на функция",
		"activity\x04feature flags":  "флагове на функции",
		"Feature flag set":           "Флаг на функция: задаване",
		"Feature flag unset":         "Флаг на функция: изчистване",
		"Flags":                      "Флагове",
		"Flag":                       "Флаг",
		"Stage":                      "Етап",
		"This tenant":                "Този тенант",
		"Turn on":                    "Включи",
		"set for this tenant":        "зададено за този тенант",
		"Use the server default":     "Използвай настройката на сървъра",
		"This version of tix declares no feature flags yet.": "Тази версия на tix още не обявява флагове на функции.",
		"A feature flag turns a newer part of tix on or off for this tenant. The server sets a default for every tenant; a setting here overrides it until it is cleared.": "Флагът на функция включва или изключва по-нова част от tix за този тенант. Сървърът задава стойност по подразбиране за всеки тенант; настройката тук я замества, докато не бъде изчистена.",
		"experimental":            "експериментален",
		"beta":                    "бета",
		"stable":                  "стабилен",
		"feature flag turned on":  "флагът е включен",
		"feature flag turned off": "флагът е изключен",
		"feature flag follows the instance default": "флагът следва настройката на сървъра",
	})
}
