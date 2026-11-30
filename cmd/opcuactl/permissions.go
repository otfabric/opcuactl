// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/otfabric/go-opcua"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

// permissionNames returns the names of the bits of a PermissionType.
func permissionNames(p ua.PermissionType) []string {
	out := []string{}
	for bit := ua.PermissionTypeBrowse; bit <= ua.PermissionTypeAddNode; bit <<= 1 {
		if p&bit != 0 {
			out = append(out, strings.TrimPrefix(bit.String(), "PermissionType"))
		}
	}
	return out
}

// restrictionNames returns the names of the bits of an AccessRestrictionType.
func restrictionNames(r ua.AccessRestrictionType) []string {
	out := []string{}
	for bit := ua.AccessRestrictionTypeSigningRequired; bit <= ua.AccessRestrictionTypeApplyRestrictionsToBrowse; bit <<= 1 {
		if r&bit != 0 {
			out = append(out, strings.TrimPrefix(bit.String(), "AccessRestrictionType"))
		}
	}
	return out
}

// roleNames names roles: the well-known ones, and those of the server by
// their BrowseName.
type roleNames struct {
	c     *opcua.Client
	names map[string]string
}

func (r *roleNames) name(ctx context.Context, n *ua.NodeID) string {
	if n == nil || n.Namespace() == 0 && n.IntID() == 0 {
		return ""
	}
	if name := wellKnownRole(n); name != "" {
		return name
	}
	key := n.String()
	if name, ok := r.names[key]; ok {
		return name
	}
	name := key
	if q, err := r.c.Node(n).BrowseName(ctx); err == nil && q != nil {
		name = q.Name
	}
	r.names[key] = name
	return name
}

// wellKnownRole is the name of a well-known role (Part 3 §4.9.2), empty for
// another one.
func wellKnownRole(n *ua.NodeID) string {
	if n.Namespace() == 0 {
		if name, ok := strings.CutPrefix(id.Name(n.IntID()), "WellKnownRole_"); ok {
			return name
		}
	}
	return ""
}

// roleOf returns the RolePermissionType of an ExtensionObject.
func roleOf(eo *ua.ExtensionObject) (*ua.RolePermissionType, bool) {
	if eo == nil {
		return nil, false
	}
	p, ok := eo.Value.(*ua.RolePermissionType)
	return p, ok && p.RoleID != nil
}

// permissions returns the role permissions of a value, nil when it holds
// none.
func (r *roleNames) permissions(ctx context.Context, v *ua.Variant) []model.RolePermission {
	if v == nil {
		return nil
	}
	list, ok := v.Value().([]*ua.ExtensionObject)
	if !ok {
		return nil
	}
	out := []model.RolePermission{}
	for _, eo := range list {
		if p, ok := roleOf(eo); ok {
			out = append(out, model.RolePermission{Role: r.name(ctx, p.RoleID), RoleID: p.RoleID.String(), Permissions: permissionNames(p.Permissions)})
		}
	}
	return out
}

// restrictions returns the access restrictions of a value, nil when it holds
// none.
func restrictions(v *ua.Variant) []string {
	if v == nil {
		return nil
	}
	n, ok := v.Value().(uint16)
	if !ok {
		return nil
	}
	return restrictionNames(ua.AccessRestrictionType(n))
}

func newGetPermissionsCmd() *cobra.Command {
	var nodes []string
	cmd := &cobra.Command{
		Use:   "permissions",
		Short: "Get who may do what with a node",
		Long: `Read the RolePermissions, UserRolePermissions and AccessRestrictions of one
or more nodes (OPC 10000-3 §5.2.9 to §5.2.11): what each role may do, what the
session may do, and what the secure channel needs.

RolePermissions are often readable for administrators only: STATUS tells. A
node without them follows its namespace (find namespace --metadata).

Examples:
  opcuactl get permissions -e opc.tcp://plc:4840 -n "ns=2;s=Temp"
  opcuactl get permissions -e opc.tcp://plc:4840 -n "ns=2;s=Temp" --auth username --username admin --password-file admin.txt --format json`,
		Args: cobra.NoArgs,
		RunE: func(_ *cobra.Command, _ []string) error {
			if len(nodes) == 0 {
				return exitCodef(exitUsage, "at least one --node is required")
			}
			nodeIDs, err := parse.NodeIDs(nodes)
			if err != nil {
				return exitCode(exitUsage, err)
			}
			return withClient(func(ctx context.Context, c *opcua.Client) error {
				names := &roleNames{c: c, names: map[string]string{}}
				out := make([]model.NodePermissions, 0, len(nodeIDs))
				for _, nid := range nodeIDs {
					p, err := nodePermissions(ctx, c, names, nid)
					if err != nil {
						format.Errf("reading the permissions of %s: %v", nid, err)
						return exitCode(exitProtocol, err)
					}
					out = append(out, p)
				}
				return writePermissions(out)
			})
		},
	}
	cmd.Flags().StringArrayVarP(&nodes, "node", "n", nil, "Node ID (repeatable)")
	return cmd
}

func nodePermissions(ctx context.Context, c *opcua.Client, names *roleNames, nid *ua.NodeID) (model.NodePermissions, error) {
	p := model.NodePermissions{NodeID: nid.String()}
	n := c.Node(nid)
	if _, err := n.NodeClass(ctx); err != nil {
		return p, err
	}
	dvs, err := n.Attributes(ctx, ua.AttributeIDRolePermissions, ua.AttributeIDUserRolePermissions, ua.AttributeIDAccessRestrictions)
	if err != nil {
		return p, err
	}
	status := make([]string, 3)
	values := make([]*ua.Variant, 3)
	for i, dv := range dvs {
		status[i] = dv.Status.Symbol()
		if !isBadStatus(dv.Status) {
			values[i] = dv.Value
		}
	}
	p.RolePermissions = names.permissions(ctx, values[0])
	p.UserRolePermissions = names.permissions(ctx, values[1])
	p.AccessRestrictions = restrictions(values[2])
	p.RolePermissionsStatus, p.UserRolePermissionsStatus, p.AccessRestrictionsStatus = status[0], status[1], status[2]
	return p, nil
}

func writePermissions(list []model.NodePermissions) error {
	if format.ParseFormat(outputFormat) != format.Table {
		return newWriter().Write(list)
	}
	var rows [][]string
	for _, p := range list {
		add := func(attr, status string, perms []model.RolePermission) {
			if len(perms) == 0 {
				rows = append(rows, []string{p.NodeID, attr, "", "", status})
			}
			for _, r := range perms {
				rows = append(rows, []string{p.NodeID, attr, r.Role, strings.Join(r.Permissions, " "), status})
			}
		}
		add("RolePermissions", p.RolePermissionsStatus, p.RolePermissions)
		add("UserRolePermissions", p.UserRolePermissionsStatus, p.UserRolePermissions)
		rows = append(rows, []string{p.NodeID, "AccessRestrictions", "", strings.Join(p.AccessRestrictions, " "), p.AccessRestrictionsStatus})
	}
	return newWriter().WriteTable([]string{"NODE ID", "ATTRIBUTE", "ROLE", "VALUE", "STATUS"}, rows)
}

// namespaceMetadata reads the NamespaceMetadata objects of the server
// (OPC 10000-5 §6.3.13), by URI.
func namespaceMetadata(ctx context.Context, c *opcua.Client) (map[string]*model.NamespaceMetadata, error) {
	out := map[string]*model.NamespaceMetadata{}
	names := &roleNames{c: c, names: map[string]string{}}
	folder := ua.NewNumericNodeID(0, id.ServerNamespaces)
	for ref, err := range usable(c.Node(folder).BrowseAll(ctx, id.HierarchicalReferences, ua.BrowseDirectionForward, ua.NodeClassObject, true)) {
		if err != nil {
			return nil, fmt.Errorf("%s: %w", folder, err)
		}
		props, err := properties(ctx, c, ref.NodeID.NodeID)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", ref.NodeID.NodeID, err)
		}
		uri, _ := propertyValue(props, "NamespaceUri").(string)
		if uri == "" {
			continue
		}
		m := &model.NamespaceMetadata{NodeID: ref.NodeID.NodeID.String()}
		m.Version, _ = propertyValue(props, "NamespaceVersion").(string)
		if t, ok := propertyValue(props, "NamespacePublicationDate").(time.Time); ok {
			m.PublicationDate = model.FormatTimestamp(t)
		}
		m.ModelVersion, _ = propertyValue(props, "ModelVersion").(string)
		m.Subset, _ = propertyValue(props, "IsNamespaceSubset").(bool)
		m.DefaultRolePermissions = names.permissions(ctx, props["DefaultRolePermissions"])
		m.DefaultUserRolePermissions = names.permissions(ctx, props["DefaultUserRolePermissions"])
		m.DefaultAccessRestrictions = restrictions(props["DefaultAccessRestrictions"])
		out[uri] = m
	}
	return out, nil
}

// properties reads the Properties of a node by name; those that cannot be
// read are left out.
func properties(ctx context.Context, c *opcua.Client, n *ua.NodeID) (map[string]*ua.Variant, error) {
	out := map[string]*ua.Variant{}
	for ref, err := range usable(c.Node(n).BrowseAll(ctx, id.HasProperty, ua.BrowseDirectionForward, ua.NodeClassVariable, true)) {
		if err != nil {
			return nil, err
		}
		if dv, err := c.ReadValue(ctx, ref.NodeID.NodeID); err == nil && !isBadStatus(dv.Status) && dv.Value != nil {
			out[ref.BrowseName.Name] = dv.Value
		}
	}
	return out, nil
}

func propertyValue(props map[string]*ua.Variant, name string) any {
	if v := props[name]; v != nil {
		return v.Value()
	}
	return nil
}

// permissionsText is the role permissions in a table cell.
func permissionsText(list []model.RolePermission) string {
	parts := make([]string, len(list))
	for i, p := range list {
		parts[i] = p.Role + ": " + strings.Join(p.Permissions, " ")
	}
	return strings.Join(parts, "; ")
}
