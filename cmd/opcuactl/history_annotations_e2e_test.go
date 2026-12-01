// SPDX-License-Identifier: MIT

package opcuactl

import (
	"fmt"
	"strings"
	"testing"

	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/serve"
)

// TestE2E_HistoryAnnotations annotates the history of Demo.Sine.
func TestE2E_HistoryAnnotations(t *testing.T) {
	s, ep := startDemo(t)
	sine, plain := s.node(serve.DemoSine), s.node(serve.DemoInt32)
	const t1, t2 = "2020-01-01T00:00:00Z", "2020-01-01T00:01:00Z"
	run := func(args ...string) string {
		t.Helper()
		return mustRun(t, append([]string{"history", args[0], "-e", ep, "-n", sine}, args[1:]...)...)
	}
	fail := func(code int, node string, args []string, want ...string) {
		t.Helper()
		refused(t, code, append([]string{"history", args[0], "-e", ep, "-n", node}, args[1:]...), want...)
	}
	read := func(args ...string) []model.Annotation {
		t.Helper()
		return runJSON[[]model.Annotation](t, append([]string{"history", "annotations", "-e", ep, "-n", sine}, args...)...)
	}

	fail(exitSafety, sine, []string{"annotate", "--at", t1, "--message", "x"}, "--yes")
	wantContains(t, run("annotate", "--at", t1, "--at", t2, "--message", "sensor replaced", "--annotation-user", "joe", "--yes"), "annotate", "GoodEntryInserted")
	got := read("--at", t1, "--at", "2021-01-01T00:00:00Z")
	if len(got) != 2 || got[0].Message != "sensor replaced" || got[0].UserName != "joe" || got[0].AnnotationTime == "" || got[1].Status != "BadNoData" {
		t.Errorf("at = %+v", got)
	}
	run("annotate", "--mode", "replace", "--at", t2, "--message", "recalibrated", "--yes")
	if got = read("--start", t1, "--end", "2020-01-02T00:00:00Z"); len(got) != 2 || got[0].Time != t1 || got[1].Message != "recalibrated" {
		t.Errorf("range = %+v", got)
	}
	if got = read("--start", t1, "--end", "2020-01-02T00:00:00Z", "--max-values", "1"); len(got) != 1 {
		t.Errorf("--max-values 1 = %+v", got)
	}
	wantContains(t, run("annotations", "--at", t1), "MESSAGE", "sensor replaced", "joe")
	fail(exitProtocol, sine, []string{"annotate", "--at", t1, "--message", "again", "--yes"}, "every change failed")
	fail(exitPartial, sine, []string{"annotate", "--mode", "replace", "--at", t1, "--at", "2022-01-01T00:00:00Z", "--message", "x", "--yes"}, "1 of 2")
	fail(exitSafety, sine, []string{"delete-annotations", "--at", t1}, "--yes")
	wantContains(t, run("delete-annotations", "--at", t1, "--yes"), "delete-annotation", "Good")
	if got = read("--at", t1); got[0].Status != "BadNoData" {
		t.Errorf("after the delete: %+v", got)
	}

	for _, args := range [][]string{
		{"annotations", "--at", t1}, {"annotations", "--start", t1, "--end", t2},
		{"annotate", "--at", t1, "--message", "x", "--yes"}, {"delete-annotations", "--at", t1, "--yes"},
	} {
		fail(exitProtocol, plain, args, "the node has no annotations")
	}
	for _, args := range [][]string{
		{"annotations"}, {"annotations", "--at", "x"}, {"annotations", "--at", t1, "--start", t1},
		{"annotations", "--start", "x", "--end", t1}, {"annotations", "--start", t1, "--end", "x"},
		{"annotate", "--at", t1}, {"annotate", "--message", "x"}, {"annotate", "--at", "x", "--message", "x"}, {"annotate", "--mode", "x", "--at", t1, "--message", "x"},
		{"delete-annotations"}, {"delete-annotations", "--at", "x"},
	} {
		fail(exitUsage, sine, args)
		fail(exitUsage, "", args)
		fail(exitUsage, "x", args)
	}
}

func TestE2E_HistoryCapabilities(t *testing.T) {
	s, ep := startDemo(t)
	sine := s.node(serve.DemoSine)
	list := runJSON[[]model.HistoryCapability](t, "history", "capabilities", "-e", ep, "-n", sine)
	names := map[string]any{}
	for _, p := range list {
		names[p.Source+" "+p.Name] = p.Value
	}
	for _, want := range []string{"server AccessHistoryDataCapability", "server InsertAnnotationCapability", "aggregates Average"} {
		if _, ok := names[want]; !ok {
			t.Errorf("no %s in %v", want, names)
		}
	}
	wantContains(t, mustRun(t, "history", "capabilities", "-e", ep), "SOURCE", "AccessHistoryDataCapability")
	refused(t, exitUsage, []string{"history", "capabilities", "-e", ep, "-n", "x"})
	refused(t, exitProtocol, []string{"history", "capabilities", "-e", ep, "-n", "ns=1;s=nothing"}, "history configuration")
}

// TestE2E_HistoryModified reads modified values by pages and with a limit,
// and aggregates with a configuration.
func TestE2E_HistoryModified(t *testing.T) {
	s, ep := startDemo(t)
	sine := s.node(serve.DemoSine)
	for mode, v := range map[string]float64{"insert": 1} {
		mustRun(t, "history", "update-values", "-e", ep, "-n", sine, "--mode", mode, "--sample", fmt.Sprintf("2020-01-01T00:00:00Z=%v", v), "--sample", "2020-01-01T00:01:00Z=2", "--yes")
	}
	mustRun(t, "history", "update-values", "-e", ep, "-n", sine, "--mode", "replace", "--sample", "2020-01-01T00:00:00Z=3", "--sample", "2020-01-01T00:01:00Z=4", "--yes")
	args := []string{"history", "value", "-e", ep, "-n", sine, "--start", "2019-12-31T00:00:00Z", "--end", "2020-01-02T00:00:00Z"}
	modified := append(args, "--mode", "modified")
	got := runJSON[[]model.HistoryValue](t, modified...)
	if len(got) < 2 || got[0].UpdateType == "" || got[0].ModificationTime == "" {
		t.Errorf("modified = %+v", got)
	}
	if got = runJSON[[]model.HistoryValue](t, append(modified, "--max-values", "1")...); len(got) != 1 {
		t.Errorf("--max-values 1 = %+v", got)
	}
	wantContains(t, mustRun(t, modified...), "MODIFIED", "UPDATE", "Replace")

	processed := append(args, "--mode", "processed", "--interval", "24h")
	mustRun(t, append(processed, "--percent-data-bad", "10", "--percent-data-good", "90", "--treat-uncertain-as-bad=false", "--sloped-extrapolation")...)
	refused(t, exitUsage, append(processed, "--percent-data-bad", "10", "--percent-data-good", "10"), "together 100 or more")
	if out := mustRun(t, "export", "values", "-e", ep, "-n", sine, "--history", "--mode", "modified", "--start", "2019-12-31T00:00:00Z", "--end", "2020-01-02T00:00:00Z"); !strings.Contains(out, "2020-01-01") {
		t.Errorf("export: %s", out)
	}
}
