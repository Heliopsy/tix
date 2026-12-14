// SPDX-License-Identifier: AGPL-3.0-or-later

package taskio

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/heliopsy/tix/internal/core"
)

var (
	todoPriority = regexp.MustCompile(`^\(([A-Z])\)(?:\s+|$)`)
	todoDate     = regexp.MustCompile(`^(\d{4}-\d{2}-\d{2})(?:\s+|$)`)
	todoKeyValue = regexp.MustCompile(`^([^:\s]+):(\S+)$`)
	todoRec      = regexp.MustCompile(`^(\+?)(\d*)([dwmyb])$`)
	allDigits    = regexp.MustCompile(`^\d+$`)
)

var todoUnits = map[string]string{"d": "day", "w": "week", "m": "month", "y": "year"}

// TodoTxtDraft reads one line of a todo.txt file: x for done, (A) to (Z) as
// highest to lowest priority, the completion and creation dates, @context and
// +project as tags, and the due:, rec: and pri: keys. Other key:value pairs
// and the dates go to the description.
func TodoTxtDraft(line int, text string) Draft {
	d := Draft{Line: line}
	rest := strings.TrimSpace(text)
	var body []string
	if after, done := strings.CutPrefix(rest, "x "); done {
		d.Status, d.StatusRaw = "done", "done"
		rest = strings.TrimSpace(after)
		d.Priority = todoTxtPriority(&rest)
		dates := leadingDates(&rest, 2)
		labels := []string{"completed", "created"}
		for i, date := range dates {
			body = append(body, "**"+labels[i]+":** "+date)
		}
	} else {
		d.Priority = todoTxtPriority(&rest)
		for _, date := range leadingDates(&rest, 1) {
			body = append(body, "**created:** "+date)
		}
	}
	var title []string
	for _, word := range strings.Fields(rest) {
		switch {
		case len(word) > 1 && (word[0] == '@' || word[0] == '+'):
			d.Tags = appendUnique(d.Tags, word[1:])
		case todoKeyValue.MatchString(word) && !isTodoTxtText(word):
			if note := d.todoTxtKey(word); note != "" {
				body = append(body, note)
			}
		default:
			title = append(title, word)
		}
	}
	d.Title = strings.Join(title, " ")
	d.Body = strings.Join(body, "\n\n")
	if d.Title == "" {
		d.Errors = append(d.Errors, "title is empty")
	}
	return d
}

// isTodoTxtText is a word shaped like key:value that is prose: a time such
// as 10:30 or a link.
func isTodoTxtText(word string) bool {
	m := todoKeyValue.FindStringSubmatch(word)
	return allDigits.MatchString(m[1]) || strings.HasPrefix(m[2], "//")
}

// todoTxtKey applies one key:value pair, returning the description line for
// a key tix has no field for.
func (d *Draft) todoTxtKey(word string) string {
	m := todoKeyValue.FindStringSubmatch(word)
	key, value := m[1], m[2]
	switch key {
	case "due":
		at, err := time.ParseInLocation("2006-01-02", value, time.UTC)
		if err != nil {
			d.Errors = append(d.Errors, fmt.Sprintf("due:%s is not a date YYYY-MM-DD", value))
			return ""
		}
		d.Due = &at
	case "rec":
		rule, err := todoTxtRecurrence(value)
		if err != nil {
			d.Errors = append(d.Errors, err.Error())
			return ""
		}
		d.Recurrence = rule
	case "pri":
		if p, ok := todoTxtLetter(value); ok && d.Priority == 0 {
			d.Priority = p
		}
	default:
		return "**" + key + ":** " + value
	}
	return ""
}

func todoTxtPriority(rest *string) core.Priority {
	m := todoPriority.FindStringSubmatch(*rest)
	if m == nil {
		return 0
	}
	*rest = (*rest)[len(m[0]):]
	p, _ := todoTxtLetter(m[1])
	return p
}

// todoTxtLetter reads a priority letter: A highest, B high, C normal, D low,
// and E to Z lowest.
func todoTxtLetter(v string) (core.Priority, bool) {
	if len(v) != 1 || v[0] < 'A' || v[0] > 'Z' {
		return 0, false
	}
	return core.Priority(min(int(v[0]-'A')+1, int(core.PriorityLowest))), true
}

func leadingDates(rest *string, n int) []string {
	var out []string
	for len(out) < n {
		m := todoDate.FindStringSubmatch(*rest)
		if m == nil {
			break
		}
		out = append(out, m[1])
		*rest = (*rest)[len(m[0]):]
	}
	return out
}

// todoTxtRecurrence reads the rec: extension, [+]N then d, w, m, y or b for
// business days. A leading + counts from the due date, without it from
// completion.
func todoTxtRecurrence(v string) (string, error) {
	m := todoRec.FindStringSubmatch(v)
	if m == nil {
		return "", fmt.Errorf("rec:%s is not a repeat tix can read; write it as [+]N then d, w, m, y or b", v)
	}
	n := 1
	if m[2] != "" {
		n, _ = strconv.Atoi(m[2])
	}
	var rule string
	if m[3] == "b" {
		if n != 1 {
			return "", fmt.Errorf("rec:%s repeats every %d business days, which tix cannot say", v, n)
		}
		rule = "every week on mon,tue,wed,thu,fri"
	} else {
		rule = everyRule(n, todoUnits[m[3]])
		if m[1] == "" {
			rule += " after done"
		}
	}
	if _, err := core.NormalizeRecurrence(rule); err != nil {
		return "", fmt.Errorf("rec:%s: %s", v, errText(err))
	}
	return rule, nil
}
