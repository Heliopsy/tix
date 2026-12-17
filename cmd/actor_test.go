// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// The directory is what a person or an agent is assigned by, so listing it
// has to name the agents too. The seeded fixture holds four people and three
// agents, and all seven must come back.
func TestActorLsListsPeopleAndAgents(t *testing.T) {
	c := newCLI(t)
	db := filepath.Join(t.TempDir(), "actors.db")
	c.mustRun("--db", db, "demo", "seed", "--days", "7")

	var actors []core.Actor
	if err := json.Unmarshal([]byte(c.mustRun("--db", db, "actor", "ls", "-o", "json").out), &actors); err != nil {
		t.Fatalf("actor ls is not json: %v", err)
	}
	handles := map[string]bool{}
	for _, a := range actors {
		if a.Handle == "" {
			t.Errorf("actor %q has no handle to offer", a.ID)
		}
		handles[a.Handle] = true
	}

	cases := []struct {
		name   string
		handle string
	}{
		{"a person", "nadia"},
		{"another person", "raj"},
		{"a build agent", "atlas"},
		{"a triage agent", "scout"},
		{"a docs agent", "mint"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if !handles[tc.handle] {
				t.Errorf("actor ls did not name %q: %v", tc.handle, handles)
			}
		})
	}
}

func TestActorLsLimitIsHonoured(t *testing.T) {
	c := newCLI(t)
	db := filepath.Join(t.TempDir(), "actors.db")
	c.mustRun("--db", db, "demo", "seed", "--days", "7")

	got := c.mustRun("--db", db, "actor", "ls", "--limit", "2", "-o", "json")
	var actors []core.Actor
	if err := json.Unmarshal([]byte(got.out), &actors); err != nil {
		t.Fatalf("actor ls is not json: %v", err)
	}
	if len(actors) != 2 {
		t.Fatalf("actor ls --limit 2 returned %d actors", len(actors))
	}
	if got.err == "" {
		t.Error("a truncated listing reported no next cursor on stderr")
	}
}

// An agent is created from the command line, handed to a person and back to
// the tenant's admins; asking for both or neither is a usage error.
func TestActorCreateAndTransfer(t *testing.T) {
	c := newCLI(t)
	db := filepath.Join(t.TempDir(), "actors.db")
	c.mustRun("--db", db, "demo", "seed", "--days", "7")

	var bot core.Actor
	out := c.mustRun("--db", db, "actor", "create", "ci-bot", "--display-name", "CI bot", "-o", "json").out
	if err := json.Unmarshal([]byte(out), &bot); err != nil {
		t.Fatalf("actor create is not json: %v\n%s", err, out)
	}
	if bot.Kind != core.ActorAgent || bot.Handle != "ci-bot" || bot.DisplayName != "CI bot" || bot.OwnerID != "" {
		t.Fatalf("created %+v, want an unowned agent ci-bot from the shell", bot)
	}
	if got := c.run("--db", db, "actor", "create", "ci-bot"); got.code != core.ExitConflict {
		t.Errorf("a taken handle exited %d, want %d", got.code, core.ExitConflict)
	}

	var nadia core.Actor
	if err := json.Unmarshal([]byte(c.mustRun("--db", db, "actor", "show", "nadia", "-o", "json").out), &nadia); err != nil {
		t.Fatal(err)
	}
	var moved core.Actor
	out = c.mustRun("--db", db, "actor", "transfer", "ci-bot", "--owner", "nadia", "-o", "json").out
	if err := json.Unmarshal([]byte(out), &moved); err != nil {
		t.Fatalf("actor transfer is not json: %v\n%s", err, out)
	}
	if moved.OwnerID != nadia.ID {
		t.Errorf("owner after transfer = %q, want nadia %q", moved.OwnerID, nadia.ID)
	}
	out = c.mustRun("--db", db, "actor", "transfer", "ci-bot", "--none", "-o", "json").out
	moved = core.Actor{}
	if err := json.Unmarshal([]byte(out), &moved); err != nil || moved.OwnerID != "" {
		t.Errorf("transfer --none answered %s, %v; want no owner", out, err)
	}
	for _, args := range [][]string{{}, {"--owner", "nadia", "--none"}} {
		got := c.run(append([]string{"--db", db, "actor", "transfer", "ci-bot"}, args...)...)
		if got.code != core.ExitUsage {
			t.Errorf("transfer %v exited %d, want %d", args, got.code, core.ExitUsage)
		}
	}
}

// tix user rename and tix actor rename run the one operation, keep the
// identifier and exit with the code the refusal names.
func TestRenameFromBothCommandGroups(t *testing.T) {
	c := newCLI(t)
	db := filepath.Join(t.TempDir(), "rename.db")
	c.mustRun("--db", db, "user", "create", "bob@example.com", "--handle", "bob", "--role", "member")
	c.mustRun("--db", db, "actor", "create", "ci-bot")

	var before, after core.Actor
	if err := json.Unmarshal([]byte(c.mustRun("--db", db, "actor", "show", "bob", "-o", "json").out), &before); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(c.mustRun("--db", db, "user", "rename", "bob", "robert", "-o", "json").out), &after); err != nil {
		t.Fatal(err)
	}
	if after.ID != before.ID || after.Handle != "robert" {
		t.Errorf("user rename printed %+v, want %s as robert", after, before.ID)
	}
	c.mustRun("--db", db, "actor", "rename", "ci-bot", "deploy-bot")
	c.mustRun("--db", db, "actor", "show", "deploy-bot")

	for _, tc := range []struct {
		args []string
		want int
	}{
		{[]string{"user", "rename", "robert", "Not Valid"}, core.ExitUsage},
		{[]string{"actor", "rename", "nobody", "somebody"}, core.ExitNotFound},
		{[]string{"actor", "rename", "deploy-bot", "robert"}, core.ExitConflict},
		{[]string{"user", "rename", "robert", "ext-robert"}, core.ExitConflict},
	} {
		if got := c.run(append([]string{"--db", db}, tc.args...)...).code; got != tc.want {
			t.Errorf("%v exited %d, want %d", tc.args, got, tc.want)
		}
	}
}
