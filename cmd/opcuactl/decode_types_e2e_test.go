// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
)

// pumpNodeSet has a Structure, with a field of another one, that opcuactl has
// no Go type for.
const pumpNodeSet = `<?xml version="1.0" encoding="utf-8"?>
<UANodeSet xmlns="http://opcfoundation.org/UA/2011/03/UANodeSet.xsd">
  <NamespaceUris><Uri>urn:otfabric:opcuactl:pumps</Uri></NamespaceUris>
  <Aliases>
    <Alias Alias="Int32">i=6</Alias>
    <Alias Alias="String">i=12</Alias>
    <Alias Alias="HasSubtype">i=45</Alias>
    <Alias Alias="HasEncoding">i=38</Alias>
    <Alias Alias="HasTypeDefinition">i=40</Alias>
    <Alias Alias="Organizes">i=35</Alias>
  </Aliases>
  <UADataType NodeId="ns=1;i=3001" BrowseName="1:Range">
    <DisplayName>Range</DisplayName>
    <References><Reference ReferenceType="HasSubtype" IsForward="false">i=22</Reference></References>
    <Definition Name="1:Range"><Field Name="Low" DataType="Int32"/><Field Name="High" DataType="Int32"/></Definition>
  </UADataType>
  <UADataType NodeId="ns=1;i=3002" BrowseName="1:Pump">
    <DisplayName>Pump</DisplayName>
    <References><Reference ReferenceType="HasSubtype" IsForward="false">i=22</Reference></References>
    <Definition Name="1:Pump">
      <Field Name="Name" DataType="String"/>
      <Field Name="Speed" DataType="ns=1;i=3001"/>
      <Field Name="Tags" DataType="String" ValueRank="1"/>
      <Field Name="Limit" DataType="Int32" IsOptional="true"/>
    </Definition>
  </UADataType>
  <UAObject NodeId="ns=1;i=5001" BrowseName="Default Binary">
    <DisplayName>Default Binary</DisplayName>
    <References>
      <Reference ReferenceType="HasEncoding" IsForward="false">ns=1;i=3001</Reference>
      <Reference ReferenceType="HasTypeDefinition">i=76</Reference>
    </References>
  </UAObject>
  <UAObject NodeId="ns=1;i=5002" BrowseName="Default Binary">
    <DisplayName>Default Binary</DisplayName>
    <References>
      <Reference ReferenceType="HasEncoding" IsForward="false">ns=1;i=3002</Reference>
      <Reference ReferenceType="HasTypeDefinition">i=76</Reference>
    </References>
  </UAObject>
  <UAVariable NodeId="ns=1;s=Pump1" BrowseName="1:Pump1" DataType="ns=1;i=3002" AccessLevel="3" UserAccessLevel="3">
    <DisplayName>Pump1</DisplayName>
    <References>
      <Reference ReferenceType="HasTypeDefinition">i=63</Reference>
      <Reference ReferenceType="Organizes" IsForward="false">i=85</Reference>
    </References>
  </UAVariable>
</UANodeSet>`

// startPumpServer starts a server with a Pump value and returns it with the
// node of the value.
func startPumpServer(t *testing.T) (*testServer, string) {
	t.Helper()
	s := startServerWith(t, func(srv *server.Server) {
		if err := srv.ImportNodeSetXML([]byte(pumpNodeSet)); err != nil {
			t.Fatal(err)
		}
	})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	c, err := opcua.NewClient(s.url, opcua.InsecureNoSecurity())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	ns, err := c.FindNamespace(ctx, "urn:otfabric:opcuactl:pumps")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.LoadDataTypes(ctx, ua.NewNumericNodeID(ns, 3002)); err != nil {
		t.Fatal(err)
	}
	v, err := c.DynamicTypes().New(ua.NewNumericNodeID(ns, 3002))
	if err != nil {
		t.Fatal(err)
	}
	speed, err := c.DynamicTypes().New(ua.NewNumericNodeID(ns, 3001))
	if err != nil {
		t.Fatal(err)
	}
	for _, set := range []error{
		speed.Set("Low", int32(10)), speed.Set("High", int32(1450)),
		v.Set("Name", "P-101"), v.Set("Speed", speed), v.Set("Tags", []string{"water", "north"}),
	} {
		if set != nil {
			t.Fatal(set)
		}
	}
	body, err := v.Encode()
	if err != nil {
		t.Fatal(err)
	}
	node := ua.NewStringNodeID(ns, "Pump1")
	if err := s.srv.Node(node).SetAttribute(ua.AttributeIDValue, server.DataValueFromValue(ua.MustVariant(&ua.ExtensionObject{
		TypeID:       &ua.ExpandedNodeID{NodeID: ua.NewNumericNodeID(ns, 5002)},
		EncodingMask: ua.ExtensionObjectBinary,
		Value:        body,
	}))); err != nil {
		t.Fatal(err)
	}
	return s, node.String()
}

func TestE2E_DecodeTypes(t *testing.T) {
	s, node := startPumpServer(t)
	const pump = `{"Name":"P-101","Speed":{"Low":10,"High":1450},"Tags":["water","north"]}`
	for _, c := range [][]string{
		{"get", "value", "-n", node},
		{"get", "value", "-n", node, "--format", "json"},
		{"get", "attr", "-n", node, "--attr", "Value", "--format", "json"},
		{"monitor", "value", "-n", node, "--count", "1", "--jsonl"},
		{"monitor", "value", "-n", node, "--count", "1"},
	} {
		out := mustRun(t, append(c, "-e", s.url, "--decode-types")...)
		wantContains(t, out, pump)
	}
	// Without it the body stays as it is.
	if out := mustRun(t, "get", "value", "-n", node, "-e", s.url, "--format", "json"); strings.Contains(out, "P-101") {
		t.Errorf("decoded without --decode-types: %s", out)
	}
}
