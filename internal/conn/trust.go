// SPDX-License-Identifier: MIT

package conn

import (
	"crypto/sha256"
	"crypto/x509"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/otfabric/go-opcua"
	uaerrors "github.com/otfabric/go-opcua/errors"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/pki"
)

// The answers of --on-untrusted to a server certificate that is valid but
// not trusted.
const (
	OnUntrustedReject = "reject"
	OnUntrustedAsk    = "ask"
	OnUntrustedAccept = "accept-valid"
)

// HasTrustList reports whether a trust list with revocation lists is
// configured (--trust-list, --issuer-cert, --crl). Without one the trusted
// certificates alone decide, as opcua.TrustedCertificates does.
func (cfg *Config) HasTrustList() bool {
	return cfg.TrustListDir != "" || len(cfg.IssuerCertFiles) > 0 || len(cfg.CRLFiles) > 0
}

// ValidateTrust checks the flags of the trust list against each other, and
// that its files can be read. trusted is set where the trusted certificates
// alone make a trust list, as for the clients of serve.
func (cfg *Config) ValidateTrust(trusted bool) error {
	switch cfg.OnUntrusted {
	case "", OnUntrustedReject, OnUntrustedAsk, OnUntrustedAccept:
	default:
		return fmt.Errorf("invalid --on-untrusted %q (reject|ask|accept-valid)", cfg.OnUntrusted)
	}
	if (cfg.SuppressRevocationUnknown || cfg.SuppressIssuerRevocationUnknown) && !cfg.HasTrustList() && !trusted {
		return fmt.Errorf("--suppress-revocation-unknown and --suppress-issuer-revocation-unknown need --trust-list, --issuer-cert or --crl: CRLs are only checked with these")
	}
	for _, p := range cfg.AllowObsoletePolicies {
		if !ua.IsObsoleteSecurityPolicy(ua.FormatSecurityPolicyURI(p)) {
			return fmt.Errorf("invalid --allow-obsolete-policy %q (Basic128Rsa15|Basic256)", p)
		}
	}
	if cfg.CreateCert && (cfg.CertFile == "" || cfg.KeyFile == "") {
		return fmt.Errorf("--create-cert needs --cert and --key, the files to create")
	}
	if len(cfg.CertIssuerFiles) > 0 && (cfg.CertFile == "" || cfg.CreateCert) {
		return fmt.Errorf("--cert-issuer needs a --cert that a CA issued (not --create-cert)")
	}
	if cfg.HasTrustList() {
		if _, err := cfg.TrustList(); err != nil {
			return err
		}
	}
	return nil
}

// trustOptions returns the options about the server certificate.
func (cfg *Config) trustOptions() ([]opcua.Option, error) {
	var opts []opcua.Option
	if len(cfg.TrustedCertFiles) > 0 {
		trusted, err := loadTrustedCertificates(cfg.TrustedCertFiles)
		if err != nil {
			return nil, err
		}
		opts = append(opts, opcua.TrustedCertificates(trusted...))
	}
	if cfg.HasTrustList() {
		tl, err := cfg.TrustList()
		if err != nil {
			return nil, err
		}
		opts = append(opts, opcua.TrustList(tl))
		if suppress := cfg.TrustListValidation(); suppress != 0 {
			opts = append(opts, opcua.TrustListValidation(suppress))
		}
	}
	switch {
	case cfg.InsecureSkipVerify:
		opts = append(opts, opcua.InsecureSkipVerify())
	case cfg.OnUntrusted == OnUntrustedAccept:
		opts = append(opts, opcua.InsecureAcceptAnyValidCertificate())
	case cfg.OnUntrusted == OnUntrustedAsk:
		opts = append(opts, opcua.OnUntrustedCertificate(cfg.askUntrusted()))
		// The answer may take as long as the connection may (--timeout),
		// not only the library's default of 30 s.
		if cfg.Timeout > 0 {
			opts = append(opts, opcua.UntrustedCertificateWait(cfg.Timeout))
		}
	}
	return opts, nil
}

// TrustList reads the trust list: the PKI directory of --trust-list, the
// certificates and CRLs of --issuer-cert and the CRLs of --crl.
func (cfg *Config) TrustList() (*ua.TrustListDataType, error) {
	tl := &ua.TrustListDataType{SpecifiedLists: uint32(ua.TrustListMasksAll)}
	if cfg.TrustListDir != "" {
		if _, err := pki.ReadDir(cfg.TrustListDir, tl); err != nil {
			return nil, fmt.Errorf("--trust-list: %w", err)
		}
	}
	for _, f := range cfg.IssuerCertFiles {
		certs, crls, err := pki.ReadFile(f)
		if err != nil {
			return nil, fmt.Errorf("--issuer-cert: %w", err)
		}
		tl.IssuerCertificates = append(tl.IssuerCertificates, certs...)
		tl.IssuerCrls = append(tl.IssuerCrls, crls...)
	}
	for _, f := range cfg.CRLFiles {
		certs, crls, err := pki.ReadFile(f)
		if err == nil && len(certs) > 0 {
			err = fmt.Errorf("%s: a certificate (use --issuer-cert or --trusted-cert)", f)
		}
		if err != nil {
			return nil, fmt.Errorf("--crl: %w", err)
		}
		tl.TrustedCrls = append(tl.TrustedCrls, crls...)
	}
	return tl, nil
}

// TrustListValidation returns the suppressions of the trust list.
func (cfg *Config) TrustListValidation() (suppress ua.TrustListValidationOptions) {
	if cfg.SuppressRevocationUnknown {
		suppress |= ua.TrustListValidationOptionsSuppressRevocationStatusUnknown
	}
	if cfg.SuppressIssuerRevocationUnknown {
		suppress |= ua.TrustListValidationOptionsSuppressIssuerRevocationStatusUnknown
	}
	return suppress
}

// errNotAccepted is the answer no to --on-untrusted ask.
var errNotAccepted = errors.New("the certificate was not accepted")

// askUntrusted returns the handler of --on-untrusted ask: it asks once per
// certificate, also when the client reconnects or renews its channel.
func (cfg *Config) askUntrusted() opcua.UntrustedCertificateHandler {
	var mu sync.Mutex
	answers := map[[sha256.Size]byte]bool{}
	return func(chain []*x509.Certificate) error {
		mu.Lock()
		defer mu.Unlock()
		fp := sha256.Sum256(chain[0].Raw)
		accepted, asked := answers[fp]
		if !asked {
			accepted = cfg.AskUntrusted != nil && cfg.AskUntrusted(chain)
			answers[fp] = accepted
		}
		if !accepted {
			return errNotAccepted
		}
		return nil
	}
}

// DescribeCertificate returns what a person needs to recognise a
// certificate.
func DescribeCertificate(c *x509.Certificate) string {
	var uris []string
	for _, u := range c.URIs {
		uris = append(uris, u.String())
	}
	return fmt.Sprintf(`  Subject:         %s
  Issuer:          %s
  ApplicationUri:  %s
  Valid:           %s to %s
  SHA-1:           %s
  SHA-256:         %X`,
		c.Subject, c.Issuer, strings.Join(uris, ", "),
		c.NotBefore.UTC().Format(time.RFC3339), c.NotAfter.UTC().Format(time.RFC3339),
		Thumbprint(c.Raw), sha256.Sum256(c.Raw))
}

// CertificateError is a server certificate that the client refused, or a
// security policy it does not use, with what to do about it. Unwrap returns
// go-opcua's error.
type CertificateError struct {
	Hint string
	err  error
}

func (e *CertificateError) Error() string { return e.err.Error() + " (" + e.Hint + ")" }
func (e *CertificateError) Unwrap() error { return e.err }

// certificateHint returns err as a CertificateError when it is a refusal of
// the client that a flag answers, nil otherwise. The status codes of
// certificates may also come from the server, about the certificate of the
// client: only the client's own errors carry ErrInvalidCertificate.
func certificateHint(err error) error {
	hint := ""
	switch {
	case errors.Is(err, uaerrors.ErrObsoleteSecurityPolicy):
		hint = "the policy relies on SHA-1; for a server that offers nothing better name it with --security-policy and --allow-obsolete-policy"
	case errors.Is(err, errNotAccepted):
		return nil
	case !errors.Is(err, uaerrors.ErrInvalidCertificate):
		return nil
	case errors.Is(err, ua.StatusBadCertificateRevocationUnknown), errors.Is(err, ua.StatusBadCertificateIssuerRevocationUnknown):
		flag := "--suppress-revocation-unknown"
		if errors.Is(err, ua.StatusBadCertificateIssuerRevocationUnknown) {
			flag = "--suppress-issuer-revocation-unknown"
		}
		hint = "there is no current CRL of the CA: give it in --trust-list or with --crl; " + flag + " accepts the certificate without one"
	case errors.Is(err, ua.StatusBadCertificateRevoked), errors.Is(err, ua.StatusBadCertificateIssuerRevoked):
		hint = "a CRL of the trust list revokes it, which no flag overrides"
	case errors.Is(err, ua.StatusBadCertificateChainIncomplete):
		hint = "the trust list does not have every CA up to the root: give the missing ones in --trust-list (issuer/certs) or with --issuer-cert"
	case errors.Is(err, ua.StatusBadCertificateUntrusted):
		hint = "neither it nor a CA that issued it is trusted: give one in --trust-list (trusted/certs) or with --trusted-cert, or decide with --on-untrusted ask"
	}
	if hint == "" {
		return nil
	}
	return &CertificateError{Hint: hint, err: err}
}
