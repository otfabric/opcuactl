// SPDX-License-Identifier: MIT

package opcuactl

import (
	"slices"
	"testing"

	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/model"
)

// rolePermissions is the value of a RolePermissions attribute.
func rolePermissions(perms ...*ua.RolePermissionType) *ua.DataValue {
	eos := make([]*ua.ExtensionObject, len(perms))
	for i, p := range perms {
		eos[i] = ua.NewExtensionObject(p)
	}
	return server.DataValueFromValue(eos)
}

func TestE2E_Permissions(t *testing.T) {
	s, admin := adminServer(t)
	n := s.srv.Node(ua.MustParseNodeID(s.node("Int32")))
	custom := ua.MustParseNodeID(s.node("Double"))
	set := func(attr ua.AttributeID, v *ua.DataValue) {
		t.Helper()
		if err := n.SetAttribute(attr, v); err != nil {
			t.Fatal(err)
		}
	}
	all := ua.PermissionTypeBrowse | ua.PermissionTypeRead | ua.PermissionTypeReadRolePermissions
	set(ua.AttributeIDRolePermissions, rolePermissions(
		&ua.RolePermissionType{RoleID: ua.RoleSecurityAdmin.NodeID(), Permissions: all},
		&ua.RolePermissionType{RoleID: ua.RoleAnonymous.NodeID(), Permissions: ua.PermissionTypeBrowse},
		&ua.RolePermissionType{RoleID: custom, Permissions: ua.PermissionTypeCall},
	))
	set(ua.AttributeIDAccessRestrictions, server.DataValueFromValue(uint16(ua.AccessRestrictionTypeSigningRequired)))

	got := runJSON[[]model.NodePermissions](t, append([]string{"get", "permissions", "-n", s.node("Int32")}, admin...)...)
	if len(got) != 1 || len(got[0].RolePermissions) != 3 || got[0].RolePermissionsStatus != "Good" {
		t.Fatalf("permissions = %+v", got)
	}
	p := got[0].RolePermissions
	if p[0].Role != "SecurityAdmin" || !slices.Equal(p[0].Permissions, []string{"Browse", "ReadRolePermissions", "Read"}) || p[1].Role != "Anonymous" || p[2].Role != "Double" {
		t.Errorf("roles = %+v", p)
	}
	if !slices.Equal(got[0].AccessRestrictions, []string{"SigningRequired"}) || len(got[0].UserRolePermissions) == 0 {
		t.Errorf("permissions = %+v", got[0])
	}
	wantContains(t, mustRun(t, append([]string{"get", "permissions", "-n", s.node("Int32"), "-n", s.node("Double")}, admin...)...),
		"ATTRIBUTE", "SecurityAdmin", "Browse ReadRolePermissions Read", "SigningRequired", "BadAttributeIDInvalid")

	refused(t, exitUsage, append([]string{"get", "permissions"}, admin...), "--node")
	refused(t, exitUsage, append([]string{"get", "permissions", "-n", "x"}, admin...))
	refused(t, exitProtocol, append([]string{"get", "permissions", "-n", "ns=1;s=nothing"}, admin...), "BadNodeIDUnknown")
}

func TestE2E_NamespaceMetadata(t *testing.T) {
	s := startServer(t)
	mustNil(t, s.srv.SetNamespaceDefaults(s.ns.Name(), server.NamespaceDefaults{
		RolePermissions: []*ua.RolePermissionType{{RoleID: ua.RoleAnonymous.NodeID(), Permissions: ua.PermissionTypeBrowse | ua.PermissionTypeRead}},
	}))
	got := runJSON[[]model.NamespaceEntry](t, "find", "namespace", "-e", s.url, "--metadata")
	if got[0].Metadata == nil || got[0].Metadata.Version == "" || got[0].Metadata.PublicationDate == "" {
		t.Errorf("namespace 0 = %+v", got[0])
	}
	m := got[s.ns.ID()].Metadata
	if m == nil || len(m.DefaultUserRolePermissions) != 1 || m.DefaultUserRolePermissions[0].Role != "Anonymous" {
		t.Errorf("namespace %d = %+v", s.ns.ID(), m)
	}
	wantContains(t, mustRun(t, "find", "namespace", "-e", s.url, "--metadata"), "DEFAULT PERMISSIONS", "Anonymous: Browse Read")
	if got := runJSON[[]model.NamespaceEntry](t, "find", "namespace", "-e", s.url); got[0].Metadata != nil {
		t.Errorf("metadata without --metadata: %+v", got[0])
	}
}

func mustNil(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
