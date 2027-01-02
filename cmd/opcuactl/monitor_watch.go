// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"iter"
	"strings"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

func newMonitorWatchCmd() *cobra.Command {
	var (
		nodes []string
		wf    watchFlags
	)
	cmd := &cobra.Command{
		Use:   "watch",
		Short: "Watch values, on servers without subscriptions too",
		Long: `Print the values of nodes and their changes: with a subscription, and from a
server that does not support subscriptions by reading the values every
--interval. A value that was read is marked [READ] (read in JSON).

monitor value has the settings of a subscription: queues, deadbands, triggers.

A lost connection ends the stream with exit 4.

Examples:
  opcuactl monitor watch -e opc.tcp://plc:4840 -n i=2258
  opcuactl monitor watch -e opc.tcp://plc:4840 -n "ns=2;s=Temp" -n "ns=2;s=Level" --interval 500ms --jsonl`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if len(nodes) == 0 {
				return exitCodef(exitUsage, "at least one --node is required")
			}
			nodeIDs, err := parse.NodeIDs(nodes)
			if err != nil {
				return exitCode(exitUsage, err)
			}
			if err := wf.validate(); err != nil {
				return err
			}
			ctx, stop := wf.context()
			defer stop()
			c, lost, err := newStreamClient(ctx)
			if err != nil {
				format.Errf("%v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()
			watchCtx, cancel := context.WithCancel(ctx)
			defer cancel()
			go func() {
				select {
				case <-lost:
					cancel()
				case <-watchCtx.Done():
				}
			}()

			out := &lines{flags: &wf}
			return printWatch(ctx, out, lost, c.WatchValues(watchCtx, wf.interval, nodeIDs...), "watching "+strings.Join(nodes, ", "))
		},
	}
	cmd.Flags().StringArrayVarP(&nodes, "node", "n", nil, "Node ID to watch (repeatable)")
	wf.register(cmd, time.Second, "samples")
	return cmd
}

// printWatch prints the values of watch until ctx is done, --count is reached,
// the watch fails or the connection is lost: that is exitTransport, whatever
// was printed before. The client tells of the loss on lost, and ends the watch
// with an error of its own, in either order.
func printWatch(ctx context.Context, out *lines, lost <-chan string, watch iter.Seq2[opcua.ValueChange, error], what string) error {
	for ch, err := range watch {
		if ctx.Err() != nil {
			return nil
		}
		gone := connectionLost(err)
		select {
		case <-lost:
			gone = true
		default:
		}
		if gone {
			err := exitCodef(exitTransport, "%s: %s", what, lostConnection)
			format.Errf("%v", err)
			return err
		}
		if done, err := printWatched(out, ch, err); done {
			return err
		}
	}
	return nil
}

// printWatched prints a watched value or takes the error of the watch, and
// reports whether the command is done: an error before any value ends it, the
// watch goes on after another, or ends after its last.
func printWatched(out *lines, ch opcua.ValueChange, err error) (bool, error) {
	if err != nil {
		format.Errf("watching values: %v", err)
		return out.n == 0, exitCode(exitProtocol, err)
	}
	v := watchedValue(ch)
	return out.print(v, watchedText(v)), nil
}

func watchedValue(ch opcua.ValueChange) model.WatchedValue {
	v := model.WatchedValue{Timestamp: model.FormatTimestamp(time.Now()), NodeID: ch.NodeID.String(), Read: ch.Read}
	if dv := ch.Value; dv != nil {
		v.Status, v.StatusCode = dv.Status.Symbol(), dv.Status.Uint32()
		v.SourceTimestamp, v.ServerTimestamp = model.FormatTimestamp(dv.SourceTimestamp), model.FormatTimestamp(dv.ServerTimestamp)
		if dv.Value != nil {
			v.Value, v.Type = format.Value(dv.Value.Value()), dv.Value.Type().String()
		}
	}
	return v
}

func watchedText(v model.WatchedValue) string {
	text := fmt.Sprintf("%s  %s  %s  [%s]", v.Timestamp, v.NodeID, format.FormatValue(v.Value), v.Status)
	if v.Read {
		text += " [READ]"
	}
	return text
}

func newMonitorServerCmd() *cobra.Command {
	var wf watchFlags
	cmd := &cobra.Command{
		Use:   "server",
		Short: "Watch the state of the server",
		Long: `Print the state of the server and its changes, with the reason and the time
left of a shutdown (OPC 10000-5 §12.6, §12.10). opcuactl reads the state every
--interval.

It leaves a server that announces a shutdown, as the specification asks of
clients: the stream ends with exit 4 after the line that says so, as with a
lost connection.

Examples:
  opcuactl monitor server -e opc.tcp://plc:4840
  opcuactl monitor server -e opc.tcp://plc:4840 --interval 1s --jsonl`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := wf.validate(); err != nil {
				return err
			}
			ctx, stop := wf.context()
			defer stop()
			events := make(chan opcua.ServerStateEvent, 16)
			c, lost, err := newStreamClient(ctx, opcua.MonitorServerState(wf.interval, sendTo(ctx, events)))
			if err != nil {
				format.Errf("%v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = c.Close(context.WithoutCancel(ctx)) }()
			out := &lines{flags: &wf}
			opCtx, cancel := connCfg.TimeoutContext(ctx)
			st, err := c.ServerStatus(opCtx)
			cancel()
			if err != nil {
				format.Errf("reading the server status: %v", err)
				return exitCode(exitProtocol, err)
			}
			if st.State == ua.ServerStateRunning {
				// Another state is told by the monitor.
				if printServerState(out, opcua.ServerStateEvent{Status: st}) {
					return nil
				}
			}
			for {
				select {
				case ev := <-events:
					if printServerState(out, ev) {
						return nil
					}
				case <-ctx.Done():
					return nil
				case <-lost:
					return serverLost(out, events)
				}
			}
		},
	}
	wf.register(cmd, 5*time.Second, "reads")
	return cmd
}

// sendTo returns a function that sends to ch until ctx is done.
func sendTo[T any](ctx context.Context, ch chan<- T) func(T) {
	return func(v T) {
		select {
		case ch <- v:
		case <-ctx.Done():
		}
	}
}

// serverLost ends the watch of a server whose connection is lost, after the
// states it told.
func serverLost(out *lines, events <-chan opcua.ServerStateEvent) error {
	if printServerStates(out, events) {
		return nil
	}
	err := exitCodef(exitTransport, "watching the server state: connection lost")
	format.Errf("%v", err)
	return err
}

// printServerStates prints the states that are waiting in events, and reports
// whether --count is reached.
func printServerStates(out *lines, events <-chan opcua.ServerStateEvent) bool {
	for {
		select {
		case ev := <-events:
			if printServerState(out, ev) {
				return true
			}
		default:
			return false
		}
	}
}

// printServerState prints a state of the server, and reports whether --count
// is reached.
func printServerState(out *lines, ev opcua.ServerStateEvent) bool {
	st := ev.Status
	if st == nil {
		return false
	}
	s := model.ServerState{
		Timestamp:           model.FormatTimestamp(time.Now()),
		State:               strings.TrimPrefix(st.State.String(), "ServerState"),
		CurrentTime:         model.FormatTimestamp(st.CurrentTime),
		EstimatedReturnTime: model.FormatTimestamp(ev.EstimatedReturnTime),
	}
	text := fmt.Sprintf("%s  %s", s.Timestamp, s.State)
	if st.State == ua.ServerStateShutdown {
		s.SecondsTillShutdown = &st.SecondsTillShutdown
		text += fmt.Sprintf("  in %d s", st.SecondsTillShutdown)
		if st.ShutdownReason != nil && st.ShutdownReason.Text != "" {
			s.ShutdownReason = st.ShutdownReason.Text
			text += "  " + s.ShutdownReason
		}
	}
	if s.EstimatedReturnTime != "" {
		text += "  back at " + s.EstimatedReturnTime
	}
	return out.print(s, text)
}
