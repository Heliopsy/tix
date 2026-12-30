// SPDX-License-Identifier: AGPL-3.0-or-later

package cmd

import (
	"strings"

	"github.com/spf13/cobra"

	"github.com/heliopsy/tix/internal/core"
)

// newGlobalAdminSSOCmd builds the instance sign-in provider commands.
func newGlobalAdminSSOCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "sso",
		Short: "Manage instance sign-in providers that tenants opt in to",
		Long: "An instance provider is an OpenID Connect identity provider (kind oidc) or a GitHub\n" +
			"OAuth app (kind oauth_github) defined once for the whole installation. A tenant with\n" +
			"the instance-sso feature flag on opts in with tix tenant sso instance opt-in and maps\n" +
			"the provider's groups to its own roles, ceilings and project grants; nothing reaches a\n" +
			"tenant before that. Register PUBLIC_URL/login/sso/callback, and the same path on every\n" +
			"tenant domain that will use it, as the redirect URL. See docs/sso.md.\n\n" +
			"Every command needs a global admin.",
		Args: noArgs,
		RunE: helpRunner,
	}
	cmd.AddCommand(instanceSSOAddCmd(g), instanceSSOLsCmd(g), instanceSSOShowCmd(g), instanceSSOEditCmd(g),
		instanceSSORmCmd(g))
	return cmd
}

// instanceSSOFlags are the settings add and edit share.
type instanceSSOFlags struct {
	name, issuer, clientID, secret                    string
	emailClaim, nameClaim, usernameClaim, groupsClaim string
	webURL, apiURL                                    string
	scopes, domains, mfaValues, orgs                  []string
}

func (s *instanceSSOFlags) bind(cmd *cobra.Command) {
	f := cmd.Flags()
	f.StringVar(&s.name, "name", "", "the name on the Sign in with button; defaults to the key")
	f.StringVar(&s.issuer, "issuer", "", "OIDC issuer URL; its /.well-known/openid-configuration is read")
	f.StringVar(&s.clientID, "client-id", "", "client id registered with the provider")
	f.StringVar(&s.secret, "client-secret", "", "client secret, or - to read standard input; sealed and never shown again")
	f.StringSliceVar(&s.scopes, "scope", nil, "OIDC scope to request, repeatable; default openid, profile, email")
	f.StringVar(&s.emailClaim, "email-claim", "", "ID token claim read as the email (default email)")
	f.StringVar(&s.nameClaim, "name-claim", "", "claim read as the display name (default name)")
	f.StringVar(&s.usernameClaim, "username-claim", "", "claim read as the handle (default preferred_username)")
	f.StringVar(&s.groupsClaim, "groups-claim", "", "claim read as the groups tenants map (default groups)")
	f.StringSliceVar(&s.domains, "allowed-domain", nil, "admit only emails at this domain in every tenant, repeatable")
	f.StringSliceVar(&s.mfaValues, "mfa-value", nil, "amr or acr value a tenant trusting the provider's second factor accepts, repeatable (default mfa)")
	f.StringSliceVar(&s.orgs, "allowed-org", nil, "GitHub organisation whose members may sign in, repeatable")
	f.StringVar(&s.webURL, "web-url", "", "GitHub Enterprise Server address, such as https://github.example.com")
	f.StringVar(&s.apiURL, "api-url", "", "GitHub Enterprise Server API address, such as https://github.example.com/api/v3")
}

func instanceSSOAddCmd(g *globals) *cobra.Command {
	var s instanceSSOFlags
	var kind string
	var disabled bool
	cmd := &cobra.Command{
		Use:   "add KEY",
		Short: "Add an instance sign-in provider",
		Long: "Add an instance provider under KEY, a short name of lowercase letters, digits and dashes.\n" +
			"It is the provider's key in every tenant that opts in, in /login/sso/KEY and in\n" +
			"tix login --sso KEY. A tenant whose own provider holds KEY cannot opt in to it.\n" +
			"SAML providers are configured per tenant with tix tenant sso add.\n\n" +
			"Exit codes: 2 an invalid setting, 4 KEY is taken, 5 not a global admin, 6 no sealing key\n" +
			"(auth.totp_key) on the server.",
		Example: "  printf %s \"$SECRET\" | tix global-admin sso add corp --kind oidc --name \"Corp ID\" \\\n" +
			"      --issuer https://id.example.com/realms/corp --client-id tix --client-secret - \\\n" +
			"      --groups-claim groups --allowed-domain example.com",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			secret, err := clientSecret(cmd, s.secret)
			if err != nil {
				return err
			}
			in := core.CreateInstanceSSOProviderInput{
				Key: args[0], Kind: core.SSOKind(kind), DisplayName: s.name, Disabled: disabled,
				AllowedDomains: s.domains, Issuer: s.issuer, ClientID: s.clientID, ClientSecret: secret,
				Scopes: s.scopes, EmailClaim: s.emailClaim, NameClaim: s.nameClaim, UsernameClaim: s.usernameClaim,
				GroupsClaim: s.groupsClaim, MFAValues: s.mfaValues, AllowedOrgs: s.orgs, WebURL: s.webURL,
				APIURL: s.apiURL,
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			p, err := conn.Service.CreateInstanceSSOProvider(ctx, in)
			if err != nil {
				return err
			}
			return g.render(cmd, p)
		},
	}
	s.bind(cmd)
	cmd.Flags().StringVar(&kind, "kind", string(core.SSOKindOIDC), "provider kind: oidc or oauth_github")
	cmd.Flags().BoolVar(&disabled, "disabled", false, "add the provider switched off")
	return cmd
}

func instanceSSOLsCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List the instance sign-in providers",
		Long:    "List the instance providers. A client secret shows only as set.\n\nExit codes: 5 not a global admin.",
		Example: "  tix global-admin sso ls",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			providers, err := conn.Service.ListInstanceSSOProviders(ctx)
			if err != nil {
				return err
			}
			return g.render(cmd, providers)
		},
	}
}

func instanceSSOShowCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "show KEY",
		Short:   "Show one instance sign-in provider",
		Long:    "Show an instance provider by key or identifier.\n\nExit codes: 3 unknown provider, 5 not a global admin.",
		Example: "  tix global-admin sso show corp",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			p, err := conn.Service.GetInstanceSSOProvider(ctx, args[0])
			if err != nil {
				return err
			}
			return g.render(cmd, p)
		},
	}
}

func instanceSSOEditCmd(g *globals) *cobra.Command {
	var s instanceSSOFlags
	var enabled bool
	cmd := &cobra.Command{
		Use:   "edit KEY",
		Short: "Change an instance sign-in provider",
		Long: "Change the settings named by the flags given, for every tenant that opted in; the rest\n" +
			"stay. A list flag replaces the whole list, and given as \"\" clears it. --enabled=false\n" +
			"stops sign-ins through it in every tenant and keeps their opt-ins.\n\n" +
			"Exit codes: 2 an invalid setting, 3 unknown provider, 5 not a global admin.",
		Example: "  printf %s \"$NEW_SECRET\" | tix global-admin sso edit corp --client-secret -\n" +
			"  tix global-admin sso edit corp --enabled=false",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in, err := instanceSSOEditInput(cmd, &s, enabled)
			if err != nil {
				return err
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			p, err := conn.Service.UpdateInstanceSSOProvider(ctx, args[0], in)
			if err != nil {
				return err
			}
			return g.render(cmd, p)
		},
	}
	s.bind(cmd)
	cmd.Flags().BoolVar(&enabled, "enabled", true, "let tenants sign in through the provider")
	return cmd
}

// instanceSSOEditInput sets each field whose flag was given.
func instanceSSOEditInput(cmd *cobra.Command, s *instanceSSOFlags, enabled bool) (core.UpdateInstanceSSOProviderInput, error) {
	var in core.UpdateInstanceSSOProviderInput
	changed := cmd.Flags().Changed
	str := func(flag string, v string, into **string) {
		if changed(flag) {
			*into = &v
		}
	}
	str("name", s.name, &in.DisplayName)
	str("issuer", s.issuer, &in.Issuer)
	str("client-id", s.clientID, &in.ClientID)
	str("email-claim", s.emailClaim, &in.EmailClaim)
	str("name-claim", s.nameClaim, &in.NameClaim)
	str("username-claim", s.usernameClaim, &in.UsernameClaim)
	str("groups-claim", s.groupsClaim, &in.GroupsClaim)
	str("web-url", s.webURL, &in.WebURL)
	str("api-url", s.apiURL, &in.APIURL)
	cleanList(changed, "scope", s.scopes, &in.Scopes)
	cleanList(changed, "allowed-domain", s.domains, &in.AllowedDomains)
	cleanList(changed, "mfa-value", s.mfaValues, &in.MFAValues)
	cleanList(changed, "allowed-org", s.orgs, &in.AllowedOrgs)
	if changed("enabled") {
		in.Enabled = &enabled
	}
	if changed("client-secret") {
		secret, err := clientSecret(cmd, s.secret)
		if err != nil {
			return in, err
		}
		in.ClientSecret = &secret
	}
	return in, nil
}

// cleanList sets a list field when its flag was given, dropping blanks, so
// a flag given as "" clears the list.
func cleanList(changed func(string) bool, flag string, v []string, into **[]string) {
	if !changed(flag) {
		return
	}
	clean := []string{}
	for _, e := range v {
		if strings.TrimSpace(e) != "" {
			clean = append(clean, e)
		}
	}
	*into = &clean
}

func instanceSSORmCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:     "rm KEY",
		Aliases: []string{"delete"},
		Short:   "Remove an instance sign-in provider",
		Long: "Remove an instance provider. Every tenant that opted in is opted out first, each\n" +
			"recorded in its own audit log: the roles its mapping set go back, and the ceilings and\n" +
			"project grants it wrote are cleared. A tenant whose opt-out is refused stops the\n" +
			"removal and is named; run it again once that is fixed.\n\n" +
			"Exit codes: 3 unknown provider, 5 not a global admin, 6 a tenant could not be opted out.",
		Example: "  tix global-admin sso rm corp",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRun {
				return g.render(cmd, newPlan("sso.instance.delete", args[0], nil))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			if err := conn.Service.DeleteInstanceSSOProvider(ctx, args[0]); err != nil {
				return err
			}
			return g.render(cmd, outcome{Ref: args[0], Status: statusOK})
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}

// newTenantSSOInstanceCmd builds the commands a tenant opts in to instance
// providers with.
func newTenantSSOInstanceCmd(g *globals) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "instance",
		Short: "Opt this tenant in to instance sign-in providers",
		Long: "Instance providers are defined once by a global admin (tix global-admin sso). This tenant\n" +
			"opts in to one, which then signs people in here under its key, and keeps its own mapping\n" +
			"of the provider's groups to tenant roles, ceilings and project grants. Other tenants\n" +
			"never see this tenant's opt-in or mapping. Needs the instance-sso feature flag and the\n" +
			"sso:admin scope. See docs/sso.md.",
		Args: noArgs,
		RunE: helpRunner,
	}
	cmd.AddCommand(ssoOptInLsCmd(g), ssoOptInCmd(g), ssoOptOutCmd(g))
	return cmd
}

func ssoOptInLsCmd(g *globals) *cobra.Command {
	return &cobra.Command{
		Use:     "ls",
		Aliases: []string{"list"},
		Short:   "List the instance providers and this tenant's opt-ins",
		Long: "List the instance providers this tenant may opt in to, each with whether it has, and its\n" +
			"mapping.\n\nExit codes: 5 permission denied, 6 the instance-sso flag is off.",
		Example: "  tix tenant sso instance ls",
		Args:    noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			out, err := conn.Service.ListSSOOptIns(ctx)
			if err != nil {
				return err
			}
			return g.render(cmd, out)
		},
	}
}

func ssoOptInCmd(g *globals) *cobra.Command {
	var (
		roleMap, projectMap, domains []string
		defaultRole                  string
		autoCreate, trustMFA, on     bool
	)
	cmd := &cobra.Command{
		Use:   "opt-in KEY",
		Short: "Opt this tenant in to an instance provider, or change its mapping",
		Long: "Opt in to the instance provider KEY, or change this tenant's opt-in. Only the flags given\n" +
			"change; a list flag replaces the whole list, and given as \"\" clears it.\n\n" +
			"At every sign-in through the provider here, the person's groups give them the highest\n" +
			"role --role-map maps (GROUP=ROLE, or GROUP=ROLE:LEVEL for a ceiling too), and a direct\n" +
			"grant on each project --project-map maps (GROUP=PROJECT:ROLE, or\n" +
			"GROUP=PROJECT:ROLE:LEVEL). A role or grant set by hand is never replaced. Grants to\n" +
			"group:NAME reach the groups the provider names, as for any provider.\n\n" +
			"Exit codes: 2 an invalid setting, 3 unknown provider or project, 4 this tenant has its\n" +
			"own provider KEY, 5 permission denied, 6 the instance-sso flag is off.",
		Example: "  tix tenant sso instance opt-in corp --role-map corp-admins=admin \\\n" +
			"      --project-map eng=WEB:member --project-map eng-leads=WEB:manager --auto-create\n" +
			"  tix tenant sso instance opt-in corp --enabled=false",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var in core.SetSSOOptInInput
			changed := cmd.Flags().Changed
			if changed("role-map") {
				mapping, ceilings, err := roleMapping(cmd, nonBlank(roleMap))
				if err != nil {
					return err
				}
				in.RoleMapping, in.CeilingMapping = &mapping, &ceilings
			}
			if changed("project-map") {
				mapping, err := projectMapping(cmd, nonBlank(projectMap))
				if err != nil {
					return err
				}
				in.ProjectMapping = &mapping
			}
			cleanList(changed, "allowed-domain", domains, &in.AllowedDomains)
			if changed("default-role") {
				role := core.Role(defaultRole)
				in.DefaultRole = &role
			}
			if changed("auto-create") {
				in.AutoCreate = &autoCreate
			}
			if changed("trust-mfa") {
				in.TrustMFA = &trustMFA
			}
			if changed("enabled") {
				in.Enabled = &on
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			out, err := conn.Service.SetSSOOptIn(ctx, args[0], in)
			if err != nil {
				return err
			}
			return g.render(cmd, out)
		},
	}
	f := cmd.Flags()
	f.StringSliceVar(&roleMap, "role-map", nil,
		"GROUP=ROLE or GROUP=ROLE:LEVEL: people in GROUP get ROLE here at sign-in, and LEVEL as their ceiling, repeatable")
	f.StringSliceVar(&projectMap, "project-map", nil,
		"GROUP=PROJECT:ROLE or GROUP=PROJECT:ROLE:LEVEL: people in GROUP get a grant on PROJECT at sign-in, repeatable")
	f.StringSliceVar(&domains, "allowed-domain", nil, "admit only emails at this domain here, beside the instance's, repeatable")
	f.StringVar(&defaultRole, "default-role", "", "role of an account auto-create makes when no group maps (default member)")
	f.BoolVar(&autoCreate, "auto-create", false, "create an account for a verified email nobody holds")
	f.BoolVar(&trustMFA, "trust-mfa", false, "skip this tenant's second factor when the provider reports one")
	f.BoolVar(&on, "enabled", true, "offer the provider at sign-in")
	return cmd
}

// nonBlank drops the empty values a flag given as "" leaves.
func nonBlank(values []string) []string {
	var out []string
	for _, v := range values {
		if strings.TrimSpace(v) != "" {
			out = append(out, v)
		}
	}
	return out
}

// projectMapping parses --project-map values.
func projectMapping(cmd *cobra.Command, values []string) ([]core.SSOProjectMapping, error) {
	out := []core.SSOProjectMapping{}
	for _, v := range values {
		group, rest, ok := strings.Cut(v, "=")
		parts := strings.Split(rest, ":")
		if !ok || strings.TrimSpace(group) == "" || len(parts) < 2 || len(parts) > 3 {
			return nil, usagef(cmd, "--project-map takes GROUP=PROJECT:ROLE or GROUP=PROJECT:ROLE:LEVEL, not %q", v)
		}
		m := core.SSOProjectMapping{Group: strings.TrimSpace(group), Project: strings.TrimSpace(parts[0]),
			Role: core.ProjectRole(strings.TrimSpace(parts[1]))}
		if len(parts) == 3 {
			l, err := core.ParseAccessLevel(parts[2])
			if err != nil {
				return nil, usagef(cmd, "--project-map %q: %v", v, err)
			}
			m.Ceiling = l
		}
		out = append(out, m)
	}
	return out, nil
}

func ssoOptOutCmd(g *globals) *cobra.Command {
	var dryRun bool
	cmd := &cobra.Command{
		Use:   "opt-out KEY",
		Short: "Opt this tenant out of an instance provider",
		Long: "Opt out of the instance provider KEY. Sign-ins through it here stop at once, its links\n" +
			"and recorded groups go, every role its mapping set returns to the role held before, and\n" +
			"every ceiling and project grant it wrote is cleared. Roles, ceilings and grants set by\n" +
			"hand, by SCIM or by another provider stay. Works while the instance-sso flag is off.\n\n" +
			"Exit codes: 3 unknown provider or not opted in, 4 it would leave no admin, 5 permission\n" +
			"denied, 6 it is the last enabled provider while password sign-in is disabled.",
		Example: "  tix tenant sso instance opt-out corp",
		Args:    exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if dryRun {
				return g.render(cmd, newPlan("sso.instance.opt_out", args[0], nil))
			}
			conn, ctx, err := g.dial(cmd)
			if err != nil {
				return err
			}
			out, err := conn.Service.DeleteSSOOptIn(ctx, args[0])
			if err != nil {
				return err
			}
			return g.render(cmd, out)
		},
	}
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "report what would change without writing")
	return cmd
}
