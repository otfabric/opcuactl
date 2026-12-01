// SPDX-License-Identifier: MIT

package opcuactl

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/otfabric/go-opcua/pubsub/remote"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/model"
)

// writeConfiguration writes cfg to a file in the OPC UA JSON or XML encoding.
func writeConfiguration(t *testing.T, name string, cfg *ua.PubSubConfiguration2DataType) string {
	t.Helper()
	b, err := ua.EncodeJSON(cfg)
	if filepath.Ext(name) == ".xml" {
		b, err = ua.EncodeXML(cfg)
	}
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(file, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

// changesOf maps the targets of changes to what became of them.
func changesOf(list []model.Change) map[string]string {
	m := map[string]string{}
	for _, c := range list {
		m[c.Target] = c.Action + " " + c.Status
	}
	return m
}

func wantChanges(t *testing.T, got []model.Change, want map[string]string) {
	t.Helper()
	have := changesOf(got)
	for target, w := range want {
		if have[target] != w {
			t.Errorf("%s: %q, want %q", target, have[target], w)
		}
	}
	if len(got) != len(want) {
		t.Errorf("%d changes, want %d: %+v", len(got), len(want), got)
	}
}

// plantConfiguration is the configuration export of a server that has been
// set up with the methods.
func plantConfiguration(t *testing.T) (*ua.PubSubConfiguration2DataType, string) {
	t.Helper()
	s := startServer(t, server.WithPubSub(nil), withRoles(ua.RoleConfigureAdmin))
	run := func(args ...string) string {
		t.Helper()
		return strings.TrimSpace(mustRun(t, append(append([]string{"pubsub", "config"}, args...), "-e", s.url)...))
	}
	run("add-dataset", "--yes", "--name", "Plant", "--var", "Temp="+s.node("Int32"))
	conn := run("add-connection", "--yes", "--name", "C", "--url", freeUDPURL(t), "--publisher-id", "7", "-q")
	wg := run("add-writer-group", "--yes", "--connection", conn, "--name", "WG", "--writer-group-id", "1", "--interval", "500ms", "-q")
	run("add-writer", "--yes", "--group", wg, "--name", "W", "--writer-id", "1", "--dataset", "Plant", "-q")
	rg := run("add-reader-group", "--yes", "--connection", conn, "--name", "RG", "-q")
	run("add-reader", "--yes", "--group", rg, "--name", "R", "--publisher-id", "8", "--writer-group-id", "1", "--writer-id", "1", "--field", "Temp:Int32", "-q")
	file := filepath.Join(t.TempDir(), "plant.json")
	mustRun(t, "pubsub", "config", "export", "-e", s.url, "--out", file)
	cfg, err := readPubSubConfiguration(file)
	if err != nil {
		t.Fatal(err)
	}
	return cfg, file
}

// TestE2E_PubSubImport brings the configuration of a server to another one.
func TestE2E_PubSubImport(t *testing.T) {
	cfg, file := plantConfiguration(t)
	s := startServer(t, server.WithPubSub(nil), withRoles(ua.RoleConfigureAdmin))
	imp := func(file string, args ...string) []string {
		return append([]string{"pubsub", "config", "import", file, "-e", s.url}, args...)
	}
	all := func(action, status string) map[string]string {
		m := map[string]string{}
		for _, target := range []string{
			`dataset "Plant"`, `connection "C"`, `connection "C" writer group "WG"`, `connection "C" writer group "WG" writer "W"`,
			`connection "C" reader group "RG"`, `connection "C" reader group "RG" reader "R"`,
		} {
			m[target] = action + " " + status
		}
		return m
	}

	wantContains(t, mustRun(t, "pubsub", "config", "import", file, "--validate"), "valid")
	if out := mustRun(t, "pubsub", "config", "import", file, "--validate", "-q"); out != "" {
		t.Errorf("-q: %q", out)
	}
	refused(t, exitSafety, imp(file), "--yes")
	wantChanges(t, runJSON[[]model.Change](t, imp(file, "--dry-run")...), all("add", "Good"))
	if out := mustRun(t, "pubsub", "config", "export", "-e", s.url); strings.Contains(out, "Plant") {
		t.Errorf("the dry run changed the server:\n%s", out)
	}

	got := runJSON[[]model.Change](t, imp(file, "--yes")...)
	wantChanges(t, got, all("add", "Good"))
	for _, c := range got {
		if c.NodeID == "" {
			t.Errorf("%s: no NodeId", c.Target)
		}
	}

	// All there is already: add is refused, nothing is left for update.
	out, _, err := runCLI(t, imp(file, "--dry-run")...)
	if ExitCode(err) != exitFindings {
		t.Errorf("dry run of an add: exit %d, %v", ExitCode(err), err)
	}
	wantContains(t, out, "BadBrowseNameDuplicated")
	out, errOut, err := runCLI(t, imp(file, "--yes")...)
	if ExitCode(err) != exitProtocol {
		t.Errorf("add again: exit %d, %v", ExitCode(err), err)
	}
	wantContains(t, out+errOut, "BadBrowseNameDuplicated", "the server changed nothing")
	wantChanges(t, runJSON[[]model.Change](t, imp(file, "--mode", "update", "--dry-run")...), nil)
	wantChanges(t, runJSON[[]model.Change](t, imp(file, "--mode", "update", "--yes")...), nil)

	// One more writer, and a writer group that differs.
	wg := cfg.Connections[0].WriterGroups[0]
	wg.PublishingInterval = 250
	w2 := *wg.DataSetWriters[0]
	w2.Name, w2.DataSetWriterID = "W2", 2
	wg.DataSetWriters = append(wg.DataSetWriters, &w2)
	changed := writeConfiguration(t, "changed.xml", cfg)
	update := map[string]string{`connection "C" writer group "WG"`: "modify Good", `connection "C" writer group "WG" writer "W2"`: "add Good"}
	wantChanges(t, runJSON[[]model.Change](t, imp(changed, "--mode", "update", "--dry-run")...), update)
	wantChanges(t, runJSON[[]model.Change](t, imp(changed, "--mode", "update", "--yes")...), update)

	// add of the same file: all or none, and those that can be.
	w3 := w2
	w3.Name, w3.DataSetWriterID = "W3", 3
	wg.DataSetWriters = append(wg.DataSetWriters, &w3)
	more := writeConfiguration(t, "more.json", cfg)
	out, _, err = runCLI(t, imp(more, "--yes")...)
	if ExitCode(err) != exitProtocol {
		t.Errorf("all or none: exit %d, %v", ExitCode(err), err)
	}
	wantContains(t, out, "NotApplied", "BadBrowseNameDuplicated")
	out, _, err = runCLI(t, imp(more, "--yes", "--partial")...)
	if ExitCode(err) != exitPartial {
		t.Errorf("--partial: exit %d, %v", ExitCode(err), err)
	}
	wantContains(t, out, `"W3"`, "Good", "BadBrowseNameDuplicated")

	// A remove takes the connection with what is in it.
	remove := map[string]string{`dataset "Plant"`: "remove Good", `connection "C"`: "remove Good"}
	wantChanges(t, runJSON[[]model.Change](t, imp(file, "--mode", "remove", "--dry-run")...), remove)
	wantChanges(t, runJSON[[]model.Change](t, imp(file, "--mode", "remove", "--yes")...), remove)
	out, _, err = runCLI(t, imp(file, "--mode", "remove", "--dry-run")...)
	if ExitCode(err) != exitFindings {
		t.Errorf("dry run of a remove: exit %d, %v", ExitCode(err), err)
	}
	wantContains(t, out, "BadNoMatch")
}

// TestE2E_PubSubImportElements imports what is not below a connection.
func TestE2E_PubSubImportElements(t *testing.T) {
	_, admin := adminServer(t, server.WithPubSub(nil))
	cfg := &ua.PubSubConfiguration2DataType{
		Enabled:              true,
		SubscribedDataSets:   []*ua.StandaloneSubscribedDataSetDataType{{Name: "SDS", DataSetMetaData: &ua.DataSetMetaDataType{Name: "SDS"}, SubscribedDataSet: ua.NewExtensionObject(&ua.TargetVariablesDataType{})}},
		SecurityGroups:       []*ua.SecurityGroupDataType{{SecurityGroupID: "sg1"}, {Name: "SG2", SecurityGroupID: "sg2"}},
		PubSubKeyPushTargets: []*ua.PubSubKeyPushTargetDataType{{ApplicationURI: "urn:target"}},
	}
	file := writeConfiguration(t, "elements.json", cfg)
	args := append([]string{"pubsub", "config", "import", file, "--dry-run"}, admin...)
	wantChanges(t, runJSON[[]model.Change](t, args...), map[string]string{
		`subscribed dataset "SDS"`: "add Good", `security group "sg1"`: "add Good", `security group "SG2"`: "add Good", `push target "urn:target"`: "add Good",
	})
}

// TestE2E_PubSubImportRefused covers what the command and the server refuse.
func TestE2E_PubSubImportRefused(t *testing.T) {
	cfg, file := plantConfiguration(t)
	dir := t.TempDir()
	garbage := filepath.Join(dir, "garbage.json")
	if err := os.WriteFile(garbage, []byte("{"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A writer of a data set that is not there.
	dataSet := writeConfiguration(t, "dataset.json", &ua.PubSubConfiguration2DataType{PublishedDataSets: cfg.PublishedDataSets})
	cfg.PublishedDataSets = nil
	noDataSet := writeConfiguration(t, "nodataset.json", cfg)
	null := writeConfiguration(t, "null.json", &ua.PubSubConfiguration2DataType{Connections: []*ua.PubSubConnectionDataType{nil}})

	s := startServer(t, server.WithPubSub(nil)) // no ConfigureAdmin
	none := startServer(t)
	imp := func(file string, args ...string) []string {
		return append([]string{"pubsub", "config", "import", file, "-e", s.url}, args...)
	}
	refused(t, exitUsage, imp(file, "--mode", "x"), "unknown --mode")
	refused(t, exitUsage, imp(file, "--validate", "--dry-run"), "exclusive")
	refused(t, exitInvalidInput, imp(filepath.Join(dir, "missing"), "--yes"), "no such file")
	refused(t, exitInvalidInput, imp(garbage, "--yes"), "garbage.json")
	refused(t, exitFindings, imp(noDataSet, "--validate"), "Plant")
	refused(t, exitInvalidInput, imp(null, "--validate"), "null")
	refused(t, exitPermission, imp(file, "--yes"), "BadUserAccessDenied")
	if _, _, err := runCLI(t, "pubsub", "config", "import", file, "-e", none.url, "--dry-run"); err == nil {
		t.Error("a server without PubSub")
	}

	ok := startServer(t, server.WithPubSub(nil), withRoles(ua.RoleConfigureAdmin))
	refused(t, exitFindings, []string{"pubsub", "config", "import", noDataSet, "-e", ok.url, "--dry-run"}, "Plant")
	mustRun(t, "pubsub", "config", "import", dataSet, "-e", ok.url, "--yes")
	mustRun(t, "pubsub", "config", "import", noDataSet, "-e", ok.url, "--dry-run")
}

func TestImportPlan(t *testing.T) {
	many := make([]*ua.SecurityGroupDataType, 65537)
	for i := range many {
		many[i] = &ua.SecurityGroupDataType{Name: "g"}
	}
	if _, err := newImportPlan(importAdd, &ua.PubSubConfiguration2DataType{SecurityGroups: many}, &ua.PubSubConfiguration2DataType{}); err == nil {
		t.Error("65537 elements")
	}
}

// TestImportResult covers answers of CloseAndUpdate a go-opcua server does not
// give, and output that cannot be written.
func TestImportResult(t *testing.T) {
	changes := func() []model.Change { return []model.Change{change(importAdd, "a"), change(importAdd, "b")} }
	t.Run("results", func(t *testing.T) {
		withOutput(t, "table", false)
		if err := importResult(changes(), &remote.UpdateResult{Results: []ua.StatusCode{ua.StatusOK}}); err == nil || !strings.Contains(err.Error(), "1 results for 2") {
			t.Errorf("one result: %v", err)
		}
		if err := importResult(changes(), &remote.UpdateResult{Results: []ua.StatusCode{ua.StatusOK, ua.StatusOK}}); err == nil || ExitCode(err) != exitProtocol {
			t.Errorf("nothing applied: %v", err)
		}
		if err := importResult(changes(), &remote.UpdateResult{ChangesApplied: true, Results: []ua.StatusCode{ua.StatusOK, ua.StatusOK}, Objects: []*ua.NodeID{nil, nil}}); err != nil {
			t.Errorf("applied: %v", err)
		}
	})
	t.Run("output", func(t *testing.T) {
		withOutput(t, "json", true)
		if err := importResult(changes(), &remote.UpdateResult{Results: []ua.StatusCode{ua.StatusOK, ua.StatusBadInternalError}}); err == nil || ExitCode(err) == exitProtocol {
			t.Errorf("importResult: %v", err)
		}
		if err := importDryRun(&importPlan{}, &ua.PubSubConfiguration2DataType{}, &ua.PubSubConfiguration2DataType{}); err == nil {
			t.Error("importDryRun")
		}
	})
}
