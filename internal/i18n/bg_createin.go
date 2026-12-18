// SPDX-License-Identifier: AGPL-3.0-or-later

package i18n

func init() {
	register(Bulgarian, map[string]string{ // #nosec G101 -- interface text keyed by its English, not credentials
		"States a new task may start in": "Състояния, в които може да започне нова задача",
		"any state":                      "всяко състояние",
		"Keys separated by commas, such as triage, todo. A task created in any other state is refused, so work reaches done through the transitions below rather than being added there. The list has to include the initial state. Leave it empty to let a new task start in any state.": "Ключове, разделени със запетаи, например triage, todo. Задача, създадена в друго състояние, се отказва, така че работата стига до готово през преходите по-долу, а не като се добави направо там. Списъкът трябва да включва началното състояние. Оставете го празно, за да може нова задача да започне във всяко състояние.",
		"new tasks start in %s":         "новите задачи започват в %s",
		"no such state in this project": "проектът няма такова състояние",
	})
}
