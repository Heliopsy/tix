// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// The kinds of record the activity filter offers, and its filter chip.
func init() {
	register(Bulgarian, map[string]string{
		"Project access":            "Достъп до проекти",
		"Field values":              "Стойности на полета",
		"Board views":               "Изгледи на таблото",
		"Invitations":               "Покани",
		"People and agents":         "Хора и агенти",
		"Second factors":            "Втори фактори",
		"Single sign-on identities": "Самоличности за единен вход",
		"Single sign-on providers":  "Доставчици на единен вход",
		"SCIM settings":             "Настройки на SCIM",
		"SCIM groups":               "SCIM групи",
		"App pairings":              "Сдвоявания с приложението",
		"Calendar feeds":            "Календарни емисии",
		"Sync sources":              "Източници за синхронизиране",
		"filter %s":                 "филтър %s",
	})
}
