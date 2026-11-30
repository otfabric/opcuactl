// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

var annotationHints = map[ua.StatusCode]string{
	ua.StatusBadHistoryOperationUnsupported: "the node has no annotations",
	ua.StatusBadNotReadable:                 "the node has no annotations, or the session may not read them",
	ua.StatusBadNotWritable:                 "the node has no annotations, or the session may not change them",
	ua.StatusBadUserAccessDenied:            "the session may not do this",
	ua.StatusBadNodeIDUnknown:               "the server has no such node",
}

// annotationTimes parses --at.
func annotationTimes(at []string, now time.Time) ([]time.Time, error) {
	out := make([]time.Time, 0, len(at))
	for _, s := range at {
		t, err := parseSampleTime(s, now)
		if err != nil {
			return nil, exitCodef(exitUsage, "invalid --at: %v", err)
		}
		out = append(out, t)
	}
	return out, nil
}

// historyNode parses --node of a history command.
func historyNode(s string) (*ua.NodeID, error) {
	if s == "" {
		return nil, exitCodef(exitUsage, "--node is required")
	}
	n, err := parse.NodeID(s)
	if err != nil {
		return nil, exitCode(exitUsage, err)
	}
	return n, nil
}

// annotationsProperty returns the Annotations Property of a node, the node
// with the history of its annotations (Part 11 §5.1.2).
func annotationsProperty(ctx context.Context, c *opcua.Client, n *ua.NodeID) (*ua.NodeID, error) {
	p, err := c.Node(n).TranslateBrowsePathsToNodeIDs(ctx, []*ua.QualifiedName{{Name: "Annotations"}})
	if errors.Is(err, ua.StatusBadNoMatch) {
		return nil, ua.StatusBadHistoryOperationUnsupported
	}
	return p, err
}

// rangeAnnotations reads the annotations of a time range.
func rangeAnnotations(ctx context.Context, c *opcua.Client, n *ua.NodeID, start, end time.Time, limit uint32) ([]opcua.HistoryAnnotation, error) {
	prop, err := annotationsProperty(ctx, c, n)
	if err != nil {
		return nil, err
	}
	items, err := readHistory(ctx, c, prop, &ua.ReadRawModifiedDetails{StartTime: start, EndTime: end, NumValuesPerNode: limit}, limit)
	if err != nil {
		return nil, err
	}
	out := make([]opcua.HistoryAnnotation, 0, len(items))
	for _, it := range items {
		a := opcua.HistoryAnnotation{Time: it.value.SourceTimestamp, Status: it.value.Status}
		if it.value.Value != nil {
			switch v := it.value.Value.Value().(type) {
			case *ua.ExtensionObject:
				if v != nil {
					a.Annotation, _ = v.Value.(*ua.Annotation)
				}
			case *ua.Annotation:
				a.Annotation = v
			}
		}
		out = append(out, a)
	}
	return out, nil
}

func newHistoryAnnotationsCmd() *cobra.Command {
	var (
		nodeStr, startStr, endStr string
		at                        []string
		maxValues                 uint32
	)
	cmd := &cobra.Command{
		Use:   "annotations",
		Short: "Read the annotations of a history",
		Long: `Read the annotations operators left in the history of a node, at times
(--at, Part 11 §6.5.6) or in a time range (--start, --end). The node has an
Annotations Property. Times are RFC 3339.

A time without an annotation is BadNoData, which is no error.

Examples:
  opcuactl history annotations -e opc.tcp://plc:4840 -n "ns=2;s=Temp" --start 2026-03-01T00:00:00Z --end 2026-03-02T00:00:00Z
  opcuactl history annotations -e opc.tcp://plc:4840 -n "ns=2;s=Temp" --at 2026-03-01T12:00:00Z --format json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			n, err := historyNode(nodeStr)
			if err != nil {
				return err
			}
			byRange := startStr != "" || endStr != ""
			if byRange == (len(at) > 0) {
				return exitCodef(exitUsage, "--at, or --start and --end, is required")
			}
			times, err := annotationTimes(at, time.Now().UTC())
			if err != nil {
				return err
			}
			var start, end time.Time
			if byRange {
				if start, err = time.Parse(time.RFC3339, startStr); err != nil {
					return exitCodef(exitUsage, "invalid --start time: %v", err)
				}
				if end, err = time.Parse(time.RFC3339, endStr); err != nil {
					return exitCodef(exitUsage, "invalid --end time: %v", err)
				}
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				var list []opcua.HistoryAnnotation
				var err error
				if byRange {
					list, err = rangeAnnotations(ctx, c, n, start, end, maxValues)
				} else {
					list, err = c.ReadAnnotations(ctx, n, times...)
				}
				if err != nil {
					return changeFailed("reading the annotations of "+n.String(), err, annotationHints)
				}
				out := make([]model.Annotation, len(list))
				for i, a := range list {
					out[i] = model.Annotation{NodeID: n.String(), Time: model.FormatTimestamp(a.Time), Status: a.Status.Symbol(), StatusCode: a.Status.Uint32()}
					if a.Annotation != nil {
						out[i].Message, out[i].UserName = a.Annotation.Message, a.Annotation.UserName
						out[i].AnnotationTime = model.FormatTimestamp(a.Annotation.AnnotationTime)
					}
				}
				return writeAnnotations(out)
			})
		},
	}
	cmd.Flags().StringVarP(&nodeStr, "node", "n", "", "Node with the history (required)")
	cmd.Flags().StringArrayVar(&at, "at", nil, "Time of an annotation, RFC 3339 (repeatable)")
	cmd.Flags().StringVar(&startStr, "start", "", "Start of the time range, RFC 3339")
	cmd.Flags().StringVar(&endStr, "end", "", "End of the time range, RFC 3339")
	cmd.Flags().Uint32Var(&maxValues, "max-values", 0, "Maximum number of annotations of a time range (0 = all)")
	return cmd
}

func writeAnnotations(list []model.Annotation) error {
	if format.ParseFormat(outputFormat) != format.Table {
		return newWriter().Write(list)
	}
	rows := make([][]string, len(list))
	for i, a := range list {
		rows[i] = []string{a.Time, a.Message, a.UserName, a.AnnotationTime, a.Status}
	}
	return newWriter().WriteTable([]string{"TIME", "MESSAGE", "USER", "ANNOTATED", "STATUS"}, rows)
}

// updateAnnotations changes annotations and prints one result each.
func updateAnnotations(action, nodeStr string, perform ua.PerformUpdateType, list []opcua.HistoryAnnotation) error {
	return withClient(func(ctx context.Context, c *opcua.Client) error {
		n, err := parse.NodeID(nodeStr)
		if err != nil {
			return exitCode(exitUsage, err)
		}
		codes, err := c.UpdateAnnotations(ctx, n, perform, list...)
		if err != nil {
			return changeFailed("changing the annotations of "+n.String(), err, annotationHints)
		}
		if len(codes) != len(list) {
			return changeFailed("changing the annotations of "+n.String(), ua.StatusBadUnknownResponse, nil)
		}
		results := make([]model.Change, len(list))
		for i, code := range codes {
			results[i] = model.Change{Action: action, Target: n.String() + " " + model.FormatTimestamp(list[i].Time), Status: code.Symbol(), StatusCode: code.Uint32()}
		}
		return writeChanges(results)
	})
}

func newHistoryAnnotateCmd() *cobra.Command {
	var (
		nodeStr, mode, message, user string
		at                           []string
		yes                          bool
	)
	modes := map[string]ua.PerformUpdateType{"insert": ua.PerformUpdateTypeInsert, "replace": ua.PerformUpdateTypeReplace, "update": ua.PerformUpdateTypeUpdate}
	cmd := &cobra.Command{
		Use:   "annotate",
		Short: "Insert, replace or update annotations of a history",
		Long: `Annotate the history of a node at times (HistoryUpdate with
UpdateStructureDataDetails, Part 11 §6.9.3). --mode insert adds an annotation
(BadEntryExists where there is one), replace replaces one (BadNoEntryExists
where there is none), update does either.

It asks on a terminal, and needs --yes without one.

Examples:
  opcuactl history annotate -e opc.tcp://plc:4840 -n "ns=2;s=Temp" --at 2026-03-01T12:00:00Z --message "sensor replaced" --yes
  opcuactl history annotate -e opc.tcp://plc:4840 -n "ns=2;s=Temp" --mode replace --at 2026-03-01T12:00:00Z --message "sensor recalibrated"`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			n, err := historyNode(nodeStr)
			if err != nil {
				return err
			}
			perform, ok := modes[strings.ToLower(mode)]
			if !ok {
				return exitCodef(exitUsage, "invalid --mode %q (insert|replace|update)", mode)
			}
			if message == "" || len(at) == 0 {
				return exitCodef(exitUsage, "--at and --message are required")
			}
			now := time.Now().UTC()
			times, err := annotationTimes(at, now)
			if err != nil {
				return err
			}
			list := make([]opcua.HistoryAnnotation, len(times))
			for i, t := range times {
				list[i] = opcua.HistoryAnnotation{Time: t, Annotation: &ua.Annotation{Message: message, UserName: user, AnnotationTime: now}}
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("%s %d annotation(s) of %s on %s?", mode, len(list), n, connCfg.Endpoint)); !ok {
				return err
			}
			return updateAnnotations("annotate", nodeStr, perform, list)
		},
	}
	cmd.Flags().StringVarP(&nodeStr, "node", "n", "", "Node with the history (required)")
	cmd.Flags().StringVar(&mode, "mode", "insert", "PerformUpdateType (insert|replace|update)")
	cmd.Flags().StringArrayVar(&at, "at", nil, "Time to annotate, RFC 3339 or now (required, repeatable)")
	cmd.Flags().StringVar(&message, "message", "", "Message of the annotation (required)")
	cmd.Flags().StringVar(&user, "annotation-user", "", "User of the annotation (the server may put that of the session)")
	yesFlag(cmd, &yes)
	_ = cmd.RegisterFlagCompletionFunc("mode", fixedCompletion(historyEventModeValues))
	return cmd
}

func newHistoryDeleteAnnotationsCmd() *cobra.Command {
	var (
		nodeStr string
		at      []string
		yes     bool
	)
	cmd := &cobra.Command{
		Use:   "delete-annotations",
		Short: "Delete annotations of a history",
		Long: `Delete the annotations of the history of a node at times
(UpdateStructureDataDetails with Remove, Part 11 §6.9.3).

It asks on a terminal, and needs --yes without one.

Examples:
  opcuactl history delete-annotations -e opc.tcp://plc:4840 -n "ns=2;s=Temp" --at 2026-03-01T12:00:00Z --yes`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			n, err := historyNode(nodeStr)
			if err != nil {
				return err
			}
			if len(at) == 0 {
				return exitCodef(exitUsage, "--at is required")
			}
			times, err := annotationTimes(at, time.Now().UTC())
			if err != nil {
				return err
			}
			list := make([]opcua.HistoryAnnotation, len(times))
			for i, t := range times {
				list[i].Time = t
			}
			if ok, err := confirmChange(yes, fmt.Sprintf("Delete %d annotation(s) of %s on %s?", len(list), n, connCfg.Endpoint)); !ok {
				return err
			}
			return updateAnnotations("delete-annotation", nodeStr, ua.PerformUpdateTypeRemove, list)
		},
	}
	cmd.Flags().StringVarP(&nodeStr, "node", "n", "", "Node with the history (required)")
	cmd.Flags().StringArrayVar(&at, "at", nil, "Time of the annotation, RFC 3339 (required, repeatable)")
	yesFlag(cmd, &yes)
	return cmd
}
