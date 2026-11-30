// SPDX-License-Identifier: MIT

package model

// Change is the result of one change of the address space or the
// configuration of a server.
type Change struct {
	Action string `json:"action"`
	// Target is what was changed: a node, a role, a file, a key.
	Target string `json:"target"`
	// NodeID is the node the change created, if any.
	NodeID     string `json:"nodeId,omitempty"`
	Status     string `json:"status"`
	StatusCode uint32 `json:"statusCode"`
}

// Role is a role of the RoleSet of a server (Part 18 §4.4.1).
type Role struct {
	NodeID              string         `json:"nodeId"`
	Name                string         `json:"name"`
	Identities          []IdentityRule `json:"identities"`
	Applications        []string       `json:"applications"`
	ApplicationsExclude bool           `json:"applicationsExclude"`
	Endpoints           []RoleEndpoint `json:"endpoints"`
	EndpointsExclude    bool           `json:"endpointsExclude"`
	CustomConfiguration bool           `json:"customConfiguration"`
}

// IdentityRule is an identity mapping rule of a role (Part 18 §4.4.3).
type IdentityRule struct {
	CriteriaType string `json:"criteriaType"`
	Criteria     string `json:"criteria"`
}

// RoleEndpoint is an endpoint of a role (Part 18 §4.4.2).
type RoleEndpoint struct {
	EndpointURL      string `json:"endpointUrl"`
	SecurityMode     string `json:"securityMode,omitempty"`
	SecurityPolicy   string `json:"securityPolicy,omitempty"`
	TransportProfile string `json:"transportProfile,omitempty"`
}

// File is a file or directory of OPC UA file transfer (Part 20). Size is set
// for a file only.
type File struct {
	Path         string  `json:"path"`
	NodeID       string  `json:"nodeId"`
	Directory    bool    `json:"directory"`
	Size         *uint64 `json:"size,omitempty"`
	Writable     bool    `json:"writable,omitempty"`
	UserWritable bool    `json:"userWritable,omitempty"`
	OpenCount    uint16  `json:"openCount,omitempty"`
	MimeType     string  `json:"mimeType,omitempty"`
	Modified     string  `json:"modified,omitempty"`
}

// View is a view of the address space of a server.
type View struct {
	NodeID          string `json:"nodeId"`
	BrowseName      string `json:"browseName"`
	DisplayName     string `json:"displayName"`
	ContainsNoLoops bool   `json:"containsNoLoops"`
}

// Annotation is an annotation in the history of a node (Part 11 §6.6.6).
type Annotation struct {
	NodeID         string `json:"nodeId"`
	Time           string `json:"time"`
	Message        string `json:"message,omitempty"`
	UserName       string `json:"userName,omitempty"`
	AnnotationTime string `json:"annotationTime,omitempty"`
	Status         string `json:"status"`
	StatusCode     uint32 `json:"statusCode"`
}

// HistoryCapability is a history capability of a server, one of its
// aggregate functions, or a setting of the history of a node.
type HistoryCapability struct {
	Source string `json:"source"`
	Name   string `json:"name"`
	Value  any    `json:"value"`
}

// RolePermission is what a role may do with a node.
type RolePermission struct {
	Role        string   `json:"role"`
	RoleID      string   `json:"roleId"`
	Permissions []string `json:"permissions"`
}

// NodePermissions is who may do what with a node (Part 3 §5.2.9 to §5.2.11).
// A status tells why the server did not give an attribute.
type NodePermissions struct {
	NodeID                    string           `json:"nodeId"`
	RolePermissions           []RolePermission `json:"rolePermissions"`
	RolePermissionsStatus     string           `json:"rolePermissionsStatus"`
	UserRolePermissions       []RolePermission `json:"userRolePermissions"`
	UserRolePermissionsStatus string           `json:"userRolePermissionsStatus"`
	AccessRestrictions        []string         `json:"accessRestrictions"`
	AccessRestrictionsStatus  string           `json:"accessRestrictionsStatus"`
}

// NamespaceMetadata is the metadata of a namespace (Part 5 §6.3.13).
type NamespaceMetadata struct {
	NodeID                     string           `json:"nodeId"`
	Version                    string           `json:"version,omitempty"`
	PublicationDate            string           `json:"publicationDate,omitempty"`
	ModelVersion               string           `json:"modelVersion,omitempty"`
	Subset                     bool             `json:"subset"`
	DefaultRolePermissions     []RolePermission `json:"defaultRolePermissions,omitempty"`
	DefaultUserRolePermissions []RolePermission `json:"defaultUserRolePermissions,omitempty"`
	DefaultAccessRestrictions  []string         `json:"defaultAccessRestrictions,omitempty"`
}

// DiscoveryChange is what a discovery watch saw: a server or an endpoint that
// is there at first (initial), new, added or removed.
type DiscoveryChange struct {
	Timestamp string            `json:"timestamp"`
	Change    string            `json:"change"`
	Server    *DiscoveredServer `json:"server,omitempty"`
	Endpoint  *Endpoint         `json:"endpoint,omitempty"`
}

// WatchedValue is a value of monitor watch. Read tells that it was read,
// because the server has no subscriptions.
type WatchedValue struct {
	Timestamp       string `json:"timestamp"`
	NodeID          string `json:"nodeId"`
	Value           any    `json:"value"`
	Type            string `json:"type,omitempty"`
	Status          string `json:"status"`
	StatusCode      uint32 `json:"statusCode"`
	SourceTimestamp string `json:"sourceTimestamp,omitempty"`
	ServerTimestamp string `json:"serverTimestamp,omitempty"`
	Read            bool   `json:"read"`
}

// ServerState is a state of the server.
type ServerState struct {
	Timestamp           string  `json:"timestamp"`
	State               string  `json:"state"`
	CurrentTime         string  `json:"currentTime"`
	SecondsTillShutdown *uint32 `json:"secondsTillShutdown,omitempty"`
	ShutdownReason      string  `json:"shutdownReason,omitempty"`
	EstimatedReturnTime string  `json:"estimatedReturnTime,omitempty"`
}

// KeyCredential is a credential a server uses for a resource (Part 12 §8.6).
// The secret cannot be read.
type KeyCredential struct {
	NodeID        string   `json:"nodeId"`
	Name          string   `json:"name"`
	ResourceURI   string   `json:"resourceUri"`
	ProfileURI    string   `json:"profileUri"`
	EndpointURLs  []string `json:"endpointUrls"`
	ServiceStatus string   `json:"serviceStatus,omitempty"`
}

// LogRecord is a record of a LogObject (Part 26 §5).
type LogRecord struct {
	Time       string         `json:"time"`
	Severity   uint16         `json:"severity"`
	Message    string         `json:"message"`
	EventType  string         `json:"eventType,omitempty"`
	SourceNode string         `json:"sourceNode,omitempty"`
	SourceName string         `json:"sourceName,omitempty"`
	TraceID    string         `json:"traceId,omitempty"`
	SpanID     string         `json:"spanId,omitempty"`
	Data       map[string]any `json:"data,omitempty"`
}
