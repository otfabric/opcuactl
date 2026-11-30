// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/spf13/cobra"
)

func newHistoryCapabilitiesCmd() *cobra.Command {
	var nodeStr string
	cmd := &cobra.Command{
		Use:   "capabilities",
		Short: "Show what history the server keeps and how",
		Long: `Show the HistoryServerCapabilities of the server (Part 11 §5.4) and its
aggregate functions. With --node also the historical data configuration of
the node (Part 11 §5.2), with how its aggregates are calculated.

Examples:
  opcuactl history capabilities -e opc.tcp://plc:4840
  opcuactl history capabilities -e opc.tcp://plc:4840 -n "ns=2;s=Temp" --format json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			var node *ua.NodeID
			if nodeStr != "" {
				var err error
				if node, err = historyNode(nodeStr); err != nil {
					return err
				}
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				out := []model.HistoryCapability{}
				read := func(source string, n *ua.NodeID) error { return variablesBelow(ctx, c, source, n, &out) }
				if err := read("server", ua.NewNumericNodeID(0, id.HistoryServerCapabilities)); err != nil {
					return changeFailed("reading the history capabilities", err, nil)
				}
				functions := ua.NewNumericNodeID(0, id.HistoryServerCapabilitiesAggregateFunctions)
				for ref, err := range c.Node(functions).BrowseAll(ctx, id.HierarchicalReferences, ua.BrowseDirectionForward, ua.NodeClassObject, true) {
					if err != nil {
						break // a server without aggregates
					}
					if ref.BrowseName != nil && ref.NodeID != nil && ref.NodeID.NodeID != nil {
						out = append(out, model.HistoryCapability{Source: "aggregates", Name: ref.BrowseName.Name, Value: ref.NodeID.NodeID.String()})
					}
				}
				if node == nil {
					return writeHistoryCapabilities(out)
				}
				configs, err := c.Node(node).References(ctx, id.HasHistoricalConfiguration, ua.BrowseDirectionForward, ua.NodeClassObject, true)
				if err != nil {
					return changeFailed("reading the history configuration of "+node.String(), err, nil)
				}
				for _, ref := range configs {
					if ref.NodeID == nil || ref.NodeID.NodeID == nil {
						continue
					}
					if err := read("node", ref.NodeID.NodeID); err != nil {
						return changeFailed("reading the history configuration of "+node.String(), err, nil)
					}
				}
				return writeHistoryCapabilities(out)
			})
		},
	}
	cmd.Flags().StringVarP(&nodeStr, "node", "n", "", "Node with a history")
	return cmd
}

// variablesBelow reads the variables of an object, and of the objects right
// below it (AggregateConfiguration).
func variablesBelow(ctx context.Context, c *opcua.Client, source string, obj *ua.NodeID, out *[]model.HistoryCapability) error {
	return variablesOf(ctx, c, source, "", obj, 1, out)
}

func variablesOf(ctx context.Context, c *opcua.Client, source, prefix string, obj *ua.NodeID, depth int, out *[]model.HistoryCapability) error {
	for ref, err := range c.Node(obj).BrowseAll(ctx, id.HierarchicalReferences, ua.BrowseDirectionForward, ua.NodeClassVariable|ua.NodeClassObject, true) {
		if err != nil {
			return err
		}
		if ref.NodeID == nil || ref.NodeID.NodeID == nil || ref.BrowseName == nil {
			continue
		}
		name := prefix + ref.BrowseName.Name
		if ref.NodeClass == ua.NodeClassObject {
			if depth > 0 && name != "AggregateFunctions" {
				if err := variablesOf(ctx, c, source, name+".", ref.NodeID.NodeID, depth-1, out); err != nil {
					return err
				}
			}
			continue
		}
		dv, err := c.ReadValue(ctx, ref.NodeID.NodeID)
		if err != nil || isBadStatus(dv.Status) || dv.Value == nil {
			continue
		}
		*out = append(*out, model.HistoryCapability{Source: source, Name: name, Value: format.Value(dv.Value.Value())})
	}
	return nil
}

func writeHistoryCapabilities(list []model.HistoryCapability) error {
	if format.ParseFormat(outputFormat) != format.Table {
		return newWriter().Write(list)
	}
	rows := make([][]string, len(list))
	for i, p := range list {
		rows[i] = []string{p.Source, p.Name, format.FormatValue(p.Value)}
	}
	return newWriter().WriteTable([]string{"SOURCE", "NAME", "VALUE"}, rows)
}
