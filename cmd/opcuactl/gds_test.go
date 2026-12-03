// SPDX-License-Identifier: MIT

package opcuactl

import (
	"bytes"
	"crypto"
	"crypto/ecdsa"
	"crypto/ed25519"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"io"
	"math/big"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/otfabric/go-opcua/gds"
	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/go-opcua/uapolicy"
	"github.com/otfabric/opcuactl/internal/model"
	"github.com/otfabric/opcuactl/internal/pki"
)

func TestGDSHint(t *testing.T) {
	for _, st := range []ua.StatusCode{
		ua.StatusBadUserAccessDenied, ua.StatusBadSecurityModeInsufficient, ua.StatusBadNodeIDUnknown,
		ua.StatusBadMethodInvalid, ua.StatusBadNotImplemented, ua.StatusBadTransactionPending,
		ua.StatusBadCertificateURIInvalid, ua.StatusBadCertificateTimeInvalid, ua.StatusBadSecurityChecksFailed,
		ua.StatusBadCertificateInvalid, ua.StatusBadNotSupported, ua.StatusBadEncodingLimitsExceeded,
	} {
		if gdsHint(&gds.Error{Method: "M", Status: st}) == "" {
			t.Errorf("no hint for %s", st.Symbol())
		}
	}
	if gdsHint(ua.StatusBadTimeout) != "" {
		t.Error("a hint for BadTimeout")
	}
}

func TestReadCertsAndCRLs(t *testing.T) {
	ca := newTestCA(t)
	dir := t.TempDir()
	write := func(name string, b []byte) string {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, b, 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	crl := ca.crl(t)

	// DER certificate, DER chain, DER CRL.
	for _, tc := range []struct {
		name         string
		data         []byte
		certs, crls  int
		wantErrorStr string
	}{
		{"cert.der", ca.der, 1, 0, ""},
		{"chain.der", append(append([]byte{}, ca.der...), ca.der...), 2, 0, ""},
		{"ca.crl", crl, 0, 1, ""},
		{"junk.bin", []byte("junk"), 0, 0, "not a certificate or CRL"},
		{"key.pem", []byte("-----BEGIN PRIVATE KEY-----\nAAAA\n-----END PRIVATE KEY-----\n"), 0, 0, "no CERTIFICATE"},
		{"badcert.pem", []byte("-----BEGIN CERTIFICATE-----\nAAAA\n-----END CERTIFICATE-----\n"), 0, 0, "badcert.pem"},
		{"badcrl.pem", []byte("-----BEGIN X509 CRL-----\nAAAA\n-----END X509 CRL-----\n"), 0, 0, "badcrl.pem"},
	} {
		certs, crls, err := pki.ReadFile(write(tc.name, tc.data))
		if tc.wantErrorStr != "" {
			if err == nil || !strings.Contains(err.Error(), tc.wantErrorStr) {
				t.Errorf("%s: err = %v, want %q", tc.name, err, tc.wantErrorStr)
			}
			continue
		}
		if err != nil || len(certs) != tc.certs || len(crls) != tc.crls {
			t.Errorf("%s: %d certs, %d crls, %v", tc.name, len(certs), len(crls), err)
		}
	}
	if _, err := readCerts(write("only.crl", crl)); err == nil {
		t.Error("readCerts accepted a CRL")
	}
	if _, _, err := pki.ReadFile(filepath.Join(dir, "missing")); err == nil {
		t.Error("a missing file was read")
	}
}

func TestDescribe(t *testing.T) {
	ca := newTestCA(t)
	e := describe("issuer", ca.der)
	if e.Kind != "certificate" || !e.CA || e.Subject == "" || e.Thumbprint != gds.Thumbprint(ca.der) || e.Error != "" {
		t.Errorf("certificate = %+v", e)
	}
	c := describe("issuer-crl", ca.crl(t))
	if c.Kind != "crl" || c.Issuer == "" || c.NotAfter == "" || c.Error != "" {
		t.Errorf("crl = %+v", c)
	}
	if e := describe("trusted", []byte("junk")); e.Error == "" {
		t.Error("no error for a junk certificate")
	}
	if e := describe("trusted-crl", []byte("junk")); e.Error == "" {
		t.Error("no error for a junk CRL")
	}

	// A CRL without NextUpdate.
	der, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{Number: big.NewInt(2), ThisUpdate: time.Now()}, ca.cert, ca.key)
	if err == nil {
		if c := describe("trusted-crl", der); c.NotAfter != "" {
			t.Errorf("NotAfter = %q", c.NotAfter)
		}
	}

	// A file where a directory should be.
	file := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := writeEntry(filepath.Join(file, "sub"), &e, ca.der); err == nil {
		t.Error("writeEntry into a file succeeded")
	}
}

func TestWriteCertificatesTable(t *testing.T) {
	out := captureStdout(t, func() {
		outputFormat = "table"
		_ = writeCertificates([]model.GDSCertificate{
			{List: "trusted", Kind: "certificate", Thumbprint: "AB", Subject: "CN=x", CA: true},
			{List: "trusted-crl", Kind: "crl", Thumbprint: "CD", Issuer: "CN=ca", Revoked: 2},
			{List: "rejected", Kind: "certificate", Thumbprint: "EF", Error: "broken"},
		})
	})
	wantContains(t, out, "CN=x", "yes", "CN=ca (2 revoked)", "invalid: broken")
}

// captureStdout runs fn with stdout captured, under the lock of the CLI
// tests.
func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	cliMu.Lock()
	defer cliMu.Unlock()
	saved := outputFormat
	defer func() { outputFormat = saved }()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	orig := os.Stdout
	os.Stdout = w
	done := make(chan string)
	go func() {
		b, _ := io.ReadAll(r)
		done <- string(b)
	}()
	fn()
	_ = w.Close()
	os.Stdout = orig
	return <-done
}

func TestThumbprintArg(t *testing.T) {
	const h = "0123456789abcdef0123456789ABCDEF01234567"
	got, err := thumbprintArg(" 01:23:45:67:89:ab:cd:ef:01:23:45:67:89:AB:CD:EF:01:23:45:67 ")
	if err != nil || got != strings.ToUpper(h) {
		t.Errorf("thumbprintArg = %q, %v", got, err)
	}
	if _, err := thumbprintArg("0123"); err == nil {
		t.Error("a short thumbprint was accepted")
	}
}

// selfSigned returns a self-signed application instance certificate for key
// (OPC 10000-6 §6.2.2 Table 50).
func selfSigned(t *testing.T, key crypto.Signer) []byte {
	t.Helper()
	u, _ := url.Parse(clientURI)
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "k"}, NotBefore: time.Now(), NotAfter: time.Now().Add(time.Hour),
		KeyUsage:              applicationKeyUsage(key.Public(), true),
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		URIs:                  []*url.URL{u},
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	return der
}

func TestCertificateTypeOf(t *testing.T) {
	p256, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	p384, _ := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	_, ed, _ := ed25519.GenerateKey(rand.Reader)
	small, _ := rsa.GenerateKey(rand.Reader, 1024) //nolint:gosec // RsaMin
	p224, _ := ecdsa.GenerateKey(elliptic.P224(), rand.Reader)
	for _, tc := range []struct {
		name string
		der  []byte
		want uint32
	}{
		{"p256", selfSigned(t, p256), id.EccNistP256ApplicationCertificateType},
		{"p384", selfSigned(t, p384), id.EccNistP384ApplicationCertificateType},
		{"ed25519", selfSigned(t, ed), id.EccCurve25519ApplicationCertificateType},
		{"rsa1024", selfSigned(t, small), id.RsaMinApplicationCertificateType},
		{"p224", selfSigned(t, p224), 0},
		{"junk", []byte("junk"), 0},
	} {
		got := certificateTypeOf(tc.der)
		switch {
		case tc.want == 0 && got != nil:
			t.Errorf("%s: %v, want nil", tc.name, got)
		case tc.want != 0 && (got == nil || got.IntID() != tc.want):
			t.Errorf("%s: %v, want %d", tc.name, got, tc.want)
		}
	}
}

func TestReadPrivateKey(t *testing.T) {
	cli := newIdentity(t, "p256", clientURI)
	b, f, err := readPrivateKey(cli.keyFile, cli.der, "", "")
	if err != nil || f != "PEM" || !strings.Contains(string(b), "PRIVATE KEY") {
		t.Fatalf("PEM key: %s %v", f, err)
	}
	// A key converted to PFX with the password, and read back.
	pfx, f, err := readPrivateKey(cli.keyFile, cli.der, "pfx", "pw")
	if err != nil || f != "PFX" {
		t.Fatalf("pfx: %s %v", f, err)
	}
	if k, _, err := uapolicy.ParsePFX(pfx, "pw"); err != nil || !uapolicy.KeyMatchesCertificate(k, cli.der) {
		t.Fatalf("the PFX does not hold the key: %v", err)
	}
	pfxFile := filepath.Join(t.TempDir(), "key.p12")
	if err := os.WriteFile(pfxFile, pfx, 0o600); err != nil {
		t.Fatal(err)
	}
	// A PKCS #12 file goes as it is, by default and with --key-format pfx.
	for _, kf := range []string{"", "pfx"} {
		if b, f, err := readPrivateKey(pfxFile, cli.der, kf, "pw"); err != nil || f != "PFX" || !bytes.Equal(b, pfx) {
			t.Errorf("PFX file, --key-format %q: %s %v", kf, f, err)
		}
	}
	// --key-format pem converts it.
	if b, f, err := readPrivateKey(pfxFile, cli.der, "pem", "pw"); err != nil || f != "PEM" || !strings.Contains(string(b), "PRIVATE KEY") {
		t.Errorf("PFX file as PEM: %s %v", f, err)
	}
	if _, _, err := readPrivateKey(pfxFile, cli.der, "", "wrong"); err == nil || !strings.Contains(err.Error(), "--pfx-password") {
		t.Errorf("wrong password: %v", err)
	}
	// A DER key is sent as PEM.
	der, _ := x509.MarshalPKCS8PrivateKey(cli.key)
	derFile := filepath.Join(t.TempDir(), "key.der")
	if err := os.WriteFile(derFile, der, 0o600); err != nil {
		t.Fatal(err)
	}
	if b, f, err := readPrivateKey(derFile, cli.der, "PEM", ""); err != nil || f != "PEM" || !strings.Contains(string(b), "PRIVATE KEY") {
		t.Errorf("DER key: %s %v", f, err)
	}
	if _, _, err := readPrivateKey(cli.keyFile, cli.der, "jks", ""); err == nil {
		t.Error("an unknown format was accepted")
	}
	other := newIdentity(t, "p256", clientURI)
	if _, _, err := readPrivateKey(cli.keyFile, other.der, "", ""); err == nil {
		t.Error("a key of another certificate was accepted")
	}
	junk := filepath.Join(t.TempDir(), "junk.key")
	if err := os.WriteFile(junk, []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err := readPrivateKey(junk, cli.der, "", ""); err == nil {
		t.Error("a junk key was accepted")
	}
	if _, _, err := readPrivateKey(filepath.Join(t.TempDir(), "missing"), cli.der, "", ""); err == nil {
		t.Error("a missing key was accepted")
	}
}

func TestReadPKIDir(t *testing.T) {
	dir := t.TempDir()
	// A file where trusted/certs should be a directory.
	if err := os.MkdirAll(filepath.Join(dir, "trusted"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "trusted", "certs"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := pki.ReadDir(dir, &ua.TrustListDataType{}); err == nil {
		t.Error("trusted/certs as a file was accepted")
	}

	// Junk, hidden files and subdirectories.
	ok := t.TempDir()
	certs := filepath.Join(ok, "issuer", "certs")
	if err := os.MkdirAll(filepath.Join(certs, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(certs, ".hidden"), []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	tl := &ua.TrustListDataType{}
	if m, err := pki.ReadDir(ok, tl); err != nil || m != ua.TrustListMasksIssuerCertificates {
		t.Errorf("ReadDir = %v, %v", m, err)
	}
	if err := os.WriteFile(filepath.Join(certs, "junk.der"), []byte("junk"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := pki.ReadDir(ok, tl); err == nil {
		t.Error("a junk file was accepted")
	}
}

// The certificates the tests make are application instance certificates as
// OPC 10000-6 §6.2.2 Table 50 asks, so that a server that checks their uses
// (go-opcua from v1.52.0 for the certificates pushed to a trust list) takes
// them: keyUsage digitalSignature, for RSA also nonRepudiation,
// keyEncipherment and dataEncipherment, keyCertSign exactly when self-signed;
// cA FALSE; extendedKeyUsage serverAuth and clientAuth; the ApplicationUri in
// subjectAltName.
func TestTestCertificatesTable50(t *testing.T) {
	ca := newTestCA(t)
	rsaKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	p256, _ := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	certs := map[string][]byte{
		"selfSigned rsa":  selfSigned(t, rsaKey),
		"selfSigned p256": selfSigned(t, p256),
		"issued rsa":      ca.issue(t, rsaKey.Public(), mustParse(t, selfSigned(t, rsaKey))),
		"issued p256":     ca.issue(t, p256.Public(), mustParse(t, selfSigned(t, p256))),
	}
	for _, kind := range []string{"rsa", "p256", "ed25519"} {
		certs["newIdentity "+kind] = newIdentity(t, kind, clientURI).der
	}
	for name, der := range certs {
		c := mustParse(t, der)
		want := x509.KeyUsageDigitalSignature
		if _, ok := c.PublicKey.(*rsa.PublicKey); ok {
			want |= x509.KeyUsageContentCommitment | x509.KeyUsageKeyEncipherment | x509.KeyUsageDataEncipherment
		}
		if uapolicy.IsSelfSigned(c) {
			want |= x509.KeyUsageCertSign
		}
		if c.KeyUsage != want {
			t.Errorf("%s: keyUsage %b, want %b", name, c.KeyUsage, want)
		}
		if c.IsCA {
			t.Errorf("%s: cA TRUE", name)
		}
		if !slices.Contains(c.ExtKeyUsage, x509.ExtKeyUsageServerAuth) || !slices.Contains(c.ExtKeyUsage, x509.ExtKeyUsageClientAuth) {
			t.Errorf("%s: extendedKeyUsage %v", name, c.ExtKeyUsage)
		}
		if len(c.URIs) != 1 || c.URIs[0].String() != clientURI {
			t.Errorf("%s: URIs %v, want %s", name, c.URIs, clientURI)
		}
	}
}
