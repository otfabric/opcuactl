// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
)

// TestE2E_WriteStructure writes a structure from plain JSON, of a type
// opcuactl has no Go type for and of one it has.
func TestE2E_WriteStructure(t *testing.T) {
	s, node := startPumpServer(t)
	write := func(value string, args ...string) []string {
		return append([]string{"write", "value", "-n", node, "-e", s.url, "--type", "struct", "--value", value, "--yes"}, args...)
	}
	get := func() string {
		t.Helper()
		return mustRun(t, "get", "value", "-n", node, "-e", s.url, "--decode-types", "--format", "json")
	}
	const full = `{"Name":"P-7","Speed":{"Low":1,"High":2},"Tags":["a","b"],"Limit":3}`
	dry := mustRun(t, write(full, "--dry-run", "--format", "json")...)
	wantContains(t, dry, `"newValue":`+full, "DryRun")
	wantContains(t, get(), "P-101")
	wantContains(t, mustRun(t, write(full)...), "Good")
	wantContains(t, get(), full)
	wantContains(t, mustRun(t, write(`{"Name":"P-8","Speed":{}}`)...), "Good")
	if out := get(); !strings.Contains(out, `"Name":"P-8","Speed":{"Low":0,"High":0}`) || strings.Contains(out, "Limit") {
		t.Errorf("defaults: %s", out)
	}

	for _, c := range []struct {
		code  int
		value string
		args  []string
		want  string
	}{
		{exitUsage, "5", nil, "JSON object"},
		{exitUsage, `[{},null]`, nil, "JSON object"},
		{exitUsage, full, []string{"--data-type", "NoSuchType"}, "--data-type"},
		{exitUsage, `{"Nam":"x"}`, nil, "no field Nam"},
		{exitUsage, `{"Speed":{"Lo":1}}`, nil, "no field Speed.Lo"},
		{exitUsage, `{"Name":5}`, nil, "String"},
		{exitUsage, `{"Name":5}`, []string{"--dry-run"}, "String"},
		{exitUsage, `{"Low":1,"Hi":2}`, []string{"--data-type", "Range"}, "no field Hi"},
		{exitProtocol, `{"Low":1}`, []string{"--data-type", "ns=7;i=1"}, "BadNodeIDUnknown"},
		{exitProtocol, `{"Low":1}`, []string{"-n", "i=999999"}, "reading the DataType"},
		{exitTransport, full, []string{"--dry-run", "-e", deadEndpoint}, "refused"},
	} {
		refused(t, c.code, write(c.value, c.args...), c.want)
	}
	refused(t, exitUsage, []string{"write", "value", "--yes", "-n", node, "-e", s.url, "--value", "x", "--data-type", "Range"}, "--type struct")
}

// TestE2E_CallStructure calls a Method with structures from plain JSON.
func TestE2E_CallStructure(t *testing.T) {
	s, node := startPumpServer(t)
	n, err := ua.ParseNodeID(node)
	if err != nil {
		t.Fatal(err)
	}
	pump := ua.NewNumericNodeID(n.Namespace(), 3002)
	method := server.NewFolderNode(ua.NewStringNodeID(s.ns.ID(), "Configure"), "Configure")
	method.SetNodeClass(ua.NodeClassMethod)
	s.ns.AddNode(method)
	s.ns.Objects().AddRef(method, id.HasComponent, true)
	in := []*ua.Argument{
		{Name: "pump", DataType: pump, ValueRank: -1},
		{Name: "more", DataType: pump, ValueRank: 1},
		{Name: "range", DataType: ua.NewNumericNodeID(0, id.Structure), ValueRank: -1},
		{Name: "count", DataType: ua.NewNumericNodeID(0, id.Int32), ValueRank: -1},
	}
	if err := method.SetMethodArguments(in, nil); err != nil {
		t.Fatal(err)
	}
	s.srv.RegisterMethod(s.ns.Objects().ID(), method.ID(), func(_ context.Context, _, _ *ua.NodeID, args []*ua.Variant) ([]*ua.Variant, ua.StatusCode) {
		_, ok1 := args[0].Value().(*ua.ExtensionObject)
		more, ok2 := args[1].Value().([]*ua.ExtensionObject)
		rng, ok3 := args[2].Value().(*ua.ExtensionObject)
		count, ok4 := args[3].Value().(int32)
		if !ok1 || !ok2 || !ok3 || !ok4 || len(more) != int(count) {
			return nil, ua.StatusBadInvalidArgument
		}
		if r, ok := rng.Value.(*ua.Range); !ok || r.High != 9 {
			return nil, ua.StatusBadOutOfRange
		}
		return nil, ua.StatusOK
	})
	call := func(args string) []string {
		return []string{"call", "method", "--yes", "-e", s.url, "--object", s.ns.Objects().ID().String(), "--method", method.ID().String(), "--arg-json", args}
	}
	const rng = `{"UaTypeId":"i=884","Low":1,"High":9}`
	wantContains(t, mustRun(t, call(`[{"Name":"P-1","Speed":{"Low":1,"High":2}},[{"Name":"P-2"},{"Name":"P-3"}],`+rng+`,2]`)...), "Good")
	wantContains(t, mustRun(t, call(`[{"Name":"P-1"},[],`+rng+`,0]`)...), "Good")
	refused(t, exitUsage, call(`[{"Nam":"P-1"},[],`+rng+`,0]`), "argument 0 (pump)", "no field Nam")
	refused(t, exitUsage, call(`[{},[],{"Low":1},0]`), "argument 2 (range)")

	// What is not the JSON of a structure stays as it is, and so does what the
	// InputArguments do not tell about.
	ctx := context.Background()
	c, err := opcua.NewClient(s.url, opcua.InsecureNoSecurity())
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Connect(ctx); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = c.Close(ctx) }()
	args := []any{"a", "b", "c", "d", "e"}
	inputs := []*ua.Argument{nil, {}, {DataType: pump}, {DataType: ua.NewNumericNodeID(0, id.LocalizedText)}, {DataType: ua.NewNumericNodeID(0, id.NamingRuleType)}}
	if err := structureArguments(ctx, c, []byte(`[{},{},1,{},[]]`), inputs, args); err != nil || strings.Join([]string{args[0].(string), args[1].(string), args[2].(string), args[3].(string), args[4].(string)}, "") != "abcde" {
		t.Errorf("%v, %v", args, err)
	}
	if isStructure(ctx, c, ua.NewNumericNodeID(9, 1)) || isStructure(ctx, c, ua.NewNumericNodeID(0, id.Int32)) || isStructure(ctx, c, ua.NewNumericNodeID(0, id.NamingRuleType)) {
		t.Error("a structure")
	}
	if !isStructure(ctx, c, pump) {
		t.Error("Pump is a structure")
	}
}

func TestExtraMembers(t *testing.T) {
	parse := func(s string) (v any) {
		if err := json.Unmarshal([]byte(s), &v); err != nil {
			t.Fatal(err)
		}
		return v
	}
	for _, c := range []struct{ got, have, want string }{
		{`{"A":1,"UaTypeId":"i=1"}`, `{"A":0}`, ""},
		{`{"A":1,"B":null,"C":""}`, `{"A":0}`, ""},
		{`{"A":{"X":1}}`, `{"A":{"Y":1}}`, "A.X"},
		{`{"A":{"X":1}}`, `{"A":"text"}`, ""},
		{`{"A":{"UaType":1,"Value":2}}`, `{"A":{"UaType":1}}`, ""},
		{`{"A":[{"X":1},{"X":1,"Z":1}]}`, `{"A":[{"X":0},{"X":0}]}`, "A[1].Z"},
		{`{"A":[1]}`, `{"A":null}`, ""},
	} {
		if got := extraMember(parse(c.got), parse(c.have), ""); got != c.want {
			t.Errorf("%s of %s: %q, want %q", c.got, c.have, got, c.want)
		}
	}
	d := &ua.DynamicStructure{Type: &ua.DynamicType{Definition: &ua.StructureDefinition{Fields: []*ua.StructureField{{Name: "A"}}}}, Fields: []any{nil}}
	if got := extraField(parse(`[{"A":1},{"A":1,"B":2}]`), []*ua.DynamicStructure{d, d}, "L"); got != "L[1].B" {
		t.Errorf("array of structures: %q", got)
	}
	if got := extraField(parse(`[{"A":1}]`), []*ua.DynamicStructure{d}, "L"); got != "" {
		t.Errorf("array of structures: %q", got)
	}
}
