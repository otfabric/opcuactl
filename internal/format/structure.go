// SPDX-License-Identifier: MIT

package format

import (
	"bytes"
	"encoding/json"

	"github.com/otfabric/go-opcua/ua"
	"gopkg.in/yaml.v3"
)

// Structure is a structure decoded with the DataTypeDefinition of the server
// (--decode-types): its fields, in the order of the definition, without the
// optional fields it does not have and, for a union, with the selected field
// only. JSON and YAML have it as an object.
type Structure struct {
	Type   string
	Names  []string
	Values []any
}

// Value returns v as the records carry it: a structure decoded with its
// DataTypeDefinition, alone or in an array, as a *Structure, a Guid as its
// text; anything else unchanged.
func Value(v any) any {
	switch x := v.(type) {
	case *ua.ExtensionObject:
		if x != nil {
			if d, ok := x.Value.(*ua.DynamicStructure); ok {
				return Value(d)
			}
		}
	case []*ua.ExtensionObject:
		out := make([]any, len(x))
		decoded := false
		for i, eo := range x {
			out[i] = Value(eo)
			_, ok := out[i].(*Structure)
			decoded = decoded || ok
		}
		if decoded {
			return out
		}
	case *ua.GUID:
		// Its text (Part 6 §5.1.3), as the tables show it, and not its four fields.
		if x != nil {
			return x.String()
		}
	case []*ua.GUID:
		out := make([]any, len(x))
		for i, g := range x {
			out[i] = Value(g)
		}
		return out
	case *ua.DynamicStructure:
		return structureOf(x)
	case []*ua.DynamicStructure:
		out := make([]any, len(x))
		for i, d := range x {
			out[i] = Value(d)
		}
		return out
	case *ua.DynamicMatrix:
		return Value(x.Values)
	}
	return v
}

func structureOf(d *ua.DynamicStructure) any {
	if d == nil {
		return nil
	}
	s := &Structure{}
	if d.Type == nil {
		return s
	}
	s.Type = d.Type.Name
	def, _ := d.Type.Definition.(*ua.StructureDefinition)
	for i, v := range d.Fields {
		if def == nil || i >= len(def.Fields) {
			break
		}
		union := def.StructureType == ua.StructureTypeUnion || def.StructureType == ua.StructureTypeUnionWithSubtypedValues
		if f := def.Fields[i]; (union && int(d.Switch) == i+1) || (!union && (!f.IsOptional || v != nil)) {
			s.Names = append(s.Names, f.Name)
			s.Values = append(s.Values, Value(v))
		}
	}
	return s
}

// MarshalJSON encodes the fields as an object, in their order.
func (s *Structure) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, n := range s.Names {
		if i > 0 {
			b.WriteByte(',')
		}
		name, _ := json.Marshal(n) // a string
		v, err := json.Marshal(s.Values[i])
		if err != nil {
			return nil, err
		}
		b.Write(name)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}

// MarshalYAML encodes the fields as a mapping, in their order.
func (s *Structure) MarshalYAML() (any, error) {
	n := &yaml.Node{Kind: yaml.MappingNode}
	for i, name := range s.Names {
		var v yaml.Node
		if err := v.Encode(s.Values[i]); err != nil {
			return nil, err
		}
		n.Content = append(n.Content, &yaml.Node{Kind: yaml.ScalarNode, Value: name}, &v)
	}
	return n, nil
}

// String is the type name and the JSON of the fields.
func (s *Structure) String() string {
	b, err := s.MarshalJSON()
	if err != nil {
		return s.Type
	}
	return s.Type + " " + string(b)
}
