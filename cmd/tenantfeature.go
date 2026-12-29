// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/core"
)

// newTenantFeatureCmd builds the feature flag command group.
func newTenantFeatureCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "feature",
		Aliases: []string{"features", "flag", "flags"},
		Short:   "Turn a tenant's feature flags on and off",
		Long: "List and change the feature flags of a tenant. A flag with no setting of its own follows the " +
			"server's default, features.on and features.off, and otherwise the flag's declared default. " +
			"A tenant admin changes their own tenant; a global admin may name any. Use ~ for the tenant you are in.",
		Args: noArgs,
		RunE: helpRunner,
	}
	cmd.AddCommand(tenantFeatureLsCmd(g), tenantFeatureSetCmd(g), tenantFeatureUnsetCmd(g))
	return cmd
}

func tenantFeatureLsCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "ls REF",
		Aliases: []string{"list"},
		Short:   "List a tenant's feature flags",
		Long: "List every feature flag this server declares, with its stage, whether it is on for the tenant, " +
			"where that comes from (default, instance or tenant) and the server's default.\n\n" +
			"Exit codes: 3 unknown tenant, 5 permission denied.",
		Example: "  tix tenant feature ls ~\n  tix tenant feature ls acme -o json",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			features, err := conn.Service.ListTenantFeatures(ctx, featureTenantRef(args[0]))
			if err != nil {
				return err
			}
			return g.render(cmd, features)
		},
	}
}

func tenantFeatureSetCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "set REF NAME on|off",
		Short: "Turn a feature flag on or off for a tenant",
		Long: "Turn a feature flag on or off for a tenant, overriding the server's default until it is unset.\n\n" +
			"Exit codes: 2 unknown flag or a value other than on or off, 3 unknown tenant, 5 permission denied.",
		Example: "  tix tenant feature set ~ access-levels on\n  tix tenant feature set acme access-levels off",
		Args:    exactArgs(3),
		RunE: func(cmd *cobra.Command, args []string) error {
			on, err := featureValue(cmd, args[2])
			if err != nil {
				return err
			}
			if dryRun {
				return g.render(cmd, newPlan("feature_flag.set", args[1], map[string]any{"tenant": args[0], "enabled": on}))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			f, err := conn.Service.SetTenantFeature(ctx, featureTenantRef(args[0]), core.Feature(args[1]),
				core.SetTenantFeatureInput{Enabled: on})
			if err != nil {
				return err
			}
			return g.render(cmd, f)
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

func tenantFeatureUnsetCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "unset REF NAME",
		Short: "Make a tenant follow the server's default for a flag again",
		Long: "Clear a tenant's own setting of a feature flag, so it follows the server's default. " +
			"Clearing a flag the tenant never set changes nothing.\n\n" +
			"Exit codes: 2 unknown flag, 3 unknown tenant, 5 permission denied.",
		Example: "  tix tenant feature unset ~ access-levels",
		Args:    exactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRun {
				return g.render(cmd, newPlan("feature_flag.unset", args[1], map[string]any{"tenant": args[0]}))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if err := conn.Service.UnsetTenantFeature(ctx, featureTenantRef(args[0]), core.Feature(args[1])); err != nil {
				return err
			}
			return g.render(cmd, outcome{Ref: args[1], Status: statusOK})
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

// featureTenantRef turns ~, the tenant the caller is in, into the empty
// reference the service reads that way.
func featureTenantRef(ref string) string {
	if strings.TrimSpace(ref) == "~" {
		return ""
	}
	return ref
}

// featureValue reads the value of tix tenant feature set.
func featureValue(cmd *cobra.Command, v string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(v)) {
	case "on":
		return true, nil
	case "off":
		return false, nil
	}
	return false, usagef(cmd, "a feature flag is set on or off, not %q", v)
}
