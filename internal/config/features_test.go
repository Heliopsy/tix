// SPDX-License-Identifier: AGPL-3.0-or-later

package config

import (
	"slices"
	"strings"
	"testing"

	"github.com/heliopsy/tix/internal/core"
)

var configFeatures = core.MustFeatureRegistry(
	core.FeatureFlag{Name: "alpha", Description: "a", Stage: core.FeatureBeta},
	core.FeatureFlag{Name: "beta", Description: "b", Stage: core.FeatureBeta},
)

func TestFeaturesNameOnlyDeclaredFlagsOnce(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  Features
		key  string
	}{
		{"nothing", Features{}, ""},
		{"one each way", Features{On: []string{"alpha"}, Off: []string{" beta "}}, ""},
		{"blank entries", Features{On: []string{"", " "}}, ""},
		{"a typo on", Features{On: []string{"alpah"}}, "features.on"},
		{"a typo off", Features{Off: []string{"gamma"}}, "features.off"},
		{"both ways", Features{On: []string{"alpha"}, Off: []string{"alpha"}}, "features.off"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateFeatures(tc.set, configFeatures, map[string]Layer{})
			if tc.key == "" {
				if err != nil {
					t.Fatalf("validateFeatures = %v, want accepted", err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tc.key) {
				t.Fatalf("validateFeatures = %v, want a refusal naming %s", err, tc.key)
			}
		})
	}
	on, off := Features{On: []string{" alpha", ""}, Off: []string{"beta"}}.Lists()
	if !slices.Equal(on, []core.Feature{"alpha"}) || !slices.Equal(off, []core.Feature{"beta"}) {
		t.Errorf("lists = %v, %v", on, off)
	}
}

func TestFeaturesFromTheEnvironmentAreCheckedAgainstTheProduct(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	_, err := Load(Options{Dir: dir, Home: home, Environ: environ(map[string]string{"HOME": home,
		"TIX_FEATURES_ON": "no-such-flag"})})
	if err == nil || !strings.Contains(err.Error(), "features.on") {
		t.Fatalf("an undeclared flag in TIX_FEATURES_ON = %v, want a refusal naming features.on", err)
	}
	if r := mustLoad(t, Options{Dir: dir, Home: home, Environ: environ(map[string]string{"HOME": home})}); len(r.Config.Features.On)+len(r.Config.Features.Off) != 0 {
		t.Errorf("default features = %+v, want none named", r.Config.Features)
	}
}
