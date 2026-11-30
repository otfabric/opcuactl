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

func TestE2E_BrowseView(t *testing.T) {
	s := startServer(t, server.EnableNodeManagement())
	run := func(args ...string) string { t.Helper(); return mustRun(t, append(args, "-e", s.url)...) }
	name := func(n string) string { return fmt.Sprintf("%d:%s", s.ns.ID(), n) }
	nid := func(n string) string { return fmt.Sprintf("ns=%d;s=%s", s.ns.ID(), n) }
	add := func(parent, n string, args ...string) {
		t.Helper()
		run(append([]string{"nodes", "add", "--parent", parent, "--name", name(n), "--node-id", nid(n), "--yes"}, args...)...)
	}
	add("i=87", "Sub", "--type-def", "FolderType")
	add(nid("Sub"), "Ops", "--class", "view")
	add("i=87", "Other", "--class", "view")
	add("i=85", "Line", "--type-def", "FolderType")
	add(nid("Line"), "In", "--class", "variable", "--value", "1", "--type", "int32")
	add("i=85", "Out", "--type-def", "FolderType")
	run("nodes", "add-ref", nid("Ops"), nid("Line"), "--ref", "Organizes", "--yes")

	wantContains(t, run("browse", "views"), "NO LOOPS", nid("Ops"), nid("Other"))
	var views []model.View
	if err := json.Unmarshal([]byte(run("browse", "views", "--format", "json")), &views); err != nil || len(views) != 2 || views[0].DisplayName != "Other" || views[1].NodeID != nid("Ops") {
		t.Errorf("views = %+v, %v", views, err)
	}

	out := run("browse", "children", "-n", nid("Ops"), "--view", nid("Ops"))
	wantContains(t, out, nid("Line"))
	out = run("browse", "tree", "-n", nid("Ops"), "--view", nid("Ops"))
	wantContains(t, out, "Line ("+nid("Line")+") [NodeClassObject]", "  In ("+nid("In")+")")
	var tree model.TreeNode
	if err := json.Unmarshal([]byte(run("browse", "tree", "-n", nid("Ops"), "--view", nid("Ops"), "--format", "json")), &tree); err != nil || len(tree.Children) != 1 || len(tree.Children[0].Children) != 1 {
		t.Errorf("tree = %+v, %v", tree, err)
	}
	out = run("browse", "refs", "-n", nid("Line"), "--view", nid("Ops"), "--direction", "forward", "--refs", "i=33")
	wantContains(t, out, nid("In"))
	if out = run("browse", "refs", "-n", nid("Line"), "--view", nid("Ops"), "--direction", "inverse", "--refs", "i=33"); strings.Contains(out, "i=85 ") {
		t.Errorf("the Objects folder is not in the view:\n%s", out)
	}

	for _, cmd := range []string{"children", "refs", "tree"} {
		refused(t, exitUsage, []string{"browse", cmd, "--view", "x", "-e", s.url}, "invalid --view")
		refused(t, exitProtocol, []string{"browse", cmd, "--view", nid("nothing"), "-e", s.url}, "View")
	}
	refused(t, exitPartial, []string{"browse", "tree", "-n", nid("Ops"), "--view", nid("Ops"), "--max-nodes", "1", "-e", s.url})
}
