// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/serve"
)

// jsonLines decodes newline-delimited JSON.
func jsonLines[T any](t *testing.T, out string) []T {
	t.Helper()
	var list []T
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		var v T
		if err := json.Unmarshal([]byte(line), &v); err != nil {
			t.Fatalf("%v: %q", err, line)
		}
		list = append(list, v)
	}
	return list
}

func TestE2E_DiscoverWatchServers(t *testing.T) {
	lds := startServe(t, "--lds", "--lds-allow-insecure-registration", "--no-demo", "--application-uri", "urn:otfabric:opcuactl:test:lds3")
	url := lds.url(t, ua.TransportProfileUATCP)
	const uri = "urn:otfabric:opcuactl:test:late"
	timer := time.AfterFunc(300*time.Millisecond, func() {
		ctx := context.Background()
		c, err := opcua.NewClient(url, opcua.SecurityMode(ua.MessageSecurityModeNone), opcua.InsecureNoSecurity(), opcua.AutoReconnect(false))
		if err == nil {
			err = c.Dial(ctx)
		}
		if err != nil {
			t.Error(err)
			return
		}
		defer func() { _ = c.Close(ctx) }()
		if _, err := c.RegisterServer(ctx, &ua.RegisteredServer{
			ServerURI: uri, ServerNames: []*ua.LocalizedText{ua.NewLocalizedText("Late")},
			ServerType: ua.ApplicationTypeServer, DiscoveryURLs: []string{"opc.tcp://late:4840"}, IsOnline: true,
		}); err != nil {
			t.Error(err)
		}
	})
	defer timer.Stop()
	got := jsonLines[model.DiscoveryChange](t, mustRun(t, "discover", "watch-servers", "-e", url, "--interval", "100ms", "--count", "2", "--duration", "20s", "--jsonl"))
	if len(got) != 2 || got[0].Change != "initial" || got[1].Change != "new" || got[1].Server == nil || got[1].Server.ApplicationURI != uri {
		t.Errorf("changes = %+v", got)
	}
	wantContains(t, mustRun(t, "discover", "watch-servers", "-e", url, "--duration", "300ms"), "initial", uri, "opc.tcp://late:4840")
	for _, cmd := range []string{"watch-servers", "watch-endpoints"} {
		refused(t, exitTransport, []string{"discover", cmd, "-e", "opc.tcp://" + freeAddr(t), "--timeout", "2s"})
		refused(t, exitUsage, []string{"discover", cmd})
		refused(t, exitUsage, []string{"discover", cmd, "-e", url, "--interval", "0s"}, "--interval")
	}
}

// switchProxy forwards connections to the server of target.
func switchProxy(t *testing.T, target *atomic.Pointer[string]) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func() {
				defer func() { _ = c.Close() }()
				url := target.Load()
				if url == nil {
					return
				}
				up, err := net.Dial("tcp", strings.TrimPrefix(*url, "opc.tcp://"))
				if err != nil {
					return
				}
				defer func() { _ = up.Close() }()
				go func() { _, _ = io.Copy(c, up) }()
				hdr := make([]byte, 8)
				if _, err := io.ReadFull(c, hdr); err != nil {
					return
				}
				body := make([]byte, binary.LittleEndian.Uint32(hdr[4:])-8)
				if _, err := io.ReadFull(c, body); err != nil {
					return
				}
				_, _ = up.Write(helloTo(append(hdr, body...), *url))
				_, _ = io.Copy(up, c)
			}()
		}
	}()
	return "opc.tcp://" + ln.Addr().String()
}

func TestE2E_DiscoverWatchEndpoints(t *testing.T) {
	a, b := startServer(t), startServer(t)
	var target atomic.Pointer[string]
	target.Store(&a.url)
	// A call fails in between: the watch goes on.
	first := time.AfterFunc(300*time.Millisecond, func() { target.Store(nil) })
	defer first.Stop()
	second := time.AfterFunc(700*time.Millisecond, func() { target.Store(&b.url) })
	defer second.Stop()
	url := switchProxy(t, &target)
	out, errOut, err := runCLI(t, "discover", "watch-endpoints", "-e", url, "--interval", "100ms", "--count", "3", "--duration", "20s", "--jsonl", "--timeout", "2s")
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	got := jsonLines[model.DiscoveryChange](t, out)
	if len(got) != 3 || got[0].Change != "initial" || got[1].Change != "removed" || got[2].Change != "added" || got[2].Endpoint == nil {
		t.Errorf("changes = %+v", got)
	}
	wantContains(t, errOut, "getting endpoints")
	wantContains(t, mustRun(t, "discover", "watch-endpoints", "-e", a.url, "--count", "1"), "initial", "opc.tcp", "None")
	wantContains(t, mustRun(t, "discover", "watch-endpoints", "-e", a.url, "--duration", "300ms"), "initial")
}

type fakeBrowser struct{ servers []*ua.ServerOnNetwork }

func (b *fakeBrowser) Servers(...string) []*ua.ServerOnNetwork { return b.servers }
func (b *fakeBrowser) Close() error                            { return nil }

func TestDiscoverMDNS(t *testing.T) {
	orig := newNetworkBrowser
	defer func() { newNetworkBrowser = orig }()
	var cfg opcua.NetworkBrowserConfig
	newNetworkBrowser = func(c opcua.NetworkBrowserConfig) (networkBrowser, error) {
		cfg = c
		return &fakeBrowser{[]*ua.ServerOnNetwork{{RecordID: 1, ServerName: "plc", DiscoveryURL: "opc.tcp://plc:4840", ServerCapabilities: []string{"DA"}}}}, nil
	}
	wantContains(t, mustRun(t, "discover", "mdns", "--duration", "1ms"), "SERVER NAME", "plc", "DA")
	got := runJSON[[]model.ServerOnNetwork](t, "discover", "mdns", "--duration", "1ms", "--interface", "eth0", "--ipv4-only", "--verbose")
	if len(got) != 1 || got[0].DiscoveryURL != "opc.tcp://plc:4840" || len(cfg.Interfaces) != 1 || !cfg.IPv4Only || cfg.Logger == nil {
		t.Errorf("servers = %+v, config = %+v", got, cfg)
	}
	refused(t, exitUsage, []string{"discover", "mdns", "--duration", "0s"}, "--duration")
	newNetworkBrowser = func(opcua.NetworkBrowserConfig) (networkBrowser, error) { return nil, errors.New("no multicast") }
	refused(t, exitTransport, []string{"discover", "mdns"}, "no multicast")
	newNetworkBrowser = orig
	refused(t, exitTransport, []string{"discover", "mdns", "--interface", "no-such-interface", "--duration", "1ms"}, "mDNS")
}

func TestE2E_MonitorWatch(t *testing.T) {
	s := startServer(t)
	n := s.srv.Node(ua.MustParseNodeID(s.node("Int32")))
	timer := time.AfterFunc(400*time.Millisecond, func() {
		_ = n.SetAttribute(ua.AttributeIDValue, server.DataValueFromValue(int32(43)))
		s.ns.ChangeNotification(n.ID())
	})
	defer timer.Stop()
	got := jsonLines[model.WatchedValue](t, mustRun(t, "monitor", "watch", "-e", s.url, "-n", s.node("Int32"), "--interval", "50ms", "--count", "2", "--duration", "20s", "--jsonl"))
	if len(got) != 2 || got[0].Value != float64(42) || got[1].Value != float64(43) || got[0].Read || got[0].Status != "Good" {
		t.Errorf("values = %+v", got)
	}
	wantContains(t, mustRun(t, "monitor", "watch", "-e", s.url, "-n", s.node("Int32"), "--duration", "300ms", "--interval", "50ms"), "43", "[Good]")
	if v := watchedValue(opcua.ValueChange{NodeID: n.ID(), Read: true, Value: &ua.DataValue{Status: ua.StatusBadNotReadable}}); !v.Read || v.Status != "BadNotReadable" {
		t.Errorf("read = %+v", v)
	}
	refused(t, exitUsage, []string{"monitor", "watch", "-e", s.url})
	refused(t, exitUsage, []string{"monitor", "watch", "-e", s.url, "-n", "x"})
	refused(t, exitUsage, []string{"monitor", "watch", "-e", s.url, "-n", "i=2258", "--count", "-1"})
	refused(t, exitTransport, []string{"monitor", "watch", "-e", "opc.tcp://" + freeAddr(t), "-n", "i=2258", "--timeout", "2s"})
	refused(t, exitTransport, []string{"monitor", "watch", "-e", timedCutProxy(t, s.url, time.Second), "-n", s.node("Int32"), "--duration", "20s"}, "connection lost")
}

func TestE2E_MonitorServer(t *testing.T) {
	s := startServer(t)
	timer := time.AfterFunc(500*time.Millisecond, func() {
		s.srv.SetServerState(server.ServerStateChange{State: ua.ServerStateSuspended, EstimatedReturnTime: time.Now().Add(time.Hour)})
	})
	defer timer.Stop()
	got := jsonLines[model.ServerState](t, mustRun(t, "monitor", "server", "-e", s.url, "--interval", "50ms", "--count", "2", "--duration", "20s", "--jsonl"))
	if len(got) != 2 || got[0].State != "Running" || got[1].State != "Suspended" || got[1].EstimatedReturnTime == "" {
		t.Errorf("states = %+v", got)
	}
	s.srv.SetServerState(server.ServerStateChange{State: ua.ServerStateRunning})
	later := time.AfterFunc(500*time.Millisecond, func() {
		s.srv.SetServerState(server.ServerStateChange{State: ua.ServerStateShutdown, SecondsTillShutdown: 60, Reason: ua.NewLocalizedText("Maintenance")})
	})
	defer later.Stop()
	out, _, err := runCLI(t, "monitor", "server", "-e", s.url, "--interval", "50ms", "--duration", "20s")
	if ExitCode(err) != exitTransport {
		t.Errorf("shutdown: %v", err)
	}
	wantContains(t, out, "Running", "Shutdown", "Maintenance")
	s.srv.SetServerState(server.ServerStateChange{State: ua.ServerStateRunning})
	mustRun(t, "monitor", "server", "-e", s.url, "--duration", "300ms")
	mustRun(t, "monitor", "server", "-e", s.url, "--count", "1")
	refused(t, exitUsage, []string{"monitor", "server", "-e", s.url, "--interval", "-1s"})
	refused(t, exitTransport, []string{"monitor", "server", "-e", "opc.tcp://" + freeAddr(t), "--timeout", "2s"})
}

func TestE2E_RequestState(t *testing.T) {
	var asked server.ServerStateChange
	s, admin := adminServer(t, server.WithServerStateChange(func(_ context.Context, c server.ServerStateChange) ua.StatusCode {
		asked = c
		if c.State == ua.ServerStateTest {
			return ua.StatusBadInvalidState
		}
		return ua.StatusOK
	}))
	args := func(a ...string) []string {
		return append(append([]string{"diagnostics", "request-state"}, a...), admin...)
	}
	refused(t, exitSafety, args("suspended"), "--yes")
	refused(t, exitUsage, args("nothing", "--yes"), "valid: running")
	refused(t, exitUsage, args("suspended", "--return-time", "x", "--yes"), "--return-time")
	refused(t, exitProtocol, args("test", "--yes"), "does not accept this state")
	wantContains(t, mustRun(t, args("suspended", "--reason", "Maintenance", "--in", "5", "--return-time", "2030-01-01T00:00:00Z", "--restart", "--yes")...), "request-state", "suspended", "Good")
	if asked.State != ua.ServerStateSuspended || asked.Reason.Text != "Maintenance" || asked.SecondsTillShutdown != 5 || !asked.Restart || asked.EstimatedReturnTime.Year() != 2030 {
		t.Errorf("asked = %+v", asked)
	}
	_ = s
	plain := startServer(t)
	refused(t, exitPermission, []string{"diagnostics", "request-state", "suspended", "--yes", "-e", plain.url}, "only an administrator")
}

func TestE2E_MonitorAggregate(t *testing.T) {
	s, ep := startDemo(t, "--sim-interval", "20ms")
	args := []string{"monitor", "value", "-e", ep, "-n", s.node(serve.DemoSine)}
	got := jsonLines[model.MonitoredValue](t, mustRun(t, append(args, "--aggregate", "count", "--processing-interval", "200ms", "--sampling", "20ms", "--count", "2", "--duration", "20s", "--jsonl")...))
	if len(got) != 2 {
		t.Errorf("values = %+v", got)
	}
	refused(t, exitUsage, append(args, "--aggregate", "count"), "--processing-interval")
	refused(t, exitUsage, append(args, "--aggregate", "median", "--processing-interval", "1s"))
	refused(t, exitUsage, append(args, "--aggregate", "count", "--processing-interval", "1s", "--trigger", "status"), "does not go with")
}
