// SPDX-License-Identifier: AGPL-3.0-or-later

package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

// hostile is a title built to take over a terminal: a window title, a screen
// clear, a colour, a clipboard write, a C1 CSI, a carriage return and a row
// of its own.
const hostile = "fix\x1b]0;pwned\x07\x1b[2J\x1b[31mred\x1b]52;c;ZXZpbA==\x07\u009b2J\rover\nENG-9  forged"

func TestSanitizeEscapesEveryControlCharacter(t *testing.T) {
	cases := map[string]string{
		"plain title": "plain title",
		"tab\tkept":   "tab\tkept",
		"two\nlines":  "two lines",
		"bell\x07":    `bell\x07`,
		"\x1b[2J":     `\x1b[2J`,
		"del\x7f":     `del\x7f`,
		"c1\u009b2J":  `c1\u009b2J`,
		"cr\rover":    `cr\rover`,
		"bad\xffbyte": `bad\xffbyte`,
		"émoji ✓ 漢字":  "émoji ✓ 漢字",
	}
	for in, want := range cases {
		if got := Sanitize(in); got != want {
			t.Errorf("Sanitize(%q) = %q, want %q", in, got, want)
		}
	}
	if got := SanitizeText("one\ntwo\x1b[2J"); got != "one\ntwo\\x1b[2J" {
		t.Errorf("SanitizeText kept %q", got)
	}
}

// TestATableCarriesNoControlCharacterFromTheData renders a hostile title with
// colour off, so any escape byte left in the output came from the data.
func TestATableCarriesNoControlCharacterFromTheData(t *testing.T) {
	task := sampleTask()
	task.Title = hostile
	task.Tags = []string{"tag\x1b[8m"}
	for name, data := range map[string]any{
		"slice":   []core.Task{task},
		"value":   task,
		"pointer": &task,
		"page":    core.TaskPage{Tasks: []core.Task{task}},
	} {
		got := renderWith(t, FormatTable, ModeNever, data)
		if i := strings.IndexFunc(got, func(r rune) bool {
			return r < 0x20 && r != '\n' && r != '\t' || r == 0x7f || r >= 0x80 && r <= 0x9f
		}); i >= 0 {
			t.Errorf("%s: the table carries control character %q at %d:\n%q", name, got[i], i, got)
		}
		if strings.Contains(got, "\nENG-9") || strings.Contains(got, "│ ENG-9  forged") {
			t.Errorf("%s: the title started a row of its own:\n%s", name, got)
		}
	}
	if task.Title != hostile {
		t.Fatal("rendering changed the caller's value")
	}
}

// TestMachineFormatsKeepTheTextAsStored is the other half: JSON is data, and
// a consumer reading it gets exactly what was written.
func TestMachineFormatsKeepTheTextAsStored(t *testing.T) {
	task := sampleTask()
	task.Title = hostile
	var back core.Task
	if err := json.Unmarshal([]byte(render(t, FormatJSON, task)), &back); err != nil {
		t.Fatalf("decoding: %v", err)
	}
	if back.Title != hostile {
		t.Fatalf("JSON carried %q, want the stored title", back.Title)
	}
}

func TestAnEventLineCarriesNoControlCharacterFromTheData(t *testing.T) {
	e := core.Event{Seq: 7, Type: core.EventTaskTransitioned, ActorID: "eve\x1b[2J",
		Payload: map[string]any{"ref": "ENG-1\x1b]0;x\x07", "from": hostile, "to": "done"}}
	line := FormatEventLine(NewPainter(ModeNever, nil), e)
	if strings.ContainsAny(line, "\x1b\x07\r\n\u009b") {
		t.Fatalf("the event line carries a control character: %q", line)
	}
}

// renderWith renders data in format under a colour mode.
func renderWith(t *testing.T, format string, mode Mode, data any) string {
	t.Helper()
	var buf bytes.Buffer
	if err := NewWithStyle(format, mode, utcStyle(t)).Format(&buf, data); err != nil {
		t.Fatalf("format %s: %v", format, err)
	}
	return buf.String()
}
