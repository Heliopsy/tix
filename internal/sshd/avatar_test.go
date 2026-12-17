// SPDX-License-Identifier: AGPL-3.0-or-later

package sshd_test

import (
	"bytes"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/sshd"
)

func TestAPictureIsSetReadAndRemovedThroughStandardInputOverSSH(t *testing.T) {
	l, p, client := enrolled(t, nil)
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewGray(image.Rect(0, 0, 20, 20))); err != nil {
		t.Fatal(err)
	}

	r := run(t, client, "account avatar set -", bytes.NewReader(buf.Bytes()), nil)
	if r.code != 0 {
		t.Fatalf("set - exited %d: %s", r.code, r.err)
	}
	actor, err := l.svc.GetActor(sshd.SessionContext(p.Actor), p.Actor.ID)
	if err != nil || actor.AvatarImage == "" {
		t.Fatalf("the picture sent over ssh was not stored: %+v %v", actor, err)
	}

	r = run(t, client, "actor avatar", nil, nil)
	cfg, err := png.DecodeConfig(strings.NewReader(r.out))
	if r.code != 0 || err != nil || cfg.Width != core.AvatarSide {
		t.Fatalf("actor avatar exited %d with %dx%d (%v): %s", r.code, cfg.Width, cfg.Height, err, r.err)
	}

	if r = run(t, client, "account avatar rm", nil, nil); r.code != 0 {
		t.Fatalf("rm exited %d: %s", r.code, r.err)
	}
	if r = run(t, client, "actor avatar", nil, nil); r.code != core.ExitNotFound {
		t.Fatalf("reading a removed picture exited %d, want %d", r.code, core.ExitNotFound)
	}
}
