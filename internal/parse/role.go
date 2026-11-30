// SPDX-License-Identifier: MIT

package parse

import (
	"encoding/json"
	"errors"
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

// rolePermission is an element of RolePermissions, as get permissions --format
// json prints it, or as the UA JSON encoding of a RolePermissionType.
type rolePermission struct {
	Role        string          `json:"role"`
	RoleID      string          `json:"roleId"`
	Permissions json.RawMessage `json:"permissions"`
}

// RolePermissions parses the value of the RolePermissions Attribute (Part 3
// §5.2.9): a JSON array of {"roleId": NodeId, "permissions": [names]}, with
// "role", the name of a well-known role, instead of roleId, and the bits of
// the PermissionType as a number instead of names.
func RolePermissions(s string) ([]*ua.ExtensionObject, error) {
	var list []rolePermission
	dec := json.NewDecoder(strings.NewReader(s))
	dec.DisallowUnknownFields()
	err := dec.Decode(&list)
	if err == nil && (list == nil || dec.More()) {
		err = errors.New("not one array")
	}
	if err != nil {
		return nil, fmt.Errorf("want a JSON array of {\"role\": ..., \"permissions\": [...]}: %w", err)
	}
	out := []*ua.ExtensionObject{}
	for i, r := range list {
		role, err := r.role()
		if err != nil {
			return nil, fmt.Errorf("element %d: %w", i, err)
		}
		bits, err := permissionBits(r.Permissions)
		if err != nil {
			return nil, fmt.Errorf("element %d: %w", i, err)
		}
		out = append(out, ua.NewExtensionObject(&ua.RolePermissionType{RoleID: role, Permissions: bits}))
	}
	return out, nil
}

func (r rolePermission) role() (*ua.NodeID, error) {
	if r.RoleID != "" {
		n, err := ua.ParseNodeID(r.RoleID)
		if err != nil {
			return nil, fmt.Errorf("roleId %q: %w", r.RoleID, err)
		}
		return n, nil
	}
	if n, ok := ua.StandardNodeID("WellKnownRole_" + r.Role); ok {
		return n, nil
	}
	return nil, fmt.Errorf("%q is not a well-known role: give the roleId", r.Role)
}

// permissionBits parses the permissions of a role: names, or a number.
func permissionBits(raw json.RawMessage) (ua.PermissionType, error) {
	var bits uint32
	if json.Unmarshal(raw, &bits) == nil && string(raw) != "null" {
		return ua.PermissionType(bits), nil
	}
	var names []string
	if err := json.Unmarshal(raw, &names); err != nil || names == nil {
		return 0, errors.New("permissions: want an array of names, or a number")
	}
	var p ua.PermissionType
	for _, name := range names {
		bit, ok := permissionBit(name)
		if !ok {
			return 0, fmt.Errorf("permissions: unknown permission %q", name)
		}
		p |= bit
	}
	return p, nil
}

func permissionBit(name string) (ua.PermissionType, bool) {
	for bit := ua.PermissionTypeBrowse; bit <= ua.PermissionTypeAddNode; bit <<= 1 {
		if strings.EqualFold(strings.TrimPrefix(bit.String(), "PermissionType"), name) {
			return bit, true
		}
	}
	return 0, false
}
