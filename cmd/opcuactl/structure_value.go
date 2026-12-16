// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/parse"
)

// structType is the --type of a structure in plain JSON.
const structType = "struct"

// jsonStructures returns the JSON objects of data, one or an array of them, and
// whether it is an array; false when data is something else.
func jsonStructures(data []byte) (list []map[string]json.RawMessage, array, ok bool) {
	var one map[string]json.RawMessage
	if json.Unmarshal(data, &one) == nil && one != nil {
		return []map[string]json.RawMessage{one}, false, true
	}
	if json.Unmarshal(data, &list) != nil || list == nil || slices.ContainsFunc(list, func(m map[string]json.RawMessage) bool { return m == nil }) {
		return nil, false, false
	}
	return list, true, true
}

// structInput is the --value of --type struct.
type structInput struct {
	list     []map[string]json.RawMessage
	array    bool
	dataType *ua.NodeID // nil: that of the node
}

// newStructInput parses --value and --data-type.
func newStructInput(value, dataType string) (*structInput, error) {
	in := &structInput{}
	var ok bool
	if in.list, in.array, ok = jsonStructures([]byte(value)); !ok {
		return nil, exitCodef(exitUsage, "--value of --type struct: want a JSON object, or an array of them")
	}
	if dataType != "" {
		n, err := parse.StandardNodeID(dataType)
		if err != nil {
			return nil, exitCodef(exitUsage, "--data-type: %w", err)
		}
		in.dataType = n
	}
	return in, nil
}

// value makes the structures for the node.
func (in *structInput) value(ctx context.Context, c *opcua.Client, node *ua.NodeID) (any, error) {
	dataType := in.dataType
	if dataType == nil {
		var err error
		if dataType, err = c.Node(node).DataType(ctx); err != nil {
			return nil, exitCodef(exitProtocol, "reading the DataType of %s: %w", node, err)
		}
	}
	v, err := structureValue(ctx, c, dataType, in.list, in.array)
	if err != nil {
		format.Errf("--value as %s: %v", dataType, err)
	}
	return v, err
}

// structureValue makes a structure of the DataType dataType of each JSON object
// of list, with the DataTypeDefinitions of the server for types opcuactl has no
// Go type for. An object of another DataType, such as a subtype of an abstract
// one, names it as UaTypeId (Part 6 §5.4.2.16).
func structureValue(ctx context.Context, c *opcua.Client, dataType *ua.NodeID, list []map[string]json.RawMessage, array bool) (any, error) {
	var loadErr error
	out := make([]*ua.ExtensionObject, len(list))
	for i, m := range list {
		if _, ok := m["UaTypeId"]; !ok {
			// The text of a NodeId has no characters JSON escapes but those
			// Marshal does, and Marshal does not fail on strings.
			b, _ := json.Marshal(dataType.String())
			m["UaTypeId"] = b
		}
		b, _ := json.Marshal(m)
		eo, err := decodeLoading(ctx, c, b, &loadErr)
		if err != nil {
			if loadErr != nil {
				return nil, exitCodef(exitProtocol, "%w (%w)", err, loadErr)
			}
			return nil, exitCode(exitUsage, err)
		}
		// A misspelled member would leave the field at its default.
		if name := unknownMember(b, eo); name != "" {
			return nil, exitCodef(exitUsage, "the structure has no field %s", name)
		}
		out[i] = eo
	}
	if array {
		return out, nil
	}
	return out[0], nil
}

// maxTypeLoads bounds the rounds of decodeLoading: each loads the
// DataTypes a decode asked for, with those they depend on.
const maxTypeLoads = 8

// decodeLoading decodes the JSON structure b with the DataTypes of the
// server. The library asks its WithDynamicTypes function on a goroutine of
// its own, with a deadline: the function only records the DataTypes asked
// for, which are loaded here, outside it, before the decode is tried again.
// The errors of the loads are joined into loadErr.
func decodeLoading(ctx context.Context, c *opcua.Client, b []byte, loadErr *error) (*ua.ExtensionObject, error) {
	loaded := map[string]bool{}
	for round := 0; ; round++ {
		var mu sync.Mutex
		var asked []*ua.NodeID
		lookup := func(n *ua.NodeID) *ua.DynamicTypes {
			mu.Lock()
			asked = append(asked, n)
			mu.Unlock()
			return c.DynamicTypes()
		}
		eo := new(ua.ExtensionObject)
		err := ua.DecodeJSON(b, eo, ua.WithDynamicTypes(lookup))
		if err == nil {
			return eo, nil
		}
		mu.Lock()
		todo := asked
		mu.Unlock()
		more := false
		for _, n := range todo {
			if n == nil || loaded[n.String()] {
				continue
			}
			loaded[n.String()] = true
			more = true
			*loadErr = errors.Join(*loadErr, c.LoadDataTypes(ctx, n))
		}
		if !more || round+1 >= maxTypeLoads {
			return nil, err
		}
	}
}

// isStructure reports whether the server has a StructureDefinition of dataType.
func isStructure(ctx context.Context, c *opcua.Client, dataType *ua.NodeID) bool {
	if c.LoadDataTypes(ctx, dataType) != nil {
		return false
	}
	t := c.DynamicTypes().Type(dataType)
	if t != nil {
		_, ok := t.Definition.(*ua.StructureDefinition)
		return ok
	}
	return false
}

// encodingMembers are the members of the JSON encoding that are no fields.
var encodingMembers = []string{"UaTypeId", "UaEncoding", "UaBody", "EncodingMask", "SwitchField"}

// unknownMember returns the path of a member of the JSON of a structure that
// is not one of eo, empty when there is none.
func unknownMember(data []byte, eo *ua.ExtensionObject) string {
	var got any
	_ = json.Unmarshal(data, &got) // it was decoded
	if d, ok := eo.Value.(*ua.DynamicStructure); ok {
		return extraField(got, d, "")
	}
	// A value of a Go type is compared with its own encoding.
	var have any
	b, _ := ua.EncodeJSON(eo, ua.WithJSONForm(ua.JSONVerbose))
	_ = json.Unmarshal(b, &have)
	return extraMember(got, have, "")
}

// extraField returns the path of a member of got that is no field of the
// dynamic structures in have.
func extraField(got, have any, path string) string {
	switch h := have.(type) {
	case *ua.DynamicStructure:
		members, _ := got.(map[string]any)
		for k, v := range members {
			if slices.Contains(encodingMembers, k) {
				continue
			}
			field, ok := h.Field(k)
			if !ok {
				return strings.TrimPrefix(path+"."+k, ".")
			}
			if p := extraField(v, field, path+"."+k); p != "" {
				return p
			}
		}
	case []*ua.DynamicStructure:
		list, _ := got.([]any)
		for i := range min(len(list), len(h)) {
			if p := extraField(list[i], h[i], fmt.Sprintf("%s[%d]", path, i)); p != "" {
				return p
			}
		}
	}
	return ""
}

// extraMember returns the path of a member of got that have does not have: a
// field the decoder did not take. Variants, StatusCodes and structures in
// another encoding are not compared, nor is what may be left out of have.
func extraMember(got, have any, path string) string {
	switch g := got.(type) {
	case map[string]any:
		h, ok := have.(map[string]any)
		if !ok || path != "" && slices.ContainsFunc([]string{"UaTypeId", "TypeId", "UaType", "Type", "Code"}, func(k string) bool { _, ok := g[k]; return ok }) {
			return ""
		}
		for k, v := range g {
			if slices.Contains(encodingMembers, k) || v == nil || v == "" {
				continue
			}
			field, ok := h[k]
			if !ok {
				return strings.TrimPrefix(path+"."+k, ".")
			}
			if p := extraMember(v, field, path+"."+k); p != "" {
				return p
			}
		}
	case []any:
		h, _ := have.([]any)
		for i := range min(len(g), len(h)) {
			if p := extraMember(g[i], h[i], fmt.Sprintf("%s[%d]", path, i)); p != "" {
				return p
			}
		}
	}
	return ""
}
