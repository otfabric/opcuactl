// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/rolemgmt"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

var roleHints = map[ua.StatusCode]string{
	ua.StatusBadUserAccessDenied:         "role management needs the SecurityAdmin role: connect with an administrator identity (--auth username|certificate|issued)",
	ua.StatusBadSecurityModeInsufficient: "role management needs an encrypted channel: --security-mode SignAndEncrypt with --security-policy, --cert and --key",
	ua.StatusBadMethodInvalid:            "the server has no managed RoleSet",
	ua.StatusBadNodeIDUnknown:            "the server has no managed RoleSet",
	ua.StatusBadAlreadyExists:            "it is there already",
	ua.StatusBadNotFound:                 "the role does not have it",
	ua.StatusBadNotSupported:             "the server does not allow this",
	ua.StatusBadRequestNotAllowed:        "the server does not allow this for a role it needs",
}

func newRolesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "roles",
		Aliases: []string{"role"},
		Short:   "Show and manage the roles of a server (Part 18)",
		Long: `Show and manage the roles of a server: its RoleSet with the well-known
roles (Anonymous, AuthenticatedUser, Observer, Operator, Engineer,
Supervisor, ConfigureAdmin, SecurityAdmin ...) and those it added, the
identities each is granted to, and the applications and endpoints it is
limited to (OPC 10000-18 §4).

Servers allow this, reading included, only to a session with the
SecurityAdmin role over a SignAndEncrypt channel.

A role is named by its name (Operator) or its NodeId (i=15680).

Commands that change something ask on a terminal, and need --yes without
one.

Examples:
  SEC="--security-mode SignAndEncrypt --security-policy Basic256Sha256 --cert app.pem --key app.key --trusted-cert server.der --auth username --username secadmin --password-file secadmin.txt"
  opcuactl roles list -e opc.tcp://plc:4840 $SEC
  opcuactl roles grant Operator -e opc.tcp://plc:4840 $SEC --identity user:joe
  opcuactl roles revoke Operator -e opc.tcp://plc:4840 $SEC --identity user:joe --yes`,
	}
	cmd.AddCommand(newRolesListCmd(), newRolesShowCmd(), newRolesAddCmd(), newRolesRemoveCmd(),
		newRolesGrantCmd(true), newRolesGrantCmd(false), newRolesSetCmd())
	return cmd
}

// findRole returns the role that s names.
func findRole(ctx context.Context, set *rolemgmt.RoleSet, s string) (*rolemgmt.Role, error) {
	if id, err := parse.NodeID(s); err == nil && strings.Contains(s, "=") {
		return set.Role(id), nil
	}
	roles, err := set.Roles(ctx)
	if err != nil {
		return nil, changeFailed("reading the RoleSet", err, roleHints)
	}
	var names []string
	for _, r := range roles {
		if roleName(r) == s {
			return r, nil
		}
		names = append(names, roleName(r))
	}
	return nil, exitCodef(exitInvalidInput, "the server has no role %q (%s)", s, strings.Join(names, ", "))
}

func roleName(r *rolemgmt.Role) string {
	if r.BrowseName == nil {
		return ""
	}
	return r.BrowseName.Name
}

// roleModel reads the configuration of a role.
func roleModel(ctx context.Context, r *rolemgmt.Role) (model.Role, error) {
	m := model.Role{NodeID: r.NodeID.String(), Name: roleName(r), Identities: []model.IdentityRule{}, Applications: []string{}, Endpoints: []model.RoleEndpoint{}}
	cfg, err := r.Config(ctx)
	if err != nil {
		return m, err
	}
	for _, i := range cfg.Identities {
		if i != nil {
			m.Identities = append(m.Identities, model.IdentityRule{CriteriaType: parse.IdentityCriteriaName(i.CriteriaType), Criteria: i.Criteria})
		}
	}
	m.Applications = append(m.Applications, cfg.Applications...)
	m.ApplicationsExclude, m.EndpointsExclude, m.CustomConfiguration = cfg.ApplicationsExclude, cfg.EndpointsExclude, cfg.CustomConfiguration
	for _, ep := range slices.DeleteFunc(slices.Clone(cfg.Endpoints), func(ep *ua.EndpointType) bool { return ep == nil }) {
		e := model.RoleEndpoint{EndpointURL: ep.EndpointURL, TransportProfile: ep.TransportProfileURI}
		if ep.SecurityMode != ua.MessageSecurityModeInvalid {
			e.SecurityMode = strings.TrimPrefix(ep.SecurityMode.String(), "MessageSecurityMode")
		}
		if ep.SecurityPolicyURI != "" {
			e.SecurityPolicy = strings.TrimPrefix(ep.SecurityPolicyURI, ua.SecurityPolicyURIPrefix)
		}
		m.Endpoints = append(m.Endpoints, e)
	}
	return m, nil
}

// limit renders the applications or endpoints a role is limited to.
func limit(list []string, exclude bool) string {
	switch {
	case len(list) == 0 && !exclude:
		return "none"
	case len(list) == 0:
		return "any"
	case exclude:
		return "not " + strings.Join(list, ", ")
	}
	return strings.Join(list, ", ")
}

func identityText(rules []model.IdentityRule) string {
	out := make([]string, len(rules))
	for i, r := range rules {
		if out[i] = r.CriteriaType; r.Criteria != "" {
			out[i] += ":" + r.Criteria
		}
	}
	return strings.Join(out, ", ")
}

func endpointText(eps []model.RoleEndpoint) []string {
	out := make([]string, len(eps))
	for i, e := range eps {
		out[i] = strings.Join(strings.Fields(strings.Join([]string{e.EndpointURL, e.SecurityMode, e.SecurityPolicy}, " ")), " ")
	}
	return out
}

func newRolesListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the roles with who has them",
		Long: `List the roles of the RoleSet with the identities they are granted to and
the applications and endpoints they are limited to. With -q only the names.

"any" means no limit; "not ..." lists the excluded ones; "none" is an empty
list that is no exclude list (no application or endpoint has the role).

Examples:
  opcuactl roles list -e opc.tcp://plc:4840 $SEC
  opcuactl roles list -e opc.tcp://plc:4840 $SEC --format json`,
		Args: cobra.NoArgs,
		RunE: func(*cobra.Command, []string) error {
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				roles, err := rolemgmt.New(c).Roles(ctx)
				if err != nil {
					return changeFailed("reading the RoleSet", err, roleHints)
				}
				out := make([]model.Role, len(roles))
				for i, r := range roles {
					if quiet {
						fmt.Println(roleName(r))
						continue
					}
					if out[i], err = roleModel(ctx, r); err != nil {
						return changeFailed("reading the role "+roleName(r), err, roleHints)
					}
				}
				if quiet {
					return nil
				}
				if format.ParseFormat(outputFormat) != format.Table {
					return newWriter().Write(out)
				}
				rows := make([][]string, len(out))
				for i, m := range out {
					rows[i] = []string{m.Name, m.NodeID, identityText(m.Identities), limit(m.Applications, m.ApplicationsExclude), limit(endpointText(m.Endpoints), m.EndpointsExclude)}
				}
				return newWriter().WriteTable([]string{"ROLE", "NODE ID", "IDENTITIES", "APPLICATIONS", "ENDPOINTS"}, rows)
			})
		},
	}
}

func newRolesShowCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "show <role>",
		Short: "Show one role",
		Long: `Show the configuration of one role: its identity mapping rules, the
applications and endpoints it is limited to, and whether the server has more
rules of its own (CustomConfiguration).

Examples:
  opcuactl roles show Operator -e opc.tcp://plc:4840 $SEC
  opcuactl roles show i=15680 -e opc.tcp://plc:4840 $SEC --format json`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				r, err := findRole(ctx, rolemgmt.New(c), args[0])
				if err != nil {
					return err
				}
				m, err := roleModel(ctx, r)
				if err != nil {
					return changeFailed("reading the role "+args[0], err, roleHints)
				}
				if m.Name == "" {
					m.Name = args[0]
				}
				if format.ParseFormat(outputFormat) != format.Table {
					return newWriter().Write(m)
				}
				format.Printf("Role %s (%s)\n", m.Name, m.NodeID)
				format.Printf("  Identities:            %s\n", identityText(m.Identities))
				format.Printf("  Applications:          %s\n", limit(m.Applications, m.ApplicationsExclude))
				format.Printf("  Endpoints:             %s\n", limit(endpointText(m.Endpoints), m.EndpointsExclude))
				format.Printf("  Custom configuration:  %t\n", m.CustomConfiguration)
				return nil
			})
		},
	}
}

func newRolesAddCmd() *cobra.Command {
	var (
		namespaceURI string
		yes          bool
	)
	cmd := &cobra.Command{
		Use:   "add <name>",
		Short: "Add a role",
		Long: `Add a role to the RoleSet (AddRole, OPC 10000-18 §4.2.2). --namespace-uri
qualifies the name; by default the server chooses the namespace. A
well-known role a server does not have yet is added with the namespace URI
http://opcfoundation.org/UA/.

Examples:
  opcuactl roles add Maintenance -e opc.tcp://plc:4840 $SEC --namespace-uri urn:plant:roles --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if ok, err := confirmChange(yes, fmt.Sprintf("Add the role %s to %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				r, err := rolemgmt.New(c).AddRole(ctx, args[0], namespaceURI)
				if err != nil {
					return changeFailed("AddRole", err, roleHints)
				}
				res := change("add-role", args[0])
				res.NodeID = r.NodeID.String()
				return writeChanges([]model.Change{res})
			})
		},
	}
	cmd.Flags().StringVar(&namespaceURI, "namespace-uri", "", "Namespace URI of the name (default: the server chooses)")
	yesFlag(cmd, &yes)
	return cmd
}

func newRolesRemoveCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "remove <role>",
		Short: "Remove a role",
		Long: `Remove a role from the RoleSet (RemoveRole, OPC 10000-18 §4.2.3). Sessions
lose it. Servers refuse to remove roles they need.

Examples:
  opcuactl roles remove Maintenance -e opc.tcp://plc:4840 $SEC --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if ok, err := confirmChange(yes, fmt.Sprintf("Remove the role %s from %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				set := rolemgmt.New(c)
				r, err := findRole(ctx, set, args[0])
				if err != nil {
					return err
				}
				if err := set.RemoveRole(ctx, r.NodeID); err != nil {
					return changeFailed("RemoveRole", err, roleHints)
				}
				return writeChanges([]model.Change{change("remove-role", args[0])})
			})
		},
	}
	yesFlag(cmd, &yes)
	return cmd
}

// newRolesGrantCmd is roles grant, or roles revoke.
func newRolesGrantCmd(grant bool) *cobra.Command {
	var (
		identities, applications, endpoints []string
		yes                                 bool
	)
	cmd := &cobra.Command{
		Use:   "revoke <role>",
		Short: "Remove identities, applications or endpoints from a role",
		Long: `Remove identity mapping rules (RemoveIdentity), ApplicationUris
(RemoveApplication) and endpoints (RemoveEndpoint) from a role (OPC 10000-18
§4.4.6, §4.4.8, §4.4.10). Give them as roles grant takes them, and as roles
show prints them.

Examples:
  opcuactl roles revoke Operator -e opc.tcp://plc:4840 $SEC --identity user:joe --yes`,
		Args: cobra.ExactArgs(1),
	}
	verb, prep, act := "Revoke", "from", "remove"
	if grant {
		verb, prep, act = "Grant", "to", "add"
		cmd.Use = "grant <role>"
		cmd.Short = "Add identities, applications or endpoints to a role"
		cmd.Long = `Add identity mapping rules (AddIdentity), ApplicationUris (AddApplication)
and endpoints (AddEndpoint) to a role (OPC 10000-18 §4.4.5, §4.4.7, §4.4.9).

--identity is who has the role (repeatable):
  user:NAME             the user of a UserName token
  thumbprint:HEX        the user certificate with this thumbprint
  x509:SUBJECT          the user certificate with this subject name
  role:NAME             a role of an issued token
  group:ID              a group of the authorization service
  application:URI       a client application over a signed channel
  anonymous             every session
  authenticated         every session with a user
  trusted-application   every session of a trusted client application
--application limits the role to clients with the ApplicationUri, --role-endpoint
to sessions of an endpoint: URL[,MODE[,POLICY[,TRANSPORT-PROFILE-URI]]], with
the parts left out not compared. roles set makes these lists exclude lists.

Examples:
  opcuactl roles grant Operator -e opc.tcp://plc:4840 $SEC --identity user:joe --identity user:ann --yes
  opcuactl roles grant Engineer -e opc.tcp://plc:4840 $SEC --application urn:plant:engineering --yes
  opcuactl roles grant ConfigureAdmin -e opc.tcp://plc:4840 $SEC --role-endpoint opc.tcp://plc:4840,SignAndEncrypt --yes`
	}
	cmd.RunE = func(_ *cobra.Command, args []string) error {
		type step struct {
			target string
			do     func(ctx context.Context, r *rolemgmt.Role) error
		}
		var steps []step
		for _, s := range identities {
			rule, err := parse.IdentityRule(s)
			if err != nil {
				return exitCodef(exitUsage, "--identity: %v", err)
			}
			steps = append(steps, step{s, func(ctx context.Context, r *rolemgmt.Role) error {
				if grant {
					return r.AddIdentity(ctx, rule)
				}
				return r.RemoveIdentity(ctx, rule)
			}})
		}
		for _, s := range applications {
			steps = append(steps, step{s, func(ctx context.Context, r *rolemgmt.Role) error {
				if grant {
					return r.AddApplication(ctx, s)
				}
				return r.RemoveApplication(ctx, s)
			}})
		}
		for _, s := range endpoints {
			ep, err := parse.RoleEndpoint(s)
			if err != nil {
				return exitCodef(exitUsage, "--role-endpoint: %v", err)
			}
			steps = append(steps, step{s, func(ctx context.Context, r *rolemgmt.Role) error {
				if grant {
					return r.AddEndpoint(ctx, ep)
				}
				return r.RemoveEndpoint(ctx, ep)
			}})
		}
		if len(steps) == 0 {
			return exitCodef(exitUsage, "nothing to %s: give --identity, --application or --role-endpoint", act)
		}
		targets := make([]string, len(steps))
		for i, s := range steps {
			targets[i] = s.target
		}
		if ok, err := confirmChange(yes, fmt.Sprintf("%s %s %s the role %s of %s?", verb, strings.Join(targets, ", "), prep, args[0], connCfg.Endpoint)); !ok {
			return err
		}
		return withClient(func(ctx context.Context, c *opcua.Client) error {
			r, err := findRole(ctx, rolemgmt.New(c), args[0])
			if err != nil {
				return err
			}
			var done []model.Change
			for _, s := range steps {
				if err := s.do(ctx, r); err != nil {
					if len(done) > 0 {
						_ = printChanges(done)
					}
					return changeFailed(fmt.Sprintf("%s %s", strings.ToLower(verb), s.target), err, roleHints)
				}
				done = append(done, change(strings.ToLower(verb), args[0]+": "+s.target))
			}
			return writeChanges(done)
		})
	}
	cmd.Flags().StringArrayVar(&identities, "identity", nil, "Identity mapping rule (repeatable): user:NAME|thumbprint:HEX|x509:SUBJECT|role:NAME|group:ID|application:URI|anonymous|authenticated|trusted-application")
	cmd.Flags().StringArrayVar(&applications, "application", nil, "ApplicationUri of a client (repeatable)")
	cmd.Flags().StringArrayVar(&endpoints, "role-endpoint", nil, "Endpoint (repeatable): URL[,MODE[,POLICY[,TRANSPORT-PROFILE-URI]]]")
	_ = cmd.RegisterFlagCompletionFunc("identity", cobra.FixedCompletions(identityValues(), cobra.ShellCompDirectiveNoFileComp|cobra.ShellCompDirectiveNoSpace))
	yesFlag(cmd, &yes)
	return cmd
}

func identityValues() []string {
	out := make([]string, len(parse.IdentityCriteria))
	for i, c := range parse.IdentityCriteria {
		if out[i] = c.Name; c.Value {
			out[i] += ":"
		}
	}
	return out
}

func newRolesSetCmd() *cobra.Command {
	var applications, endpoints, yes bool
	cmd := &cobra.Command{
		Use:   "set <role>",
		Short: "Make the applications or endpoints of a role an exclude list",
		Long: `Set whether the applications (ApplicationsExclude) and the endpoints
(EndpointsExclude) of a role are the ones that are excluded from it, true, or
the only ones that may have it, false (OPC 10000-18 §4.4.1).

Examples:
  opcuactl roles set Operator -e opc.tcp://plc:4840 $SEC --applications-exclude=false --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			var steps []model.Change
			for _, f := range []struct {
				name  string
				value bool
			}{{"applications-exclude", applications}, {"endpoints-exclude", endpoints}} {
				if cmd.Flags().Changed(f.name) {
					steps = append(steps, change("set", fmt.Sprintf("%s: %s=%t", args[0], f.name, f.value)))
				}
			}
			if len(steps) == 0 {
				return exitCodef(exitUsage, "nothing to set: give --applications-exclude or --endpoints-exclude")
			}
			targets := make([]string, len(steps))
			for i, s := range steps {
				targets[i] = s.Target
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Set %s on %s?", strings.Join(targets, ", "), connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				r, err := findRole(ctx, rolemgmt.New(c), args[0])
				if err != nil {
					return err
				}
				if cmd.Flags().Changed("applications-exclude") {
					if err := r.SetApplicationsExclude(ctx, applications); err != nil {
						return changeFailed("writing ApplicationsExclude", err, roleHints)
					}
				}
				if cmd.Flags().Changed("endpoints-exclude") {
					if err := r.SetEndpointsExclude(ctx, endpoints); err != nil {
						return changeFailed("writing EndpointsExclude", err, roleHints)
					}
				}
				return writeChanges(steps)
			})
		},
	}
	cmd.Flags().BoolVar(&applications, "applications-exclude", false, "Whether the applications of the role are excluded from it")
	cmd.Flags().BoolVar(&endpoints, "endpoints-exclude", false, "Whether the endpoints of the role are excluded from it")
	yesFlag(cmd, &yes)
	return cmd
}
