// SPDX-License-Identifier: MIT

package format

import (
	"bytes"
	"encoding/json"
	"errors"
	"testing"

	"github.com/otfabric/go-opcua/ua"
)

func dynamicType(st ua.StructureType, fields ...*ua.StructureField) *ua.DynamicType {
	return &ua.DynamicType{Name: "T", Definition: &ua.StructureDefinition{StructureType: st, Fields: fields}}
}

func TestValue(t *testing.T) {
	inner := &ua.DynamicStructure{
		Type:   dynamicType(ua.StructureTypeStructure, &ua.StructureField{Name: "Low"}, &ua.StructureField{Name: "High"}),
		Fields: []any{int32(1), int32(2), "beyond the definition"},
	}
	optional := &ua.DynamicStructure{
		Type:   dynamicType(ua.StructureTypeStructureWithOptionalFields, &ua.StructureField{Name: "B"}, &ua.StructureField{Name: "A", IsOptional: true}, &ua.StructureField{Name: "C", IsOptional: true}),
		Fields: []any{"x", nil, []*ua.DynamicStructure{inner}},
	}
	union := &ua.DynamicStructure{
		Type:   dynamicType(ua.StructureTypeUnion, &ua.StructureField{Name: "I"}, &ua.StructureField{Name: "S"}),
		Fields: []any{nil, "picked"},
		Switch: 2,
	}
	raw := &ua.ExtensionObject{EncodingMask: ua.ExtensionObjectBinary, RawBody: []byte{1}}
	for _, c := range []struct {
		name string
		v    any
		want string
	}{
		{"structure", &ua.ExtensionObject{Value: inner}, `{"Low":1,"High":2}`},
		{"optional", optional, `{"B":"x","C":[{"Low":1,"High":2}]}`},
		{"union", union, `{"S":"picked"}`},
		{"array", []*ua.ExtensionObject{{Value: inner}, nil}, `[{"Low":1,"High":2},null]`},
		{"matrix", &ua.DynamicMatrix{Dimensions: []int32{1, 1}, Values: []*ua.DynamicStructure{union}}, `[{"S":"picked"}]`},
		{"no type", &ua.DynamicStructure{}, `{}`},
		{"nil", (*ua.DynamicStructure)(nil), `null`},
		{"number", int32(7), `7`},
	} {
		b, err := json.Marshal(Value(c.v))
		if err != nil || string(b) != c.want {
			t.Errorf("%s: %s, %v, want %s", c.name, b, err, c.want)
		}
	}
	if got := Value(raw); got != any(raw) {
		t.Errorf("a raw body became %T", got)
	}
	if got, ok := Value([]*ua.ExtensionObject{raw}).([]*ua.ExtensionObject); !ok || len(got) != 1 {
		t.Errorf("an array of raw bodies became %T", Value([]*ua.ExtensionObject{raw}))
	}
	if got := FormatValue(Value(inner)); got != `T {"Low":1,"High":2}` {
		t.Errorf("FormatValue = %s", got)
	}
}

// TestValueGuid: a Guid is its text, in an array too, and a null one is null.
func TestValueGuid(t *testing.T) {
	const text = "72962B91-FA75-4AE6-8D28-B404DC7DAF63"
	g := ua.NewGUID(text)
	b, err := json.Marshal([]any{Value(g), Value([]*ua.GUID{g, nil}), Value((*ua.GUID)(nil))})
	if want := `["` + text + `",["` + text + `",null],null]`; err != nil || string(b) != want {
		t.Errorf("%s, %v; want %s", b, err, want)
	}
}

func TestStructureYAML(t *testing.T) {
	var out bytes.Buffer
	w := &Writer{out: &out, format: YAML}
	s := &Structure{Type: "T", Names: []string{"b", "a"}, Values: []any{1, &Structure{Names: []string{"c"}, Values: []any{"x"}}}}
	if err := w.Write(s); err != nil {
		t.Fatal(err)
	}
	if got, want := out.String(), "b: 1\na:\n    c: x\n"; got != want {
		t.Errorf("YAML = %q, want %q", got, want)
	}
}

func TestStructureNotEncodable(t *testing.T) {
	s := &Structure{Type: "T", Names: []string{"f"}, Values: []any{func() {}}}
	if _, err := json.Marshal(s); err == nil {
		t.Error("a func was encoded as JSON")
	}
	if got := s.String(); got != "T" {
		t.Errorf("String = %q", got)
	}
}

// badYAML has no YAML encoding.
type badYAML struct{}

func (badYAML) MarshalYAML() (any, error) { return nil, errors.New("no encoding") }

func TestStructureMarshalYAML(t *testing.T) {
	if _, err := (&Structure{Names: []string{"A"}, Values: []any{badYAML{}}}).MarshalYAML(); err == nil {
		t.Error("a value without an encoding was encoded")
	}
}
