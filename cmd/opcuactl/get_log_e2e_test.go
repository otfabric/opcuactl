// SPDX-License-Identifier: MIT

package opcuactl

import (
	"testing"
	"time"

	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uafx/fxserver"
	"github.com/otfabric/opcuactl/internal/model"
)

func TestE2E_GetLog(t *testing.T) {
	s := startFxCMServerLog(t, true, true, &fxserver.LogOptions{MaxReturnRecords: 2}, withRoles(ua.RoleSecurityAdmin))
	log := s.cm.Log()
	at := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
	for i, msg := range []string{"one", "two", "three"} {
		log.Add(ua.LogRecord{
			Time: at.Add(time.Duration(i) * time.Minute), Severity: uint16(100 * (i + 1)), Message: ua.NewLocalizedText(msg),
			EventType: ua.NewNumericNodeID(0, 2041), SourceNode: ua.NewNumericNodeID(0, 2253), SourceName: "cm",
			TraceContext:   &ua.TraceContextDataType{TraceID: ua.NewGUID("72962B91-FA75-4AE6-8D28-B404DC7DAF63"), SpanID: 7},
			AdditionalData: []*ua.NameValuePair{{Name: "Count", Value: ua.MustVariant(int32(i))}},
		})
	}
	read := func(args ...string) []model.LogRecord {
		t.Helper()
		return runJSON[[]model.LogRecord](t, append([]string{"get", "log", "-e", s.url}, args...)...)
	}
	got := read("--connection-manager")
	if len(got) != 3 || got[0].Message != "one" || got[2].Severity != 300 || got[0].SourceName != "cm" || got[0].SourceNode != "i=2253" ||
		got[0].EventType != "i=2041" || got[0].SpanID != "0000000000000007" || got[0].TraceID == "" || got[1].Data["Count"] != float64(1) {
		t.Errorf("records = %+v", got)
	}
	if got = read("--node", log.Node().String(), "--min-severity", "200", "--max-records", "1"); len(got) != 1 || got[0].Message != "three" {
		t.Errorf("--min-severity 200 --max-records 1 = %+v", got)
	}
	if got = read("--connection-manager", "--start", "2026-03-01T12:00:30Z", "--end", "2026-03-01T12:01:30Z"); len(got) != 1 || got[0].Message != "two" {
		t.Errorf("range = %+v", got)
	}
	wantContains(t, mustRun(t, "get", "log", "-e", s.url, "--connection-manager"), "SEVERITY", "three")

	for _, args := range [][]string{
		{}, {"--node", "x"}, {"--node", "i=85", "--connection-manager"}, {"--connection-manager", "--start", "x"},
		{"--connection-manager", "--end", "x"}, {"--connection-manager", "--min-severity", "1001"}, {"--component", "x"},
	} {
		refused(t, exitUsage, append([]string{"get", "log", "-e", s.url}, args...))
	}
	refused(t, exitProtocol, []string{"get", "log", "-e", s.url, "--component", "i=85"}, "finding the log")
	refused(t, exitProtocol, []string{"get", "log", "-e", s.url, "--node", "i=85"}, "reading the log")
	anyone := startFxCMServerLog(t, true, true, &fxserver.LogOptions{})
	refused(t, exitPermission, []string{"get", "log", "-e", anyone.url, "--connection-manager"}, "reading the log", "ConnectionAdmin")
}
