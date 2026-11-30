// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/conn"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/spf13/cobra"
)

// watchFlags bound a watch.
type watchFlags struct {
	interval time.Duration
	duration time.Duration
	count    int
	jsonl    bool
}

func (f *watchFlags) register(cmd *cobra.Command, interval time.Duration, what string) {
	cmd.Flags().DurationVar(&f.interval, "interval", interval, "Time between "+what)
	cmd.Flags().DurationVar(&f.duration, "duration", 0, "Stop after this duration (0 = run until Ctrl+C)")
	cmd.Flags().IntVar(&f.count, "count", 0, "Stop after this many lines (0 = unlimited)")
	cmd.Flags().BoolVar(&f.jsonl, "jsonl", false, "Output newline-delimited JSON (JSONL)")
}

func (f *watchFlags) validate() error {
	if f.interval <= 0 || f.duration < 0 || f.count < 0 {
		return exitCodef(exitUsage, "--interval is more than 0, --duration and --count are 0 or more")
	}
	return nil
}

// context ends with Ctrl+C or --duration.
func (f *watchFlags) context() (context.Context, context.CancelFunc) {
	ctx, stop := signalContext()
	if f.duration == 0 {
		return ctx, stop
	}
	ctx, cancel := context.WithTimeout(ctx, f.duration)
	return ctx, func() { cancel(); stop() }
}

// lines prints the lines of a watch and counts them.
type lines struct {
	flags *watchFlags
	n     int
}

// print prints a line, and reports whether --count is reached.
func (l *lines) print(v any, text string) bool {
	if l.flags.jsonl || format.ParseFormat(outputFormat) != format.Table {
		data, _ := json.Marshal(v)
		fmt.Println(string(data))
	} else {
		format.Printf("%s\n", text)
	}
	l.n++
	return l.flags.count > 0 && l.n >= l.flags.count
}

// discoveryFailed handles the error of a call of a discovery watch: the
// first call ends it, a later one is told and tried again.
func discoveryFailed(ctx context.Context, what string, first bool, err error) error {
	if ctx.Err() != nil {
		return nil
	}
	format.Errf("%s: %v", what, err)
	if first {
		return exitCode(exitTransport, err)
	}
	return nil
}

func newDiscoverWatchServersCmd() *cobra.Command {
	var wf watchFlags
	cmd := &cobra.Command{
		Use:   "watch-servers",
		Short: "Watch a discovery server for new servers",
		Long: `Call FindServers at a discovery endpoint again and again, and print the
servers that are new: those of the first call as initial, later ones as new.
A server is its ApplicationUri.

The responses come without security: a new server is a hint, not a server to
trust. A call that fails is reported and tried again; the first one that fails
ends the watch with exit 4.

Examples:
  opcuactl discover watch-servers -e opc.tcp://lds:4840
  opcuactl discover watch-servers -e opc.tcp://lds:4840 --interval 1m --jsonl`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := connCfg.RequireEndpoint(); err != nil {
				return exitCode(exitUsage, err)
			}
			if err := wf.validate(); err != nil {
				return err
			}
			ctx, stop := wf.context()
			defer stop()
			out := &lines{flags: &wf}
			first := true
			for ch, err := range opcua.WatchServers(ctx, connCfg.Endpoint, wf.interval, connCfg.DiscoveryOptions()...) {
				if err != nil {
					if err := discoveryFailed(ctx, "discovering servers", first, err); err != nil {
						return err
					}
					continue
				}
				kind, list := "new", ch.New
				if first {
					kind, list, first = "initial", ch.Servers, false
				}
				for _, app := range list {
					s := discoveredServer(app)
					r := model.DiscoveryChange{Timestamp: model.FormatTimestamp(time.Now()), Change: kind, Server: &s}
					if out.print(r, fmt.Sprintf("%s  %-7s  %s  %s  %s", r.Timestamp, kind, s.ApplicationURI, s.ApplicationName, strings.Join(s.DiscoveryURLs, ", "))) {
						return nil
					}
				}
			}
			return nil
		},
	}
	wf.register(cmd, time.Minute, "two FindServers calls")
	return cmd
}

func newDiscoverWatchEndpointsCmd() *cobra.Command {
	var wf watchFlags
	cmd := &cobra.Command{
		Use:   "watch-endpoints",
		Short: "Watch a server for changes of its endpoints",
		Long: `Call GetEndpoints again and again, and print what changes: endpoints that are
added and removed. An endpoint that changed, a renewed server certificate
included, is both. The endpoints of the first call are initial.

A call that fails is reported and tried again; the first one that fails ends
the watch with exit 4.

Examples:
  opcuactl discover watch-endpoints -e opc.tcp://plc:4840
  opcuactl discover watch-endpoints -e opc.tcp://plc:4840 --interval 10s --jsonl`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if err := connCfg.RequireEndpoint(); err != nil {
				return exitCode(exitUsage, err)
			}
			if err := wf.validate(); err != nil {
				return err
			}
			ctx, stop := wf.context()
			defer stop()
			out := &lines{flags: &wf}
			first := true
			for ch, err := range opcua.WatchEndpoints(ctx, connCfg.Endpoint, wf.interval, connCfg.DiscoveryOptions()...) {
				if err != nil {
					if err := discoveryFailed(ctx, "getting endpoints", first, err); err != nil {
						return err
					}
					continue
				}
				print := func(kind string, list []*ua.EndpointDescription) bool {
					for _, ep := range list {
						e := endpointModel(ep)
						r := model.DiscoveryChange{Timestamp: model.FormatTimestamp(time.Now()), Change: kind, Endpoint: &e}
						if out.print(r, fmt.Sprintf("%s  %-7s  %s  %s  %s  %s  %s", r.Timestamp, kind, e.EndpointURL,
							conn.TransportName(e.TransportProfile), e.SecurityPolicy, e.SecurityMode, e.CertThumbprint)) {
							return true
						}
					}
					return false
				}
				if first {
					first = false
					if print("initial", ch.Endpoints) {
						return nil
					}
					continue
				}
				if print("removed", ch.Removed) || print("added", ch.Added) {
					return nil
				}
			}
			return nil
		},
	}
	wf.register(cmd, time.Minute, "two GetEndpoints calls")
	return cmd
}

// networkBrowser finds servers with mDNS; tests replace newNetworkBrowser.
type networkBrowser interface {
	Servers(capabilities ...string) []*ua.ServerOnNetwork
	Close() error
}

var newNetworkBrowser = func(cfg opcua.NetworkBrowserConfig) (networkBrowser, error) {
	b, err := opcua.NewNetworkBrowser(cfg)
	if err != nil {
		return nil, err
	}
	return b, nil
}

func newDiscoverMDNSCmd() *cobra.Command {
	var (
		duration     time.Duration
		interfaces   []string
		capabilities []string
		ipv4         bool
	)
	cmd := &cobra.Command{
		Use:   "mdns",
		Short: "Find servers on the local network with mDNS",
		Long: `Find the servers that announce themselves with mDNS on the local network
(OPC 10000-12 §4.3.4), without a discovery server to ask. It listens for
--duration.

Anyone on the network can announce anything: what is found is a hint, not a
server to trust.

Examples:
  opcuactl discover mdns
  opcuactl discover mdns --duration 10s --capability DA --interface eth0 --format json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if duration <= 0 {
				return exitCodef(exitUsage, "--duration is more than 0")
			}
			ctx, stop := signalContext()
			defer stop()
			var logger *slog.Logger
			if verbose {
				logger = slog.New(slog.NewTextHandler(os.Stderr, nil))
			}
			b, err := newNetworkBrowser(opcua.NetworkBrowserConfig{Interfaces: interfaces, IPv4Only: ipv4, Logger: logger})
			if err != nil {
				format.Errf("mDNS: %v", err)
				return exitCode(exitTransport, err)
			}
			defer func() { _ = b.Close() }()
			timer := time.NewTimer(duration)
			defer timer.Stop()
			select {
			case <-ctx.Done():
			case <-timer.C:
			}
			results := []model.ServerOnNetwork{}
			for _, s := range b.Servers(capabilities...) {
				results = append(results, serverOnNetwork(s))
			}
			if format.ParseFormat(outputFormat) == format.Table {
				return writeServersOnNetworkTable(newWriter(), results)
			}
			return newWriter().Write(results)
		},
	}
	cmd.Flags().DurationVar(&duration, "duration", 3*time.Second, "How long to listen")
	cmd.Flags().StringArrayVar(&interfaces, "interface", nil, "Network interface to use (repeatable; default: every one)")
	cmd.Flags().StringArrayVar(&capabilities, "capability", nil, "Only servers with this capability (repeatable, e.g. DA, HD, LDS)")
	cmd.Flags().BoolVar(&ipv4, "ipv4-only", false, "Do not use IPv6")
	return cmd
}
