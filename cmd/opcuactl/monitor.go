// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/otfabric/go-opcua"
	uaerrors "github.com/otfabric/go-opcua/errors"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

func newMonitorCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "monitor",
		Short: "Subscribe to live data changes and events",
		Long: `Monitor real-time value changes and event notifications from a server.

Examples:
  opcuactl monitor value --endpoint opc.tcp://localhost:4840 --node i=2258
  opcuactl monitor event --endpoint opc.tcp://localhost:4840 --node i=2253
  opcuactl monitor watch --endpoint opc.tcp://localhost:4840 --node i=2258
  opcuactl monitor server --endpoint opc.tcp://localhost:4840`,
	}
	cmd.AddCommand(newMonitorValueCmd(), newMonitorEventCmd(), newMonitorAlarmCmd(), newMonitorWatchCmd(), newMonitorServerCmd())
	return cmd
}

func newMonitorValueCmd() *cobra.Command {
	var (
		nodes         []string
		interval      time.Duration
		sampling      time.Duration
		queueSize     uint32
		discardOldest bool
		timestamps    string
		duration      time.Duration
		count         int
		jsonl         bool
		trigger       string
		deadbandType  string
		deadband      float64
		indexRange    string
		aggregate     string
		processing    time.Duration
	)

	cmd := &cobra.Command{
		Use:   "value",
		Short: "Subscribe to live value changes",
		Long: `Subscribe to data-change notifications on one or more nodes.

Output streams line-by-line to stdout. Use --jsonl for newline-delimited JSON.
Cancel with Ctrl+C. Optionally limit by --duration or --count.
A lost connection, or a subscription that the server ends or transfers to
another session, ends the stream with exit 4; opcuactl does not reconnect.

--queue-size and --discard-oldest control the server-side monitored-item queue
(Part 4 window semantics). Overflow is reported when the queue drops samples.

A DataChangeFilter reduces what the server reports:
  --trigger         what counts as a change: status, status-value (default) or
                    status-value-timestamp (also a new source timestamp)
  --deadband-type   absolute: report when the value moved more than --deadband
                    from the last reported one; percent: --deadband is a
                    percentage (0-100) of the variable's EURange
  --deadband        the deadband value
Deadbands need a numeric variable; the server rejects the item otherwise.
--aggregate has the server report an aggregate of the value instead, such as
average, min or max, once per --processing-interval (AggregateFilter, Part 4
§7.22.4; the names are those of history value).
--index-range monitors a part of an array: changes outside it do not notify.

Items the server rejects are reported on stderr; the command fails when none
could be created.

Examples:
  opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258
  opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258 -n "ns=2;s=Temp" --interval 500ms
  opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258 --queue-size 10 --sampling 100ms
  opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Temp" --deadband-type absolute --deadband 0.5
  opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Level" --deadband-type percent --deadband 2
  opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Temp" --trigger status-value-timestamp
  opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Temp" --aggregate average --processing-interval 10s
  opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Array" --index-range "0:3"
  opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258 --jsonl --duration 30s
  opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258 --count 10 --format json`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if len(nodes) == 0 {
				return exitCodef(exitUsage, "at least one --node is required")
			}

			nodeIDs, err := parse.NodeIDs(nodes)
			if err != nil {
				return exitCode(exitUsage, err)
			}

			ts, err := parse.TimestampsToReturn(timestamps)
			if err != nil {
				return exitCode(exitUsage, err)
			}

			// DataChangeFilter: only sent when asked for, so servers without
			// filter support keep working with the defaults.
			var filter *ua.ExtensionObject
			flags := cmd.Flags()
			if flags.Changed("trigger") || flags.Changed("deadband-type") || flags.Changed("deadband") {
				trig, err := parse.DataChangeTrigger(trigger)
				if err != nil {
					return exitCodef(exitUsage, "invalid --trigger: %v", err)
				}
				dbType, err := parse.DeadbandType(deadbandType)
				if err != nil {
					return exitCodef(exitUsage, "invalid --deadband-type: %v", err)
				}
				switch {
				case dbType == ua.DeadbandTypeNone && flags.Changed("deadband"):
					return exitCodef(exitUsage, "--deadband needs --deadband-type absolute or percent")
				case deadband < 0:
					return exitCodef(exitUsage, "--deadband must not be negative")
				case dbType == ua.DeadbandTypePercent && deadband > 100:
					return exitCodef(exitUsage, "--deadband is a percentage (0-100) with --deadband-type percent")
				}
				filter = opcua.NewDataChangeFilter(trig, dbType, deadband)
			}

			if aggregate != "" {
				switch {
				case filter != nil:
					return exitCodef(exitUsage, "--aggregate does not go with --trigger, --deadband-type and --deadband")
				case processing <= 0:
					return exitCodef(exitUsage, "--aggregate needs --processing-interval")
				}
				aggID, err := aggregateNodeID(aggregate)
				if err != nil {
					return exitCode(exitUsage, err)
				}
				filter = ua.NewExtensionObject(&ua.AggregateFilter{
					StartTime: time.Now().UTC(), AggregateType: aggID, ProcessingInterval: float64(processing.Milliseconds()),
					AggregateConfiguration: &ua.AggregateConfiguration{UseServerCapabilitiesDefaults: true},
				})
			}

			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			c, lost, err := newStreamClient(ctx)
			if err != nil {
				format.Errf("%v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()

			items := make([]*ua.MonitoredItemCreateRequest, len(nodeIDs))
			samplingMs := 0.0
			if sampling > 0 {
				samplingMs = float64(sampling.Milliseconds())
			}
			for i, nid := range nodeIDs {
				req := opcua.NewMonitoredItemCreateRequestWithDefaults(nid, ua.AttributeIDValue, uint32(i))
				req.RequestedParameters.QueueSize = queueSize
				req.RequestedParameters.DiscardOldest = discardOldest
				req.RequestedParameters.SamplingInterval = samplingMs
				req.RequestedParameters.Filter = filter
				req.ItemToMonitor.IndexRange = indexRange
				items[i] = req
			}

			notifyCh := make(chan *opcua.PublishNotificationData, 256)
			sub, err := c.Subscribe(ctx, &opcua.SubscriptionParameters{Interval: interval}, notifyCh)
			if err != nil {
				format.Errf("starting subscription: %v", err)
				return exitCode(exitProtocol, err)
			}
			defer func() { _ = sub.Cancel(context.WithoutCancel(ctx)) }()

			// The server answers per item: a filter it cannot apply (deadband
			// on a non-numeric value, percent deadband without EURange) or a
			// bad IndexRange rejects that item only.
			created, err := sub.Monitor(ctx, ts, items...)
			if err != nil {
				format.Errf("creating monitored items: %v", err)
				return exitCode(exitProtocol, err)
			}
			accepted := 0
			for i, res := range created.Results {
				if res.StatusCode == ua.StatusOK {
					accepted++
					continue
				}
				if i < len(nodeIDs) {
					format.Errf("monitoring %s: %s", nodeIDs[i], res.StatusCode.Symbol())
				}
			}
			if accepted == 0 {
				return exitCodef(exitProtocol, "the server rejected all monitored items")
			}

			if sub.RevisedPublishingInterval != interval {
				format.Infof("server revised publishing interval: %s → %s", interval, sub.RevisedPublishingInterval)
			}
			if verbose {
				format.Infof("subscription %d started, monitoring %d node(s), interval=%s, queue-size=%d, discard-oldest=%v",
					sub.SubscriptionID, len(nodeIDs), sub.RevisedPublishingInterval, queueSize, discardOldest)
				if sampling > 0 {
					format.Infof("  sampling interval: %s", sampling)
				}
			}

			handleMap := make(map[uint32]string)
			for i, nid := range nodeIDs {
				handleMap[uint32(i)] = nid.String()
			}

			var deadline <-chan time.Time
			if duration > 0 {
				timer := time.NewTimer(duration)
				defer timer.Stop()
				deadline = timer.C
			}

			useJSON := jsonl || format.ParseFormat(outputFormat) != format.Table
			what := "monitoring " + strings.Join(nodes, ", ")
			return streamNotifications(ctx, deadline, lost, notifyCh, what, valuePrinter(handleMap, count, useJSON))
		},
	}

	cmd.Flags().StringArrayVarP(&nodes, "node", "n", nil, "Node ID to monitor (repeatable)")
	cmd.Flags().DurationVar(&interval, "interval", 100*time.Millisecond, "Publishing interval")
	cmd.Flags().DurationVar(&sampling, "sampling", 0, "Sampling interval per monitored item (0 = server-decided)")
	cmd.Flags().Uint32Var(&queueSize, "queue-size", 10, "Monitored item queue size")
	cmd.Flags().BoolVar(&discardOldest, "discard-oldest", true, "Discard oldest samples when the queue is full")
	cmd.Flags().StringVar(&timestamps, "timestamps", "both", "Timestamps to return (source|server|both|neither)")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Stop after this duration (0 = run until Ctrl+C)")
	cmd.Flags().IntVar(&count, "count", 0, "Stop after this many notifications (0 = unlimited)")
	cmd.Flags().BoolVar(&jsonl, "jsonl", false, "Output newline-delimited JSON (JSONL)")
	cmd.Flags().StringVar(&trigger, "trigger", "status-value", "DataChangeFilter trigger (status|status-value|status-value-timestamp)")
	cmd.Flags().StringVar(&deadbandType, "deadband-type", "none", "DataChangeFilter deadband type (none|absolute|percent)")
	cmd.Flags().Float64Var(&deadband, "deadband", 0, "DataChangeFilter deadband value (absolute change, or percent of EURange)")
	cmd.Flags().StringVar(&indexRange, "index-range", "", "IndexRange to monitor for array values (e.g. \"0:3\")")
	cmd.Flags().StringVar(&aggregate, "aggregate", "", "Report this aggregate of the value (average|min|max|count|... or a NodeId)")
	cmd.Flags().DurationVar(&processing, "processing-interval", 0, "Interval of an --aggregate")
	_ = cmd.RegisterFlagCompletionFunc("aggregate", fixedCompletion(aggregateValues))
	_ = cmd.RegisterFlagCompletionFunc("timestamps", fixedCompletion(timestampValues))
	_ = cmd.RegisterFlagCompletionFunc("trigger", fixedCompletion(triggerValues))
	_ = cmd.RegisterFlagCompletionFunc("deadband-type", fixedCompletion(deadbandTypeValues))
	return cmd
}

// newStreamClient connects a client for a stream, and returns a channel that
// says why the stream ended, once, and is then closed: the connection is lost,
// or the delivery of a subscription failed (its queue filled although the
// client suspended publishing: the library deleted it, and no notification
// says so). Either ends the stream. Reconnecting would hide a lost connection:
// the client retries forever while the notification channel stays silent, and
// events of the gap could go unseen.
func newStreamClient(ctx context.Context, opts ...opcua.Option) (*opcua.Client, <-chan string, error) {
	lost, onState, onDelivery := streamLoss()
	c, err := connCfg.NewClient(ctx, append(opts, opcua.AutoReconnect(false), opcua.WithConnStateHandler(onState), opcua.WithDeliveryHandler(onDelivery))...)
	return c, lost, err
}

// streamLoss returns the channel of newStreamClient and the handlers that end
// it: the first loss is sent, then the channel is closed.
func streamLoss() (<-chan string, func(opcua.ConnState), func(opcua.DeliveryEvent)) {
	lost := make(chan string, 1)
	var once sync.Once
	end := func(why string) {
		once.Do(func() {
			lost <- why
			close(lost)
		})
	}
	onState := func(s opcua.ConnState) {
		if s == opcua.Disconnected {
			end(lostConnection)
		}
	}
	onDelivery := func(e opcua.DeliveryEvent) {
		if e.State == opcua.DeliveryFailed {
			end(lostDelivery)
		}
	}
	return lost, onState, onDelivery
}

// The reasons newStreamClient gives.
const (
	lostConnection = "connection lost"
	lostDelivery   = "subscription lost: delivery failed (the output did not keep up)"
)

// streamNotifications passes the notifications of ch to handle until ctx ends,
// deadline passes, handle reports it is done (count reached), the server ends
// the subscription (streamEnd) or lost is closed. The last two fail with
// exitTransport after what arrived before them. what names the stream in that
// failure.
func streamNotifications(ctx context.Context, deadline <-chan time.Time, lost <-chan string, ch <-chan *opcua.PublishNotificationData, what string, handle func(*opcua.PublishNotificationData) bool) error {
	// next handles one notification: done when the handler is, or when the
	// stream ended (err).
	next := func(notif *opcua.PublishNotificationData) (done bool, err error) {
		if reason := streamEnd(notif); reason != "" {
			err := exitCodef(exitTransport, "%s: %s", what, reason)
			format.Errf("%v", err)
			return true, err
		}
		return handle(notif), nil
	}
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-deadline:
			return nil
		case why := <-lost:
			if why == "" {
				why = lostConnection
			}
			// What arrived before the connection went comes first.
			for {
				select {
				case notif := <-ch:
					if done, err := next(notif); done {
						return err
					}
				default:
					err := exitCodef(exitTransport, "%s: %s", what, why)
					format.Errf("%v", err)
					return err
				}
			}
		case notif := <-ch:
			if done, err := next(notif); done {
				return err
			}
		}
	}
}

// streamEnd says why no notification of the subscription will arrive again,
// "" when the stream goes on:
//   - a StatusChangeNotification (Part 4 §7.20.4) with a Bad status: the
//     server closed the subscription, Bad_Timeout when its lifetime expired;
//   - one with Good_SubscriptionTransferred: another session took it over
//     (TransferSubscriptions, Part 4 §5.13.7);
//   - an error of the client's publishing other than a NotificationData it
//     could not use: the client stops publishing after it (streams do not
//     reconnect).
//
// A StatusChangeNotification with another status is passed on.
func streamEnd(notif *opcua.PublishNotificationData) string {
	if notif == nil {
		return ""
	}
	if err := notif.Error; err != nil {
		if errors.Is(err, uaerrors.ErrEmptyResponse) || errors.Is(err, uaerrors.ErrInvalidResponseType) {
			return ""
		}
		return fmt.Sprintf("subscription lost: %v", err)
	}
	sc, ok := notif.Value.(*ua.StatusChangeNotification)
	if !ok || sc == nil {
		return ""
	}
	switch {
	case sc.Status == ua.StatusGoodSubscriptionTransferred:
		return fmt.Sprintf("the server transferred the subscription to another session (%s)", sc.Status.Symbol())
	case isBadStatus(sc.Status):
		return fmt.Sprintf("the server ended the subscription (%s)", sc.Status.Symbol())
	}
	return ""
}

// valuePrinter returns the handler of monitor value: it prints the data
// changes of a notification and reports whether count is reached (0: no limit).
func valuePrinter(handleMap map[uint32]string, count int, useJSON bool) func(*opcua.PublishNotificationData) bool {
	received := 0
	return func(notif *opcua.PublishNotificationData) bool {
		if notif.Error != nil {
			format.Errf("notification error: %v", notif.Error)
			return false
		}
		dcn, ok := notif.Value.(*ua.DataChangeNotification)
		if !ok {
			return false
		}
		for _, item := range dcn.MonitoredItems {
			nodeStr := handleMap[item.ClientHandle]
			if nodeStr == "" {
				nodeStr = fmt.Sprintf("handle:%d", item.ClientHandle)
			}

			overflow := item.Value != nil && item.Value.Status.HasOverflow()
			mv := model.MonitoredValue{
				Timestamp:       model.FormatTimestamp(time.Now()),
				NodeID:          nodeStr,
				Status:          item.Value.Status.Symbol(),
				StatusCode:      item.Value.Status.Uint32(),
				Overflow:        overflow,
				SourceTimestamp: model.FormatTimestamp(item.Value.SourceTimestamp),
				ServerTimestamp: model.FormatTimestamp(item.Value.ServerTimestamp),
			}

			if item.Value.Value != nil {
				mv.Value = format.Value(item.Value.Value.Value())
				mv.Type = item.Value.Value.Type().String()
			}

			if useJSON {
				data, _ := json.Marshal(mv)
				fmt.Println(string(data))
			} else {
				outTS := mv.SourceTimestamp
				if outTS == "" {
					outTS = mv.Timestamp
				}
				overflowMark := ""
				if overflow {
					overflowMark = "  [OVERFLOW]"
				}
				format.Printf("%s  %s  %s  [%s]%s\n", outTS, mv.NodeID, format.FormatValue(mv.Value), mv.Status, overflowMark)
			}

			received++
			if count > 0 && received >= count {
				return true
			}
		}
		return false
	}
}

// eventPrinter returns the handler of monitor event and monitor alarm: it
// prints the events of a notification and reports whether count is reached
// (0: no limit).
func eventPrinter(node string, fields []string, count int, useJSON bool) func(*opcua.PublishNotificationData) bool {
	received := 0
	return func(notif *opcua.PublishNotificationData) bool {
		if notif.Error != nil {
			format.Errf("notification error: %v", notif.Error)
			return false
		}
		evtList, ok := notif.Value.(*ua.EventNotificationList)
		if !ok {
			return false
		}
		for _, evt := range evtList.Events {
			me := model.MonitoredEvent{
				Timestamp: model.FormatTimestamp(time.Now()),
				NodeID:    node,
				Fields:    make(map[string]interface{}),
			}

			for i, field := range evt.EventFields {
				name := "unknown"
				if i < len(fields) {
					name = fields[i]
				}
				if field != nil {
					me.Fields[name] = format.Value(field.Value())
				}
			}

			if useJSON {
				data, _ := json.Marshal(me)
				fmt.Println(string(data))
			} else {
				var parts []string
				for _, name := range fields {
					if v, ok := me.Fields[name]; ok {
						parts = append(parts, fmt.Sprintf("%s=%s", name, format.FormatValue(v)))
					}
				}
				format.Printf("%s  %s  %s\n", me.Timestamp, me.NodeID, strings.Join(parts, "  "))
			}

			received++
			if count > 0 && received >= count {
				return true
			}
		}
		return false
	}
}

// eventQueueSize is the queue size of the event monitored item of monitor
// event and monitor alarm.
const eventQueueSize = 10

func newMonitorEventCmd() *cobra.Command {
	var (
		nodeStr     string
		selectStr   []string
		ofTypeStr   string
		severityMin uint16
		severityMax uint16
		duration    time.Duration
		count       int
		jsonl       bool
		interval    time.Duration
	)

	defaultFields := []string{"EventType", "SourceName", "Message", "Severity", "Time"}

	cmd := &cobra.Command{
		Use:   "event",
		Short: "Subscribe to event notifications",
		Long: `Subscribe to event notifications on a node (typically the Server object or an event notifier).

Select fields are the OPC UA event field names to return. Defaults to:
EventType, SourceName, Message, Severity, Time.

Optional WhereClause filters:
  --of-type <NodeId>   OfType filter (e.g. i=2041 for BaseEventType)
  --severity-min N     Severity >= N
  --severity-max N     Severity <= N

Examples:
  opcuactl monitor event -e opc.tcp://localhost:4840 --node i=2253
  opcuactl monitor event -e opc.tcp://localhost:4840 --node i=2253 --severity-min 500
  opcuactl monitor event -e opc.tcp://localhost:4840 --node i=2253 --of-type i=2041 --select Severity --select Message
  opcuactl monitor event -e opc.tcp://localhost:4840 --node i=2253 --jsonl --duration 60s`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if nodeStr == "" {
				return exitCodef(exitUsage, "--node is required")
			}

			nodeID, err := parse.NodeID(nodeStr)
			if err != nil {
				return exitCode(exitUsage, err)
			}

			fields := defaultFields
			if len(selectStr) > 0 {
				fields = selectStr
			}

			var ofType *ua.NodeID
			if ofTypeStr != "" {
				ofType, err = parse.NodeID(ofTypeStr)
				if err != nil {
					return exitCodef(exitUsage, "invalid --of-type: %v", err)
				}
			}
			var sevMin, sevMax *uint16
			if cmd.Flags().Changed("severity-min") {
				v := severityMin
				sevMin = &v
			}
			if cmd.Flags().Changed("severity-max") {
				v := severityMax
				sevMax = &v
			}
			filter := buildEventFilter(fields, ofType, sevMin, sevMax)

			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			c, lost, err := newStreamClient(ctx)
			if err != nil {
				format.Errf("%v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()

			// A notifier the server rejects (an unknown node, one that is
			// no event notifier) exits 6.
			sub, notifyCh, err := eventSubscription(ctx, c, &notifierFlags{node: nodeStr, interval: interval, queueSize: eventQueueSize}, filter)
			if err != nil {
				return err
			}
			defer func() { _ = sub.Cancel(context.WithoutCancel(ctx)) }()

			if sub.RevisedPublishingInterval != interval {
				format.Infof("server revised publishing interval: %s → %s", interval, sub.RevisedPublishingInterval)
			}
			if verbose {
				format.Infof("subscription %d started, monitoring events on %s (fields: %s)",
					sub.SubscriptionID, nodeID, strings.Join(fields, ", "))
			}

			var deadline <-chan time.Time
			if duration > 0 {
				timer := time.NewTimer(duration)
				defer timer.Stop()
				deadline = timer.C
			}

			useJSON := jsonl || format.ParseFormat(outputFormat) != format.Table
			what := "monitoring events on " + nodeID.String()
			return streamNotifications(ctx, deadline, lost, notifyCh, what, eventPrinter(nodeID.String(), fields, count, useJSON))
		},
	}

	cmd.Flags().StringVarP(&nodeStr, "node", "n", "", "Event notifier node ID (required)")
	cmd.Flags().StringArrayVar(&selectStr, "select", nil, "Event field to select (repeatable; default: EventType,SourceName,Message,Severity,Time)")
	cmd.Flags().StringVar(&ofTypeStr, "of-type", "", "OfType WhereClause filter (NodeId)")
	cmd.Flags().Uint16Var(&severityMin, "severity-min", 0, "Minimum Severity (inclusive)")
	cmd.Flags().Uint16Var(&severityMax, "severity-max", 0, "Maximum Severity (inclusive)")
	cmd.Flags().DurationVar(&interval, "interval", 100*time.Millisecond, "Publishing interval")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Stop after this duration (0 = run until Ctrl+C)")
	cmd.Flags().IntVar(&count, "count", 0, "Stop after this many events (0 = unlimited)")
	cmd.Flags().BoolVar(&jsonl, "jsonl", false, "Output newline-delimited JSON (JSONL)")
	return cmd
}

func newMonitorAlarmCmd() *cobra.Command {
	var (
		nodeStr   string
		selectStr []string
		duration  time.Duration
		count     int
		jsonl     bool
		interval  time.Duration
	)

	defaultFields := []string{
		"EventType", "SourceName", "Message", "Severity", "Time",
		"ActiveState", "AckedState", "ConfirmedState", "Retain",
	}

	cmd := &cobra.Command{
		Use:   "alarm",
		Short: "Subscribe to alarm and condition notifications",
		Long: `Subscribe to alarm/condition event notifications on a node.

This is a specialization of event monitoring with alarm-relevant default
fields: EventType, SourceName, Message, Severity, Time, ActiveState,
AckedState, ConfirmedState, Retain.

Fields that are not resolvable on a given server will appear as null values.

For the state of the conditions (a ConditionRefresh first, the states by
their Id, the EventId to acknowledge with) use opcuactl alarms watch and
opcuactl alarms list.

Examples:
  opcuactl monitor alarm -e opc.tcp://localhost:4840 --node i=2253
  opcuactl monitor alarm -e opc.tcp://localhost:4840 --node i=2253 --jsonl
  opcuactl monitor alarm -e opc.tcp://localhost:4840 --node i=2253 --select EventType --select Message --select ActiveState`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if nodeStr == "" {
				return exitCodef(exitUsage, "--node is required")
			}

			nodeID, err := parse.NodeID(nodeStr)
			if err != nil {
				return exitCode(exitUsage, err)
			}

			fields := defaultFields
			if len(selectStr) > 0 {
				fields = selectStr
			}

			// Plain event fields; alarms watch uses the Part 9 condition fields.
			filter := buildEventFilter(fields, nil, nil, nil)

			ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
			defer stop()

			c, lost, err := newStreamClient(ctx)
			if err != nil {
				format.Errf("%v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()

			// A notifier the server rejects (an unknown node, one that is
			// no event notifier) exits 6.
			sub, notifyCh, err := eventSubscription(ctx, c, &notifierFlags{node: nodeStr, interval: interval, queueSize: eventQueueSize}, filter)
			if err != nil {
				return err
			}
			defer func() { _ = sub.Cancel(context.WithoutCancel(ctx)) }()

			if sub.RevisedPublishingInterval != interval {
				format.Infof("server revised publishing interval: %s → %s", interval, sub.RevisedPublishingInterval)
			}
			if verbose {
				format.Infof("subscription %d started, monitoring alarms on %s (fields: %s)",
					sub.SubscriptionID, nodeID, strings.Join(fields, ", "))
			}

			var deadline <-chan time.Time
			if duration > 0 {
				timer := time.NewTimer(duration)
				defer timer.Stop()
				deadline = timer.C
			}

			useJSON := jsonl || format.ParseFormat(outputFormat) != format.Table
			what := "monitoring events on " + nodeID.String()
			return streamNotifications(ctx, deadline, lost, notifyCh, what, eventPrinter(nodeID.String(), fields, count, useJSON))
		},
	}

	cmd.Flags().StringVarP(&nodeStr, "node", "n", "", "Event notifier node ID (required)")
	cmd.Flags().StringArrayVar(&selectStr, "select", nil, "Event field to select (repeatable; default: alarm-related fields)")
	cmd.Flags().DurationVar(&interval, "interval", 100*time.Millisecond, "Publishing interval")
	cmd.Flags().DurationVar(&duration, "duration", 0, "Stop after this duration (0 = run until Ctrl+C)")
	cmd.Flags().IntVar(&count, "count", 0, "Stop after this many events (0 = unlimited)")
	cmd.Flags().BoolVar(&jsonl, "jsonl", false, "Output newline-delimited JSON (JSONL)")
	return cmd
}
