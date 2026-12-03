// SPDX-License-Identifier: MIT

package model

// ServeInfo describes a server started by `opcuactl serve`.
type ServeInfo struct {
	ApplicationURI string `json:"applicationUri"`
	// DemoNamespace is the URI and index of the demo namespace, empty with
	// --no-demo.
	DemoNamespace      string `json:"demoNamespace,omitempty"`
	DemoNamespaceIndex uint16 `json:"demoNamespaceIndex,omitempty"`
	// Namespaces are the namespace URIs of the server, by index.
	Namespaces   []string           `json:"namespaces"`
	Certificates []ServeCertificate `json:"certificates,omitempty"`
	// ClientTrust is the number of trusted client certificates ("2
	// certificate(s)"), "none" when no client is trusted, or "any" when
	// every client application certificate is accepted
	// (--insecure-accept-untrusted-clients).
	ClientTrust string `json:"clientTrust"`
	// Users are the user names the server accepts; Anonymous whether it
	// accepts anonymous sessions.
	Anonymous bool     `json:"anonymous"`
	Users     []string `json:"users,omitempty"`
	// Limits are what clients may open.
	Limits ServeLimits `json:"limits"`
	// LDS is true when the server is a Local Discovery Server (--lds);
	// RegisteredWith are the discovery servers it registers with
	// (--register-with); NodeManagement whether clients may add and
	// delete nodes (--node-management).
	LDS            bool       `json:"lds,omitempty"`
	RegisteredWith []string   `json:"registeredWith,omitempty"`
	NodeManagement bool       `json:"nodeManagement,omitempty"`
	Endpoints      []Endpoint `json:"endpoints"`
}

// ServeLimits are the session and subscription limits of the server.
type ServeLimits struct {
	MaxSessions                int `json:"maxSessions"`
	MaxSubscriptions           int `json:"maxSubscriptions"`
	MaxSubscriptionsPerSession int `json:"maxSubscriptionsPerSession"`
	// MaxOperations is the limit of operations per service call; 0 is none.
	MaxOperations int `json:"maxOperations"`
}

// ServeCertificate is an application instance certificate of the server.
type ServeCertificate struct {
	Thumbprint string `json:"thumbprint"`
	KeyType    string `json:"keyType"`
	Subject    string `json:"subject"`
	NotAfter   string `json:"notAfter"`
	// Generated is true for a self-signed certificate made at start.
	Generated bool `json:"generated"`
	// File is where the certificate was written (--cert-out) or read from.
	File string `json:"file,omitempty"`
}
