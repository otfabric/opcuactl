// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"crypto"
	"crypto/tls"
	"fmt"
	"strings"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/gds"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

func newGDSKeyCredentialCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "keycredential",
		Aliases: []string{"keycredentials"},
		Short:   "Manage the credentials a server uses for brokers and services",
		Long: `Show and change the KeyCredentials of a server (OPC 10000-12 §8.6): the names
and secrets it uses for resources such as an MQTT broker. Servers let
administrators do so, over an encrypted session. No command reads a secret
back.

create, update and delete ask on a terminal, and need --yes without one.

Examples:
  opcuactl gds keycredential list -e opc.tcp://plc:4840 --security-mode auto --cert admin.pem --key admin.key --trusted-cert plc.der --auth username --username admin --password-file admin.txt
  opcuactl gds keycredential create -e opc.tcp://plc:4840 broker --resource urn:broker --url mqtts://broker:8883 --yes
  opcuactl gds keycredential update -e opc.tcp://plc:4840 broker --id plc7 --secret-file secret.txt --yes
  opcuactl gds keycredential delete -e opc.tcp://plc:4840 broker --yes`,
	}
	cmd.AddCommand(newKeyCredentialListCmd(), newKeyCredentialCreateCmd(), newKeyCredentialUpdateCmd(), newKeyCredentialDeleteCmd())
	return cmd
}

// keyCredentials reads the KeyCredential objects of a server.
func keyCredentials(ctx context.Context, c *opcua.Client) ([]model.KeyCredential, error) {
	out := []model.KeyCredential{}
	for ref, err := range usable(c.Node(gds.KeyCredentialConfiguration).BrowseAll(ctx, id.HierarchicalReferences, ua.BrowseDirectionForward, ua.NodeClassObject, true)) {
		if err != nil {
			return nil, err
		}
		props, err := properties(ctx, c, ref.NodeID.NodeID)
		if err != nil {
			return nil, err
		}
		out = append(out, keyCredentialModel(ref.NodeID.NodeID, ref.BrowseName.Name, props))
	}
	return out, nil
}

// keyCredentialModel is a KeyCredential with its properties.
func keyCredentialModel(n *ua.NodeID, name string, props map[string]*ua.Variant) model.KeyCredential {
	k := model.KeyCredential{NodeID: n.String(), Name: name, EndpointURLs: []string{}}
	k.ResourceURI, _ = propertyValue(props, "ResourceUri").(string)
	k.ProfileURI, _ = propertyValue(props, "ProfileUri").(string)
	if urls, ok := propertyValue(props, "EndpointUrls").([]string); ok {
		k.EndpointURLs = urls
	}
	if st, ok := propertyValue(props, "ServiceStatus").(ua.StatusCode); ok {
		k.ServiceStatus = st.Symbol()
	}
	return k
}

// keyCredential returns the node of a KeyCredential by name or NodeId.
func keyCredential(ctx context.Context, c *opcua.Client, name string) (*ua.NodeID, error) {
	if n, err := parse.NodeID(name); err == nil && strings.Contains(name, "=") {
		return n, nil
	}
	list, err := keyCredentials(ctx, c)
	if err != nil {
		return nil, gdsFailed("reading the KeyCredentials", err)
	}
	for _, k := range list {
		if k.Name == name {
			return parse.NodeID(k.NodeID)
		}
	}
	return nil, exitCodef(exitInvalidInput, "the server has no KeyCredential %q", name)
}

func newKeyCredentialListCmd() *cobra.Command {
	return &cobra.Command{
		Use:     "list",
		Aliases: []string{"ls"},
		Short:   "List the KeyCredentials of a server",
		Long: `List the KeyCredentials of a server: the resource each is for, its URLs and
the result of its last use.

Examples:
  opcuactl gds keycredential list -e opc.tcp://plc:4840 --security-mode auto --cert admin.pem --key admin.key --trusted-cert plc.der --format json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				list, err := keyCredentials(ctx, c)
				if err != nil {
					return gdsFailed("reading the KeyCredentials", err)
				}
				if format.ParseFormat(outputFormat) != format.Table {
					return newWriter().Write(list)
				}
				rows := make([][]string, len(list))
				for i, k := range list {
					rows[i] = []string{k.Name, k.ResourceURI, strings.Join(k.EndpointURLs, ", "), k.ServiceStatus, k.NodeID}
				}
				return newWriter().WriteTable([]string{"NAME", "RESOURCE", "URLS", "LAST USE", "NODE ID"}, rows)
			})
		},
	}
}

func newKeyCredentialCreateCmd() *cobra.Command {
	var (
		resource, profile string
		urls              []string
		yes               bool
	)
	cmd := &cobra.Command{
		Use:   "create <name>",
		Short: "Create a KeyCredential (CreateCredential)",
		Long: `Create a KeyCredential. It has no secret, and is not used, before
gds keycredential update.

Examples:
  opcuactl gds keycredential create -e opc.tcp://plc:4840 broker --resource urn:broker --url mqtts://broker:8883 --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if resource == "" {
				return exitCodef(exitUsage, "--resource is required")
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Create the KeyCredential %s of %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withGDS(func(ctx context.Context, g *gds.Client) error {
				n, err := g.CreateKeyCredential(ctx, args[0], resource, profile, urls)
				if err != nil {
					return gdsFailed("creating the KeyCredential "+args[0], err)
				}
				ch := change("create", args[0])
				ch.NodeID = n.String()
				return writeChanges([]model.Change{ch})
			})
		},
	}
	cmd.Flags().StringVar(&resource, "resource", "", "ResourceUri: what accepts the credential (required)")
	cmd.Flags().StringVar(&profile, "profile", "", "ProfileUri: the authentication mechanism")
	cmd.Flags().StringArrayVar(&urls, "url", nil, "URL of the resource (repeatable)")
	yesFlag(cmd, &yes)
	return cmd
}

func newKeyCredentialUpdateCmd() *cobra.Command {
	var (
		credentialID, secretFile, policy string
		encrypt, yes                     bool
	)
	cmd := &cobra.Command{
		Use:   "update <name|node>",
		Short: "Set the identifier and secret of a KeyCredential (UpdateCredential)",
		Long: `Set the identifier (user name) and the secret (password) of a KeyCredential.
The secret is read from --secret-file (- for stdin), never from an argument.

It goes to the server in the encrypted session. --encrypt encrypts it also by
itself, with a key of the server, and with --encrypt-policy with that security
policy only. An ECC policy signs it with --cert and --key (PEM).

Examples:
  opcuactl gds keycredential update -e opc.tcp://plc:4840 broker --id plc7 --secret-file secret.txt --yes
  opcuactl gds keycredential update -e opc.tcp://plc:4840 broker --id plc7 --secret-file - --encrypt --yes < secret.txt`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if credentialID == "" || secretFile == "" {
				return exitCodef(exitUsage, "--id and --secret-file are required")
			}
			if policy != "" && !encrypt {
				return exitCodef(exitUsage, "--encrypt-policy needs --encrypt")
			}
			if secretFile == "-" && !yes {
				return exitCodef(exitUsage, "--secret-file - needs --yes: there is no terminal to ask on")
			}
			u := &gds.KeyCredentialUpdate{CredentialID: credentialID, Encrypt: encrypt}
			if policy != "" {
				u.SecurityPolicyURI = parse.SecurityPolicy(policy)
			}
			if encrypt && connCfg.CertFile != "" && connCfg.KeyFile != "" {
				// For an ECC policy; another needs no signature.
				if pair, err := tls.LoadX509KeyPair(connCfg.CertFile, connCfg.KeyFile); err == nil {
					u.Key, _ = pair.PrivateKey.(crypto.Signer)
					for _, der := range pair.Certificate {
						u.Certificate = append(u.Certificate, der...)
					}
				}
			}
			secret, err := readSecret(secretFile)
			if err != nil {
				return exitCodef(exitInvalidInput, "--secret-file: %v", err)
			}
			u.Secret = []byte(secret)
			if ok, err := confirmChange(yes, fmt.Sprintf("Change the KeyCredential %s of %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				n, err := keyCredential(ctx, c, args[0])
				if err != nil {
					return err
				}
				if err := gds.New(c).UpdateKeyCredential(ctx, n, u); err != nil {
					return gdsFailed("updating the KeyCredential "+args[0], err)
				}
				return writeChanges([]model.Change{change("update", args[0])})
			})
		},
	}
	cmd.Flags().StringVar(&credentialID, "id", "", "CredentialId, such as a user name (required)")
	cmd.Flags().StringVar(&secretFile, "secret-file", "", "File with the secret (required, - for stdin)")
	cmd.Flags().BoolVar(&encrypt, "encrypt", false, "Encrypt the secret by itself too, with a key of the server")
	cmd.Flags().StringVar(&policy, "encrypt-policy", "", "Security policy that encrypts the secret (default: the server chooses)")
	yesFlag(cmd, &yes)
	_ = cmd.RegisterFlagCompletionFunc("encrypt-policy", fixedCompletion(securityPolicyValues))
	return cmd
}

func newKeyCredentialDeleteCmd() *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:     "delete <name|node>",
		Aliases: []string{"rm"},
		Short:   "Delete a KeyCredential (DeleteCredential)",
		Long: `Delete a KeyCredential of a server.

Examples:
  opcuactl gds keycredential delete -e opc.tcp://plc:4840 broker --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if ok, err := confirmChange(yes, fmt.Sprintf("Delete the KeyCredential %s of %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				n, err := keyCredential(ctx, c, args[0])
				if err != nil {
					return err
				}
				if err := gds.New(c).DeleteKeyCredential(ctx, n); err != nil {
					return gdsFailed("deleting the KeyCredential "+args[0], err)
				}
				return writeChanges([]model.Change{change("delete", args[0])})
			})
		},
	}
	yesFlag(cmd, &yes)
	return cmd
}
