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
