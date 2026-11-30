// SPDX-License-Identifier: MIT

package pki

import (
	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/otfabric/go-opcua/ua"
)

// testCA returns a CA certificate and an empty CRL of it.
func testCA(t *testing.T) (cert, crl []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "CA"},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour),
		KeyUsage: x509.KeyUsageCertSign | x509.KeyUsageCRLSign, BasicConstraintsValid: true, IsCA: true,
	}
	if cert, err = x509.CreateCertificate(rand.Reader, tmpl, tmpl, key.Public(), key); err != nil {
		t.Fatal(err)
	}
	parsed, _ := x509.ParseCertificate(cert)
	crl, err = x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number: big.NewInt(1), ThisUpdate: time.Now(), NextUpdate: time.Now().Add(time.Hour),
	}, parsed, key)
	if err != nil {
		t.Fatal(err)
	}
	return cert, crl
}

func write(t *testing.T, file string, b []byte) string {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(file, b, 0o600); err != nil {
		t.Fatal(err)
	}
	return file
}

func TestReadFile(t *testing.T) {
	cert, crl := testCA(t)
	dir := t.TempDir()
	block := func(typ string, b []byte) []byte { return pem.EncodeToMemory(&pem.Block{Type: typ, Bytes: b}) }
	for _, c := range []struct {
		name        string
		data        []byte
		certs, crls int
		want        string
	}{
		{"cert.der", cert, 1, 0, ""},
		{"chain.der", bytes.Repeat(cert, 2), 2, 0, ""},
		{"ca.crl", crl, 0, 1, ""},
		{"both.pem", append(block("CERTIFICATE", cert), block("X509 CRL", crl)...), 1, 1, ""},
		{"junk.bin", []byte("junk"), 0, 0, "PEM or DER"},
		{"key.pem", block("PRIVATE KEY", []byte{1}), 0, 0, "no CERTIFICATE"},
		{"badcert.pem", block("CERTIFICATE", []byte{1}), 0, 0, "badcert.pem"},
		{"badcrl.pem", block("X509 CRL", []byte{1}), 0, 0, "badcrl.pem"},
	} {
		certs, crls, err := ReadFile(write(t, filepath.Join(dir, c.name), c.data))
		if c.want != "" {
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("%s: %v, want %q", c.name, err, c.want)
			}
		} else if err != nil || len(certs) != c.certs || len(crls) != c.crls {
			t.Errorf("%s: %d certificates, %d CRLs, %v", c.name, len(certs), len(crls), err)
		}
	}
	if _, _, err := ReadFile(filepath.Join(dir, "missing")); err == nil {
		t.Error("a missing file was read")
	}
}

func TestReadDir(t *testing.T) {
	cert, crl := testCA(t)
	dir := t.TempDir()
	write(t, filepath.Join(dir, "trusted", "certs", "ca.der"), cert)
	write(t, filepath.Join(dir, "trusted", "certs", ".hidden"), []byte("junk"))
	write(t, filepath.Join(dir, "trusted", "certs", "sub", "x"), []byte("junk"))
	write(t, filepath.Join(dir, "trusted", "crl", "ca.crl"), crl)
	write(t, filepath.Join(dir, "issuer", "certs", "ca.der"), cert)
	var tl ua.TrustListDataType
	m, err := ReadDir(dir, &tl)
	if want := ua.TrustListMasksAll &^ ua.TrustListMasksIssuerCrls; err != nil || m != want {
		t.Errorf("ReadDir = %v, %v", m, err)
	}
	if len(tl.TrustedCertificates) != 1 || len(tl.TrustedCrls) != 1 || len(tl.IssuerCertificates) != 1 || len(tl.IssuerCrls) != 0 {
		t.Errorf("trust list = %+v", tl)
	}
	for _, c := range []struct {
		file string
		data []byte
		want string
	}{
		{filepath.Join("trusted", "crl", "x.der"), cert, "a certificate in"},
		{filepath.Join("trusted", "certs", "x.crl"), crl, "a CRL in"},
		{filepath.Join("trusted", "certs", "x.der"), []byte("junk"), "not a certificate"},
		{filepath.Join("trusted", "certs"), nil, "certs"},
		{"other", nil, "no trusted/certs"},
	} {
		dir := t.TempDir()
		write(t, filepath.Join(dir, c.file), c.data)
		if _, err := ReadDir(dir, &ua.TrustListDataType{}); err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: %v, want %q", c.file, err, c.want)
		}
	}
}
