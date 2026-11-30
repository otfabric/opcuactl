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
