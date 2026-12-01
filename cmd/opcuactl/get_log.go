// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uafx"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

func newGetLogCmd() *cobra.Command {
	var (
		node, component, start, end string
		manager                     bool
		severity                    uint16
		maxRecords                  uint32
	)
	cmd := &cobra.Command{
		Use:   "log",
		Short: "Get the records of a log object",
		Long: `Read the records of a LogObject (OPC 10000-26 §5), oldest first: that of
--node, the log of an OPC UA FX AutomationComponent (--component) or that of
the ConnectionManager of the server (--connection-manager).

--start and --end bound the time (RFC 3339), --min-severity the severity
(1 to 1000). --max-records keeps the newest records only. More than 100000
records are an error: use --start and --end.
A log of OPC UA FX of a go-opcua server from v1.45.0 needs the role
SecurityAdmin, ConfigureAdmin or ConnectionAdmin.

Examples:
  opcuactl get log -e opc.tcp://plc:4840 -n "ns=2;s=Log" --min-severity 500
  opcuactl get log -e opc.tcp://plc:4840 --connection-manager --format json
  opcuactl get log -e opc.tcp://plc:4840 --component "ns=3;s=AC1" --start 2026-03-01T00:00:00Z`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			given := 0
			for _, set := range []bool{node != "", component != "", manager} {
				if set {
					given++
				}
			}
			if given != 1 {
				return exitCodef(exitUsage, "one of --node, --component and --connection-manager is required")
			}
			if severity > 1000 {
				return exitCodef(exitUsage, "--min-severity is 1 to 1000")
			}
			req := uafx.GetRecordsRequest{
				MinimumSeverity: severity,
				RequestMask:     ua.LogRecordMaskEventType | ua.LogRecordMaskSourceNode | ua.LogRecordMaskSourceName | ua.LogRecordMaskTraceContext | ua.LogRecordMaskAdditionalData,
			}
			var err error
			if start != "" {
				if req.StartTime, err = time.Parse(time.RFC3339, start); err != nil {
					return exitCodef(exitUsage, "invalid --start time: %v", err)
				}
			}
			if end != "" {
				if req.EndTime, err = time.Parse(time.RFC3339, end); err != nil {
					return exitCodef(exitUsage, "invalid --end time: %v", err)
				}
			}
			var target *ua.NodeID
			if name := node + component; name != "" {
				if target, err = parse.NodeID(name); err != nil {
					return exitCode(exitUsage, err)
				}
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				log := target
				var err error
				switch {
				case manager:
					log, err = uafx.ConnectionManagerLog(ctx, c)
				case component != "":
					log, err = uafx.AutomationComponentLog(ctx, c, target)
				}
				if err != nil {
					return changeFailed("finding the log", err, nil)
				}
				records, err := uafx.ReadLog(ctx, c, log, req)
				if err != nil {
					return changeFailed("reading the log "+log.String(), err, map[ua.StatusCode]string{
						ua.StatusBadUserAccessDenied: "the session may not read it: a log of OPC UA FX needs the role SecurityAdmin, ConfigureAdmin or ConnectionAdmin",
					})
				}
				if n := uint32(len(records)); maxRecords > 0 && n > maxRecords {
					records = records[n-maxRecords:]
				}
				out := make([]model.LogRecord, 0, len(records))
				for _, r := range records {
					if r != nil {
						out = append(out, logRecord(r))
					}
				}
				return writeLogRecords(out)
			})
		},
	}
	cmd.Flags().StringVarP(&node, "node", "n", "", "Node ID of the LogObject")
	cmd.Flags().StringVar(&component, "component", "", "Node ID of an AutomationComponent: its AutomationComponentLog")
	cmd.Flags().BoolVar(&manager, "connection-manager", false, "The ConnectionManagerLog of the server")
	cmd.Flags().StringVar(&start, "start", "", "Time of the first record, RFC 3339")
	cmd.Flags().StringVar(&end, "end", "", "Time of the last record, RFC 3339")
	cmd.Flags().Uint16Var(&severity, "min-severity", 1, "Lowest severity (1 to 1000)")
	cmd.Flags().Uint32Var(&maxRecords, "max-records", 0, "Keep the newest records only (0 = all)")
	return cmd
}

func logRecord(r *ua.LogRecord) model.LogRecord {
	out := model.LogRecord{Time: model.FormatTimestamp(r.Time), Severity: r.Severity, SourceName: r.SourceName}
	if r.Message != nil {
		out.Message = r.Message.Text
	}
	if r.EventType != nil {
		out.EventType = r.EventType.String()
	}
	if r.SourceNode != nil {
		out.SourceNode = r.SourceNode.String()
	}
	if t := r.TraceContext; t != nil && t.TraceID != nil {
		out.TraceID, out.SpanID = t.TraceID.String(), fmt.Sprintf("%016x", t.SpanID)
	}
	for _, p := range r.AdditionalData {
		if p == nil {
			continue
		}
		if out.Data == nil {
			out.Data = map[string]any{}
		}
		var v any
		if p.Value != nil {
			v = format.Value(p.Value.Value())
		}
		out.Data[p.Name] = v
	}
	return out
}

func writeLogRecords(list []model.LogRecord) error {
	if format.ParseFormat(outputFormat) != format.Table {
		return newWriter().Write(list)
	}
	rows := make([][]string, len(list))
	for i, r := range list {
		rows[i] = []string{r.Time, fmt.Sprint(r.Severity), r.SourceName, r.Message}
	}
	return newWriter().WriteTable([]string{"TIME", "SEVERITY", "SOURCE", "MESSAGE"}, rows)
}
