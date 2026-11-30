// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"math"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/pubsub/sks"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uamethod"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

// The kinds of model.SecurityGroup.
const (
	sksGroup  = "group"
	sksFolder = "folder"
)

// sksRoot is PublishSubscribe.SecurityGroups, the uppermost folder.
var sksRoot = ua.NewNumericNodeID(0, id.PublishSubscribeSecurityGroups)

// sksHints explain the StatusCodes of the Methods of a Security Key Service.
var sksHints = map[ua.StatusCode]string{
	ua.StatusBadSecurityModeInsufficient: "use --security-mode SignAndEncrypt",
	ua.StatusBadUserAccessDenied:         "the roles for this are SecurityKeyServerAdmin and, for set-keys, SecurityKeyServerPush",
	ua.StatusBadMethodInvalid:            "the server does not implement this",
	ua.StatusBadNodeIDUnknown:            "the server has no Security Key Service",
}

// millis is a Duration of a server as text.
func millis(ms float64) string {
	if math.Abs(ms) < float64(math.MaxInt64/int64(time.Millisecond)) {
		return time.Duration(ms * float64(time.Millisecond)).String()
	}
	return fmt.Sprintf("%gms", ms)
}

// securityGroups reads the SecurityGroups below folder, and the folders of
// them, each once.
func securityGroups(ctx context.Context, c *opcua.Client, folder *ua.NodeID, path string, seen map[string]bool) ([]model.SecurityGroup, error) {
	out := []model.SecurityGroup{}
	for ref, err := range usable(c.Node(folder).BrowseAll(ctx, id.HierarchicalReferences, ua.BrowseDirectionForward, ua.NodeClassObject, true)) {
		if err != nil {
			return nil, err
		}
		n := ref.NodeID.NodeID
		g := model.SecurityGroup{NodeID: n.String(), Name: ref.BrowseName.Name, Path: path + ref.BrowseName.Name, Folder: folder.String()}
		if seen[g.NodeID] || ref.TypeDefinition == nil {
			continue
		}
		switch {
		case ref.TypeDefinition.NodeID.Equal(ua.NewNumericNodeID(0, id.SecurityGroupType)):
			props, err := properties(ctx, c, n)
			if err != nil {
				return nil, err
			}
			securityGroupModel(&g, props)
		case ref.TypeDefinition.NodeID.Equal(ua.NewNumericNodeID(0, id.SecurityGroupFolderType)):
			g.Kind = sksFolder
		default:
			continue
		}
		seen[g.NodeID] = true
		out = append(out, g)
		if g.Kind == sksFolder {
			below, err := securityGroups(ctx, c, n, g.Path+"/", seen)
			if err != nil {
				return nil, err
			}
			out = append(out, below...)
		}
	}
	return out, nil
}

// securityGroupModel fills in the properties of a SecurityGroup.
func securityGroupModel(g *model.SecurityGroup, props map[string]*ua.Variant) {
	g.Kind = sksGroup
	g.SecurityGroupID, _ = propertyValue(props, "SecurityGroupId").(string)
	g.SecurityPolicyURI, _ = propertyValue(props, "SecurityPolicyUri").(string)
	if ms, ok := propertyValue(props, "KeyLifetime").(float64); ok {
		g.KeyLifetime = millis(ms)
	}
	g.MaxFutureKeyCount, _ = propertyValue(props, "MaxFutureKeyCount").(uint32)
	g.MaxPastKeyCount, _ = propertyValue(props, "MaxPastKeyCount").(uint32)
}

// sksNode finds the SecurityGroup or folder of a kind by its NodeId,
// SecurityGroupId or path, and returns it and the folder it is in.
func sksNode(ctx context.Context, c *opcua.Client, kind, name string) (node, folder *ua.NodeID, err error) {
	list, err := securityGroups(ctx, c, sksRoot, "", map[string]bool{})
	if err != nil {
		return nil, nil, changeFailed("reading the SecurityGroups", err, sksHints)
	}
	if n, err := parse.NodeID(name); err == nil {
		name = n.String()
	}
	for _, g := range list {
		if g.Kind == kind && (g.NodeID == name || g.Path == name || kind == sksGroup && g.SecurityGroupID == name) {
			// Both are the text of NodeIds.
			node, _ = ua.ParseNodeID(g.NodeID)
			folder, _ = ua.ParseNodeID(g.Folder)
			return node, folder, nil
		}
	}
	err = exitCodef(exitInvalidInput, "the server has no security %s %q", kind, name)
	format.Errf("%v", err)
	return nil, nil, err
}

// sksFolderNode is the folder of --folder: SecurityGroups without it.
func sksFolderNode(ctx context.Context, c *opcua.Client, name string) (*ua.NodeID, error) {
	if name == "" {
		return sksRoot, nil
	}
	n, _, err := sksNode(ctx, c, sksFolder, name)
	return n, err
}

func newPubSubSKSGroupsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "groups",
		Short: "List the SecurityGroups of a Security Key Service",
		Long: `List the SecurityGroups of a Security Key Service and the folders they are in
(PublishSubscribe.SecurityGroups, Part 14 §8.4 and §8.5), without keys.

Examples:
  opcuactl pubsub sks groups -e opc.tcp://sks:4840 --security-mode auto --cert client.pem --key client.key --trusted-cert sks.der`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				list, err := securityGroups(ctx, c, sksRoot, "", map[string]bool{})
				if err != nil {
					return changeFailed("reading the SecurityGroups", err, sksHints)
				}
				if format.ParseFormat(outputFormat) != format.Table {
					return newWriter().Write(list)
				}
				rows := make([][]string, len(list))
				for i, g := range list {
					keys := ""
					if g.Kind == sksGroup {
						keys = fmt.Sprintf("%d past, %d future", g.MaxPastKeyCount, g.MaxFutureKeyCount)
					}
					rows[i] = []string{g.Kind, g.Path, g.SecurityGroupID, g.KeyLifetime, keys, g.SecurityPolicyURI, g.NodeID}
				}
				return newWriter().WriteTable([]string{"KIND", "NAME", "SECURITY GROUP ID", "KEY LIFETIME", "KEYS", "POLICY", "NODE ID"}, rows)
			})
		},
	}
}

func newPubSubSKSAddGroupCmd() *cobra.Command {
	var (
		folder, policy string
		lifetime       time.Duration
		future, past   uint32
		yes            bool
	)
	cmd := &cobra.Command{
		Use:   "add-group <name>",
		Short: "Add a SecurityGroup (AddSecurityGroup)",
		Long: `Add a SecurityGroup to a Security Key Service, or to a folder of one
(AddSecurityGroup, Part 14 §8.5.2). The service creates its keys and may
change the settings: a 0 and an empty policy ask for its own.

Examples:
  opcuactl pubsub sks add-group sg1 -e opc.tcp://sks:4840 --key-lifetime 1h --max-future-keys 3 --yes
  opcuactl pubsub sks add-group sg2 -e opc.tcp://sks:4840 --folder Plant --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if lifetime < 0 {
				return exitCodef(exitUsage, "--key-lifetime must not be negative")
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Add the SecurityGroup %s to %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				obj, err := sksFolderNode(ctx, c, folder)
				if err != nil {
					return err
				}
				out, err := uamethod.CallSecurityGroupFolderTypeAddSecurityGroup(ctx, c, obj, nil, &uamethod.SecurityGroupFolderTypeAddSecurityGroupInput{
					SecurityGroupName: args[0], KeyLifetime: float64(lifetime) / float64(time.Millisecond), SecurityPolicyURI: policy,
					MaxFutureKeyCount: future, MaxPastKeyCount: past,
				})
				if err != nil {
					return changeFailed("adding the SecurityGroup "+args[0], err, sksHints)
				}
				ch := change("add", out.SecurityGroupID)
				ch.NodeID = out.SecurityGroupNodeID.String()
				return writeChanges([]model.Change{ch})
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&folder, "folder", "", "Folder to add it to: a path or NodeId (default: SecurityGroups)")
	f.StringVar(&policy, "policy", "", "SecurityPolicyUri of the keys (default: that of the service)")
	f.DurationVar(&lifetime, "key-lifetime", 0, "Lifetime of a key (0: that of the service)")
	f.Uint32Var(&future, "max-future-keys", 0, "Future keys the service keeps (0: those of the service)")
	f.Uint32Var(&past, "max-past-keys", 0, "Past keys the service keeps")
	yesFlag(cmd, &yes)
	return cmd
}

func newPubSubSKSAddFolderCmd() *cobra.Command {
	var (
		folder string
		yes    bool
	)
	cmd := &cobra.Command{
		Use:   "add-folder <name>",
		Short: "Add a folder for SecurityGroups (AddSecurityGroupFolder)",
		Long: `Add a folder for SecurityGroups to a Security Key Service
(AddSecurityGroupFolder, Part 14 §8.5.4).

Examples:
  opcuactl pubsub sks add-folder Plant -e opc.tcp://sks:4840 --yes
  opcuactl pubsub sks add-folder Line1 -e opc.tcp://sks:4840 --folder Plant --yes`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if ok, err := confirmChange(yes, fmt.Sprintf("Add the folder %s to %s?", args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				obj, err := sksFolderNode(ctx, c, folder)
				if err != nil {
					return err
				}
				out, err := uamethod.CallSecurityGroupFolderTypeAddSecurityGroupFolder(ctx, c, obj, nil,
					&uamethod.SecurityGroupFolderTypeAddSecurityGroupFolderInput{Name: args[0]})
				if err != nil {
					return changeFailed("adding the folder "+args[0], err, sksHints)
				}
				ch := change("add", args[0])
				ch.NodeID = out.SecurityGroupFolderNodeID.String()
				return writeChanges([]model.Change{ch})
			})
		},
	}
	cmd.Flags().StringVar(&folder, "folder", "", "Folder to add it to: a path or NodeId (default: SecurityGroups)")
	yesFlag(cmd, &yes)
	return cmd
}

// sksAction is a command that calls a Method about a SecurityGroup or folder.
type sksAction struct {
	name, short, long, action, question string
	kind                                string
	call                                func(ctx context.Context, c *opcua.Client, node, folder *ua.NodeID) error
}

var sksActions = []sksAction{{
	name: "remove-group", kind: sksGroup, action: "remove", question: "Remove the SecurityGroup",
	short: "Remove a SecurityGroup (RemoveSecurityGroup)",
	long: `Remove a SecurityGroup and its keys from a Security Key Service
(RemoveSecurityGroup, Part 14 §8.5.3). Its publishers and subscribers get no
more keys from it.`,
	call: func(ctx context.Context, c *opcua.Client, node, folder *ua.NodeID) error {
		return uamethod.CallSecurityGroupFolderTypeRemoveSecurityGroup(ctx, c, folder, nil, &uamethod.SecurityGroupFolderTypeRemoveSecurityGroupInput{SecurityGroupNodeID: node})
	},
}, {
	name: "remove-folder", kind: sksFolder, action: "remove", question: "Remove, with the SecurityGroups in it, the folder",
	short: "Remove a folder of SecurityGroups (RemoveSecurityGroupFolder)",
	long: `Remove a folder of SecurityGroups, with what is in it, from a Security Key
Service (RemoveSecurityGroupFolder, Part 14 §8.5.5).`,
	call: func(ctx context.Context, c *opcua.Client, node, folder *ua.NodeID) error {
		return uamethod.CallSecurityGroupFolderTypeRemoveSecurityGroupFolder(ctx, c, folder, nil, &uamethod.SecurityGroupFolderTypeRemoveSecurityGroupFolderInput{SecurityGroupFolderNodeID: node})
	},
}, {
	name: "invalidate-keys", kind: sksGroup, action: "invalidate-keys", question: "Invalidate the keys of the SecurityGroup",
	short: "Invalidate the keys of a SecurityGroup (InvalidateKeys)",
	long: `Make all keys of a SecurityGroup invalid and create new ones (InvalidateKeys,
Part 14 §8.4.2), for keys that are known to others.`,
	call: func(ctx context.Context, c *opcua.Client, node, _ *ua.NodeID) error {
		return uamethod.CallSecurityGroupTypeInvalidateKeys(ctx, c, node, nil)
	},
}, {
	name: "force-rotation", kind: sksGroup, action: "force-rotation", question: "Go to the next key of the SecurityGroup",
	short: "Go to the next key of a SecurityGroup (ForceKeyRotation)",
	long: `Make a Security Key Service go to the next key of a SecurityGroup before the
current one is at its end (ForceKeyRotation, Part 14 §8.4.3).`,
	call: func(ctx context.Context, c *opcua.Client, node, _ *ua.NodeID) error {
		return uamethod.CallSecurityGroupTypeForceKeyRotation(ctx, c, node, nil)
	},
}}

func newPubSubSKSActionCmd(a sksAction) *cobra.Command {
	var yes bool
	arg := "<SecurityGroupId|path|node>"
	if a.kind == sksFolder {
		arg = "<path|node>"
	}
	cmd := &cobra.Command{
		Use:   a.name + " " + arg,
		Short: a.short,
		Long:  a.long + "\n\nExamples:\n  opcuactl pubsub sks " + a.name + " Plant -e opc.tcp://sks:4840 --yes",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			if ok, err := confirmChange(yes, fmt.Sprintf("%s %s of %s?", a.question, args[0], connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				node, folder, err := sksNode(ctx, c, a.kind, args[0])
				if err != nil {
					return err
				}
				if err := a.call(ctx, c, node, folder); err != nil {
					return changeFailed(a.name+" "+args[0], err, sksHints)
				}
				return writeChanges([]model.Change{change(a.action, args[0])})
			})
		},
	}
	yesFlag(cmd, &yes)
	return cmd
}

func newPubSubSKSSetKeysCmd() *cobra.Command {
	var (
		file, group string
		next        time.Duration
		yes         bool
	)
	cmd := &cobra.Command{
		Use:   "set-keys",
		Short: "Give a publisher or subscriber the keys of a SecurityGroup (SetSecurityKeys)",
		Long: `Push keys of a SecurityGroup to a publisher or subscriber (SetSecurityKeys,
Part 14 §9.1.3.3), as a Security Key Service that pushes does. The keys come
from a file, as pubsub sks get-keys --show-keys --format json writes it; they
are never arguments and never printed. Treat the file as a secret.

The server takes them over an encrypted session only, and from those it lets.
The time to the next key is the one in the file: a file that was written a
while ago needs --time-to-next-key.

Examples:
  opcuactl pubsub sks set-keys -e opc.tcp://plc:4840 --keys-file keys.json --yes
  opcuactl pubsub sks set-keys -e opc.tcp://plc:4840 --keys-file keys.json --time-to-next-key 20m --yes`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if file == "" {
				return exitCodef(exitUsage, "--keys-file is required")
			}
			keys, err := readKeysFile(file)
			if err != nil {
				return exitCode(exitInvalidInput, err)
			}
			if keys.times != nil {
				return exitCodef(exitInvalidInput, "%s: %w", file, keys.times)
			}
			if next < 0 {
				return exitCodef(exitUsage, "--time-to-next-key must not be negative")
			}
			if cmd.Flags().Changed("time-to-next-key") {
				keys.TimeToNextKey = next
			}
			if group == "" {
				group = keys.group
			}
			if group == "" {
				return exitCodef(exitUsage, "%s names no SecurityGroup: give it with --security-group", file)
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Set %d keys of the SecurityGroup %s at %s?", len(keys.Keys), group, connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				if err := sks.SetSecurityKeys(ctx, c, group, &keys.Result); err != nil {
					return changeFailed("SetSecurityKeys", err, sksHints)
				}
				return writeChanges([]model.Change{change("set-keys", group)})
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&file, "keys-file", "", "File with the keys, saved with 'pubsub sks get-keys --show-keys --format json'")
	f.StringVar(&group, "security-group", "", "SecurityGroupId (default: that of the file)")
	f.DurationVar(&next, "time-to-next-key", 0, "Time until the next key is used (default: that of the file)")
	yesFlag(cmd, &yes)
	return cmd
}
