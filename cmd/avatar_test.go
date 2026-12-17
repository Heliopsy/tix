// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

func grayPNG(t *testing.T, side int) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, side, side))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func actorAvatarImage(t *testing.T, c *cli, ref string) string {
	t.Helper()
	var a core.Actor
	if err := json.Unmarshal([]byte(c.mustRun("actor", "show", ref, "-o", "json").out), &a); err != nil {
		t.Fatal(err)
	}
	return a.AvatarImage
}

func TestAccountAvatarCommands(t *testing.T) {
	c := newCLI(t)
	c.mustRun("user", "create", "bob@example.com", "--handle", "bob", "--role", "member")
	dir := t.TempDir()
	me := filepath.Join(dir, "me.png")
	if err := os.WriteFile(me, grayPNG(t, 300), 0o600); err != nil {
		t.Fatal(err)
	}

	var set core.Actor
	if err := json.Unmarshal([]byte(c.mustRun("account", "avatar", "set", me, "-o", "json").out), &set); err != nil {
		t.Fatal(err)
	}
	if set.AvatarImage == "" {
		t.Fatalf("set answered %+v, without the picture", set)
	}

	saved := filepath.Join(dir, "saved.png")
	c.mustRun("actor", "avatar", "--out", saved)
	got, err := os.ReadFile(saved)
	if err != nil {
		t.Fatal(err)
	}
	if cfg, err := png.DecodeConfig(bytes.NewReader(got)); err != nil || cfg.Width != core.AvatarSide || cfg.Height != core.AvatarSide {
		t.Fatalf("--out wrote %dx%d (%v)", cfg.Width, cfg.Height, err)
	}
	if piped := c.mustRun("actor", "avatar", set.ID); piped.out != string(got) {
		t.Fatal("the picture written to a pipe differs from the one written to --out")
	}

	c.runIn(string(grayPNG(t, 10)), "account", "avatar", "set", "-", "--actor", "bob")
	if actorAvatarImage(t, c, "bob") == "" {
		t.Fatal("set - --actor bob stored no picture for bob")
	}
	c.mustRun("account", "avatar", "rm", "--actor", "bob")
	if digest := actorAvatarImage(t, c, "bob"); digest != "" {
		t.Fatalf("rm --actor bob left %q", digest)
	}
	if got := c.run("actor", "avatar", "bob"); got.code != core.ExitNotFound {
		t.Fatalf("reading a removed picture exited %d, want %d", got.code, core.ExitNotFound)
	}

	text := filepath.Join(dir, "notes.txt")
	if err := os.WriteFile(text, []byte("not a picture"), 0o600); err != nil {
		t.Fatal(err)
	}
	renamed := filepath.Join(dir, "me.jpg")
	if err := os.WriteFile(renamed, grayPNG(t, 8), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{text, renamed, filepath.Join(dir, "missing.png")} {
		if got := c.run("account", "avatar", "set", path); got.code != core.ExitUsage {
			t.Errorf("set %s exited %d, want %d\n%s", filepath.Base(path), got.code, core.ExitUsage, got.err)
		}
	}
	if got := c.run("account", "avatar", "set", text); !strings.Contains(got.err, "not a PNG, JPEG or WebP") {
		t.Errorf("a text file was refused with %q", got.err)
	}
	if actorAvatarImage(t, c, set.ID) != set.AvatarImage {
		t.Fatal("a refused upload replaced the picture")
	}
	if got := c.run("account", "avatar", "set", me, "--actor", "nobody"); got.code != core.ExitNotFound {
		t.Fatalf("set --actor nobody exited %d, want %d", got.code, core.ExitNotFound)
	}
}
