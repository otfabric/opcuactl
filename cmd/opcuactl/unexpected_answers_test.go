// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/pubsub"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uasc"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
)

// answerHeader is the header of a response to r.
func answerHeader(r ua.Request) *ua.ResponseHeader {
	return &ua.ResponseHeader{
		Timestamp: time.Now(), RequestHandle: r.Header().RequestHandle,
		ServiceDiagnostics: &ua.DiagnosticInfo{}, StringTable: []string{}, AdditionalHeader: ua.NewExtensionObject(nil),
	}
}

// answering starts a server that answers the requests of an encoding with
// what answer makes.
func answering(t *testing.T, encoding uint16, answer func(r ua.Request) ua.Response) *testServer {
	t.Helper()
	return startServerWith(t, func(srv *server.Server) { answerWith(srv, encoding, answer) })
}

func answerWith(srv *server.Server, encoding uint16, answer func(r ua.Request) ua.Response) {
	srv.RegisterHandler(encoding, func(_ context.Context, _ *uasc.SecureChannel, r ua.Request, _ uint32) (ua.Response, error) {
		return answer(r), nil
	})
}

// TestUnexpectedAnswers covers responses without the result of the one
// operation asked for, and values in more than one response.
func TestUnexpectedAnswers(t *testing.T) {
	s := answering(t, id.AddNodesRequestEncodingDefaultBinary, func(r ua.Request) ua.Response {
		return &ua.AddNodesResponse{ResponseHeader: answerHeader(r)}
	})
	refused(t, exitProtocol, []string{"nodes", "add", "--parent", "i=85", "--name", "1:X", "--yes", "-e", s.url}, "BadUnknownResponse")

	s = answering(t, id.BrowseRequestEncodingDefaultBinary, func(r ua.Request) ua.Response {
		return &ua.BrowseResponse{ResponseHeader: answerHeader(r)}
	})
	refused(t, exitProtocol, []string{"browse", "children", "-n", "i=85", "--view", "i=87", "-e", s.url}, "BadUnknownResponse")

	s = startServerWith(t, func(srv *server.Server) {
		answerWith(srv, id.BrowseRequestEncodingDefaultBinary, func(r ua.Request) ua.Response {
			return &ua.BrowseResponse{ResponseHeader: answerHeader(r), Results: []*ua.BrowseResult{{ContinuationPoint: []byte{1}}}}
		})
		answerWith(srv, id.BrowseNextRequestEncodingDefaultBinary, func(r ua.Request) ua.Response {
			h := answerHeader(r)
			h.ServiceResult = ua.StatusBadNoContinuationPoints
			return &ua.BrowseNextResponse{ResponseHeader: h}
		})
	})
	refused(t, exitProtocol, []string{"browse", "children", "-n", "i=85", "--view", "i=87", "-e", s.url}, "BadNoContinuationPoints")

	pages := &atomic.Int32{}
	s = answering(t, id.HistoryReadRequestEncodingDefaultBinary, func(r ua.Request) ua.Response {
		res := &ua.HistoryReadResult{HistoryData: ua.NewExtensionObject(&ua.HistoryData{DataValues: []*ua.DataValue{{
			EncodingMask: ua.DataValueValue | ua.DataValueSourceTimestamp, Value: ua.MustVariant(pages.Add(1)), SourceTimestamp: time.Now(),
		}}})}
		if pages.Load() == 1 {
			res.ContinuationPoint = []byte{1}
		}
		return &ua.HistoryReadResponse{ResponseHeader: answerHeader(r), Results: []*ua.HistoryReadResult{res}}
	})
	out := mustRun(t, "history", "value", "-n", s.node("Int32"), "--start", "2026-01-01T00:00:00Z", "--end", "2026-02-01T00:00:00Z", "--mode", "processed", "--aggregate", "Average", "--interval", "1s", "-e", s.url)
	if pages.Load() != 2 {
		t.Errorf("%d pages:\n%s", pages.Load(), out)
	}
}

// TestUsableReferences covers the references without a target or a name.
func TestUsableReferences(t *testing.T) {
	good := &ua.ReferenceDescription{NodeID: ua.NewTwoByteExpandedNodeID(85), BrowseName: &ua.QualifiedName{Name: "Objects"}}
	refs := []*ua.ReferenceDescription{nil, {}, {NodeID: &ua.ExpandedNodeID{}}, {NodeID: ua.NewTwoByteExpandedNodeID(1)}, good, good}
	seq := func(yield func(*ua.ReferenceDescription, error) bool) {
		for _, r := range refs {
			if !yield(r, nil) {
				return
			}
		}
		yield(nil, ua.StatusBadConnectionClosed)
	}
	n := 0
	for ref, err := range usable(seq) {
		if err == nil && ref != good {
			t.Errorf("reference %+v", ref)
		}
		n++
	}
	if n != 3 {
		t.Errorf("%d references and errors, want 3", n)
	}
	for ref, err := range usable(seq) {
		if err != nil || ref != good {
			t.Errorf("first reference %+v, %v", ref, err)
		}
		break
	}
}

// TestE2E_ViewFolders lists views in folders that refer to each other.
func TestE2E_ViewFolders(t *testing.T) {
	s := startServer(t, server.EnableNodeManagement())
	ns := s.ns.ID()
	nid := func(n string) string { return fmt.Sprintf("ns=%d;s=%s", ns, n) }
	for _, f := range []string{"A", "B"} {
		mustRun(t, "nodes", "add", "--parent", "i=87", "--name", fmt.Sprintf("%d:%s", ns, f), "--node-id", nid(f), "--type-def", "FolderType", "--yes", "-e", s.url)
	}
	mustRun(t, "nodes", "add", "--parent", nid("A"), "--name", fmt.Sprintf("%d:V", ns), "--node-id", nid("V"), "--class", "view", "--yes", "-e", s.url)
	for _, r := range [][]string{{nid("B"), nid("V")}, {nid("B"), nid("A")}, {nid("A"), nid("B")}} {
		mustRun(t, "nodes", "add-ref", r[0], r[1], "--ref", "Organizes", "--yes", "-e", s.url)
	}
	// In a view a node that two references lead to is listed once. Both
	// may start at a View: Organizes (OPC 10000-3 7.11) and HasEventSource
	// (7.17); HasComponent may not (7.7), and the server refuses it.
	for _, ref := range []string{"Organizes", "HasEventSource"} {
		mustRun(t, "nodes", "add-ref", nid("V"), nid("A"), "--ref", ref, "--yes", "-e", s.url)
	}
	if got := runJSON[[]model.View](t, "browse", "views", "-e", s.url); len(got) != 1 || got[0].NodeID != nid("V") {
		t.Errorf("views = %+v", got)
	}
	if got := runJSON[[]model.ChildNode](t, "browse", "children", "-n", nid("V"), "--view", nid("V"), "-e", s.url); len(got) != 1 {
		t.Errorf("children = %+v", got)
	}
	// The server is lost in a folder below.
	lost := false
	for frames := 5; frames < 40; frames++ {
		_, _, err := runCLI(t, "browse", "views", "-e", cutProxy(t, s.url, frames), "--timeout", "1s")
		lost = lost || ExitCode(err) == exitTransport
	}
	if !lost {
		t.Error("the loss of the server was not told")
	}
}

// historyConfigNodeSet gives a variable a HistoricalDataConfiguration with an
// AggregateConfiguration.
const historyConfigNodeSet = `<?xml version="1.0" encoding="utf-8"?>
<UANodeSet xmlns="http://opcfoundation.org/UA/2011/03/UANodeSet.xsd">
  <NamespaceUris><Uri>urn:otfabric:opcuactl:history</Uri></NamespaceUris>
  <Aliases>
    <Alias Alias="Boolean">i=1</Alias>
    <Alias Alias="Double">i=11</Alias>
    <Alias Alias="HasTypeDefinition">i=40</Alias>
    <Alias Alias="HasProperty">i=46</Alias>
    <Alias Alias="HasComponent">i=47</Alias>
    <Alias Alias="Organizes">i=35</Alias>
    <Alias Alias="HasHistoricalConfiguration">i=56</Alias>
  </Aliases>
  <UAVariable NodeId="ns=1;s=Speed" BrowseName="1:Speed" DataType="Double">
    <DisplayName>Speed</DisplayName>
    <References>
      <Reference ReferenceType="HasTypeDefinition">i=63</Reference>
      <Reference ReferenceType="Organizes" IsForward="false">i=85</Reference>
      <Reference ReferenceType="HasHistoricalConfiguration">ns=1;s=Config</Reference>
    </References>
  </UAVariable>
  <UAObject NodeId="ns=1;s=Config" BrowseName="HA Configuration">
    <DisplayName>HA Configuration</DisplayName>
    <References>
      <Reference ReferenceType="HasTypeDefinition">i=2318</Reference>
      <Reference ReferenceType="HasHistoricalConfiguration" IsForward="false">ns=1;s=Speed</Reference>
      <Reference ReferenceType="HasComponent">ns=1;s=Aggregate</Reference>
      <Reference ReferenceType="HasProperty">ns=1;s=Stepped</Reference>
    </References>
  </UAObject>
  <UAVariable NodeId="ns=1;s=Stepped" BrowseName="Stepped" DataType="Boolean">
    <DisplayName>Stepped</DisplayName>
    <References>
      <Reference ReferenceType="HasTypeDefinition">i=68</Reference>
      <Reference ReferenceType="HasProperty" IsForward="false">ns=1;s=Config</Reference>
    </References>
    <Value><uax:Boolean xmlns:uax="http://opcfoundation.org/UA/2008/02/Types.xsd">true</uax:Boolean></Value>
  </UAVariable>
  <UAObject NodeId="ns=1;s=Aggregate" BrowseName="AggregateConfiguration">
    <DisplayName>AggregateConfiguration</DisplayName>
    <References>
      <Reference ReferenceType="HasTypeDefinition">i=11187</Reference>
      <Reference ReferenceType="HasComponent" IsForward="false">ns=1;s=Config</Reference>
      <Reference ReferenceType="HasProperty">ns=1;s=Extrapolation</Reference>
    </References>
  </UAObject>
  <UAVariable NodeId="ns=1;s=Extrapolation" BrowseName="UseSlopedExtrapolation" DataType="Boolean">
    <DisplayName>UseSlopedExtrapolation</DisplayName>
    <References>
      <Reference ReferenceType="HasTypeDefinition">i=68</Reference>
      <Reference ReferenceType="HasProperty" IsForward="false">ns=1;s=Aggregate</Reference>
    </References>
    <Value><uax:Boolean xmlns:uax="http://opcfoundation.org/UA/2008/02/Types.xsd">true</uax:Boolean></Value>
  </UAVariable>
</UANodeSet>`

// TestE2E_HistoricalConfiguration reads the HistoricalDataConfiguration of a
// node, also from a server that is lost meanwhile.
func TestE2E_HistoricalConfiguration(t *testing.T) {
	var node string
	s := startServerWith(t, func(srv *server.Server) {
		if err := srv.ImportNodeSetXML([]byte(historyConfigNodeSet)); err != nil {
			t.Fatal(err)
		}
		for i, uri := range srv.Namespaces() {
			if uri.Name() == "urn:otfabric:opcuactl:history" {
				node = fmt.Sprintf("ns=%d;s=Speed", i)
			}
		}
	})
	found := map[string]any{}
	for _, c := range runJSON[[]model.HistoryCapability](t, "history", "capabilities", "-n", node, "-e", s.url) {
		if c.Source == "node" {
			found[c.Name] = c.Value
		}
	}
	if found["Stepped"] != true || found["AggregateConfiguration.UseSlopedExtrapolation"] != true {
		t.Errorf("configuration = %v", found)
	}
	for frames := 5; frames < 200; frames++ {
		_, stderr, err := runCLI(t, "history", "capabilities", "-n", node, "-e", cutProxy(t, s.url, frames), "--timeout", "1s")
		if err == nil {
			return
		}
		if ExitCode(err) != exitTransport || stderr == "" {
			t.Fatalf("after %d messages: %v\n%s", frames, err, stderr)
		}
	}
	t.Error("never enough messages")
}

// TestMoreUnexpectedValues covers values that the servers of the tests do not
// send, and the ends of a watch.
func TestMoreUnexpectedValues(t *testing.T) {
	if got := limit([]string{"a", "b"}, false); got != "a, b" {
		t.Errorf("limit = %q", got)
	}
	if r := logRecord(&ua.LogRecord{AdditionalData: []*ua.NameValuePair{nil, {Name: "Batch", Value: ua.MustVariant("7")}}}); len(r.Data) != 1 || r.Data["Batch"] != "7" {
		t.Errorf("record = %+v", r)
	}
	resp := &ua.HistoryReadResponse{Results: []*ua.HistoryReadResult{{HistoryData: ua.NewExtensionObject(&ua.HistoryData{DataValues: []*ua.DataValue{nil, {}}})}}}
	if items, _, err := historyPage(resp); err != nil || len(items) != 1 {
		t.Errorf("items = %v, %v", items, err)
	}
	k := keyCredentialModel(ua.NewTwoByteNodeID(1), "broker", map[string]*ua.Variant{"ServiceStatus": ua.MustVariant(ua.StatusBadIdentityTokenRejected)})
	if k.ServiceStatus != "BadIdentityTokenRejected" {
		t.Errorf("credential = %+v", k)
	}
	fields := []parse.PubSubFieldValue{{Value: []byte{1, 2, 3}}, {Value: "ab"}, {Value: int32(1)}}
	md := make([]pubsub.Field, len(fields))
	rawStringLengths(fields, md)
	if md[0].MaxStringLength != 3 || md[1].MaxStringLength != 2 || md[2].MaxStringLength != 0 {
		t.Errorf("fields = %+v", md)
	}

	t.Run("output", func(t *testing.T) {
		withOutput(t, "table", false)
		out := &lines{flags: &watchFlags{count: 1}}
		failed := errors.New("failed")
		if done, err := printWatched(out, opcua.ValueChange{}, failed); !done || !errors.Is(err, failed) {
			t.Errorf("an error before a value: %v, %v", done, err)
		}
		if done, err := printWatched(out, opcua.ValueChange{NodeID: ua.NewTwoByteNodeID(1)}, nil); !done || err != nil {
			t.Errorf("the only value: %v, %v", done, err)
		}
		if done, _ := printWatched(out, opcua.ValueChange{}, failed); done {
			t.Error("the watch ended with an error after a value")
		}
		events := make(chan opcua.ServerStateEvent, 1)
		if err := serverLost(out, events); ExitCode(err) != exitTransport {
			t.Errorf("lost: %v", err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		send := sendTo(ctx, events)
		send(opcua.ServerStateEvent{Status: &ua.ServerStatusDataType{}})
		cancel()
		send(opcua.ServerStateEvent{}) // events is full: the context ends it
		if err := serverLost(out, events); err != nil {
			t.Errorf("--count reached: %v", err)
		}
	})
	t.Run("broken output", func(t *testing.T) {
		withOutput(t, "json", true)
		if err := writeChanges([]model.Change{change("add", "x")}); err == nil {
			t.Error("written to a closed file")
		}
	})
}

// TestE2E_TrustListRefused changes trust lists as someone who may not, and
// while another session reads the list.
func TestE2E_TrustListRefused(t *testing.T) {
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	ca := newTestCA(t)
	s := startGDSServer(t, srvID, cli)
	secure := []string{"-e", s.url, "--security-policy", "Basic256Sha256", "--security-mode", "SignAndEncrypt",
		"--cert", cli.certFile, "--key", cli.keyFile, "--trusted-cert", srvID.certFile}
	nobody := append([]string{"gds"}, secure...)
	admin := append(append([]string{"gds"}, secure...), "--auth", "username", "--username", gdsAdmin, "--password", gdsAdminPwd)
	with := func(base []string, args ...string) []string { return append(append([]string{}, base...), args...) }

	refused(t, exitPermission, with(nobody, "trustlist", "add", "--yes", ca.certFile), "reading the trust list")
	refused(t, exitPermission, with(nobody, "trustlist", "add", "--yes", cli.certFile), "adding")
	refused(t, exitPermission, with(nobody, "self-signed", "--type", "rsa", "--replace", "--yes"), "DeleteCertificate")

	c, err := opcua.NewClient(s.url, opcua.SecurityPolicy("Basic256Sha256"), opcua.SecurityMode(ua.MessageSecurityModeSignAndEncrypt),
		opcua.CertificateFile(cli.certFile), opcua.PrivateKeyFile(cli.keyFile), opcua.RemoteCertificateFile(srvID.certFile),
		opcua.AuthUsername(gdsAdmin, gdsAdminPwd), opcua.InsecureSkipVerify())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := c.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	res, err := c.Call(ctx, &ua.CallMethodRequest{
		ObjectID:       ua.NewNumericNodeID(0, id.ServerConfigurationCertificateGroupsDefaultApplicationGroupTrustList),
		MethodID:       ua.NewNumericNodeID(0, id.ServerConfigurationCertificateGroupsDefaultApplicationGroupTrustListOpen),
		InputArguments: []*ua.Variant{ua.MustVariant(byte(ua.OpenFileModeRead))},
	})
	if err != nil || res.StatusCode != ua.StatusOK {
		t.Fatalf("Open: %v %+v", err, res)
	}
	refused(t, exitProtocol, with(admin, "trustlist", "add", "--yes", ca.certFile), "writing the trust list")
}

// TestServeTrustListUnreadable refuses a CRL file that is none.
func TestServeTrustListUnreadable(t *testing.T) {
	file := filepath.Join(t.TempDir(), "ca.crl")
	if err := os.WriteFile(file, []byte("no CRL"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, stderr, err := runCLI(t, "serve", "--listen", "127.0.0.1:0", "--crl", file); err == nil {
		t.Errorf("served with it: %s", stderr)
	}
}
