// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		// People and access on a project's settings.
		"People and access":            "Хора и достъп",
		"Add access":                   "Добави достъп",
		"Add access to %s":             "Добавяне на достъп до %s",
		"Person or group":              "Човек или група",
		"Restricted":                   "Ограничен",
		"Save restriction":             "Запази ограничението",
		"Save access":                  "Запази достъпа",
		"Remove access":                "Премахни достъпа",
		"Remove the grant of %s":       "Премахни правата на %s",
		"Remove the grant of %s?":      "Да се премахнат ли правата на %s?",
		"access saved":                 "достъпът е запазен",
		"access removed":               "достъпът е премахнат",
		"project restricted":           "проектът е ограничен",
		"project opened to the tenant": "проектът е отворен за целия тенант",
		"A handle, or group:NAME for every member of a group.":                                                               "Псевдоним или group:ИМЕ за всеки член на група.",
		"Only tenant admins and the people and groups below see this project.":                                               "Само администраторите на тенанта и хората и групите по-долу виждат този проект.",
		"Everybody in the tenant sees this project, with what their tenant role allows unless a grant below says otherwise.": "Всички в тенанта виждат този проект, с това, което ролята им в тенанта позволява, освен ако правата по-долу не казват друго.",
		"Nobody holds a grant on this project. Everybody's tenant role applies.":                                             "Никой няма права в този проект. Важи ролята на всеки в тенанта.",
		"%s goes back to what their tenant role allows in %s, or loses sight of it while the project is restricted.":         "%s се връща към това, което ролята в тенанта позволява в %s, или престава да го вижда, докато проектът е ограничен.",
		"A grant gives one person, or every member of a group, a role in this project in place of what their tenant role gives them here: none, viewer, member, maintainer or manager. A grant can raise a tenant viewer as well as narrow a member.": "Правата дават на един човек или на всеки член на група роля в този проект вместо тази, която ролята в тенанта им дава тук: none, viewer, member, maintainer или manager. Правата могат да повишат зрител в тенанта, както и да ограничат член.",
		"Only tenant admins and the people and groups holding a grant on a restricted project see it. Everybody else in the tenant no longer finds it in lists, searches or the sidebar.":                                                             "Ограничен проект виждат само администраторите на тенанта и хората и групите с права в него. Всички останали в тенанта вече не го намират в списъци, търсения и страничната лента.",
	})
}
