// SPDX-License-Identifier: MIT

package opcuactl

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/opcuactl/internal/model"
)

func TestE2E_Nodes(t *testing.T) {
	s := startServer(t, server.EnableNodeManagement())
	ns := s.ns.ID()
	run := func(args ...string) string { t.Helper(); return mustRun(t, append(args, "-e", s.url)...) }
	fail := func(code int, args []string, want ...string) {
		t.Helper()
		refused(t, code, append(args, "-e", s.url), want...)
	}
	add := func(args ...string) model.Change {
		t.Helper()
		var out []model.Change
		if err := json.Unmarshal([]byte(run(append([]string{"nodes", "add", "--yes", "--format", "json"}, args...)...)), &out); err != nil || len(out) != 1 {
			t.Fatalf("%v, %v", out, err)
		}
		return out[0]
	}
	name := func(n string) string { return fmt.Sprintf("%d:%s", ns, n) }
	nid := func(n string) string { return fmt.Sprintf("ns=%d;s=%s", ns, n) }

	fail(exitSafety, []string{"nodes", "add", "--parent", "i=85", "--name", name("F")}, "--yes")
	folder := add("--parent", "i=85", "--name", name("Recipes"), "--node-id", nid("Recipes"), "--type-def", "FolderType", "--description", "All recipes", "--events")
	if folder.NodeID != nid("Recipes") || folder.Status != "Good" || folder.Action != "add" || folder.Target != name("Recipes") {
		t.Errorf("folder = %+v", folder)
	}
	speed := add("--parent", folder.NodeID, "--name", name("Speed"), "--class", "variable", "--value", "12.5", "--type", "double", "--writable", "--ref", "HasComponent", "--display-name", "Speed of the line")
	wantContains(t, run("get", "value", "-n", speed.NodeID), "12.5")
	run("write", "value", "-n", speed.NodeID, "--value", "13.5", "--type", "double", "--yes")
	wantContains(t, run("get", "value", "-n", speed.NodeID), "13.5")
	wantContains(t, run("get", "node", "-n", speed.NodeID), "Speed of the line", "Double")
	list := add("--parent", folder.NodeID, "--name", name("List"), "--class", "variable", "--value", `{"UaType":6,"Value":[1,2,3]}`, "--type", "ua-json", "--data-type", "Int32")
	wantContains(t, run("get", "node", "-n", list.NodeID), "Int32")
	if id := strings.TrimSpace(run("nodes", "add", "--parent", folder.NodeID, "--name", name("Box"), "-q", "--yes")); !strings.HasPrefix(id, fmt.Sprintf("ns=%d;", ns)) {
		t.Errorf("--quiet = %q", id)
	}
	view := add("--parent", "i=87", "--name", name("Operators"), "--class", "view")
	wantContains(t, run("browse", "children", "-n", "i=87"), view.NodeID, "View")

	fail(exitProtocol, []string{"nodes", "add", "--parent", "i=85", "--name", name("Again"), "--node-id", folder.NodeID, "--yes"}, "another --node-id")
	fail(exitProtocol, []string{"nodes", "add", "--parent", nid("nothing"), "--name", name("X"), "--yes"}, "the parent does not exist")

	// References.
	fail(exitUsage, []string{"nodes", "add-ref", view.NodeID, speed.NodeID, "--yes"}, "--ref is required")
	fail(exitSafety, []string{"nodes", "add-ref", view.NodeID, speed.NodeID, "--ref", "Organizes"}, "--yes")
	wantContains(t, run("nodes", "add-ref", view.NodeID, speed.NodeID, "--ref", "Organizes", "--yes"), "add-ref", "-Organizes->", "Good")
	wantContains(t, run("browse", "refs", "-n", view.NodeID, "--direction", "forward"), speed.NodeID)
	fail(exitProtocol, []string{"nodes", "add-ref", view.NodeID, nid("nothing"), "--ref", "Organizes", "--yes"}, "reading the node class")
	fail(exitSafety, []string{"nodes", "delete-ref", view.NodeID, speed.NodeID, "--ref", "Organizes"}, "--yes")
	wantContains(t, run("nodes", "delete-ref", speed.NodeID, view.NodeID, "--ref", "Organizes", "--inverse", "--yes"), "<-Organizes-", "Good")
	if out := run("browse", "refs", "-n", view.NodeID, "--direction", "forward"); strings.Contains(out, speed.NodeID) {
		t.Errorf("reference not deleted:\n%s", out)
	}
	run("nodes", "add-ref", view.NodeID, "s=far", "--ref", "Organizes", "--target-server", "urn:other:server", "--target-namespace", "urn:other:ns", "--yes")
	fail(exitUsage, []string{"nodes", "add-ref", view.NodeID, "s=far", "--ref", "Organizes", "--target-server", "urn:other:server", "--yes"}, "go together")
	fail(exitUsage, []string{"nodes", "delete-ref", view.NodeID, "s=far", "--ref", "Organizes", "--target-server", "urn:other:server", "--yes"}, "go together")
	far := func(server string) []string {
		return []string{"nodes", "delete-ref", view.NodeID, "s=far", "--ref", "Organizes", "--target-server", server, "--target-namespace", "urn:other:ns", "--yes"}
	}
	fail(exitInvalidInput, far("urn:nobody"), "the ServerArray of the server has no urn:nobody")
	wantContains(t, run(far("urn:other:server")...), "-Organizes-> s=far", "Good")
	fail(exitProtocol, far("urn:other:server"), "BadNotFound")
	fail(exitUsage, []string{"nodes", "add-ref", view.NodeID, "ns=1;s=far", "--ref", "Organizes", "--target-server", "urn:other:server", "--target-namespace", "urn:other:ns", "--yes"}, "go together")

	fail(exitSafety, []string{"nodes", "delete", speed.NodeID}, "--yes")
	fail(exitPartial, []string{"nodes", "delete", speed.NodeID, nid("nothing"), "--yes"}, "1 of 2 changes failed")
	run("nodes", "delete", list.NodeID, "--keep-target-references", "--yes")
	fail(exitProtocol, []string{"nodes", "delete", speed.NodeID, "--yes"}, "every change failed")

	for _, args := range [][]string{
		{"add", "--parent", "x", "--name", "n"},
		{"add", "--parent", "i=85"},
		{"add", "--parent", "i=85", "--name", "n", "--ref", "x"},
		{"add", "--parent", "i=85", "--name", "n", "--node-id", "x"},
		{"add", "--parent", "i=85", "--name", "n", "--class", "x"},
		{"add", "--parent", "i=85", "--name", "n", "--type-def", "x"},
		{"add", "--parent", "i=85", "--name", "n", "--class", "view", "--type-def", "FolderType"},
		{"add", "--parent", "i=85", "--name", "n", "--writable"},
		{"add", "--parent", "i=85", "--name", "n", "--class", "variable", "--events"},
		{"add", "--parent", "i=85", "--name", "n", "--class", "variable", "--value", "x", "--type", "int32"},
		{"add", "--parent", "i=85", "--name", "n", "--class", "variable", "--value", "{", "--type", "ua-json"},
		{"add", "--parent", "i=85", "--name", "n", "--class", "variable", "--data-type", "x"},
		{"delete", "x"},
		{"add-ref", "x", "i=1", "--ref", "Organizes"},
		{"add-ref", "i=1", "x", "--ref", "Organizes"},
		{"add-ref", "i=1", "i=2", "--ref", "x"},
		{"delete-ref", "i=1", "i=2"},
	} {
		fail(exitUsage, append(append([]string{"nodes"}, args...), "--yes"))
	}

	// A server without node management.
	plain := startServer(t)
	for _, args := range [][]string{
		{"add", "--parent", "i=85", "--name", "n"}, {"delete", "i=85"},
		{"add-ref", "i=85", "i=86", "--ref", "Organizes"}, {"delete-ref", "i=85", "i=86", "--ref", "Organizes"},
	} {
		refused(t, exitUnsupported, append(append([]string{"nodes"}, args...), "--yes", "-e", plain.url), "no node management")
	}
}
