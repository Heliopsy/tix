// SPDX-License-Identifier: AGPL-3.0-or-later

package taskio

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

// taskwarriorDate is the one date layout the Taskwarrior JSON format allows.
const taskwarriorDate = "20060102T150405Z"

// isTaskwarrior reports whether a record carries the four fields every
// Taskwarrior task has.
func isTaskwarrior(obj *object) bool {
	for _, k := range []string{"uuid", "description", "status", "entry"} {
		if _, ok := obj.vals[k]; !ok {
			return false
		}
	}
	return true
}

var taskwarriorPriorities = map[string]string{"H": "high", "M": "medium", "L": "low"}

// shapeTaskwarrior rewrites the fields of a Taskwarrior task that do not read
// as they are, and returns why the row is skipped when it is a recurring
// template: its pending instance carries the series instead.
func shapeTaskwarrior(obj *object) string {
	status, _ := obj.vals["status"].(string)
	if status == "pending" && cellText(obj.vals["start"]) != "" {
		obj.vals["status"] = "active"
	}
	if p, ok := taskwarriorPriorities[cellText(obj.vals["priority"])]; ok {
		obj.vals["priority"] = p
	}
	if notes, ok := obj.vals["annotations"].([]any); ok {
		obj.vals["annotations"] = annotationList(notes)
	}
	if recur := cellText(obj.vals["recur"]); recur != "" {
		instance := cellText(obj.vals["parent"]) != ""
		switch {
		case status == "recurring":
			return "a Taskwarrior recurring template; its pending instance carries the repeat rule"
		case instance && status != "pending" && status != "waiting":
			obj.vals["recur"] = ""
		default:
			obj.vals["recur"] = taskwarriorRecurrence(recur, cellText(obj.vals["until"]))
		}
	}
	return ""
}

func annotationList(notes []any) string {
	lines := make([]string, 0, len(notes))
	for _, n := range notes {
		note, ok := n.(*object)
		if !ok {
			continue
		}
		text := cellText(note.vals["description"])
		if text == "" {
			continue
		}
		if at, err := time.Parse(taskwarriorDate, cellText(note.vals["entry"])); err == nil {
			text = at.Format("2006-01-02 15:04") + " " + text
		}
		lines = append(lines, "- "+text)
	}
	return strings.Join(lines, "\n")
}

var (
	taskwarriorDuration = regexp.MustCompile(`^(\d+)?\s*([a-z]+)$`)
	isoDuration         = regexp.MustCompile(`^p(\d+)([dwmy])$`)
)

type period struct {
	n    int
	unit string
}

// taskwarriorUnits are the Taskwarrior duration units a tix rule can say.
// Hours, minutes and seconds are not among them.
var taskwarriorUnits = map[string]period{}

func init() {
	for unit, names := range map[period][]string{
		{1, "day"}:   {"d", "day", "days", "daily"},
		{1, "week"}:  {"w", "wk", "wks", "week", "weeks", "weekly", "sennight"},
		{2, "week"}:  {"biweekly", "fortnight"},
		{1, "month"}: {"mo", "mos", "mth", "mths", "mnths", "month", "months", "monthly"},
		{2, "month"}: {"bimonthly"},
		{3, "month"}: {"q", "qtr", "qtrs", "qrtrs", "quarters", "quarterly"},
		{6, "month"}: {"semiannual"},
		{1, "year"}:  {"y", "yr", "yrs", "year", "years", "yearly", "annual"},
		{2, "year"}:  {"biannual", "biyearly"},
	} {
		for _, n := range names {
			taskwarriorUnits[n] = unit
		}
	}
}

var shorthandRules = map[string]string{"day": "daily", "week": "weekly", "month": "monthly", "year": "yearly"}

// taskwarriorRecurrence turns a Taskwarrior recur duration, and its until
// date, into a tix repeat rule. A duration tix cannot say comes back as it
// is, so the row is refused naming it.
func taskwarriorRecurrence(recur, until string) string {
	text := strings.ToLower(strings.TrimSpace(recur))
	var rule string
	switch m, iso := taskwarriorDuration.FindStringSubmatch(text), isoDuration.FindStringSubmatch(text); {
	case text == "weekdays":
		rule = "every week on mon,tue,wed,thu,fri"
	case iso != nil:
		n, _ := strconv.Atoi(iso[1])
		unit := map[string]string{"d": "day", "w": "week", "m": "month", "y": "year"}[iso[2]]
		rule = everyRule(n, unit)
	case m != nil:
		p, ok := taskwarriorUnits[m[2]]
		if !ok {
			return recur
		}
		n := p.n
		if m[1] != "" {
			k, _ := strconv.Atoi(m[1])
			n *= k
		}
		if m[1] == "" && n == 1 {
			rule = shorthandRules[p.unit]
		} else {
			rule = everyRule(n, p.unit)
		}
	default:
		return recur
	}
	if at, err := time.Parse(taskwarriorDate, until); err == nil {
		rule += " until " + at.Format("2006-01-02")
	}
	return rule
}

func everyRule(n int, unit string) string {
	if n != 1 {
		unit += "s"
	}
	return "every " + strconv.Itoa(n) + " " + unit
}
