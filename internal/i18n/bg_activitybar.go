// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The Activity screen's filter bar: Add filter, the presets, the pills and
// the time window.
func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"(excluded)":                   "(изключено)",
		"(in force, choose to remove)": "(в сила, изберете, за да го махнете)",
		"Add filter":                   "Добави филтър",
		"Any time":                     "По всяко време",
		"Custom range":                 "Избран период",
		"Exclude":                      "Изключи",
		"Exclude %s":                   "Изключи %s",
		"Exclude instead":              "Изключи вместо това",
		"Filter activity":              "Филтриране на активността",
		"Filter, for example actor:me kind:task since:7d": "Филтър, например actor:me kind:task since:7d",
		"Include instead": "Включи вместо това",
		"Last %s":         "Последните %s",
		"Last 24 hours":   "Последните 24 часа",
		"Last 30 days":    "Последните 30 дни",
		"Last 7 days":     "Последните 7 дни",
		"Last hour":       "Последния час",
		"Me":              "Аз",
		"Mine":            "Моите",
		"Nothing is shown until the filter reads. Fix the marked term, or start again.": "Нищо не се показва, докато филтърът не се прочете. Поправете отбелязания израз или започнете отначало.",
		"Nothing recorded yet.": "Още няма записи.",
		"Only %s":               "Само %s",
		"People only":           "Само хора",
		"Person":                "Човек",
		"Project %s":            "Проект %s",
		"Quick filters":         "Бързи филтри",
		"Search filters":        "Търсене във филтрите",
		"Search people, projects, kinds, actions": "Търсете хора, проекти, видове, действия",
		"Sections":                  "Раздели",
		"Settings and integrations": "Настройки и интеграции",
		"Shift or Alt with Enter or a click excludes instead.": "Shift или Alt с Enter или щракване изключва вместо това.",
		"Since %s":          "От %s",
		"Stop excluding":    "Спри изключването",
		"Stop excluding %s": "Спри изключването на %s",
		"Surface":           "Повърхност",
		"Term":              "Израз",
		"Terms are combined: actor:me kind:task action:task.* project:web via:api token:ci since:30d until:7d. The same key twice means either, different keys mean both, and a leading - excludes a term. Bare words match anywhere in the row, including people's names and a task's comments.": "Изразите се комбинират: actor:me kind:task action:task.* project:web via:api token:ci since:30d until:7d. Един и същ ключ два пъти означава кое да е от двете, различни ключове означават и двете, а водещо - изключва израза. Свободните думи съвпадат навсякъде в реда, включително с имената на хората и коментарите на задачата.",
		"Text":                                 "Текст",
		"The term at fault is marked.":         "Сгрешеният израз е отбелязан.",
		"This filter could not be applied: %s": "Този филтър не може да се приложи: %s",
		"Times are in your time zone.":         "Времената са във вашата часова зона.",
		"Try without %s":                       "Опитайте без %s",
		"Until":                                "До",
		"is":                                   "е",
		"is not":                               "не е",
	})
}
