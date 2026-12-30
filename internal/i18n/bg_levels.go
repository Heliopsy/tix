// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

// Task access levels: the level names, the picker, the ceiling fields and
// their messages.
func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"public":                                "публично",
		"internal":                              "вътрешно",
		"confidential":                          "поверително",
		"restricted":                            "ограничено",
		"Access level":                          "Ниво на достъп",
		"Access levels":                         "Нива на достъп",
		"Ceiling":                               "Таван",
		"Ceiling of %s":                         "Таван на %s",
		"Ceiling of the %s role":                "Таван на ролята %s",
		"ceilings saved":                        "тавани запазени",
		"default level saved":                   "нивото по подразбиране е запазено",
		"handle":                                "потребителско име",
		"Level of new tasks":                    "Ниво на новите задачи",
		"no cap":                                "без таван",
		"no owner, public tasks only":           "без собственик, само публични задачи",
		"Only %s tasks":                         "Само задачи с ниво %s",
		"owner saved":                           "собственикът е запазен",
		"Reaches tasks up to this access level": "Достига задачи до това ниво на достъп",
		"Save ceilings":                         "Запази таваните",
		"Save level":                            "Запази нивото",
		"Set":                                   "Задай",
		"Set level":                             "Задай ниво",
		"Set owner":                             "Задай собственик",
		"their own":                             "собственият им",
		"the role's":                            "на ролята",
		"unchanged":                             "без промяна",
		"up to %s":                              "до %s",
		"Send this endpoint the task events this member may see":                                                                                                                                                  "Изпращай на тази крайна точка събитията за задачи, които този член може да вижда",
		"Registered before endpoints had owners, so it is sent events about public tasks only until it is given one.":                                                                                             "Регистрирана е преди крайните точки да имат собственици, затова получава събития само за публични задачи, докато не ѝ бъде даден собственик.",
		"Add :level after the role, as in contractors=member:internal, to give the group an access level ceiling as well. A person gets the highest ceiling their groups map, at every sign-in.":                  "Добавете :ниво след ролята, например contractors=member:internal, за да дадете на групата и таван на достъпа. Човек получава най-високия таван от групите си при всяко влизане.",
		"An endpoint is sent the task events its owner may see. One with no owner was registered before owners were recorded and is sent events about public tasks only, until it is given one.":                  "Крайната точка получава събитията за задачи, които собственикът ѝ може да вижда. Точка без собственик е регистрирана преди собствениците да се записват и получава събития само за публични задачи, докато не ѝ бъде даден собственик.",
		"A new task in this project gets this level unless whoever creates it picks another, lowered to what they can read. A reader whose ceiling is below a task's level does not find the task at all.":        "Нова задача в този проект получава това ниво, освен ако създателят ѝ не избере друго, понижено до това, което той може да чете. Читател, чийто таван е под нивото на задача, изобщо не я намира.",
		"The highest access level the grant reaches in this project. Their own keeps the ceiling the person or group has anyway, and granting again keeps the ceiling a grant holds.":                             "Най-високото ниво на достъп, което предоставянето достига в този проект. „Собственият им“ запазва тавана, който човекът или групата има и без това, а повторното предоставяне запазва тавана на предоставянето.",
		"The highest task access level each role reaches. A member's own ceiling, set in the Members table, replaces their role's, and a project grant can set another in one project. Admins reach every level.": "Най-високото ниво на достъп до задачи, което всяка роля достига. Собственият таван на член, зададен в таблицата Членове, замества този на ролята му, а предоставяне в проект може да зададе друг в този проект. Администраторите достигат всяко ниво.",
		"The highest task access level this token reaches, below whatever its actor reaches. Pick one below your own to keep an agent to the ordinary work of a project.":                                         "Най-високото ниво на достъп до задачи, което този токен достига, под това, което достига актьорът му. Изберете ниво под вашето, за да ограничите агент до обикновената работа в проект.",
		"ceiling saved": "таванът е запазен",
	})
}
