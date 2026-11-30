// SPDX-License-Identifier: MIT

package parse

import (
	"fmt"
	"strings"

	"github.com/otfabric/go-opcua/ua"
)

// StandardNodeID parses a NodeId, or the name of a node of namespace 0
// ("Organizes", "BaseDataVariableType").
func StandardNodeID(s string) (*ua.NodeID, error) {
	if n, err := NodeID(s); err == nil && strings.Contains(s, "=") {
		return n, nil
	}
	if n, ok := ua.StandardNodeID(s); ok {
		return n, nil
	}
	return nil, fmt.Errorf("%q is neither a NodeId (ns=2;s=Name) nor the name of a standard node", s)
}
