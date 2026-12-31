// SPDX-License-Identifier: MIT

// Package interop tests the opcuactl binary against the independent OPC UA
// server stacks of the opcua-interop images (open62541, Eclipse Milo,
// async-opcua, UA-.NETStandard, node-opcua, asyncua, open62541 Python,
// awcullen/opcua):
// ping, endpoint discovery, the namespace table, reads of the baseline
// fixture's scalars, browse, a write read back, and a method call. Each
// stack serves the baseline fixture of the opcua-interop release the suite
// pins (testdata/baseline.json is that release's fixture). The tests carry
// the interop build tag and need Docker:
//
//	go test -tags interop -p 1 ./interop
//
// Without Docker the suite skips, or fails with OPCUACTL_REQUIRE_INTEROP=1.
package interop
