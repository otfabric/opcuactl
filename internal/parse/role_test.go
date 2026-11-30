// SPDX-License-Identifier: MIT

package parse

import (
	"strings"
	"testing"

	"github.com/otfabric/go-opcua/ua"
)

func TestIdentityRule(t *testing.T) {
	for s, want := range map[string]ua.IdentityMappingRuleType{
		"user:joe":            {CriteriaType: ua.IdentityCriteriaTypeUserName, Criteria: "joe"},
		"USER:a:b":            {CriteriaType: ua.IdentityCriteriaTypeUserName, Criteria: "a:b"},
		"x509:CN=joe/O=Plant": {CriteriaType: ua.IdentityCriteriaTypeX509Subject, Criteria: "CN=joe/O=Plant"},
		"anonymous":           {CriteriaType: ua.IdentityCriteriaTypeAnonymous},
		"trusted-application": {CriteriaType: ua.IdentityCriteriaTypeTrustedApplication},
	} {
		got, err := IdentityRule(s)
		if err != nil || *got != want {
			t.Errorf("%s: %+v, %v", s, got, err)
			continue
		}
		if name := IdentityCriteriaName(got.CriteriaType); name == "" || name == got.CriteriaType.String() {
			t.Errorf("%s: name %q", s, name)
		}
	}
	for _, s := range []string{"", "joe", "user", "user:", "anonymous:x", "nobody:x"} {
		if _, err := IdentityRule(s); err == nil {
			t.Errorf("%q was accepted", s)
		}
	}
	if got := IdentityCriteriaName(99); got == "" {
		t.Error("no name for an unknown criteria type")
	}
}

func TestRoleEndpoint(t *testing.T) {
	ep, err := RoleEndpoint("opc.tcp://h:4840,Sign,Basic256Sha256," + ua.TransportProfileUATCP)
	if err != nil || ep.EndpointURL != "opc.tcp://h:4840" || ep.SecurityMode != ua.MessageSecurityModeSign ||
		ep.SecurityPolicyURI != ua.SecurityPolicyURIBasic256Sha256 || ep.TransportProfileURI != ua.TransportProfileUATCP {
		t.Errorf("%+v, %v", ep, err)
	}
	if ep, err = RoleEndpoint("opc.tcp://h:4840,,"); err != nil || ep.SecurityMode != 0 || ep.SecurityPolicyURI != "" {
		t.Errorf("%+v, %v", ep, err)
	}
	for _, s := range []string{"", ",Sign", "a,b", "a,Sign,b,c,d"} {
		if _, err := RoleEndpoint(s); err == nil {
			t.Errorf("%q was accepted", s)
		}
	}
}

func TestRolePermissions(t *testing.T) {
	got, err := RolePermissions(`[
		{"role":"Operator","roleId":"i=15680","permissions":["Browse","read"]},
		{"role":"Observer","permissions":[]},
		{"RoleId":"ns=2;s=Mine","Permissions":33}]`)
	if err != nil {
		t.Fatal(err)
	}
	for i, want := range []ua.RolePermissionType{
		{RoleID: ua.NewNumericNodeID(0, 15680), Permissions: ua.PermissionTypeBrowse | ua.PermissionTypeRead},
		{RoleID: ua.NewNumericNodeID(0, 15668)},
		{RoleID: ua.NewStringNodeID(2, "Mine"), Permissions: ua.PermissionTypeBrowse | ua.PermissionTypeRead},
	} {
		p := got[i].Value.(*ua.RolePermissionType)
		if !p.RoleID.Equal(want.RoleID) || p.Permissions != want.Permissions {
			t.Errorf("%d: %v %v, want %v %v", i, p.RoleID, p.Permissions, want.RoleID, want.Permissions)
		}
	}
	if got, err := RolePermissions("[]"); err != nil || got == nil || len(got) != 0 {
		t.Errorf("[]: %v, %v", got, err)
	}
	for in, want := range map[string]string{
		"":                                      "JSON array",
		"null":                                  "not one array",
		"[] 1":                                  "not one array",
		`[{"role":"Operator","permission":[]}]`: "unknown field",
		`[{"role":"Operator"}]`:                 "element 0: permissions: want",
		`[{"role":"Operator","permissions":null}]`:          "permissions: want",
		`[{"role":"Operator","permissions":["Fly"]}]`:       `unknown permission "Fly"`,
		`[{"role":"Nobody","permissions":[]}]`:              "not a well-known role",
		`[{"roleId":"ns=x;i=1","permissions":[]}]`:          `roleId "ns=x;i=1"`,
		`[{"role":"Operator","permissions":"Browse|Read"}]`: "array of names",
	} {
		if _, err := RolePermissions(in); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: %v, want %q", in, err, want)
		}
	}
}
