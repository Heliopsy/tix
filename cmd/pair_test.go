// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
	"github.com/heliopsy/tix/internal/qr"
)

// tix pair prints the link on standard output and, where colour is on, the
// exact half-block symbol qr renders for that link on standard error.
func TestPairDrawsTheLinkAndItsQRCode(t *testing.T) {
	c := newCLI(t)
	c.mustRun("task", "add", "seed the store")
	c.mustRun("user", "create", "ci@example.com", "--handle", "ci", "--role", "member")
	got := c.mustRun("pair", "--actor", "ci", "--scope", "task:read", "--public-url", "https://tix.example.com/",
		"--color")
	link := strings.TrimSpace(got.out)
	if strings.Count(got.out, "\n") != 1 {
		t.Fatalf("stdout = %q, want the link alone on one line", got.out)
	}
	parts, err := core.ParsePairingLink(link)
	if err != nil || parts.Server != "https://tix.example.com" || parts.Code == "" {
		t.Fatalf("stdout %q reads back as %+v, %v", link, parts, err)
	}
	symbol, err := qr.Encode(link)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(got.err, symbol.Terminal()) {
		t.Errorf("stderr does not start with the link's QR code:\n%s", got.err)
	}
	if !strings.Contains(got.err, "acting as ci") || !strings.Contains(got.err, "works once") {
		t.Errorf("stderr does not say what the code gives the app:\n%s", got.err)
	}

	plain := c.mustRun("pair", "--actor", "ci", "--scope", "task:read", "--public-url", "https://tix.example.com")
	if strings.Contains(plain.err, "\x1b[") {
		t.Errorf("without colour the QR code was drawn anyway:\n%s", plain.err)
	}
}

// -o json is the whole pairing, the code included, for a script to hand on.
func TestPairPrintsThePairingAsJSON(t *testing.T) {
	c := newCLI(t)
	c.mustRun("task", "add", "seed the store")
	got := c.mustRun("pair", "--scope", "task:read", "--name", "phone", "--public-url", "https://tix.example.com",
		"-o", "json")
	var issued core.IssuedPairing
	if err := json.Unmarshal([]byte(got.out), &issued); err != nil {
		t.Fatalf("decoding %q: %v", got.out, err)
	}
	if issued.Kind != core.PairingToken || issued.TokenName != "phone" || issued.Code == "" ||
		!strings.Contains(issued.Link, issued.Code) {
		t.Errorf("pairing = %+v, want a token pairing named phone with its code and link", issued)
	}
}

// With no address to put in the link there is nothing to scan, and the
// command says what to pass rather than printing an empty line.
func TestPairWithNoAddressNamesTheFlag(t *testing.T) {
	c := newCLI(t)
	c.mustRun("task", "add", "seed the store")
	got := c.run("pair", "--scope", "task:read")
	if got.code != core.ExitPrecondtion || !strings.Contains(got.err, "--public-url") || got.out != "" {
		t.Errorf("tix pair with no address exited %d\nstdout: %q\nstderr: %s; want %d naming --public-url",
			got.code, got.out, got.err, core.ExitPrecondtion)
	}
}

// A sign-in pairing's token flags without --scope are refused before
// anything is created.
func TestPairRefusesTokenFlagsWithoutAScope(t *testing.T) {
	c := newCLI(t)
	got := c.run("pair", "--name", "phone")
	if got.code != core.ExitUsage {
		t.Errorf("tix pair --name without --scope exited %d, want %d: %s", got.code, core.ExitUsage, got.err)
	}
}

// tix pair runs over ssh as the session's actor, so a person at an ssh
// terminal pairs the app without a context.
func TestPairRunsOverSSH(t *testing.T) {
	r := newHostedRig(t)
	code, out, errOut := r.run(t, "", "pair", "--scope", "task:read", "--public-url", "https://tix.example.com",
		"-o", "json")
	if code != core.ExitOK {
		t.Fatalf("pair over ssh: exit %d, %s", code, errOut)
	}
	var issued core.IssuedPairing
	if err := json.Unmarshal([]byte(out), &issued); err != nil {
		t.Fatalf("decoding %q: %v", out, err)
	}
	if issued.Kind != core.PairingToken || issued.ActorID != r.actor.ID || !strings.HasPrefix(issued.Link, "tix://pair?") {
		t.Errorf("pairing over ssh = %+v, want a token pairing for the session's actor with its link", issued)
	}
}
