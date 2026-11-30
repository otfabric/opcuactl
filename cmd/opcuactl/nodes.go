// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

var nodeHints = map[ua.StatusCode]string{
	ua.StatusBadServiceUnsupported:     "the server has no node management",
	ua.StatusBadUserAccessDenied:       "the session may not change this node",
	ua.StatusBadNodeIDExists:           "another --node-id, or none for one the server assigns",
	ua.StatusBadNodeIDRejected:         "the server does not take this --node-id",
	ua.StatusBadBrowseNameDuplicated:   "the parent has a node of that name",
	ua.StatusBadTypeDefinitionInvalid:  "--type-def names no type of this node class",
	ua.StatusBadReferenceTypeIDInvalid: "--ref names no reference type",
	ua.StatusBadReferenceNotAllowed:    "--ref may not be used between these nodes",
	ua.StatusBadParentNodeIDInvalid:    "the parent does not exist",
}

func newNodesCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "nodes",
		Short: "Add and delete nodes and references of a server",
		Long: `Add and delete nodes and references with the NodeManagement services
(OPC 10000-4 §5.8), on servers that have them.

Reference types, types and data types are NodeIds or names of namespace 0:
Organizes, HasComponent, FolderType, Double.

Every command changes the server: it asks on a terminal, and needs --yes
without one.

Examples:
  opcuactl nodes add -e opc.tcp://plc:4840 --parent i=85 --name 2:Recipes --type-def FolderType --yes
  opcuactl nodes add -e opc.tcp://plc:4840 --parent "ns=2;s=Recipes" --name 2:Speed --class variable --value 12.5 --type double --yes
  opcuactl nodes add-ref -e opc.tcp://plc:4840 "ns=2;s=Recipes" "ns=2;s=Speed" --ref Organizes --yes
  opcuactl nodes delete -e opc.tcp://plc:4840 "ns=2;s=Speed"`,
	}
	cmd.AddCommand(newNodesAddCmd(), newNodesDeleteCmd(), newNodesAddRefCmd(), newNodesDeleteRefCmd())
	return cmd
}

// newNode is the node of nodes add.
type newNode struct {
	parent, name, nodeID, class, typeDef, ref string
	displayName, description                  string
	value, valueType, dataType                string
	writable                                  bool
	events                                    bool
}

// variable returns the attributes of a variable.
func (n *newNode) variable(display, description *ua.LocalizedText) (*ua.VariableAttributes, error) {
	a := &ua.VariableAttributes{
		DisplayName: display, Description: description,
		ValueRank:   -1,
		AccessLevel: uint8(ua.AccessLevelTypeCurrentRead),
	}
	mask := ua.NodeAttributesMaskDataType | ua.NodeAttributesMaskValueRank | ua.NodeAttributesMaskAccessLevel | ua.NodeAttributesMaskUserAccessLevel
	if n.writable {
		a.AccessLevel |= uint8(ua.AccessLevelTypeCurrentWrite)
	}
	a.UserAccessLevel = a.AccessLevel
	a.DataType = ua.NewNumericNodeID(0, id.BaseDataType)
	if n.value != "" {
		v, err := parseVariant(n.value, n.valueType)
		if err != nil {
			return nil, exitCodef(exitUsage, "invalid --value: %v", err)
		}
		a.Value = v
		mask |= ua.NodeAttributesMaskValue
		a.DataType = ua.NewNumericNodeID(0, uint32(v.Type()))
		if v.Type() == ua.TypeIDVariant {
			a.DataType = ua.NewNumericNodeID(0, id.BaseDataType)
		}
		if v.IsArray() {
			a.ValueRank = 1
			if dims := v.ArrayDimensions(); len(dims) > 1 {
				a.ValueRank = int32(len(dims))
			}
		}
	}
	if n.dataType != "" {
		var err error
		if a.DataType, err = parse.StandardNodeID(n.dataType); err != nil {
			return nil, exitCodef(exitUsage, "invalid --data-type: %v", err)
		}
	}
	a.SpecifiedAttributes = uint32(mask | n.texts())
	return a, nil
}

// texts is the mask of the attributes every node class has.
func (n *newNode) texts() ua.NodeAttributesMask {
	mask := ua.NodeAttributesMaskDisplayName
	if n.description != "" {
		mask |= ua.NodeAttributesMaskDescription
	}
	return mask
}

// item returns the node to add.
func (n *newNode) item() (*ua.AddNodesItem, error) {
	parent, err := parse.NodeID(n.parent)
	if err != nil {
		return nil, exitCodef(exitUsage, "invalid --parent: %v", err)
	}
	name := parse.QualifiedName(n.name)
	if name.Name == "" {
		return nil, exitCodef(exitUsage, "--name is required")
	}
	ref, err := parse.StandardNodeID(n.ref)
	if err != nil {
		return nil, exitCodef(exitUsage, "invalid --ref: %v", err)
	}
	item := &ua.AddNodesItem{
		ParentNodeID:       ua.NewExpandedNodeID(parent, "", 0),
		ReferenceTypeID:    ref,
		RequestedNewNodeID: ua.NewTwoByteExpandedNodeID(0),
		BrowseName:         name,
		TypeDefinition:     ua.NewTwoByteExpandedNodeID(0),
	}
	if n.nodeID != "" {
		nid, err := parse.NodeID(n.nodeID)
		if err != nil {
			return nil, exitCodef(exitUsage, "invalid --node-id: %v", err)
		}
		item.RequestedNewNodeID = ua.NewExpandedNodeID(nid, "", 0)
	}
	display := ua.NewLocalizedText(name.Name)
	if n.displayName != "" {
		display = ua.NewLocalizedText(n.displayName)
	}
	description := ua.NewLocalizedText(n.description)
	notifier, mask := uint8(0), n.texts()
	if n.events {
		notifier = uint8(ua.EventNotifierTypeSubscribeToEvents)
		mask |= ua.NodeAttributesMaskEventNotifier
	}
	typeDef := n.typeDef
	switch strings.ToLower(n.class) {
	case "object":
		item.NodeClass = ua.NodeClassObject
		item.NodeAttributes = ua.NewExtensionObject(&ua.ObjectAttributes{
			SpecifiedAttributes: uint32(mask), DisplayName: display, Description: description, EventNotifier: notifier,
		})
		if typeDef == "" {
			typeDef = "BaseObjectType"
		}
	case "variable":
		item.NodeClass = ua.NodeClassVariable
		a, err := n.variable(display, description)
		if err != nil {
			return nil, err
		}
		item.NodeAttributes = ua.NewExtensionObject(a)
		if typeDef == "" {
			typeDef = "BaseDataVariableType"
		}
	case "view":
		item.NodeClass = ua.NodeClassView
		item.NodeAttributes = ua.NewExtensionObject(&ua.ViewAttributes{
			SpecifiedAttributes: uint32(mask), DisplayName: display, Description: description, EventNotifier: notifier,
		})
		if typeDef != "" {
			return nil, exitCodef(exitUsage, "a view has no --type-def")
		}
	default:
		return nil, exitCodef(exitUsage, "unknown --class %q (valid: object, variable, view)", n.class)
	}
	if item.NodeClass != ua.NodeClassVariable && (n.value != "" || n.dataType != "" || n.writable) {
		return nil, exitCodef(exitUsage, "--value, --data-type and --writable need --class variable")
	}
	if item.NodeClass == ua.NodeClassVariable && n.events {
		return nil, exitCodef(exitUsage, "--events needs --class object or view")
	}
	if typeDef != "" {
		t, err := parse.StandardNodeID(typeDef)
		if err != nil {
			return nil, exitCodef(exitUsage, "invalid --type-def: %v", err)
		}
		item.TypeDefinition = ua.NewExpandedNodeID(t, "", 0)
	}
	return item, nil
}

// parseVariant converts a value as write value does.
func parseVariant(value, typeName string) (*ua.Variant, error) {
	if parse.IsUAEncodedType(typeName) {
		return parse.UAVariant(value, typeName)
	}
	v, err := parse.CoerceValue(value, typeName)
	if err != nil {
		return nil, err
	}
	return ua.NewVariant(v)
}

func newNodesAddCmd() *cobra.Command {
	var (
		n   newNode
		yes bool
	)
	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add a node (AddNodes)",
		Long: `Add an object, variable or view. The server assigns the NodeId unless
--node-id requests one, and adds the mandatory children of the type.

--quiet prints the NodeId of the new node only.

Examples:
  opcuactl nodes add -e opc.tcp://plc:4840 --parent i=85 --name 2:Recipes --type-def FolderType --yes
  opcuactl nodes add -e opc.tcp://plc:4840 --parent "ns=2;s=Recipes" --name 2:Speed --node-id "ns=2;s=Speed" --class variable --value 12.5 --type double --writable --yes
  opcuactl nodes add -e opc.tcp://plc:4840 --parent i=87 --ref Organizes --name 2:Operators --class view`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			item, err := n.item()
			if err != nil {
				return err
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Add the %s %s under %s of %s?", strings.ToLower(n.class), n.name, n.parent, connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				resp, err := c.AddNodes(ctx, &ua.AddNodesRequest{NodesToAdd: []*ua.AddNodesItem{item}})
				if err != nil {
					return changeFailed("adding "+n.name, err, nodeHints)
				}
				if len(resp.Results) != 1 || resp.Results[0] == nil {
					return changeFailed("adding "+n.name, ua.StatusBadUnknownResponse, nodeHints)
				}
				r := resp.Results[0]
				ch := change("add", n.name)
				ch.Status, ch.StatusCode = r.StatusCode.Symbol(), r.StatusCode.Uint32()
				if r.AddedNodeID != nil && !isBadStatus(r.StatusCode) {
					ch.NodeID = r.AddedNodeID.String()
				}
				return writeNodeChanges([]model.Change{ch}, n.name)
			})
		},
	}
	f := cmd.Flags()
	f.StringVar(&n.parent, "parent", "", "Node the new node is under (required)")
	f.StringVar(&n.name, "name", "", "BrowseName of the new node, ns:Name (required)")
	f.StringVar(&n.nodeID, "node-id", "", "NodeId of the new node (default: the server assigns one)")
	f.StringVar(&n.class, "class", "object", "Node class: object, variable or view")
	f.StringVar(&n.typeDef, "type-def", "", "Type of the new node (default: BaseObjectType, BaseDataVariableType)")
	f.StringVar(&n.ref, "ref", "Organizes", "Reference type from the parent to the new node")
	f.StringVar(&n.displayName, "display-name", "", "DisplayName (default: the name)")
	f.StringVar(&n.description, "description", "", "Description")
	f.StringVar(&n.value, "value", "", "Value of a variable, as in write value")
	f.StringVar(&n.valueType, "type", "", "Type of --value, as in write value")
	f.StringVar(&n.dataType, "data-type", "", "DataType of a variable (default: that of --value, or BaseDataType)")
	f.BoolVar(&n.writable, "writable", false, "The value of the variable may be written")
	f.BoolVar(&n.events, "events", false, "Clients may subscribe to events of the object or view")
	yesFlag(cmd, &yes)
	_ = cmd.RegisterFlagCompletionFunc("class", fixedCompletion([]string{"object", "variable", "view"}))
	_ = cmd.RegisterFlagCompletionFunc("ref", fixedCompletion(refTypeValues))
	return cmd
}

var refTypeValues = []string{"Organizes", "HasComponent", "HasProperty", "HasOrderedComponent", "HasEventSource", "HasNotifier"}

// writeNodeChanges is writeChanges, with the hint of the failures.
func writeNodeChanges(results []model.Change, what string) error {
	for _, r := range results {
		if code := ua.StatusCode(r.StatusCode); isBadStatus(code) {
			target := r.Target
			if what != "" {
				target = what
			}
			msg := fmt.Sprintf("%s %s: %v", r.Action, target, code)
			if hint := nodeHints[code]; hint != "" {
				msg += " (" + hint + ")"
			}
			format.Errf("%s", msg)
		}
	}
	return writeChanges(results)
}

func newNodesDeleteCmd() *cobra.Command {
	var keepTargets, yes bool
	cmd := &cobra.Command{
		Use:     "delete <node>...",
		Aliases: []string{"rm"},
		Short:   "Delete nodes (DeleteNodes)",
		Long: `Delete nodes and, unless --keep-target-references, the references to them.
What becomes of the nodes below is up to the server.

Examples:
  opcuactl nodes delete -e opc.tcp://plc:4840 "ns=2;s=Speed"
  opcuactl nodes delete -e opc.tcp://plc:4840 "ns=2;s=A" "ns=2;s=B" --yes`,
		Args: cobra.MinimumNArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			req := &ua.DeleteNodesRequest{}
			for _, a := range args {
				nid, err := parse.NodeID(a)
				if err != nil {
					return exitCode(exitUsage, err)
				}
				req.NodesToDelete = append(req.NodesToDelete, &ua.DeleteNodesItem{NodeID: nid, DeleteTargetReferences: !keepTargets})
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Delete %s of %s?", strings.Join(args, ", "), connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				resp, err := c.DeleteNodes(ctx, req)
				if err != nil {
					return changeFailed("deleting nodes", err, nodeHints)
				}
				return statusChanges("delete", args, resp.Results)
			})
		},
	}
	cmd.Flags().BoolVar(&keepTargets, "keep-target-references", false, "Keep the references of other nodes to the deleted ones")
	yesFlag(cmd, &yes)
	return cmd
}

// statusChanges prints one result per target.
func statusChanges(action string, targets []string, codes []ua.StatusCode) error {
	if len(codes) != len(targets) {
		return changeFailed(action, ua.StatusBadUnknownResponse, nil)
	}
	results := make([]model.Change, len(targets))
	for i, code := range codes {
		results[i] = model.Change{Action: action, Target: targets[i], Status: code.Symbol(), StatusCode: code.Uint32()}
	}
	return writeNodeChanges(results, "")
}

// nodeReference is the reference of add-ref and delete-ref.
type nodeReference struct {
	ref     string
	inverse bool
}

func (r *nodeReference) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&r.ref, "ref", "", "Reference type (required)")
	cmd.Flags().BoolVar(&r.inverse, "inverse", false, "The reference points from the target to the source")
	_ = cmd.RegisterFlagCompletionFunc("ref", fixedCompletion(refTypeValues))
}

// parse returns the source, target and type, and how to name the reference.
func (r *nodeReference) parse(args []string) (source, target, refType *ua.NodeID, name string, err error) {
	if source, err = parse.NodeID(args[0]); err == nil {
		target, err = parse.NodeID(args[1])
	}
	if err != nil {
		return nil, nil, nil, "", exitCode(exitUsage, err)
	}
	if r.ref == "" {
		return nil, nil, nil, "", exitCodef(exitUsage, "--ref is required")
	}
	if refType, err = parse.StandardNodeID(r.ref); err != nil {
		return nil, nil, nil, "", exitCodef(exitUsage, "invalid --ref: %v", err)
	}
	arrow := fmt.Sprintf("%s -%s-> %s", args[0], r.ref, args[1])
	if r.inverse {
		arrow = fmt.Sprintf("%s <-%s- %s", args[0], r.ref, args[1])
	}
	return source, target, refType, arrow, nil
}

// remoteTarget is where the target of a reference to another server is.
type remoteTarget struct {
	server, namespace string
}

func (f *remoteTarget) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.server, "target-server", "", "ApplicationUri of the server the target is on (default: this server)")
	cmd.Flags().StringVar(&f.namespace, "target-namespace", "", "Namespace URI of a target on another server")
}

func (f *remoteTarget) check(target *ua.NodeID) error {
	if (f.server == "") != (f.namespace == "") || f.server != "" && target.Namespace() != 0 {
		return exitCodef(exitUsage, "--target-server and --target-namespace go together, with a target without a namespace (s=Speed)")
	}
	return nil
}

// index is the index of the server of the target in the ServerArray of c,
// that of the requested server for none.
func (f *remoteTarget) index(ctx context.Context, c *opcua.Client) (uint32, error) {
	if f.server == "" {
		return 0, nil
	}
	dv, err := c.ReadValue(ctx, ua.NewNumericNodeID(0, id.ServerServerArray))
	if err != nil {
		return 0, changeFailed("reading the ServerArray", err, nil)
	}
	var servers []string
	if dv.Value != nil {
		servers, _ = dv.Value.Value().([]string)
	}
	i := slices.Index(servers, f.server)
	if i < 0 {
		return 0, exitCodef(exitInvalidInput, "the ServerArray of the server has no %s", f.server)
	}
	return uint32(i), nil
}

func newNodesAddRefCmd() *cobra.Command {
	var (
		r   nodeReference
		far remoteTarget
		yes bool
	)
	cmd := &cobra.Command{
		Use:   "add-ref <source> <target>",
		Short: "Add a reference (AddReferences)",
		Long: `Add a reference between two nodes. The class of the target is read from
the server.

A target on another server has the ApplicationUri of that server in
--target-server and its namespace URI in --target-namespace; the target
itself is then written without a namespace: s=Speed.

Examples:
  opcuactl nodes add-ref -e opc.tcp://plc:4840 "ns=2;s=Line1" "ns=2;s=Speed" --ref Organizes --yes
  opcuactl nodes add-ref -e opc.tcp://plc:4840 "ns=2;s=Line1" "s=Speed" --ref Organizes --target-server urn:other:plc --target-namespace http://example.com/line --yes`,
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			source, target, refType, name, err := r.parse(args)
			if err != nil {
				return err
			}
			if err := far.check(target); err != nil {
				return err
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Add the reference %s to %s?", name, connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				class := ua.NodeClassUnspecified
				if far.server == "" {
					if class, err = c.Node(target).NodeClass(ctx); err != nil {
						return changeFailed("reading the node class of "+args[1], err, nodeHints)
					}
				}
				resp, err := c.AddReferences(ctx, &ua.AddReferencesRequest{ReferencesToAdd: []*ua.AddReferencesItem{{
					SourceNodeID: source, ReferenceTypeID: refType, IsForward: !r.inverse,
					TargetServerURI: far.server, TargetNodeID: ua.NewExpandedNodeID(target, far.namespace, 0), TargetNodeClass: class,
				}}})
				if err != nil {
					return changeFailed("adding the reference", err, nodeHints)
				}
				return statusChanges("add-ref", []string{name}, resp.Results)
			})
		},
	}
	r.register(cmd)
	far.register(cmd)
	yesFlag(cmd, &yes)
	return cmd
}

func newNodesDeleteRefCmd() *cobra.Command {
	var (
		r       nodeReference
		far     remoteTarget
		oneSide bool
		yes     bool
	)
	cmd := &cobra.Command{
		Use:   "delete-ref <source> <target>",
		Short: "Delete a reference (DeleteReferences)",
		Long: `Delete a reference between two nodes and, unless --one-side, its other end.

A target on another server has the ApplicationUri of that server in
--target-server, which the ServerArray of the server must list, and its
namespace URI in --target-namespace, as for nodes add-ref. Its other end is
on that server and stays.

Examples:
  opcuactl nodes delete-ref -e opc.tcp://plc:4840 "ns=2;s=Line1" "ns=2;s=Speed" --ref Organizes --yes
  opcuactl nodes delete-ref -e opc.tcp://plc:4840 "ns=2;s=Line1" "s=Speed" --ref Organizes --target-server urn:other:plc --target-namespace http://example.com/line --yes`,
		Args: cobra.ExactArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			source, target, refType, name, err := r.parse(args)
			if err != nil {
				return err
			}
			if err := far.check(target); err != nil {
				return err
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Delete the reference %s of %s?", name, connCfg.Endpoint)); !ok {
				return err
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				server, err := far.index(ctx, c)
				if err != nil {
					return err
				}
				resp, err := c.DeleteReferences(ctx, &ua.DeleteReferencesRequest{ReferencesToDelete: []*ua.DeleteReferencesItem{{
					SourceNodeID: source, ReferenceTypeID: refType, IsForward: !r.inverse,
					TargetNodeID: ua.NewExpandedNodeID(target, far.namespace, server), DeleteBidirectional: !oneSide,
				}}})
				if err != nil {
					return changeFailed("deleting the reference", err, nodeHints)
				}
				return statusChanges("delete-ref", []string{name}, resp.Results)
			})
		},
	}
	r.register(cmd)
	far.register(cmd)
	cmd.Flags().BoolVar(&oneSide, "one-side", false, "Keep the opposite reference of the target")
	yesFlag(cmd, &yes)
	return cmd
}
