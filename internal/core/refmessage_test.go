// SPDX-License-Identifier: AGPL-3.0-or-later

package core

import "testing"

// A reference that parses as neither form says what a task reference looks
// like. It used to call the expected shape a "project reference", which is a
// project key, not a task.
func TestAnUnparsableTaskReferenceSaysWhatOneLooksLike(t *testing.T) {
	_, err := ParseTaskRef("nope")
	want := `invalid: task reference "nope" is neither a task ID nor a project key and number such as infra-2`
	if err == nil || err.Error() != want {
		t.Errorf("ParseTaskRef(nope) = %v, want %s", err, want)
	}
}
