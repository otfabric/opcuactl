// SPDX-License-Identifier: MIT

package conn

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	uaerrors "github.com/otfabric/go-opcua/errors"
	"github.com/otfabric/go-opcua/ua"
)

func TestValidateTrust(t *testing.T) {
	t.Parallel()
	cert, _ := writeTestCertKey(t, t.TempDir())
	for _, c := range []struct {
		name string
		cfg  Config
		want string
	}{
		{"defaults", Config{}, ""},
		{"ask", Config{OnUntrusted: OnUntrustedAsk}, ""},
		{"issuer", Config{IssuerCertFiles: []string{cert}, SuppressRevocationUnknown: true}, ""},
		{"obsolete", Config{AllowObsoletePolicies: []string{"Basic256", ua.SecurityPolicyURIBasic128Rsa15}}, ""},
		{"unknown decision", Config{OnUntrusted: "x"}, "--on-untrusted"},
		{"suppress", Config{SuppressIssuerRevocationUnknown: true}, "need --trust-list"},
		{"not obsolete", Config{AllowObsoletePolicies: []string{"None"}}, "--allow-obsolete-policy"},
		{"create", Config{CreateCert: true, CertFile: "x"}, "--create-cert"},
		{"issuers of none", Config{CertIssuerFiles: []string{"x"}}, "--cert-issuer"},
		{"issuers of a self-signed one", Config{CertIssuerFiles: []string{"x"}, CertFile: "x", KeyFile: "x", CreateCert: true}, "--cert-issuer"},
		{"missing list", Config{TrustListDir: filepath.Join(t.TempDir(), "x")}, "--trust-list"},
		{"missing issuer", Config{IssuerCertFiles: []string{"missing"}}, "--issuer-cert"},
		{"certificate as CRL", Config{CRLFiles: []string{cert}}, "a certificate"},
	} {
		err := c.cfg.ValidateTrust(false)
		if (c.want == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}

func TestValidateTrustServing(t *testing.T) {
	t.Parallel()
	if err := (&Config{SuppressRevocationUnknown: true}).ValidateTrust(true); err != nil {
		t.Error(err)
	}
}

func TestTrustOptions(t *testing.T) {
	t.Parallel()
	cert, key := writeTestCertKey(t, t.TempDir())
	keepAlive := time.Duration(0)
	n := func(cfg Config) int {
		t.Helper()
		opts, err := cfg.trustOptions()
		if err != nil {
			t.Fatal(err)
		}
		return len(opts) + len(cfg.sessionOptions())
	}
	for _, c := range []struct {
		name string
		cfg  Config
		want int
	}{
		{"defaults", Config{}, 0},
		{"trusted", Config{TrustedCertFiles: []string{cert}}, 1},
		{"list", Config{IssuerCertFiles: []string{cert}}, 1},
		{"list and suppressions", Config{IssuerCertFiles: []string{cert}, SuppressRevocationUnknown: true, SuppressIssuerRevocationUnknown: true}, 2},
		{"skip verify", Config{InsecureSkipVerify: true, OnUntrusted: OnUntrustedAsk}, 1},
		{"accept", Config{OnUntrusted: OnUntrustedAccept}, 1},
		{"ask", Config{OnUntrusted: OnUntrustedAsk}, 1},
		{"ask with a timeout", Config{OnUntrusted: OnUntrustedAsk, Timeout: time.Minute}, 2},
		{"session", Config{Locales: []string{"en"}, SessionTimeout: time.Minute, SessionKeepAlive: &keepAlive, DecodeTypes: true}, 4},
	} {
		if got := n(c.cfg); got != c.want {
			t.Errorf("%s: %d options, want %d", c.name, got, c.want)
		}
	}
	for _, cfg := range []Config{{TrustedCertFiles: []string{key}}, {CRLFiles: []string{"missing"}}} {
		if _, err := cfg.trustOptions(); err == nil {
			t.Errorf("%+v: no error", cfg)
		}
		if _, err := cfg.buildOptions(context.Background()); err == nil {
			t.Errorf("buildOptions of %+v: no error", cfg)
		}
	}
	if opts, err := (&Config{CertFile: cert, KeyFile: key, CertIssuerFiles: []string{cert}}).channelCertOptions(); err != nil || len(opts) != 3 {
		t.Errorf("channelCertOptions: %d options, %v", len(opts), err)
	}
	if _, err := (&Config{CertFile: cert, KeyFile: key, CertIssuerFiles: []string{key}}).channelCertOptions(); err == nil {
		t.Error("a key as --cert-issuer was accepted")
	}
}

func TestAskUntrusted(t *testing.T) {
	t.Parallel()
	cert := &x509.Certificate{Raw: []byte{1}}
	other := &x509.Certificate{Raw: []byte{2}}
	asked := 0
	ask := (&Config{AskUntrusted: func(chain []*x509.Certificate) bool {
		asked++
		return chain[0] == cert
	}}).askUntrusted()
	for range 2 {
		if err := ask([]*x509.Certificate{cert}); err != nil {
			t.Error(err)
		}
		if err := ask([]*x509.Certificate{other}); !errors.Is(err, errNotAccepted) {
			t.Error(err)
		}
	}
	if asked != 2 {
		t.Errorf("asked %d times, want once per certificate", asked)
	}
	if err := (&Config{}).askUntrusted()([]*x509.Certificate{cert}); !errors.Is(err, errNotAccepted) {
		t.Errorf("nobody to ask: %v", err)
	}
}

func TestDescribeCertificate(t *testing.T) {
	t.Parallel()
	c, err := loadLeaf(t)
	if err != nil {
		t.Fatal(err)
	}
	got := DescribeCertificate(c)
	for _, want := range []string{c.Subject.String(), Thumbprint(c.Raw), "SHA-256:", "ApplicationUri:"} {
		if !strings.Contains(got, want) {
			t.Errorf("no %q in\n%s", want, got)
		}
	}
}

func TestCertificateHint(t *testing.T) {
	t.Parallel()
	local := func(st ua.StatusCode) error { return fmt.Errorf("%w: %w", uaerrors.ErrInvalidCertificate, st) }
	for _, c := range []struct {
		err  error
		want string
	}{
		{uaerrors.ErrObsoleteSecurityPolicy, "--allow-obsolete-policy"},
		{local(ua.StatusBadCertificateRevocationUnknown), "--suppress-revocation-unknown"},
		{local(ua.StatusBadCertificateIssuerRevocationUnknown), "--suppress-issuer-revocation-unknown"},
		{local(ua.StatusBadCertificateRevoked), "no flag overrides"},
		{local(ua.StatusBadCertificateIssuerRevoked), "no flag overrides"},
		{local(ua.StatusBadCertificateChainIncomplete), "--issuer-cert"},
		{local(ua.StatusBadCertificateUntrusted), "--trusted-cert"},
		{local(ua.StatusBadCertificateTimeInvalid), ""},
		{fmt.Errorf("%w: %w", ua.StatusBadCertificateUntrusted, errNotAccepted), ""},
		// The server about the certificate of the client.
		{ua.StatusBadCertificateUntrusted, ""},
		{nil, ""},
	} {
		h := certificateHint(c.err)
		if c.want == "" {
			if h != nil {
				t.Errorf("%v: hint %v", c.err, h)
			}
			continue
		}
		if h == nil || !strings.Contains(h.Error(), c.want) || !errors.Is(h, c.err) {
			t.Errorf("%v: hint %v, want %q", c.err, h, c.want)
		}
	}
}

func TestExplain(t *testing.T) {
	t.Parallel()
	untrusted := fmt.Errorf("%w: %w", uaerrors.ErrInvalidCertificate, ua.StatusBadCertificateUntrusted)
	listed := &Config{TrustListDir: "pki"}
	for _, c := range []struct {
		cfg  *Config
		err  error
		want string
	}{
		{&Config{}, untrusted, "trust"},
		{listed, untrusted, "--trusted-cert"},
		{listed, fmt.Errorf("server endpoints of CreateSession: %w", ua.StatusBadSecurityChecksFailed), "CreateSession"},
		{listed, errors.New("refused"), "refused"},
	} {
		if err := c.cfg.explain(c.err); !strings.Contains(err.Error(), c.want) || !errors.Is(err, c.err) {
			t.Errorf("%v: %v, want %q", c.err, err, c.want)
		}
	}
	if err := (&Config{remoteCert: []byte{1}}).explain(untrusted); !strings.Contains(err.Error(), "SHA-1 thumbprint "+Thumbprint([]byte{1})) {
		t.Errorf("no thumbprint: %v", err)
	}
	https, tcp := &Config{Endpoint: "opc.https://h"}, &Config{Endpoint: "opc.tcp://h"}
	none := errors.New("no endpoint")
	for _, c := range []struct {
		cfg  *Config
		err  error
		mode ua.MessageSecurityMode
		want string
	}{
		{https, none, ua.MessageSecurityModeSignAndEncrypt, "TLS encrypts opc.https"},
		{https, none, ua.MessageSecurityModeSign, "no endpoint"},
		{tcp, none, ua.MessageSecurityModeSignAndEncrypt, "no endpoint"},
		{tcp, uaerrors.ErrObsoleteSecurityPolicy, ua.MessageSecurityModeSign, "--allow-obsolete-policy"},
	} {
		if err := c.cfg.explainSelection(c.err, c.mode); !strings.Contains(err.Error(), c.want) || !errors.Is(err, c.err) {
			t.Errorf("%v: %v, want %q", c.err, err, c.want)
		}
	}
}

func TestTrustListCRL(t *testing.T) {
	t.Parallel()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	issuer := &x509.Certificate{Subject: pkix.Name{CommonName: "CA"}, SubjectKeyId: []byte{1}, KeyUsage: x509.KeyUsageCRLSign}
	crl, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(1), NextUpdate: time.Now().Add(time.Hour)}, issuer, key)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "ca.crl")
	if err := os.WriteFile(file, crl, 0o600); err != nil {
		t.Fatal(err)
	}
	tl, err := (&Config{CRLFiles: []string{file}}).TrustList()
	if err != nil || len(tl.TrustedCrls) != 1 || !bytes.Equal(tl.TrustedCrls[0], crl) {
		t.Errorf("TrustList = %+v, %v", tl, err)
	}
}

func TestTokenSource(t *testing.T) {
	t.Parallel()
	jwt := func(claims string) string {
		enc := base64.RawURLEncoding.EncodeToString
		return enc([]byte(`{"alg":"none"}`)) + "." + enc([]byte(claims)) + ".sig"
	}
	for _, c := range []struct {
		token string
		want  int64
	}{
		{jwt(`{"exp":2000000000}`), 2000000000},
		{jwt(`{"sub":"x"}`), 0},
		{jwt(`{`), 0},
		{"a.!.c", 0},
		{"opaque", 0},
	} {
		got := jwtExpiry([]byte(c.token))
		if c.want == 0 && !got.IsZero() || c.want != 0 && got.Unix() != c.want {
			t.Errorf("%s: %v", c.token, got)
		}
	}
	file := filepath.Join(t.TempDir(), "token")
	cfg := Config{Auth: "issued", TokenFile: file}
	if _, _, err := cfg.tokenSource(context.Background()); err == nil {
		t.Error("a missing token file")
	}
	for _, tok := range []string{"first", "second"} {
		if err := os.WriteFile(file, []byte(tok+"\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if b, exp, err := cfg.tokenSource(context.Background()); err != nil || string(b) != tok || !exp.IsZero() {
			t.Errorf("token = %q, %v, %v", b, exp, err)
		}
	}
}

func loadLeaf(t *testing.T) (*x509.Certificate, error) {
	t.Helper()
	file, _ := writeTestCertKey(t, t.TempDir())
	certs, err := loadCertificatesFile(file)
	if err != nil {
		return nil, err
	}
	return certs[0], nil
}

func TestCreateCert(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	cfg := &Config{Endpoint: "opc.tcp://127.0.0.1:1", InsecureNoSecurity: true, CreateCert: true,
		CertFile: filepath.Join(dir, "client.pem"), KeyFile: filepath.Join(dir, "client.key")}
	if err := cfg.createCert(); err != nil {
		t.Fatal(err)
	}
	if fi, err := os.Stat(cfg.KeyFile); err != nil || runtime.GOOS != "windows" && fi.Mode().Perm()&0o077 != 0 {
		t.Errorf("key: %v %v", fi, err)
	}
	certs, err := loadCertificatesFile(cfg.CertFile)
	if err != nil {
		t.Fatal(err)
	}
	if got := DescribeCertificate(certs[0]); !strings.Contains(got, certs[0].URIs[0].String()) {
		t.Errorf("no ApplicationUri in\n%s", got)
	}
	// One of the two exists: nothing is written over.
	if err := os.Remove(cfg.KeyFile); err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.newClient(context.Background(), true); err == nil || !strings.Contains(err.Error(), "--create-cert") {
		t.Errorf("a certificate without its key: %v", err)
	}
}

// An obsolete policy is refused before anything is sent, with the flag that
// allows it.
func TestObsoletePolicy(t *testing.T) {
	t.Parallel()
	cert, key := writeTestCertKey(t, t.TempDir())
	cfg := Config{Endpoint: "opc.tcp://127.0.0.1:1", SecurityPolicy: "Basic256", SecurityMode: "Sign",
		CertFile: cert, KeyFile: key, ServerCertFile: cert, TrustedCertFiles: []string{cert}, Timeout: time.Second}
	if _, err := cfg.newClient(context.Background(), true); err == nil || !strings.Contains(err.Error(), "--allow-obsolete-policy") {
		t.Errorf("refused with %v", err)
	}
	cfg.AllowObsoletePolicies = []string{"Basic256"}
	if _, err := cfg.newClient(context.Background(), true); err == nil || strings.Contains(err.Error(), "--allow-obsolete-policy") {
		t.Errorf("allowed, fails with %v", err)
	}
	if _, err := (&Config{}).SelectEndpoint(nil, ua.SecurityPolicyURIBasic256, ua.MessageSecurityModeSign); err == nil {
		t.Error("no endpoint, no error")
	}
}

// TestFileError: a file of the configuration that cannot be opened is told
// apart from a failure of the connection.
func TestFileError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "missing")
	for name, cfg := range map[string]*Config{
		"trusted": {Endpoint: "opc.tcp://127.0.0.1:1", InsecureNoSecurity: true, TrustedCertFiles: []string{missing}},
		"cert":    {Endpoint: "opc.tcp://127.0.0.1:1", InsecureNoSecurity: true, CertFile: missing, KeyFile: missing},
	} {
		_, err := cfg.NewClient(context.Background())
		var fe *FileError
		if !errors.As(err, &fe) || !errors.Is(err, fs.ErrNotExist) || !strings.Contains(err.Error(), "missing") {
			t.Errorf("%s: %v", name, err)
		}
	}
	cfg := &Config{Endpoint: "opc.tcp://127.0.0.1:1", InsecureNoSecurity: true, Auth: "none"}
	var fe *FileError
	if _, err := cfg.NewClient(context.Background()); err == nil || errors.As(err, &fe) {
		t.Errorf("a flag: %v", err)
	}
}

// An issuer that --trusted-cert does not have names the server certificate and
// what to pass; with a trust list the list is the answer.
func TestUntrusted_unknownIssuer(t *testing.T) {
	t.Parallel()
	cause := fmt.Errorf("connecting: %w", x509.UnknownAuthorityError{})
	cfg := Config{TrustedCertFiles: []string{"ca.der"}, remoteCert: LeafCertificate([]byte{0x30, 0x00, 0x30, 0x00})}
	err := cfg.explain(cause)
	var untrusted *UntrustedCertificateError
	if !errors.As(err, &untrusted) || untrusted.NoTrustList || untrusted.Thumbprint != Thumbprint([]byte{0x30, 0x00}) {
		t.Fatalf("got %#v", err)
	}
	if !strings.Contains(err.Error(), "none of them issued it") || !strings.Contains(err.Error(), untrusted.Thumbprint) {
		t.Errorf("got %q", err)
	}
	if !errors.As(err, new(x509.UnknownAuthorityError)) {
		t.Error("the cause is lost")
	}
	cfg.TrustListDir = "pki"
	if err := cfg.untrusted(cause); err != nil {
		t.Errorf("with a trust list: %v", err)
	}
	if got := LeafCertificate([]byte("no DER")); string(got) != "no DER" {
		t.Errorf("got %q", got)
	}
}
