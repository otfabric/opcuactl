// SPDX-License-Identifier: MIT

package opcuactl

import (
	"slices"
	"testing"

	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uafx"
	"github.com/otfabric/go-opcua/uafx/fxserver"
	"github.com/otfabric/go-opcua/uafx/fxstore"
	"github.com/otfabric/opcuactl/internal/model"
)

// TestE2E_FxVars stores configuration Variables, lists and clears them.
func TestE2E_FxVars(t *testing.T) {
	t.Parallel()
	w := startCLIWorker(t)
	s := startFxConnServerWith(t, fxserver.ConnectionOptions{Store: &fxstore.MemoryStore{}})
	s.set(t, fxGain, 2.5)
	list := func() []model.FxStoredVariable {
		t.Helper()
		return runJSONWith[[]model.FxStoredVariable](t, w, "fx", "vars", "list", nsu(fxMotion), "-e", s.url)
	}
	if got := list(); len(got) != 0 {
		t.Errorf("stored at the start: %+v", got)
	}
	wantContains(t, w.mustRun(t, "fx", "vars", "set", nsu(fxMotion), nsu(fxGain), "--yes", "-e", s.url), "set", "Good")
	got := list()
	if len(got) != 1 || got[0].NodeID != s.id(fxGain).String() || got[0].Value != 2.5 || got[0].Type != "TypeIDDouble" {
		t.Errorf("stored: %+v", got)
	}
	wantContains(t, w.mustRun(t, "fx", "vars", "list", nsu(fxMotion), "-e", s.url), "STORED VALUE", "2.5")

	// A Variable that is not one of ConfigurationData fails, the other is
	// stored; alone it fails altogether.
	_, errOut, err := w.run(t, "fx", "vars", "set", nsu(fxMotion), nsu(fxGain), nsu(fxSetpoint), "--yes", "-e", s.url)
	if ExitCode(err) != exitPartial {
		t.Errorf("exit %d (%v), want %d\n%s", ExitCode(err), err, exitPartial, errOut)
	}
	w.mustRun(t, "fx", "vars", "clear", s.id(fxMotion).String(), nsu(fxGain), "--yes", "-e", s.url)
	if got := list(); len(got) != 0 {
		t.Errorf("stored after clear: %+v", got)
	}

	for _, c := range []struct {
		code int
		args []string
		want string
	}{
		{exitSafety, []string{"set", nsu(fxMotion), nsu(fxGain)}, "--yes"},
		{exitUsage, []string{"list", "x=y"}, "FunctionalEntity"},
		{exitUsage, []string{"set", nsu(fxMotion), "x=y", "--yes"}, "variable[0]"},
		{exitProtocol, []string{"set", "i=85", nsu(fxGain), "--yes"}, "set"},
		{exitProtocol, []string{"list", "i=85"}, "ListStoredVariables"},
		{exitProtocol, []string{"list", "i=999999"}, "browsing i=999999"},
	} {
		out, errOut, err := w.run(t, append(append([]string{"fx", "vars"}, c.args...), "-e", s.url)...)
		if ExitCode(err) != c.code {
			t.Errorf("%v: exit %d (%v), want %d\n%s%s", c.args, ExitCode(err), err, c.code, out, errOut)
			continue
		}
		wantContains(t, errOut, c.want)
	}
}

func TestStoredVariables(t *testing.T) {
	got := storedVariables([]*uafx.NodeIDValuePair{nil, {}, {Key: &uafx.NodeIDArray{Node: ua.NewNumericNodeID(0, id.ObjectsFolder), ArrayIndex: []uint32{2}}}})
	if len(got) != 1 || got[0].NodeID != "i=85" || !slices.Equal(got[0].ArrayIndex, []uint32{2}) || got[0].Value != nil {
		t.Errorf("%+v", got)
	}
	if text := storedNode(got[0]); text != "i=85[2]" {
		t.Errorf("text: %q", text)
	}
	if got := storeResults(ua.StatusUncertain, nil, 2); !slices.Equal(got, []ua.StatusCode{ua.StatusUncertain, ua.StatusUncertain}) {
		t.Errorf("no results: %v", got)
	}
	if got := storeResults(ua.StatusOK, []ua.StatusCode{ua.StatusBad}, 1); got[0] != ua.StatusBad {
		t.Errorf("results: %v", got)
	}
}
