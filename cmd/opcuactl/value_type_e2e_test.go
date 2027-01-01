// SPDX-License-Identifier: MIT

package opcuactl

import (
	"fmt"
	"strings"
	"testing"

	"github.com/otfabric/go-opcua/server"
)

// TestE2E_GuidValue creates, writes and reads a Guid Variable: --type guid is
// a Guid, and not its text.
func TestE2E_GuidValue(t *testing.T) {
	s := startServer(t, server.EnableNodeManagement())
	node := fmt.Sprintf("ns=%d;s=Batch", s.ns.ID())
	first, second := "72962B91-FA75-4AE6-8D28-B404DC7DAF63", "12345678-1234-1234-1234-123456789012"
	mustRun(t, "nodes", "add", "-e", s.url, "--yes", "--parent", "i=85", "--name", fmt.Sprintf("%d:Batch", s.ns.ID()), "--node-id", node,
		"--class", "variable", "--writable", "--value", strings.ToLower(first), "--type", "guid")
	wantContains(t, mustRun(t, "get", "node", "-e", s.url, "-n", node), "Guid")
	wantContains(t, mustRun(t, "get", "value", "-e", s.url, "-n", node), first)
	wantContains(t, mustRun(t, "write", "value", "-e", s.url, "-n", node, "--value", second, "--type", "guid", "--dry-run"), first, second)
	wantContains(t, mustRun(t, "write", "value", "-e", s.url, "-n", node, "--value", second, "--type", "guid", "--dry-run", "--format", "json"), `"newValue":"`+second+`"`)
	mustRun(t, "write", "value", "-e", s.url, "-n", node, "--value", second, "--type", "guid", "--yes")
	wantContains(t, mustRun(t, "get", "value", "-e", s.url, "-n", node), second)
}

// TestE2E_UnknownValueType gives a mistyped type to every command that takes
// one: usage, and nothing is written as a String instead.
func TestE2E_UnknownValueType(t *testing.T) {
	s, object, method := startMethodServer(t)
	node := fmt.Sprintf("ns=%d;s=Any", s.ns.ID())
	for _, args := range [][]string{
		{"write", "value", "-n", node, "--value", "1.5", "--type", "dobule", "--yes"},
		{"write", "value", "-n", node, "--value", "1.5", "--type", "dobule", "--dry-run"},
		{"nodes", "add", "--parent", "i=85", "--name", "1:X", "--class", "variable", "--value", "1.5", "--type", "dobule", "--yes"},
		{"call", "method", "--object", object, "--method", method, "--arg", "1.5", "--types", "dobule", "--yes"},
		{"history", "update-values", "-n", node, "--sample", "2026-03-01T12:00:00Z=1.5", "--type", "dobule", "--yes"},
	} {
		refused(t, exitUsage, append(args, "-e", s.url), `unknown value type "dobule"`)
	}
}
