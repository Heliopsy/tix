// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"regexp"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// cliInternalText matches what a refusal printed by the CLI must never carry:
// a ULID, driver or SQL wording, an SQLSTATE code, a Go type name or a broken
// format verb.
var cliInternalText = regexp.MustCompile(`\b[0-9A-HJKMNP-TV-Z]{26}\b|(?i)constraint failed|unique|sqlite|\bpq:|pgx|sqlstate|\(\d{4,5}\)|\b(core|store|sql|sqlb|service)\.[A-Z]\w*|%!`)

func TestRelationRefusalsPrintNoInternals(t *testing.T) {
	c := newCLI(t)
	c.mustRun("project", "create", "infra", "Infrastructure")
	for _, title := range []string{"one", "two", "three"} {
		c.mustRun("task", "add", "-p", "infra", title)
	}
	c.mustRun("task", "add", "-p", "infra", "child", "--parent", "infra-1")
	c.mustRun("dep", "add", "infra-2", "infra-1")
	c.mustRun("dep", "add", "infra-3", "infra-2")

	cases := [][]string{
		{"dep", "add", "infra-2", "infra-1"},
		{"dep", "add", "infra-1", "infra-3"},
		{"dep", "add", "infra-1", "infra-1"},
		{"dep", "add", "infra-1", "infra-99"},
		{"dep", "rm", "infra-3", "infra-1"},
		{"dep", "ls", "infra-99"},
		{"task", "add", "-p", "infra", "x", "--depends-on", "infra-1,infra-99"},
		{"task", "add", "-p", "infra", "x", "--depends-on", "nope"},
		{"task", "edit", "infra-1", "--parent", "infra-4"},
		{"task", "edit", "infra-1", "--parent", "infra-99"},
		{"task", "rm", "infra-1"},
	}
	for _, args := range cases {
		got := c.run(args...)
		if got.code == core.ExitOK {
			t.Errorf("tix %s succeeded, want a refusal", strings.Join(args, " "))
			continue
		}
		if found := cliInternalText.FindString(got.out + got.err); found != "" {
			t.Errorf("tix %s shows %q:\n%s%s", strings.Join(args, " "), found, got.out, got.err)
		}
	}
}
