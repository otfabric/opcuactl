// SPDX-License-Identifier: MIT

package opcuactl

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/model"
)

// adminServer starts a server with a SignAndEncrypt endpoint whose sessions
// have the SecurityAdmin role, and returns it with the arguments to connect.
func adminServer(t *testing.T, opts ...server.Option) (*testServer, []string) {
	t.Helper()
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	s := secureServer(t, srvID.der, srvID, append([]server.Option{trusting(cli), withRoles(ua.RoleSecurityAdmin, ua.RoleConfigureAdmin)}, opts...)...)
	return s, []string{"-e", s.url, "--security-policy", "Basic256Sha256", "--security-mode", "SignAndEncrypt",
		"--cert", cli.certFile, "--key", cli.keyFile, "--trusted-cert", srvID.certFile}
}

func TestE2E_Roles(t *testing.T) {
	s, admin := adminServer(t, server.WithRoleManagement(server.RoleManagement{}))
	run := func(args ...string) string { t.Helper(); return mustRun(t, append(args, admin...)...) }
	show := func(name string) model.Role {
		t.Helper()
		var m model.Role
		if err := json.Unmarshal([]byte(run("roles", "show", name, "--format", "json")), &m); err != nil {
			t.Fatal(err)
		}
		return m
	}
	fail := func(code int, args []string, want ...string) {
		t.Helper()
		refused(t, code, append(args, admin...), want...)
	}

	wantContains(t, run("roles", "list"), "ROLE", "Operator", "SecurityAdmin", "Anonymous")
	if names := strings.Fields(run("roles", "list", "-q")); !slices.Contains(names, "Observer") {
		t.Errorf("names = %v", names)
	}
	var all []model.Role
	if err := json.Unmarshal([]byte(run("roles", "list", "--format", "json")), &all); err != nil || len(all) < 8 {
		t.Errorf("%d roles, %v", len(all), err)
	}

	// A change needs --yes without a terminal, and a yes with one.
	fail(exitSafety, []string{"roles", "grant", "Operator", "--identity", "user:joe"}, "--yes")
	t.Run("declined", func(t *testing.T) {
		answerPrompt(t, "n")
		if _, errOut, err := runCLI(t, append([]string{"roles", "grant", "Operator", "--identity", "user:joe"}, admin...)...); err != nil {
			t.Errorf("declined: %v\n%s", err, errOut)
		}
	})
	if m := show("Operator"); len(m.Identities) != 0 {
		t.Errorf("a declined change was made: %+v", m)
	}

	const ep = "opc.tcp://plc:4840,Sign,Basic256Sha256"
	out := run("roles", "grant", "Operator", "--identity", "user:joe", "--identity", "authenticated", "--application", "urn:plant:hmi", "--role-endpoint", ep, "--yes")
	wantContains(t, out, "grant", "user:joe", "Good")
	m := show("Operator")
	if len(m.Identities) != 2 || m.Identities[0] != (model.IdentityRule{CriteriaType: "user", Criteria: "joe"}) ||
		!slices.Equal(m.Applications, []string{"urn:plant:hmi"}) || len(m.Endpoints) != 1 || m.Endpoints[0].SecurityMode != "Sign" || m.Endpoints[0].SecurityPolicy != "Basic256Sha256" {
		t.Errorf("Operator = %+v", m)
	}
	wantContains(t, run("roles", "show", "Operator"), "user:joe, authenticated", "urn:plant:hmi", "opc.tcp://plc:4840 Sign Basic256Sha256")
	wantContains(t, run("roles", "show", m.NodeID), m.NodeID)

	was := m.ApplicationsExclude
	run("roles", "set", "Operator", "--applications-exclude=true", "--endpoints-exclude=true", "--yes")
	if m = show("Operator"); !m.ApplicationsExclude || !m.EndpointsExclude {
		t.Errorf("exclude lists = %+v (before: %t)", m, was)
	}
	wantContains(t, run("roles", "list"), "not urn:plant:hmi")

	fail(exitProtocol, []string{"roles", "grant", "Operator", "--identity", "anonymous", "--identity", "user:joe", "--yes"}, "grant user:joe")
	run("roles", "revoke", "Operator", "--identity", "user:joe", "--application", "urn:plant:hmi", "--role-endpoint", ep, "--yes")
	if m = show("Operator"); len(m.Identities) != 2 || len(m.Applications) != 0 || len(m.Endpoints) != 0 {
		t.Errorf("after revoke: %+v", m)
	}
	fail(exitProtocol, []string{"roles", "revoke", "Operator", "--identity", "user:joe", "--yes"}, "revoke user:joe")

	var added []model.Change
	if err := json.Unmarshal([]byte(run("roles", "add", "Maintenance", "--namespace-uri", testNamespace, "--yes", "--format", "json")), &added); err != nil || len(added) != 1 || added[0].NodeID == "" {
		t.Fatalf("added = %+v, %v", added, err)
	}
	if m = show("Maintenance"); m.NodeID != added[0].NodeID {
		t.Errorf("Maintenance = %+v", m)
	}
	fail(exitProtocol, []string{"roles", "add", "Maintenance", "--namespace-uri", testNamespace, "--yes"}, "AddRole")
	run("roles", "remove", "Maintenance", "--yes")
	fail(exitInvalidInput, []string{"roles", "show", "Maintenance"}, "no role", "Operator")
	fail(exitInvalidInput, []string{"roles", "remove", "Maintenance", "--yes"}, "no role")
	fail(exitProtocol, []string{"roles", "remove", "i=85", "--yes"}, "RemoveRole")
	for _, c := range [][]string{{"grant", "Operator", "--identity", "user:x"}, {"set", "Operator", "--endpoints-exclude"}} {
		c = append([]string{"roles"}, c...)
		c[2] = "Nobody"
		fail(exitInvalidInput, append(c, "--yes"), "no role")
	}

	fail(exitUsage, []string{"roles", "grant", "Operator", "--identity", "joe", "--yes"}, "unknown identity")
	fail(exitUsage, []string{"roles", "grant", "Operator", "--role-endpoint", "u,v", "--yes"}, "--role-endpoint")
	fail(exitUsage, []string{"roles", "grant", "Operator", "--yes"}, "nothing to add")
	fail(exitUsage, []string{"roles", "set", "Operator", "--yes"}, "nothing to set")
	for _, c := range [][]string{{"add", "x"}, {"remove", "x"}, {"set", "x", "--endpoints-exclude"}} {
		fail(exitSafety, append([]string{"roles"}, c...), "--yes")
	}

	// Without the SecurityAdmin role, and over a channel that is not encrypted.
	refused(t, exitProtocol, []string{"roles", "list", "-e", s.url}, "encrypted channel")
	plain := startServer(t)
	for _, c := range [][]string{{"list"}, {"show", "Operator"}, {"add", "x", "--yes"}, {"remove", "i=15680", "--yes"},
		{"set", "i=15680", "--applications-exclude", "--yes"}, {"set", "i=15680", "--endpoints-exclude", "--yes"}} {
		if _, _, err := runCLI(t, append(append([]string{"roles"}, c...), "-e", plain.url)...); err == nil {
			t.Errorf("roles %v succeeded on a server without role management", c)
		}
	}
}
