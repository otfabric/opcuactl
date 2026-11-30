// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"iter"
	"strings"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

// browseView is the --view flag: the view a command browses in.
type browseView struct {
	view string
	node *ua.NodeID
}

func (v *browseView) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&v.view, "view", "", "Browse in this view: its nodes and the references between them only")
}

func (v *browseView) parse() error {
	v.node = nil
	if v.view == "" {
		return nil
	}
	var err error
	if v.node, err = parse.NodeID(v.view); err != nil {
		return exitCodef(exitUsage, "invalid --view: %v", err)
	}
	return nil
}

// viewPageSize is how many references of a node one response brings.
const viewPageSize = 1000

// refs browses the references of n, in the view if there is one
// (OPC 10000-4 §5.9.2).
func (v *browseView) refs(ctx context.Context, c *opcua.Client, n *ua.NodeID, refType uint32, dir ua.BrowseDirection, mask ua.NodeClass, subtypes bool) iter.Seq2[*ua.ReferenceDescription, error] {
	if v.node == nil {
		return c.Node(n).BrowseAll(ctx, refType, dir, mask, subtypes)
	}
	return func(yield func(*ua.ReferenceDescription, error) bool) {
		resp, err := c.Browse(ctx, &ua.BrowseRequest{
			View:                          &ua.ViewDescription{ViewID: v.node},
			RequestedMaxReferencesPerNode: viewPageSize,
			NodesToBrowse: []*ua.BrowseDescription{{
				NodeID: n, BrowseDirection: dir, ReferenceTypeID: ua.NewNumericNodeID(0, refType), IncludeSubtypes: subtypes,
				NodeClassMask: uint32(mask), ResultMask: uint32(ua.BrowseResultMaskAll),
			}},
		})
		if err != nil {
			yield(nil, err)
			return
		}
		results := resp.Results
		for {
			if len(results) != 1 || results[0] == nil {
				yield(nil, ua.StatusBadUnknownResponse)
				return
			}
			r := results[0]
			if isBadStatus(r.StatusCode) {
				yield(nil, r.StatusCode)
				return
			}
			for _, ref := range r.References {
				if !yield(ref, nil) {
					return
				}
			}
			if len(r.ContinuationPoint) == 0 {
				return
			}
			next, err := c.BrowseNext(ctx, &ua.BrowseNextRequest{ContinuationPoints: [][]byte{r.ContinuationPoint}})
			if err != nil {
				yield(nil, err)
				return
			}
			results = next.Results
		}
	}
}

// usable leaves out the references without a target or a BrowseName.
func usable(refs iter.Seq2[*ua.ReferenceDescription, error]) iter.Seq2[*ua.ReferenceDescription, error] {
	return func(yield func(*ua.ReferenceDescription, error) bool) {
		for ref, err := range refs {
			if err == nil && (ref == nil || ref.NodeID == nil || ref.NodeID.NodeID == nil || ref.BrowseName == nil) {
				continue
			}
			if !yield(ref, err) {
				return
			}
		}
	}
}

// children returns the nodes below n, each once.
func (v *browseView) children(ctx context.Context, c *opcua.Client, n *ua.NodeID, mask ua.NodeClass) ([]*opcua.Node, error) {
	if v.node == nil {
		return c.Node(n).Children(ctx, id.HierarchicalReferences, mask)
	}
	var out []*opcua.Node
	seen := map[string]bool{}
	for ref, err := range usable(v.refs(ctx, c, n, id.HierarchicalReferences, ua.BrowseDirectionForward, mask, true)) {
		if err != nil {
			return nil, err
		}
		if seen[ref.NodeID.String()] {
			continue
		}
		seen[ref.NodeID.String()] = true
		out = append(out, c.NodeFromExpandedNodeID(ref.NodeID))
	}
	return out, nil
}

// references returns the references of n.
func (v *browseView) references(ctx context.Context, c *opcua.Client, n *ua.NodeID, refType uint32, dir ua.BrowseDirection, mask ua.NodeClass, subtypes bool) ([]*ua.ReferenceDescription, error) {
	var out []*ua.ReferenceDescription
	for ref, err := range v.refs(ctx, c, n, refType, dir, mask, subtypes) {
		if err != nil {
			return nil, err
		}
		out = append(out, ref)
	}
	return out, nil
}

// printTree prints the nodes below a tree as the walk of browse tree does.
func printTree(tn model.TreeNode) {
	for _, child := range tn.Children {
		format.Printf("%s%s (%s) [%s]\n", strings.Repeat("  ", child.Depth-1), child.DisplayName, child.NodeID, child.NodeClass)
		printTree(child)
	}
}

func newBrowseViewsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "views",
		Short: "List the views of the server",
		Long: `List the views below the Views folder (i=87). browse children, refs and
tree browse in one with --view.

Examples:
  opcuactl browse views -e opc.tcp://plc:4840
  opcuactl browse tree -e opc.tcp://plc:4840 --view "ns=2;s=Operators" --node "ns=2;s=Operators"`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				views := []model.View{}
				seen := map[string]bool{}
				if err := listViews(ctx, c, ua.NewNumericNodeID(0, id.ViewsFolder), seen, &views); err != nil {
					format.Errf("browsing the views: %v", err)
					return exitCode(exitProtocol, err)
				}
				return writeViews(views)
			})
		},
	}
}

// listViews collects the views in a folder and the folders below it.
func listViews(ctx context.Context, c *opcua.Client, folder *ua.NodeID, seen map[string]bool, out *[]model.View) error {
	seen[folder.String()] = true
	var folders []*ua.NodeID
	for ref, err := range usable(c.Node(folder).BrowseAll(ctx, id.HierarchicalReferences, ua.BrowseDirectionForward, ua.NodeClassView|ua.NodeClassObject, true)) {
		if err != nil {
			return fmt.Errorf("%s: %w", folder, err)
		}
		nid := ref.NodeID.NodeID
		if ref.NodeID.ServerIndex != 0 || seen[nid.String()] {
			continue
		}
		if ref.NodeClass != ua.NodeClassView {
			folders = append(folders, nid)
			continue
		}
		seen[nid.String()] = true
		v := model.View{NodeID: nid.String(), BrowseName: formatBrowseName(ref.BrowseName)}
		if ref.DisplayName != nil {
			v.DisplayName = ref.DisplayName.Text
		}
		if dv, err := c.Node(nid).Attribute(ctx, ua.AttributeIDContainsNoLoops); err == nil && dv != nil {
			v.ContainsNoLoops, _ = dv.Value().(bool)
		}
		*out = append(*out, v)
	}
	for _, f := range folders {
		if !seen[f.String()] {
			if err := listViews(ctx, c, f, seen, out); err != nil {
				return err
			}
		}
	}
	return nil
}

func writeViews(views []model.View) error {
	if format.ParseFormat(outputFormat) != format.Table {
		return newWriter().Write(views)
	}
	rows := make([][]string, len(views))
	for i, v := range views {
		rows[i] = []string{v.NodeID, v.BrowseName, v.DisplayName, fmt.Sprint(v.ContainsNoLoops)}
	}
	return newWriter().WriteTable([]string{"NODE ID", "BROWSE NAME", "DISPLAY NAME", "NO LOOPS"}, rows)
}
