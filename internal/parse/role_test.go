// SPDX-License-Identifier: MIT

package parse

import (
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
