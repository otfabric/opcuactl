// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/gds"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/pubsub"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/serve"
)

// TestServerLostAnywhere loses the server after each message of a command in
// turn: the command exits 4 and says what it was doing, until it gets far
// enough to succeed.
func TestServerLostAnywhere(t *testing.T) {
	s, root, _, _ := startFileServer(t)
	demo, demoURL := startDemo(t)
	nodes := startServer(t, server.EnableNodeManagement(), server.WithRoleManagement(server.RoleManagement{}), server.WithPubSub(nil))
	creds := startServer(t, server.WithPubSub(nil), withRoles(ua.RoleSecurityAdmin, ua.RoleConfigureAdmin), server.WithKeyCredentials(server.KeyCredential{Name: "broker", KeyCredential: pubsub.KeyCredential{ResourceURI: "urn:broker", ProfileURI: "http://opcfoundation.org/UA-Profile/Security/UserToken/Server/UserNamePassword", EndpointURLs: []string{"mqtts://broker:8883"}, CredentialID: "plc7", Secret: "test"}}))
	local := filepath.Join(t.TempDir(), "local")
	if err := os.WriteFile(local, []byte("recipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	files := func(args ...string) []string { return append(append([]string{"file"}, args...), "--root", root) }
	mustRun(t, append(files("mkdir", "dir", "--yes"), "-e", s.url)...)
	mustRun(t, append(files("put", local, "dir/inner", "--yes"), "-e", s.url)...)
	sine := demo.node(serve.DemoSine)
	_, config := plantConfiguration(t)
	plant, admin := adminServer(t, server.WithPubSub(nil))
	for _, c := range []struct {
		url  string
		args []string
	}{
		{nodes.url, []string{"browse", "views"}},
		{nodes.url, []string{"browse", "children", "-n", "i=85", "--view", "i=85"}},
		{nodes.url, []string{"get", "permissions", "-n", nodes.node("Int32")}},
		{nodes.url, []string{"find", "namespace", "--metadata"}},
		{nodes.url, []string{"roles", "list"}},
		{nodes.url, []string{"roles", "show", "Operator"}},
		{nodes.url, []string{"roles", "add", "Night", "--yes"}},
		{creds.url, []string{"gds", "keycredential", "list"}},
		{nodes.url, []string{"gds", "keycredential", "delete", "broker", "--yes"}},
		{nodes.url, []string{"nodes", "add", "--parent", "i=85", "--name", "1:X", "--yes"}},
		{nodes.url, []string{"nodes", "delete", "ns=1;s=nothing", "--yes"}},
		{nodes.url, []string{"nodes", "add-ref", nodes.node("Int32"), nodes.node("Double"), "--ref", "Organizes", "--yes"}},
		{nodes.url, []string{"nodes", "delete-ref", nodes.node("Int32"), "s=x", "--ref", "Organizes", "--target-server", "urn:x", "--target-namespace", "urn:x", "--yes"}},
		{nodes.url, []string{"monitor", "watch", "-n", nodes.node("Int32"), "--count", "1"}},
		{nodes.url, []string{"monitor", "server", "--count", "1"}},
		{nodes.url, []string{"get", "log", "-n", "i=85"}},
		{creds.url, []string{"pubsub", "sks", "groups"}},
		{plant.url, append([]string{"pubsub", "config", "import", config, "--mode", "update", "--dry-run"}, admin[2:]...)},
		{plant.url, append([]string{"pubsub", "config", "import", config, "--mode", "update", "--yes"}, admin[2:]...)},
		{nodes.url, []string{"fx", "vars", "list", "i=85"}},
		{nodes.url, []string{"write", "value", "-n", nodes.node("Int32"), "--data-type", "Range", "--value", "{}", "--yes", "--type", "struct"}},
		{s.url, files("ls", "--recursive")},
		{s.url, files("info", "dir/inner")},
		{s.url, files("get", "dir/inner")},
		{s.url, files("put", local, "dir/new", "--yes")},
		{s.url, files("mkdir", "dir2", "--yes")},
		{s.url, files("rm", "dir/inner", "README", "--yes")},
		{demoURL, []string{"history", "capabilities", "-n", sine}},
		{demoURL, []string{"history", "annotations", "-n", sine, "--start", "2026-01-01T00:00:00Z", "--end", "2030-01-01T00:00:00Z"}},
		{demoURL, []string{"history", "annotations", "-n", sine, "--at", "2026-01-01T00:00:00Z"}},
		{demoURL, []string{"history", "annotate", "-n", sine, "--at", "now", "--message", "x", "--yes"}},
	} {
		t.Run(strings.Join(c.args[:2], " ")+" "+filepath.Base(c.args[len(c.args)-1]), func(t *testing.T) {
			lost := 0
			for frames := 5; frames < 60; frames++ {
				_, stderr, err := runCLI(t, append(slices.Clone(c.args), "-e", cutProxy(t, c.url, frames), "--timeout", "1s")...)
				if ExitCode(err) != exitTransport {
					break // the command got all its answers
				}
				lost++
				if strings.TrimSpace(stderr+err.Error()) == "" {
					t.Errorf("after %d messages: no message", frames)
				}
			}
			if lost == 0 {
				t.Error("the loss of the server was not told")
			}
		})
	}
}

// TestE2E_FileFailures covers what a server refuses, and standard input.
func TestE2E_FileFailures(t *testing.T) {
	s, root, readOnly, _ := startFileServer(t)
	local := filepath.Join(t.TempDir(), "local")
	if err := os.WriteFile(local, []byte("recipe"), 0o600); err != nil {
		t.Fatal(err)
	}
	refused(t, exitProtocol, []string{"file", "put", local, "..", "--root", root, "--yes", "-e", s.url}, "CreateFile ..")
	refused(t, exitProtocol, []string{"file", "put", local, "fixed", "--root", readOnly, "--yes", "-e", s.url}, "writing fixed")
	mustRun(t, "file", "put", local, "gone", "--root", root, "--yes", "-e", s.url)
	out, _, err := runCLI(t, "file", "rm", "gone", "gone", "--root", root, "--yes", "-e", s.url)
	if ExitCode(err) != exitPartial || !strings.Contains(out, "gone") {
		t.Errorf("deleted twice: %v\n%s", err, out)
	}
	stdin := os.Stdin
	defer func() { os.Stdin = stdin }()
	f, err := os.Open(local)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	os.Stdin = f
	mustRun(t, "file", "put", "-", "new", "--root", root, "--yes", "-e", s.url)
	if out = mustRun(t, "file", "get", "new", "--root", root, "-e", s.url); out != "recipe" {
		t.Errorf("content %q", out)
	}
}

func TestE2E_BrowseViewPaging(t *testing.T) {
	s := startServer(t, server.EnableNodeManagement())
	mustRun(t, "nodes", "add", "--parent", "i=87", "--name", fmt.Sprintf("%d:Ops", s.ns.ID()), "--node-id", fmt.Sprintf("ns=%d;s=Ops", s.ns.ID()), "--class", "view", "--yes", "-e", s.url)
	view := fmt.Sprintf("ns=%d;s=Ops", s.ns.ID())
	c, err := opcua.NewClient(s.url, opcua.SecurityMode(ua.MessageSecurityModeNone), opcua.InsecureNoSecurity())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := c.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	const children = viewPageSize + 5
	for i := range children {
		name := fmt.Sprintf("Child%d", i)
		resp, err := c.AddNodes(ctx, &ua.AddNodesRequest{NodesToAdd: []*ua.AddNodesItem{{
			ParentNodeID:    ua.NewExpandedNodeID(ua.MustParseNodeID(view), "", 0),
			ReferenceTypeID: ua.NewNumericNodeID(0, id.Organizes),
			BrowseName:      &ua.QualifiedName{NamespaceIndex: s.ns.ID(), Name: name},
			NodeClass:       ua.NodeClassObject,
			NodeAttributes:  ua.NewExtensionObject(&ua.ObjectAttributes{SpecifiedAttributes: uint32(ua.NodeAttributesMaskDisplayName), DisplayName: ua.NewLocalizedText(name)}),
			TypeDefinition:  ua.NewExpandedNodeID(ua.NewNumericNodeID(0, id.FolderType), "", 0),
		}}})
		if err != nil || resp.Results[0].StatusCode != ua.StatusOK {
			t.Fatalf("%v %+v", err, resp)
		}
	}
	got := runJSON[[]model.ChildNode](t, "browse", "children", "-n", view, "--view", view, "-e", s.url)
	if len(got) != children {
		t.Errorf("%d children, want %d", len(got), children)
	}
	refused(t, exitProtocol, []string{"browse", "children", "-n", "ns=1;s=nothing", "--view", view, "-e", s.url}, "BadNodeIDUnknown")
}

// TestUnexpectedValues covers values and results that the servers of the
// tests do not send.
func TestUnexpectedValues(t *testing.T) {
	r := &roleNames{names: map[string]string{"ns=9;i=1": "Known"}}
	ctx := context.Background()
	if got := r.name(ctx, nil); got != "" {
		t.Errorf("no role = %q", got)
	}
	if got := r.name(ctx, ua.NewNumericNodeID(9, 1)); got != "Known" {
		t.Errorf("role = %q", got)
	}
	if got := r.permissions(ctx, ua.MustVariant("x")); got != nil {
		t.Errorf("permissions = %v", got)
	}
	if got := r.permissions(ctx, ua.MustVariant([]*ua.ExtensionObject{nil, ua.NewExtensionObject(&ua.Argument{})})); len(got) != 0 {
		t.Errorf("permissions = %v", got)
	}
	if got := restrictions(ua.MustVariant("x")); got != nil {
		t.Errorf("restrictions = %v", got)
	}
	for _, resp := range []*ua.HistoryReadResponse{nil, {}, {Results: []*ua.HistoryReadResult{nil}}} {
		if _, _, err := historyPage(resp); err == nil {
			t.Errorf("%+v: no error", resp)
		}
	}
	if items, next, err := historyPage(&ua.HistoryReadResponse{Results: []*ua.HistoryReadResult{{ContinuationPoint: []byte{1}}}}); err != nil || items != nil || len(next) != 1 {
		t.Errorf("no data: %v %v %v", items, next, err)
	}
	if err := statusChanges("delete", []string{"a", "b"}, []ua.StatusCode{ua.StatusOK}); ExitCode(err) != exitProtocol {
		t.Errorf("results missing: %v", err)
	}
	if printServerState(nil, opcua.ServerStateEvent{}) {
		t.Error("a state without status was printed")
	}
	if got := watchedText(model.WatchedValue{NodeID: "i=1", Read: true}); !strings.HasSuffix(got, "[READ]") {
		t.Errorf("text = %q", got)
	}
	n := &newNode{value: "1", valueType: "int32", class: "variable"}
	if a, err := n.variable(nil, nil); err != nil || a.ValueRank != -1 {
		t.Errorf("attributes = %+v, %v", a, err)
	}
	n = &newNode{value: `{"UaType":6,"Value":[1,2,3,4],"Dimensions":[2,2]}`, valueType: "ua-json", class: "variable"}
	if a, err := n.variable(nil, nil); err != nil || a.ValueRank != 2 {
		t.Errorf("attributes = %+v, %v", a, err)
	}
	n = &newNode{value: `{"UaType":24,"Value":[{"UaType":6,"Value":1}]}`, valueType: "ua-json", class: "variable"}
	if a, err := n.variable(nil, nil); err != nil || a.DataType.IntID() != id.BaseDataType || a.ValueRank != 1 {
		t.Errorf("attributes = %+v, %v", a, err)
	}
	for _, st := range []ua.StatusCode{ua.StatusBadCertificateRevocationUnknown, ua.StatusBadCertificateIssuerRevocationUnknown} {
		if got := gdsHint(st); !strings.Contains(got, "CRL") {
			t.Errorf("%v: %q", st, got)
		}
	}
}

func TestSelfSignedHosts(t *testing.T) {
	req := &gds.SelfSignedCertificate{}
	if selfSignedHosts(req, "opc.tcp://192.0.2.1:4840"); !slices.Equal(req.IPAddresses, []string{"192.0.2.1"}) || len(req.DNSNames) != 0 {
		t.Errorf("hosts = %+v", req)
	}
}
