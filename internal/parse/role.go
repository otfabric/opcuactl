// SPDX-License-Identifier: MIT

package parse

import (
	"fmt"
	"strings"

	"github.com/otfabric/go-opcua/ua"
)

// IdentityCriteria are the criteria types of identity mapping rules (Part 18
// §4.4.4) with the names the command line uses; Value tells whether the rule
// has a criteria.
var IdentityCriteria = []struct {
	Name  string
	Type  ua.IdentityCriteriaType
	Value bool
}{
	{"user", ua.IdentityCriteriaTypeUserName, true},
	{"thumbprint", ua.IdentityCriteriaTypeThumbprint, true},
	{"role", ua.IdentityCriteriaTypeRole, true},
	{"group", ua.IdentityCriteriaTypeGroupID, true},
	{"anonymous", ua.IdentityCriteriaTypeAnonymous, false},
	{"authenticated", ua.IdentityCriteriaTypeAuthenticatedUser, false},
	{"application", ua.IdentityCriteriaTypeApplication, true},
	{"x509", ua.IdentityCriteriaTypeX509Subject, true},
	{"trusted-application", ua.IdentityCriteriaTypeTrustedApplication, false},
}

// IdentityRule parses an identity mapping rule: user:NAME, thumbprint:HEX,
// role:NODEID, group:ID, anonymous, authenticated, application:URI,
// x509:SUBJECT or trusted-application.
func IdentityRule(s string) (*ua.IdentityMappingRuleType, error) {
	name, value, _ := strings.Cut(s, ":")
	for _, c := range IdentityCriteria {
		if !strings.EqualFold(name, c.Name) {
			continue
		}
		switch {
		case c.Value && value == "":
			return nil, fmt.Errorf("%q needs a value (%s:...)", s, c.Name)
		case !c.Value && value != "":
			return nil, fmt.Errorf("%q: %s has no value", s, c.Name)
		}
		return &ua.IdentityMappingRuleType{CriteriaType: c.Type, Criteria: value}, nil
	}
	return nil, fmt.Errorf("unknown identity %q (user:NAME|thumbprint:HEX|role:NODEID|group:ID|anonymous|authenticated|application:URI|x509:SUBJECT|trusted-application)", s)
}

// IdentityCriteriaName returns the name of a criteria type on the command
// line.
func IdentityCriteriaName(t ua.IdentityCriteriaType) string {
	for _, c := range IdentityCriteria {
		if c.Type == t {
			return c.Name
		}
	}
	return t.String()
}

// RoleEndpoint parses an endpoint of a role: URL[,MODE[,POLICY[,TRANSPORT]]].
// What is left out is not compared with the endpoint of a session.
func RoleEndpoint(s string) (*ua.EndpointType, error) {
	f := strings.Split(s, ",")
	if f[0] == "" || len(f) > 4 {
		return nil, fmt.Errorf("invalid endpoint %q (URL[,MODE[,POLICY[,TRANSPORT-PROFILE-URI]]])", s)
	}
	ep := &ua.EndpointType{EndpointURL: f[0]}
	if len(f) > 1 && f[1] != "" {
		if ep.SecurityMode = ua.MessageSecurityModeFromString(f[1]); ep.SecurityMode == ua.MessageSecurityModeInvalid {
			return nil, fmt.Errorf("invalid security mode %q in %q (None|Sign|SignAndEncrypt)", f[1], s)
		}
	}
	if len(f) > 2 && f[2] != "" {
		ep.SecurityPolicyURI = ua.FormatSecurityPolicyURI(f[2])
	}
	if len(f) > 3 {
		ep.TransportProfileURI = f[3]
	}
	return ep, nil
}
