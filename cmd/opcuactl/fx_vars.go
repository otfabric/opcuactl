// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uafx"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/spf13/cobra"
)

func newFxVarsCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "vars",
		Short: "Manage the stored configuration Variables of a FunctionalEntity",
		Long: `Work with the configuration Variables a FunctionalEntity stores and applies
again after a power cycle (OPC 10000-81 §6.4.6): the Methods of its
ConfigurationData folder. The first argument is the FunctionalEntity or its
ConfigurationData folder.

set and clear ask on a terminal, and need --yes without one.

Examples:
  opcuactl fx vars list -e opc.tcp://localhost:4840 "ns=2;i=1200"
  opcuactl fx vars set -e opc.tcp://localhost:4840 "ns=2;i=1200" "ns=2;i=1241" --yes
  opcuactl fx vars clear -e opc.tcp://localhost:4840 "ns=2;i=1200" "ns=2;i=1241" --yes`,
	}
	cmd.AddCommand(newFxVarsListCmd(),
		newFxVarsStoreCmd("set", "Store the values of configuration Variables (SetStoredVariables)",
			`Store the current values of configuration Variables of a FunctionalEntity
(SetStoredVariables, OPC 10000-81 §6.4.6.3), which it applies again after a
power cycle.`, "Store the values of %d Variables at %s?", uafx.SetStoredVariables),
		newFxVarsStoreCmd("clear", "Clear the stored values of configuration Variables (ClearStoredVariables)",
			`Remove configuration Variables from those a FunctionalEntity applies after a
power cycle (ClearStoredVariables, OPC 10000-81 §6.4.6.4). Their values stay
as they are.`, "Clear the stored values of %d Variables at %s?", uafx.ClearStoredVariables))
	return cmd
}

// fxFolder returns the ConfigurationData folder of a FunctionalEntity, or the
// node itself, when it has none.
func fxFolder(ctx context.Context, c *opcua.Client, node *ua.NodeID) (*ua.NodeID, error) {
	for ref, err := range usable(c.Node(node).BrowseAll(ctx, id.HierarchicalReferences, ua.BrowseDirectionForward, ua.NodeClassObject, true)) {
		if err != nil {
			return nil, changeFailed("browsing "+node.String(), err, nil)
		}
		if ref.BrowseName.Name == "ConfigurationData" {
			return ref.NodeID.NodeID, nil
		}
	}
	return node, nil
}

// withFxFolder runs fn with the ConfigurationData folder that node names.
func withFxFolder(node string, fn func(ctx context.Context, c *opcua.Client, b *fxRequestBuilder, folder *ua.NodeID) error) error {
	return withClient(func(ctx context.Context, c *opcua.Client) error {
		b, n, err := fxBuilderOf(ctx, c, "FunctionalEntity", node)
		if err != nil {
			return err
		}
		folder, err := fxFolder(ctx, c, n)
		if err != nil {
			return err
		}
		return fn(ctx, c, b, folder)
	})
}

// storedVariables are the Variables of ListStoredVariables.
func storedVariables(list []*uafx.NodeIDValuePair) []model.FxStoredVariable {
	out := []model.FxStoredVariable{}
	for _, p := range list {
		if p == nil || p.Key == nil {
			continue
		}
		v := model.FxStoredVariable{NodeID: p.Key.Node.String(), ArrayIndex: p.Key.ArrayIndex}
		if p.Value != nil {
			v.Value, v.Type = format.Value(p.Value.Value()), p.Value.Type().String()
		}
		out = append(out, v)
	}
	return out
}

// storedNode is the node of a stored Variable, with the element of an array.
func storedNode(v model.FxStoredVariable) string {
	if len(v.ArrayIndex) > 0 {
		return v.NodeID + fmt.Sprint(v.ArrayIndex)
	}
	return v.NodeID
}

func newFxVarsListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list <FunctionalEntity>",
		Short: "List the stored Variables with their values (ListStoredVariables)",
		Long: `List the stored configuration Variables of a FunctionalEntity and those below
it, with the values stored (ListStoredVariables, OPC 10000-81 §6.4.6.5).

Examples:
  opcuactl fx vars list -e opc.tcp://localhost:4840 "ns=2;i=1200" --format json`,
		Args: cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			return withFxFolder(args[0], func(ctx context.Context, c *opcua.Client, _ *fxRequestBuilder, folder *ua.NodeID) error {
				list, err := uafx.ListStoredVariables(ctx, c, folder)
				if err != nil {
					return changeFailed("ListStoredVariables", err, nil)
				}
				out := storedVariables(list)
				if format.ParseFormat(outputFormat) != format.Table {
					return newWriter().Write(out)
				}
				rows := make([][]string, len(out))
				for i, v := range out {
					rows[i] = []string{storedNode(v), v.Type, format.FormatValue(v.Value)}
				}
				return newWriter().WriteTable([]string{"NODE ID", "TYPE", "STORED VALUE"}, rows)
			})
		},
	}
}

// storeResults are the results of the Variables of SetStoredVariables and
// ClearStoredVariables: the one of the call where a server gives none.
func storeResults(status ua.StatusCode, results []ua.StatusCode, n int) []ua.StatusCode {
	if results != nil {
		return results
	}
	results = make([]ua.StatusCode, n)
	for i := range results {
		results[i] = status
	}
	return results
}

func newFxVarsStoreCmd(name, short, long, question string, call func(context.Context, *opcua.Client, *ua.NodeID, []*ua.NodeID) (ua.StatusCode, []ua.StatusCode, error)) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   name + " <FunctionalEntity> <variable>...",
		Short: short,
		Long:  long + "\n\nExamples:\n  opcuactl fx vars " + name + ` -e opc.tcp://localhost:4840 "ns=2;i=1200" "ns=2;i=1241" "ns=2;i=1242" --yes`,
		Args:  cobra.MinimumNArgs(2),
		RunE: func(_ *cobra.Command, args []string) error {
			if ok, err := confirmChange(yes, fmt.Sprintf(question, len(args)-1, connCfg.Endpoint)); !ok {
				return err
			}
			return withFxFolder(args[0], func(ctx context.Context, c *opcua.Client, b *fxRequestBuilder, folder *ua.NodeID) error {
				vars, err := b.nodeIDs("variable", args[1:])
				if err != nil {
					return exitCode(exitUsage, err)
				}
				status, results, err := call(ctx, c, folder, vars)
				if err != nil {
					return changeFailed(name, err, nil)
				}
				return statusChanges(name, args[1:], storeResults(status, results, len(vars)))
			})
		},
	}
	yesFlag(cmd, &yes)
	return cmd
}
