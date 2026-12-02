// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"Dependency graph": "Граф на зависимостите",
		"Every task this one waits on, through every step, is drawn to its left, and every task waiting on it to its right. An arrow runs from a task to the one waiting on it. Tasks you cannot read are left out.": "Всяка задача, която тази чака, през всяка стъпка, е отляво, а всяка задача, която чака нея, е отдясно. Стрелката води от задача към тази, която я чака. Задачите, които не можете да четете, са пропуснати.",
		"Back to %s": "Обратно към %s",
		"This task waits on nothing, and nothing waits on it.":                       "Тази задача не чака нищо и нищо не я чака.",
		"More tasks are connected than can be drawn; only the %d nearest are shown.": "Свързани са повече задачи, отколкото може да се начертаят; показани са само %d най-близки.",
		"What this task waits on":                                                    "Какво чака тази задача",
		"What waits on this task":                                                    "Какво чака тази задача да приключи",
		"waiting":                                                                    "чака",
		"Dependencies in the graph":                                                  "Зависимости в графа",
		"waits on":                                                                   "чака",
		"Dependency graph of %s":                                                     "Граф на зависимостите на %s",
		"Everything this task waits on and everything waiting on it":                 "Всичко, което тази задача чака, и всичко, което я чака",
		"Graph": "Граф",
	})
}
