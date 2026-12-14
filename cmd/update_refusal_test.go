// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/selfupdate"
)

func TestUpdateRefusalNamesThePackageManager(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		path string
		want []string
	}{
		{`C:\Users\ada\scoop\apps\tix\current\tix.exe`, []string{"managed by Scoop", "upgrade with: scoop update tix"}},
		{"/home/ada/.local/share/mise/installs/tix/0.3.0/tix", []string{"managed by mise", "upgrade with: mise upgrade tix"}},
		{"/opt/homebrew/Caskroom/tix/0.3.0/tix", []string{"managed by Homebrew", "upgrade with: brew upgrade tix"}},
	} {
		t.Run(tc.path, func(t *testing.T) {
			t.Parallel()
			method, owner := selfupdate.Detect(tc.path, "", "", func(string) string { return "" })
			err := refusal(tc.path, method, owner)
			if err == nil {
				t.Fatalf("refusal(%q) = nil, want a refusal", tc.path)
			}
			for _, w := range tc.want {
				if !strings.Contains(err.Error(), w) {
					t.Errorf("refusal(%q) = %q, want it to contain %q", tc.path, err.Error(), w)
				}
			}
		})
	}
}

func TestUpdateAllowsAReleaseInstall(t *testing.T) {
	t.Parallel()
	if err := refusal("/home/ada/.local/bin/tix", selfupdate.MethodRelease, selfupdate.PackageManager{}); err != nil {
		t.Errorf("refusal for a release install = %v, want nil", err)
	}
}
