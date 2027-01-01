// SPDX-License-Identifier: MIT

package opcuactl

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"math/big"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/conn"
)

// secureServer starts a server with the certificate der and a Basic256Sha256
// SignAndEncrypt endpoint.
func secureServer(t *testing.T, der []byte, id *identity, opts ...server.Option) *testServer {
	t.Helper()
	return startServer(t, append([]server.Option{
		server.ApplicationIdentity(der, id.key),
		server.EnableSecurity("Basic256Sha256", ua.MessageSecurityModeSignAndEncrypt),
	}, opts...)...)
}

// secureRead is a read of the server over Basic256Sha256 as cli.
func secureRead(s *testServer, cli *identity, args ...string) []string {
	return append([]string{"get", "value", "-n", s.node("Int32"), "-q", "-e", s.url, "--security-policy", "Basic256Sha256",
		"--security-mode", "SignAndEncrypt", "--cert", cli.certFile, "--key", cli.keyFile}, args...)
}

// refused runs opcuactl, which must fail with code and text on stderr.
func refused(t *testing.T, code int, args []string, want ...string) {
	t.Helper()
	out, errOut, err := runCLI(t, args...)
	if ExitCode(err) != code {
		t.Fatalf("exit %d (%v), want %d\n%s%s", ExitCode(err), err, code, out, errOut)
	}
	wantContains(t, errOut, want...)
}

// writePKI writes a trust list directory; a nil entry makes no file.
func writePKI(t *testing.T, trusted, trustedCRL, issuer, issuerCRL []byte) string {
	t.Helper()
	dir := t.TempDir()
	for sub, b := range map[string][]byte{
		"trusted/certs/a.der": trusted, "trusted/crl/a.crl": trustedCRL,
		"issuer/certs/a.der": issuer, "issuer/crl/a.crl": issuerCRL,
	} {
		f := filepath.Join(dir, filepath.FromSlash(sub))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			t.Fatal(err)
		}
		if b != nil {
			if err := os.WriteFile(f, b, 0o600); err != nil {
				t.Fatal(err)
			}
		}
	}
	return dir
}

func TestE2E_TrustList(t *testing.T) {
	ca := newTestCA(t)
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	cert := ca.issue(t, srvID.key.Public(), mustParse(t, srvID.der))
	s := secureServer(t, cert, srvID, trusting(cli))
	crl, crlFile := ca.crl(t), ca.crlFile(t)
	read := func(args ...string) []string { return secureRead(s, cli, args...) }

	// The trusted certificates alone: no CRL is asked for, as in go-opcua.
	wantContains(t, mustRun(t, read("--trusted-cert", ca.certFile)...), "42")

	// With a trust list the CA needs a CRL.
	wantContains(t, mustRun(t, read("--trusted-cert", ca.certFile, "--crl", crlFile)...), "42")
	wantContains(t, mustRun(t, read("--trust-list", writePKI(t, ca.der, crl, nil, nil))...), "42")
	leaf := filepath.Join(t.TempDir(), "leaf.pem")
	writePEM(t, leaf, "CERTIFICATE", cert)
	wantContains(t, mustRun(t, read("--trusted-cert", leaf, "--issuer-cert", ca.certFile, "--crl", crlFile)...), "42")
	t.Setenv("OPCUACTL_TRUST_LIST", writePKI(t, ca.der, crl, nil, nil))
	wantContains(t, mustRun(t, read()...), "42")
	t.Setenv("OPCUACTL_TRUST_LIST", "")

	noCRL := writePKI(t, ca.der, nil, nil, nil)
	refused(t, exitTransport, read("--trust-list", noCRL), "BadCertificateRevocationUnknown", "--crl", "--suppress-revocation-unknown accepts")
	refused(t, exitTransport, read("--trust-list", noCRL, "--suppress-issuer-revocation-unknown"), "BadCertificateRevocationUnknown")
	wantContains(t, mustRun(t, read("--trust-list", noCRL, "--suppress-revocation-unknown")...), "42")

	// An issuer is not trusted, and a chain without its CA is incomplete.
	refused(t, exitTransport, read("--trust-list", writePKI(t, nil, nil, ca.der, crl)), "BadCertificateUntrusted", "--on-untrusted ask")
	refused(t, exitTransport, read("--trusted-cert", leaf, "--crl", crlFile), "BadCertificateChainIncomplete", "--issuer-cert")

	// A revoked certificate is refused, whatever is suppressed.
	revoked, err := x509.CreateRevocationList(rand.Reader, &x509.RevocationList{
		Number: big.NewInt(2), ThisUpdate: time.Now().Add(-time.Minute), NextUpdate: time.Now().Add(time.Hour),
		RevokedCertificateEntries: []x509.RevocationListEntry{{SerialNumber: mustParse(t, cert).SerialNumber, RevocationTime: time.Now().Add(-time.Minute)}},
	}, ca.cert, ca.key)
	if err != nil {
		t.Fatal(err)
	}
	refused(t, exitTransport, read("--trust-list", writePKI(t, ca.der, revoked, nil, nil), "--suppress-revocation-unknown"), "BadCertificateRevoked", "no flag overrides")

	for _, c := range []struct {
		args []string
		code int
		want string
	}{
		{[]string{"--suppress-revocation-unknown"}, exitUsage, "need --trust-list"},
		{[]string{"--suppress-issuer-revocation-unknown", "--trusted-cert", ca.certFile}, exitUsage, "need --trust-list"},
		{[]string{"--trust-list", t.TempDir()}, exitUsage, "no trusted/certs"},
		{[]string{"--crl", ca.certFile}, exitUsage, "a certificate (use --issuer-cert or --trusted-cert)"},
		{[]string{"--crl", cli.keyFile}, exitUsage, "not a certificate or CRL"},
		{[]string{"--issuer-cert", filepath.Join(t.TempDir(), "missing")}, exitInvalidInput, "--issuer-cert"},
		{[]string{"--on-untrusted", "maybe"}, exitUsage, "invalid --on-untrusted"},
		{[]string{"--on-untrusted", "ask"}, exitUsage, "needs a terminal"},
		{[]string{"--create-cert", "--cert", ""}, exitUsage, "--create-cert needs"},
		{[]string{"--cert-issuer", ca.certFile, "--create-cert"}, exitUsage, "--cert-issuer needs"},
		{[]string{"--session-keep-alive", "often"}, exitUsage, "invalid --session-keep-alive"},
		{[]string{"--session-keep-alive", "0s"}, exitUsage, "invalid --session-keep-alive"},
		{[]string{"--session-timeout", "-1s"}, exitUsage, "invalid --session-timeout"},
		{[]string{"--allow-obsolete-policy", "Basic256Sha256"}, exitUsage, "invalid --allow-obsolete-policy"},
	} {
		refused(t, c.code, read(c.args...), c.want)
	}
}

func TestE2E_OnUntrusted(t *testing.T) {
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	s := secureServer(t, srvID.der, srvID, trusting(cli))
	read := func(args ...string) []string { return secureRead(s, cli, args...) }

	answerPrompt(t, "y")
	out, errOut, err := runCLI(t, read("--on-untrusted", "ask")...)
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	wantContains(t, out, "42")
	wantContains(t, errOut, "is not trusted", "CN=opcuactl test rsa", serverURI, "SHA-256:", "[y/N]")

	answerPrompt(t, "n")
	refused(t, exitTransport, read("--on-untrusted", "ask"), "the certificate was not accepted")

	_, errOut, err = runCLI(t, read("--on-untrusted", "accept-valid")...)
	if err != nil {
		t.Fatalf("%v\n%s", err, errOut)
	}
	wantContains(t, errOut, "Warning: --on-untrusted accept-valid")

	// The trust list still comes first.
	wantContains(t, mustRun(t, read("--on-untrusted", "ask", "--trusted-cert", srvID.certFile)...), "42")
}

// The obsolete security policies are refused until they are allowed, each on
// its own.
func TestE2E_ObsoletePolicy(t *testing.T) {
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	s := startServer(t, server.ApplicationIdentity(srvID.der, srvID.key), trusting(cli),
		server.EnableSecurity("Basic256", ua.MessageSecurityModeSignAndEncrypt))
	read := func(args ...string) []string {
		return append([]string{"get", "value", "-n", s.node("Int32"), "-q", "-e", s.url, "--security-policy", "Basic256",
			"--security-mode", "SignAndEncrypt", "--cert", cli.certFile, "--key", cli.keyFile, "--trusted-cert", srvID.certFile}, args...)
	}
	const hint = "--allow-obsolete-policy"
	refused(t, exitTransport, read(), "obsolete security policy not allowed", hint)
	refused(t, exitTransport, read("--allow-obsolete-policy", "Basic128Rsa15"), hint)
	refused(t, exitTransport, read("--server-cert", srvID.certFile), hint)
	wantContains(t, mustRun(t, read("--allow-obsolete-policy", "Basic256")...), "42")
	t.Setenv("OPCUACTL_ALLOW_OBSOLETE_POLICY", "Basic128Rsa15,Basic256")
	wantContains(t, mustRun(t, read()...), "42")
}

// --create-cert makes the identity once and keeps it.
func TestE2E_CreateCert(t *testing.T) {
	srvID := newIdentity(t, "rsa", serverURI)
	s := secureServer(t, srvID.der, srvID)
	dir := filepath.Join(t.TempDir(), "own")
	cli := &identity{certFile: filepath.Join(dir, "cert.pem"), keyFile: filepath.Join(dir, "key.pem")}
	args := secureRead(s, cli, "--create-cert", "--trusted-cert", srvID.certFile)
	// The server trusts no client yet: the certificate is made, and the
	// server refuses it until its operator trusts it.
	refused(t, exitTransport, args, "BadSecurityChecksFailed")
	first, err := os.ReadFile(cli.certFile)
	if err != nil {
		t.Fatal(err)
	}
	if st, err := os.Stat(cli.keyFile); err != nil || runtime.GOOS != "windows" && st.Mode().Perm() != 0o600 {
		t.Errorf("key file: %v, %v", st, err)
	}
	block, _ := pem.Decode(first)
	if c := mustParse(t, block.Bytes); c.Subject.CommonName != "opcuactl" || len(c.URIs) != 1 {
		t.Errorf("certificate = %v %v", c.Subject, c.URIs)
	}
	if err := s.srv.SetClientTrustList(&ua.TrustListDataType{TrustedCertificates: [][]byte{block.Bytes}}); err != nil {
		t.Fatal(err)
	}
	wantContains(t, mustRun(t, args...), "42")
	if again, _ := os.ReadFile(cli.certFile); string(again) != string(first) {
		t.Error("the second run replaced the certificate")
	}
	if err := os.Remove(cli.keyFile); err != nil {
		t.Fatal(err)
	}
	refused(t, exitTransport, args, "--create-cert")
}

// --cert-issuer sends the CA of the client certificate, which a server that
// trusts only the root above it needs.
func TestE2E_CertIssuer(t *testing.T) {
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	root, sub := newTestCA(t), newSubCA(t)
	subCert, err := x509.CreateCertificate(rand.Reader, sub.cert, root.cert, sub.key.Public(), root.key)
	if err != nil {
		t.Fatal(err)
	}
	sub.cert = mustParse(t, subCert)
	writePEM(t, sub.certFile, "CERTIFICATE", subCert)
	writePEM(t, cli.certFile, "CERTIFICATE", sub.issue(t, cli.key.Public(), mustParse(t, cli.der)))
	s := secureServer(t, srvID.der, srvID, server.WithClientTrustList(&ua.TrustListDataType{
		TrustedCertificates: [][]byte{root.der}, TrustedCrls: [][]byte{root.crl(t), sub.crl(t)},
	}))
	args := secureRead(s, cli, "--trusted-cert", srvID.certFile)
	if _, _, err := runCLI(t, args...); err == nil {
		t.Fatal("a server without the issuing CA accepted the certificate alone")
	}
	wantContains(t, mustRun(t, append(args, "--cert-issuer", sub.certFile)...), "42")
	refused(t, exitTransport, append(args, "--cert-issuer", cli.keyFile), "--cert-issuer")
}

// newSubCA returns a CA whose certificate another CA is to issue.
func newSubCA(t *testing.T) *testCA {
	t.Helper()
	ca := newTestCA(t)
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	ca.key = key
	tmpl := *ca.cert
	tmpl.SerialNumber = big.NewInt(77)
	tmpl.Subject.CommonName = "opcuactl test sub CA"
	tmpl.RawSubject, tmpl.SubjectKeyId, tmpl.AuthorityKeyId = nil, nil, nil
	ca.cert = &tmpl
	return ca
}

// The settings of the session reach the server.
func TestE2E_SessionSettings(t *testing.T) {
	s := startServer(t)
	mustRun(t, "get", "value", "-n", "i=2258", "-e", s.url, "--locale", "de,en", "--session-timeout", "5m", "--session-keep-alive", "30s")
	mustRun(t, "get", "value", "-n", "i=2258", "-e", s.url, "--session-keep-alive", "off")
	out := mustRun(t, "diagnostics", "sessions", "-e", s.url, "--session", "self", "--locale", "de,en", "--session-timeout", "5m", "--format", "json")
	wantContains(t, out, `"de"`, "300000")
}

// serve checks the clients of a CA against its CRL.
func TestE2E_ServeClientTrustList(t *testing.T) {
	ca := newTestCA(t)
	cli := newIdentity(t, "rsa", clientURI)
	writePEM(t, cli.certFile, "CERTIFICATE", ca.issue(t, cli.key.Public(), mustParse(t, cli.der)))
	serving := func(cfg conn.Config, args ...string) (*servedServer, []string) {
		t.Helper()
		certOut := filepath.Join(t.TempDir(), "server.pem")
		cliMu.Lock()
		saved := connCfg
		connCfg.TrustListDir, connCfg.CRLFiles, connCfg.SuppressRevocationUnknown = cfg.TrustListDir, cfg.CRLFiles, cfg.SuppressRevocationUnknown
		s := startServe(t, append([]string{"--security-policy", "Basic256Sha256", "--cert-out", certOut}, args...)...)
		connCfg = saved
		cliMu.Unlock()
		return s, []string{"get", "value", "-n", "i=2259", "-q", "-e", s.url(t, ua.TransportProfileUATCP), "--security-policy", "Basic256Sha256",
			"--security-mode", "SignAndEncrypt", "--cert", cli.certFile, "--key", cli.keyFile, "--trusted-cert", certOut}
	}
	s, read := serving(conn.Config{TrustListDir: writePKI(t, ca.der, ca.crl(t), nil, nil)})
	mustRun(t, read...)
	if s.info.ClientTrust != "1 certificate(s)" {
		t.Errorf("client trust = %q", s.info.ClientTrust)
	}
	_, read = serving(conn.Config{CRLFiles: []string{ca.crlFile(t)}}, "--trusted-cert", ca.certFile)
	mustRun(t, read...)
	_, read = serving(conn.Config{SuppressRevocationUnknown: true}, "--trusted-cert", ca.certFile)
	mustRun(t, read...)
	_, read = serving(conn.Config{}, "--trusted-cert", ca.certFile)
	if _, _, err := runCLI(t, read...); err == nil {
		t.Error("a client was accepted without a CRL of its CA")
	}
}

// TestE2E_MissingFiles: a file of the configuration that is missing is an
// invalid input, wherever it is read.
func TestE2E_MissingFiles(t *testing.T) {
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	s := secureServer(t, srvID.der, srvID)
	missing := filepath.Join(t.TempDir(), "missing")
	for _, c := range [][]string{
		{"--security-policy", "auto", "--cert", missing, "--key", cli.keyFile, "--trusted-cert", srvID.certFile},
		{"--security-policy", "Basic256Sha256", "--security-mode", "SignAndEncrypt", "--cert", missing, "--key", cli.keyFile, "--trusted-cert", srvID.certFile},
		{"--security-policy", "auto", "--cert", cli.certFile, "--key", missing, "--trusted-cert", srvID.certFile},
		{"--security-policy", "auto", "--cert", cli.certFile, "--key", cli.keyFile, "--trusted-cert", missing},
	} {
		refused(t, exitInvalidInput, append([]string{"get", "value", "-n", s.node("Int32"), "-e", s.url}, c...), noSuchFile)
		refused(t, exitInvalidInput, append([]string{"alarms", "list", "-e", s.url}, c...), noSuchFile)
	}
}
