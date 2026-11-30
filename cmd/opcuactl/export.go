// SPDX-License-Identifier: MIT

package opcuactl

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

func newExportCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "export",
		Short: "Export data from the server",
		Long: `Export address-space metadata from the server.

Examples:
  opcuactl export nodes -e opc.tcp://localhost:4840 --depth 3
  opcuactl export nodes -e opc.tcp://localhost:4840 -n i=85 --format json`,
	}
	cmd.AddCommand(newExportNodesCmd(), newExportValuesCmd())
	return cmd
}

func newExportNodesCmd() *cobra.Command {
	var (
		nodeStr      string
		maxDepth     int
		nodeClass    string
		output       string
		includeAttrs bool
		wf           walkFlags
	)

	cmd := &cobra.Command{
		Use:   "nodes",
		Short: "Export node metadata from the address space",
		Long: `Recursively walk the address space and export enriched node metadata.

Each node is enriched with its summary attributes (data type, access level, etc.).
Output is a flat list of ExportedNode records.

Each node is visited once, also where references loop. The walk stops after
--max-nodes nodes, with the results so far and exit 7, and after
--walk-timeout with exit 5.

Use --output to write directly to a file instead of stdout.
Use --include-attrs to include additional attributes (WriteMask, ValueRank, etc.).
Supports --format csv and --format jsonl in addition to table/json/yaml.

Examples:
  opcuactl export nodes -e opc.tcp://localhost:4840
  opcuactl export nodes -e opc.tcp://localhost:4840 -n i=85 --depth 3
  opcuactl export nodes -e opc.tcp://localhost:4840 --node-class variable --format json
  opcuactl export nodes -e opc.tcp://localhost:4840 --format csv --output nodes.csv
  opcuactl export nodes -e opc.tcp://localhost:4840 --format yaml`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := wf.validate(); err != nil {
				return err
			}
			ctx, cancel := context.WithCancel(rootContext())
			defer cancel()

			c, err := connCfg.NewClient(ctx)
			if err != nil {
				format.Errf("%v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = c.Close(ctx) }()

			nodeID := ua.NewNumericNodeID(0, id.ObjectsFolder)
			if nodeStr != "" {
				nodeID, err = parse.NodeID(nodeStr)
				if err != nil {
					return exitCode(exitUsage, err)
				}
			}

			classMask, err := parse.NodeClassMask(nodeClass)
			if err != nil {
				return exitCode(exitUsage, err)
			}
			n := c.Node(nodeID)

			nodes, err := collectExportNodes(ctx, &wf, c, n, maxDepth, classMask)
			partial := partialWalk("exporting nodes", err)
			if err != nil && partial == nil {
				format.Errf("exporting nodes: %v", err)
				return exitCode(exitProtocol, err)
			}

			if includeAttrs {
				for i := range nodes {
					enrichExportedNode(ctx, c, &nodes[i])
				}
			}

			if verbose {
				format.Infof("exported %d node(s)", len(nodes))
			}

			w := newWriter()
			if output != "" {
				f, err := os.Create(output)
				if err != nil {
					return exitCodef(exitUsage, "creating output file: %v", err)
				}
				defer func() { _ = f.Close() }()
				w.SetOutput(f)
			}
			f := format.ParseFormat(outputFormat)
			if f == format.Table || f == format.CSV || f == format.JSONL {
				headers := []string{"NODE ID", "NODE CLASS", "DISPLAY NAME", "DATA TYPE", "ACCESS", "DEPTH"}
				rows := make([][]string, len(nodes))
				for i, n := range nodes {
					rows[i] = []string{
						n.NodeID,
						n.NodeClass,
						n.DisplayName,
						n.DataType,
						n.AccessLevel,
						fmt.Sprintf("%d", n.Depth),
					}
				}
				if err := w.WriteTable(headers, rows); err != nil {
					return err
				}
				return partial
			}
			if err := w.Write(nodes); err != nil {
				return err
			}
			return partial
		},
	}

	cmd.Flags().StringVarP(&nodeStr, "node", "n", "", "Start node ID (default: Objects folder ns=0;i=85)")
	cmd.Flags().IntVar(&maxDepth, "depth", 5, "Maximum tree depth (0 = no limit)")
	cmd.Flags().StringVar(&nodeClass, "node-class", "all", "Filter by node class")
	cmd.Flags().StringVar(&output, "output", "", "Write output to file instead of stdout")
	cmd.Flags().BoolVar(&includeAttrs, "include-attrs", false, "Include additional attributes (WriteMask, ValueRank, etc.)")
	wf.register(cmd.Flags())
	_ = cmd.RegisterFlagCompletionFunc("node-class", fixedCompletion(nodeClassValues))
	return cmd
}

// collectExportNodes walks n. With a *nodeLimitError it returns the nodes
// so far.
func collectExportNodes(ctx context.Context, wf *walkFlags, c *opcua.Client, n *opcua.Node, maxDepth int, classMask ua.NodeClass) ([]model.ExportedNode, error) {
	ctx, cancel := wf.context(ctx)
	defer cancel()
	var results []model.ExportedNode

	// Include the root node at depth 0
	opCtx, cancel := connCfg.TimeoutContext(ctx)
	rootEN, rootClass := nodeToExportedNode(opCtx, n, 0)
	cancel()
	if classMask == ua.NodeClassAll || rootClass&classMask != 0 {
		results = append(results, rootEN)
	}

	// Walk children with dedup; adjust limit since root is already depth 0
	walkDepth := maxDepth - 1
	if maxDepth <= 0 {
		walkDepth = -1 // unlimited
	}

	for wr, err := range wf.walk(ctx, n, walkDepth) {
		if err != nil {
			return results, err
		}

		ref := wr.Ref
		nid := ""
		if ref.NodeID != nil && ref.NodeID.NodeID != nil {
			nid = ref.NodeID.NodeID.String()
		}
		if nid == "" {
			continue
		}

		opCtx, cancel := connCfg.TimeoutContext(ctx)
		en, class := nodeToExportedNode(opCtx, c.Node(ref.NodeID.NodeID), wr.Depth+1)
		cancel()

		if classMask != ua.NodeClassAll && class&classMask == 0 {
			continue
		}
		results = append(results, en)
	}
	return results, nil
}

// nodeToExportedNode reads the summary of n. It returns the NodeClass as
// well, for the --node-class filter: ExportedNode has it as a string
// (NodeClassVariable) that ua.NodeClassFromString does not take.
func nodeToExportedNode(ctx context.Context, n *opcua.Node, depth int) (model.ExportedNode, ua.NodeClass) {
	en := model.ExportedNode{
		NodeID: n.ID.String(),
		Depth:  depth,
	}

	summary, err := n.Summary(ctx)
	if err != nil {
		return en, ua.NodeClassUnspecified
	}

	en.NodeClass = summary.NodeClass.String()
	if summary.BrowseName != nil {
		en.BrowseName = formatBrowseName(summary.BrowseName)
	}
	if summary.DisplayName != nil {
		en.DisplayName = summary.DisplayName.Text
	}
	if summary.Description != nil {
		en.Description = summary.Description.Text
	}
	if summary.DataType != nil {
		en.DataType = ua.DataTypeDisplayName(summary.DataType)
	}
	en.AccessLevel = summary.AccessLevel.String()
	en.UserAccessLevel = summary.UserAccessLevel.String()
	if summary.TypeDefinition != nil {
		en.TypeDefinition = ua.TypeDefinitionDisplayName(summary.TypeDefinition)
	}
	return en, summary.NodeClass
}

func newExportValuesCmd() *cobra.Command {
	var (
		nodes       []string
		nodesFile   string
		startNode   string
		maxDepth    int
		history     bool
		startStr    string
		endStr      string
		atTimes     []string
		mode        string
		aggregate   string
		aggInterval time.Duration
		output      string
		wf          walkFlags
	)

	cmd := &cobra.Command{
		Use:   "values",
		Short: "Export current or historical values",
		Long: `Export values for specified nodes or a discovered subtree.

In snapshot mode (default), reads current values for specified nodes or all
variable nodes in a subtree. In history mode (--history), exports historical
values within a time range. Use --mode raw|modified|processed|attime (default raw).

Use --nodes-file to read node IDs from a text file (one per line).
Use --output to write directly to a file instead of stdout.
Supports --format csv and --format jsonl in addition to table/json/yaml.

The walk of --start-node visits each node once. It stops after --max-nodes
nodes, exports the values of the variables found so far and exits 7, and
ends after --walk-timeout with exit 5.

Examples:
  opcuactl export values -e opc.tcp://localhost:4840 -n i=2258 -n i=2259
  opcuactl export values -e opc.tcp://localhost:4840 --start-node i=85 --depth 3
  opcuactl export values -e opc.tcp://localhost:4840 --nodes-file nodes.txt --format csv --output values.csv
  opcuactl export values -e opc.tcp://localhost:4840 -n i=2258 --history --start 2026-03-01T00:00:00Z --end 2026-03-11T00:00:00Z
  opcuactl export values -e opc.tcp://localhost:4840 -n i=2258 --history --mode processed --interval 1h --aggregate average --start 2026-03-01T00:00:00Z --end 2026-03-02T00:00:00Z
  opcuactl export values -e opc.tcp://localhost:4840 -n i=2258 --format json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			// Load nodes from file if specified
			if nodesFile != "" {
				fileNodes, err := readNodesFile(nodesFile)
				if err != nil {
					return exitCodef(exitUsage, "reading --nodes-file: %v", err)
				}
				nodes = append(nodes, fileNodes...)
			}

			if len(nodes) == 0 && startNode == "" {
				return exitCodef(exitUsage, "at least one --node, --nodes-file, or --start-node is required")
			}
			if err := wf.validate(); err != nil {
				return err
			}

			ctx, cancel := context.WithCancel(rootContext())
			defer cancel()

			c, err := connCfg.NewClient(ctx)
			if err != nil {
				format.Errf("%v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = c.Close(ctx) }()

			// Collect node IDs
			var nodeIDs []*ua.NodeID
			var partial error
			if len(nodes) > 0 {
				nodeIDs, err = parse.NodeIDs(nodes)
				if err != nil {
					return exitCode(exitUsage, err)
				}
			} else {
				// Discover variable nodes from subtree
				startID, err := parse.NodeID(startNode)
				if err != nil {
					return exitCode(exitUsage, err)
				}
				n := c.Node(startID)
				exported, err := collectExportNodes(ctx, &wf, c, n, maxDepth, ua.NodeClassVariable)
				partial = partialWalk("discovering variables", err)
				if err != nil && partial == nil {
					format.Errf("discovering variables: %v", err)
					return exitCode(exitProtocol, err)
				}
				for _, en := range exported {
					nid, err := parse.NodeID(en.NodeID)
					if err != nil {
						continue
					}
					nodeIDs = append(nodeIDs, nid)
				}
			}

			if len(nodeIDs) == 0 {
				if partial != nil {
					return partial
				}
				format.Errf("no variable nodes found")
				return exitCodef(exitUsage, "no nodes to export")
			}

			if history {
				err = exportHistoryValues(ctx, c, nodeIDs, exportHistoryOpts{
					startStr: startStr, endStr: endStr, atTimes: atTimes,
					mode: mode, aggregate: aggregate, aggInterval: aggInterval,
					output: output,
				})
			} else {
				err = exportSnapshotValues(ctx, c, nodeIDs, output)
			}
			if err != nil {
				return err
			}
			return partial
		},
	}

	cmd.Flags().StringArrayVarP(&nodes, "node", "n", nil, "Node ID to export (repeatable)")
	cmd.Flags().StringVar(&nodesFile, "nodes-file", "", "Read node IDs from a text file (one per line)")
	cmd.Flags().StringVar(&startNode, "start-node", "", "Start node for subtree discovery (exports all variable children)")
	cmd.Flags().IntVar(&maxDepth, "depth", 5, "Maximum depth for subtree discovery (0 = no limit)")
	wf.register(cmd.Flags())
	cmd.Flags().BoolVar(&history, "history", false, "Export historical values instead of current snapshot")
	cmd.Flags().StringVar(&startStr, "start", "", "Start time in RFC3339 format (required with --history except attime)")
	cmd.Flags().StringVar(&endStr, "end", "", "End time in RFC3339 format (required with --history except attime)")
	cmd.Flags().StringArrayVar(&atTimes, "at", nil, "Timestamp for attime mode (repeatable, RFC3339)")
	cmd.Flags().StringVar(&mode, "mode", "raw", "History mode with --history (raw|modified|processed|attime)")
	cmd.Flags().StringVar(&aggregate, "aggregate", "average", "Aggregate for processed history (average|min|max|count|timeaverage|total|range|delta|... or a NodeId; see history value --help)")
	cmd.Flags().DurationVar(&aggInterval, "interval", 0, "Aggregate interval for processed history")
	cmd.Flags().StringVar(&output, "output", "", "Write output to file instead of stdout")
	_ = cmd.RegisterFlagCompletionFunc("mode", fixedCompletion(historyModeValues))
	_ = cmd.RegisterFlagCompletionFunc("aggregate", fixedCompletion(aggregateValues))
	return cmd
}

type exportHistoryOpts struct {
	startStr, endStr string
	atTimes          []string
	mode, aggregate  string
	aggInterval      time.Duration
	output           string
}

func exportSnapshotValues(ctx context.Context, c *opcua.Client, nodeIDs []*ua.NodeID, output string) error {
	opCtx, opCancel := connCfg.TimeoutContext(ctx)
	defer opCancel()

	dvs, err := c.ReadValues(opCtx, nodeIDs...)
	if err != nil {
		format.Errf("reading values: %v", err)
		return exitCode(exitProtocol, err)
	}

	var results []model.ExportedValue
	for i, dv := range dvs {
		ev := model.ExportedValue{
			NodeID:          nodeIDs[i].String(),
			Status:          dv.Status.Symbol(),
			StatusCode:      dv.Status.Uint32(),
			SourceTimestamp: model.FormatTimestamp(dv.SourceTimestamp),
			ServerTimestamp: model.FormatTimestamp(dv.ServerTimestamp),
		}
		if dv.Value != nil {
			ev.Value = format.Value(dv.Value.Value())
			ev.Type = dv.Value.Type().String()
		}
		results = append(results, ev)
	}

	if verbose {
		format.Infof("exported %d value(s)", len(results))
	}
	return writeExportedValues(results, output)
}

func exportHistoryValues(ctx context.Context, c *opcua.Client, nodeIDs []*ua.NodeID, opts exportHistoryOpts) error {
	mode := strings.ToLower(opts.mode)
	if mode == "" {
		mode = "raw"
	}

	var startTime, endTime time.Time
	var reqTimes []time.Time
	var err error
	if mode != "attime" {
		if opts.startStr == "" || opts.endStr == "" {
			return exitCodef(exitUsage, "--start and --end are required with --history")
		}
		startTime, err = time.Parse(time.RFC3339, opts.startStr)
		if err != nil {
			return exitCodef(exitUsage, "invalid --start time: %v", err)
		}
		endTime, err = time.Parse(time.RFC3339, opts.endStr)
		if err != nil {
			return exitCodef(exitUsage, "invalid --end time: %v", err)
		}
		if !endTime.After(startTime) {
			return exitCodef(exitUsage, "--end must be after --start")
		}
	} else {
		if len(opts.atTimes) == 0 {
			return exitCodef(exitUsage, "--at is required for attime mode")
		}
		for _, s := range opts.atTimes {
			t, err := time.Parse(time.RFC3339, s)
			if err != nil {
				return exitCodef(exitUsage, "invalid --at time %q: %v", s, err)
			}
			reqTimes = append(reqTimes, t)
		}
	}

	var aggID *ua.NodeID
	if mode == "processed" {
		if opts.aggInterval == 0 {
			return exitCodef(exitUsage, "--interval is required for processed mode")
		}
		if aggID, err = aggregateNodeID(opts.aggregate); err != nil {
			return exitCode(exitUsage, err)
		}
	}

	opCtx, opCancel := connCfg.TimeoutContext(ctx)
	defer opCancel()

	var results []model.ExportedValue
	failed := 0
	for _, nid := range nodeIDs {
		var dvs []*ua.DataValue
		var resp *ua.HistoryReadResponse
		var readErr error
		switch mode {
		case "modified":
			resp, readErr = c.HistoryReadRawModified(opCtx, []*ua.HistoryReadValueID{{NodeID: nid}}, &ua.ReadRawModifiedDetails{
				IsReadModified: true, StartTime: startTime, EndTime: endTime,
			})
		case "processed":
			resp, readErr = c.HistoryReadProcessed(opCtx, []*ua.HistoryReadValueID{{NodeID: nid}}, &ua.ReadProcessedDetails{
				StartTime: startTime, EndTime: endTime,
				ProcessingInterval: float64(opts.aggInterval / time.Millisecond),
				AggregateType:      []*ua.NodeID{aggID},
			})
		case "attime":
			resp, readErr = c.HistoryReadAtTime(opCtx, []*ua.HistoryReadValueID{{NodeID: nid}}, &ua.ReadAtTimeDetails{
				ReqTimes: reqTimes,
			})
		default:
			for dv, err := range c.ReadHistoryAll(ctx, nid, startTime, endTime) {
				if err != nil {
					readErr = err
					break
				}
				dvs = append(dvs, dv)
			}
		}
		if readErr == nil && resp != nil {
			dvs, readErr = historyDataValuesFromResp(resp)
		}
		if readErr != nil {
			// The other nodes are still exported; the exit code tells.
			format.Errf("reading %s history for %s: %v", mode, nid, readErr)
			failed++
			continue
		}
		for _, dv := range dvs {
			if dv == nil {
				continue
			}
			ev := model.ExportedValue{
				NodeID:          nid.String(),
				Status:          dv.Status.Symbol(),
				StatusCode:      dv.Status.Uint32(),
				SourceTimestamp: model.FormatTimestamp(dv.SourceTimestamp),
				ServerTimestamp: model.FormatTimestamp(dv.ServerTimestamp),
			}
			if dv.Value != nil {
				ev.Value = format.Value(dv.Value.Value())
				ev.Type = dv.Value.Type().String()
			}
			results = append(results, ev)
		}
	}

	if verbose {
		format.Infof("exported %d historical value(s) across %d node(s)", len(results), len(nodeIDs))
	}
	if err := writeExportedValues(results, opts.output); err != nil {
		return err
	}
	switch {
	case failed == len(nodeIDs):
		return exitCodef(exitProtocol, "reading history: all %d node(s) failed", failed)
	case failed > 0:
		return exitCodef(exitPartial, "reading history: %d of %d node(s) failed", failed, len(nodeIDs))
	}
	return nil
}

// writeExportedValues writes the exported values to output (stdout when
// empty) in the output format.
func writeExportedValues(results []model.ExportedValue, output string) error {
	w := newWriter()
	if output != "" {
		f, err := os.Create(output)
		if err != nil {
			return exitCodef(exitUsage, "creating output file: %v", err)
		}
		defer func() { _ = f.Close() }()
		w.SetOutput(f)
	}
	f := format.ParseFormat(outputFormat)
	if f == format.Table || f == format.CSV || f == format.JSONL {
		headers := []string{"NODE ID", "VALUE", "TYPE", "STATUS", "SOURCE TIMESTAMP"}
		rows := make([][]string, len(results))
		for i, r := range results {
			rows[i] = []string{r.NodeID, format.FormatValue(r.Value), r.Type, r.Status, r.SourceTimestamp}
		}
		return w.WriteTable(headers, rows)
	}
	return w.Write(results)
}

func readNodesFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	var nodes []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		nodes = append(nodes, line)
	}
	return nodes, scanner.Err()
}

func enrichExportedNode(ctx context.Context, c *opcua.Client, en *model.ExportedNode) {
	nodeID, err := parse.NodeID(en.NodeID)
	if err != nil {
		return
	}
	opCtx, cancel := connCfg.TimeoutContext(ctx)
	defer cancel()

	n := c.Node(nodeID)
	dvs, err := n.Attributes(opCtx,
		ua.AttributeIDWriteMask,
		ua.AttributeIDValueRank,
		ua.AttributeIDArrayDimensions,
	)
	if err != nil || len(dvs) < 3 {
		return
	}
	if dvs[0] != nil && dvs[0].Value != nil {
		en.WriteMask = fmt.Sprintf("%v", dvs[0].Value.Value())
	}
	if dvs[1] != nil && dvs[1].Value != nil {
		en.ValueRank = fmt.Sprintf("%v", dvs[1].Value.Value())
	}
	if dvs[2] != nil && dvs[2].Value != nil {
		en.ArrayDimensions = fmt.Sprintf("%v", dvs[2].Value.Value())
	}
}
