// SPDX-License-Identifier: MIT

package opcuactl

import (
	"bufio"
	"context"
	"crypto/x509"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/otfabric/opcuactl/internal/conn"
	"github.com/otfabric/opcuactl/internal/format"
	"github.com/otfabric/opcuactl/internal/parse"
	"github.com/spf13/cobra"
)

var (
	connCfg           conn.Config
	returnDiagnostics string
	transportFlag     string
	jsonContentType   string
	sessionKeepAlive  string
	outputFormat      string
	prettyOutput      bool
	verbose           bool
	quiet             bool
	namespace         string
)

// rootCtx holds the context of the running Execute, cancelled by SIGINT and
// SIGTERM. Commands take it from rootContext.
var rootCtx atomic.Pointer[context.Context]

// rootContext returns the context of the running Execute.
func rootContext() context.Context {
	if ctx := rootCtx.Load(); ctx != nil {
		return *ctx
	}
	return context.Background()
}

func newWriter() *format.Writer {
	return format.NewWriter(format.ParseFormat(outputFormat), prettyOutput)
}

var rootCmd = &cobra.Command{
	Use:   "opcuactl",
	Short: "Operator-focused CLI for OPC UA servers",
	Long: `opcuactl is a command-line client for OPC UA servers.

It provides discovery, browsing, reading, writing, method invocation,
monitoring, history, alarms and conditions, server diagnostics, node, role
and file management and certificate management (GDS push and pull), inspects
and connects OPC UA FX servers, and works with OPC UA
PubSub: subscribe to and publish UADP / JSON messages over UDP and MQTT,
decode captures, get keys from a Security Key Service and configure the
PubSub of a server. opcuactl serve runs an OPC UA test server to try all of
this against.

Examples:
  opcuactl discover endpoints --endpoint opc.tcp://localhost:4840
  opcuactl get value --endpoint opc.tcp://localhost:4840 --node i=2258
  opcuactl browse children --endpoint opc.tcp://localhost:4840 --node ns=0;i=85
  opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840
  opcuactl serve --cert-out server.pem --user operator:secret
  opcuactl alarms list --endpoint opc.tcp://localhost:4840
  opcuactl diagnostics sessions --endpoint opc.wss://localhost:4843 --tls-ca ca.pem
  opcuactl gds trustlist get --endpoint opc.tcp://plc:4840 --security-policy Basic256Sha256 \
    --security-mode SignAndEncrypt --cert client.pem --key client.key --trusted-cert server.der \
    --auth username --username secadmin --password-file secadmin.txt

Besides opc.tcp, endpoints can be opc.wss:// (OPC UA over a TLS
WebSocket) and opc.https:// (UA Binary over HTTPS); --tls-ca, --tls-cert and
--tls-key configure their TLS. --transport wss-uajson or https-uajson uses
their UA JSON mapping instead of UA Binary.

A secure channel needs a server certificate that is trusted: --trust-list
(certificates, issuers and the CRL every CA needs), --trusted-cert, or
--on-untrusted ask. --create-cert makes the client certificate.

Servers that cannot be reached but can connect out (firewall, NAT) are
supported with reverse connect: --reverse-listen host:port makes opcuactl
wait for the server instead of dialling it.`,
	SilenceUsage:  true,
	SilenceErrors: true,
	PersistentPreRunE: func(cmd *cobra.Command, _ []string) error {
		if err := applyEnvOverrides(cmd); err != nil {
			return err
		}
		// The password is read where a user name (--auth username needs
		// one) can use it.
		if connCfg.Username != "" || cmd.Flags().Changed("password-file") {
			if err := resolveSecret(cmd.Flags(), "password", "OPCUACTL_PASSWORD", &connCfg.Password); err != nil {
				return err
			}
		}
		return validateGlobalFlags(cmd)
	},
}

func init() {
	pf := rootCmd.PersistentFlags()

	pf.StringVarP(&connCfg.Endpoint, "endpoint", "e", "", "OPC UA server endpoint (opc.tcp://host:port, opc.wss://host:port or opc.https://host:port)")
	pf.StringVar(&connCfg.SecurityPolicy, "security-policy", "None", "Security policy (None|Basic256Sha256|Aes128Sha256RsaOaep|Aes256Sha256RsaPss|ECC_nistP256|ECC_nistP384|ECC_nistP256_AesGcm|ECC_nistP256_ChaChaPoly|ECC_curve25519|ECC_brainpoolP256r1|ECC_brainpoolP384r1|ECC_curve448|Basic128Rsa15|Basic256|auto)")
	pf.StringVar(&connCfg.SecurityMode, "security-mode", "None", "Security mode (None|Sign|SignAndEncrypt|auto)")
	pf.StringVar(&connCfg.Auth, "auth", "anonymous", "Authentication mode (anonymous|username|certificate|issued)")
	pf.StringVar(&connCfg.Username, "username", "", "Username for --auth username")
	pf.StringVar(&connCfg.Password, "password", "", "Password for --auth username (visible in the process list: prefer --password-file or OPCUACTL_PASSWORD)")
	pf.String("password-file", "", "File with the password for --auth username, - for stdin (or OPCUACTL_PASSWORD_FILE)")
	pf.StringVar(&connCfg.AuthPolicyID, "auth-policy-id", "", "User token PolicyId (usually set automatically with security auto)")
	pf.StringVar(&connCfg.Token, "token", "", "Issued token (raw or base64) for --auth issued (visible in the process list: prefer --token-file or OPCUACTL_TOKEN)")
	pf.StringVar(&connCfg.TokenFile, "token-file", "", "Issued token file for --auth issued")
	pf.StringVar(&connCfg.CertFile, "cert", "", "Client certificate file (PEM/DER; RSA, ECDSA incl. Brainpool, Ed25519 or Ed448) for secure channel and/or certificate auth")
	pf.StringVar(&connCfg.KeyFile, "key", "", "Client private key file (PEM/DER)")
	pf.StringVar(&connCfg.ServerCertFile, "server-cert", "", "Server certificate file (overrides endpoint cert when set)")
	pf.StringArrayVar(&connCfg.TrustedCertFiles, "trusted-cert", nil, "Trusted CA or self-signed server cert (repeatable; PEM/DER)")
	pf.BoolVar(&connCfg.InsecureNoSecurity, "insecure-no-security", false, "Allow no message security (policy and mode None): anyone on the network can read and change the traffic, passwords included")
	pf.BoolVar(&connCfg.InsecureSkipVerify, "insecure-skip-verify", false, "Skip server certificate verification (INSECURE)")
	pf.StringSliceVar(&connCfg.AllowObsoletePolicies, "allow-obsolete-policy", nil, "Allow an obsolete security policy, which relies on SHA-1 (Basic128Rsa15|Basic256; repeatable). Other policies are not affected")
	pf.StringVar(&connCfg.TrustListDir, "trust-list", "", "Trust list: a directory with trusted/certs, trusted/crl, issuer/certs and issuer/crl. Every CA then needs a current CRL")
	pf.StringArrayVar(&connCfg.IssuerCertFiles, "issuer-cert", nil, "CA certificate, or certificate and CRL, that completes chains without being trusted (repeatable). Every CA then needs a current CRL")
	pf.StringArrayVar(&connCfg.CRLFiles, "crl", nil, "Certificate revocation list of a CA (repeatable; PEM/DER). Every CA then needs a current CRL")
	pf.BoolVar(&connCfg.SuppressRevocationUnknown, "suppress-revocation-unknown", false, "Accept a server certificate whose CA has no current CRL in the trust list (a revoked one is refused in any case)")
	pf.BoolVar(&connCfg.SuppressIssuerRevocationUnknown, "suppress-issuer-revocation-unknown", false, "Accept a CA certificate whose CA has no current CRL in the trust list (a revoked one is refused in any case)")
	pf.StringVar(&connCfg.OnUntrusted, "on-untrusted", conn.OnUntrustedReject, "A server certificate that is valid but not trusted: reject | ask (on a terminal) | accept-valid (INSECURE)")
	pf.BoolVar(&connCfg.CreateCert, "create-cert", false, "Create --cert and --key, a self-signed certificate and its RSA key, when neither file exists")
	pf.StringArrayVar(&connCfg.CertIssuerFiles, "cert-issuer", nil, "CA certificate to send after --cert, for servers that do not have it (repeatable; PEM/DER)")
	pf.StringSliceVar(&connCfg.Locales, "locale", nil, "Locales for texts the server localizes, in order of preference (de,en)")
	pf.DurationVar(&connCfg.SessionTimeout, "session-timeout", 0, "Session timeout to ask for (0: the library default)")
	pf.StringVar(&sessionKeepAlive, "session-keep-alive", "auto", "How long the session may go without a request before a keep-alive: auto (half the session timeout) | off | a duration")
	pf.BoolVar(&connCfg.DecodeTypes, "decode-types", false, "Decode structures of types opcuactl does not know with the DataTypeDefinition of the server (costs reads per type)")
	pf.BoolVar(&connCfg.ECCSignLegacyKeyLength, "ecc-sign-legacy-key-length", false, "Security mode Sign with ECC_nistP256/P384 or ECC_brainpoolP256r1/P384r1: derive the keys as open62541 v1.5.9 and earlier (and opcuactl v0.18.1 and earlier) do, not as Part 6 §6.8.1 asks")
	pf.StringVar(&connCfg.ReverseListen, "reverse-listen", "", "Reverse connect: listen on this address (host:port) and wait for the server to connect")
	pf.StringVar(&connCfg.ReverseServerURI, "reverse-server-uri", "", "Reverse connect: only accept the server announcing this ApplicationUri")
	pf.StringVar(&connCfg.TLSCAFile, "tls-ca", "", "opc.wss/opc.https: PEM file with the roots for the server's TLS certificate (default: system roots)")
	pf.StringVar(&connCfg.TLSCertFile, "tls-cert", "", "opc.wss/opc.https: client TLS certificate (PEM) for mutual TLS")
	pf.StringVar(&connCfg.TLSKeyFile, "tls-key", "", "opc.wss/opc.https: private key (PEM) of --tls-cert")
	pf.BoolVar(&connCfg.TLSInsecureSkipVerify, "tls-insecure-skip-verify", false, "opc.wss/opc.https: do not verify the server's TLS certificate (INSECURE, development only)")
	pf.StringVar(&transportFlag, "transport", "", "Transport mapping (tcp|wss|https|wss-uajson|https-uajson; default: UA Binary over the scheme of --endpoint)")
	pf.StringVar(&jsonContentType, "json-content-type", "", "https-uajson: Content-Type of the requests (standard: application/json | legacy: application/opcua+uajson, for UA-.NETStandard)")
	pf.StringVar(&returnDiagnostics, "return-diagnostics", "", "Ask the server for DiagnosticInfos and print them on failures (none|service|operation|all)")
	pf.DurationVar(&connCfg.Timeout, "timeout", 10*time.Second, "Connection/operation timeout")
	pf.StringVarP(&outputFormat, "format", "f", "table", "Output format (table|json|yaml|csv|jsonl)")
	pf.BoolVar(&prettyOutput, "pretty", false, "Pretty-print structured output")
	pf.BoolVarP(&verbose, "verbose", "v", false, "Verbose output")
	pf.BoolVarP(&quiet, "quiet", "q", false, "Quiet mode: emit only the primary value (for scripting)")
	pf.StringVar(&namespace, "namespace", "", "Default namespace (index or URI) for node ID shorthand")

	_ = rootCmd.RegisterFlagCompletionFunc("format", fixedCompletion(formatValues))
	_ = rootCmd.RegisterFlagCompletionFunc("security-policy", fixedCompletion(securityPolicyValues))
	_ = rootCmd.RegisterFlagCompletionFunc("security-mode", fixedCompletion(securityModeValues))
	_ = rootCmd.RegisterFlagCompletionFunc("auth", fixedCompletion(authValues))
	_ = rootCmd.RegisterFlagCompletionFunc("allow-obsolete-policy", fixedCompletion(obsoletePolicyValues))
	_ = rootCmd.RegisterFlagCompletionFunc("session-keep-alive", fixedCompletion([]string{"auto", "off"}))
	_ = rootCmd.RegisterFlagCompletionFunc("on-untrusted", fixedCompletion(onUntrustedValues))
	_ = rootCmd.RegisterFlagCompletionFunc("return-diagnostics", fixedCompletion(returnDiagnosticsValues))
	_ = rootCmd.RegisterFlagCompletionFunc("transport", fixedCompletion(transportValues))
	_ = rootCmd.RegisterFlagCompletionFunc("json-content-type", fixedCompletion(jsonContentTypeValues))

	rootCmd.AddCommand(
		newDiscoverCmd(),
		newBrowseCmd(),
		newFindCmd(),
		newGetCmd(),
		newWriteCmd(),
		newCallCmd(),
		newMonitorCmd(),
		newHistoryCmd(),
		newAlarmsCmd(),
		newDiagnosticsCmd(),
		newFileCmd(),
		newNodesCmd(),
		newFxCmd(),
		newGDSCmd(),
		newRolesCmd(),
		newExportCmd(),
		newPubSubCmd(),
		newPingCmd(),
		newServeCmd(),
		newVersionCmd(),
		newCompletionCmd(),
	)
	registerDefaultCompletions(rootCmd)
}

// applyEnvOverrides fills unset flags from the environment. Explicit CLI flags win.
func applyEnvOverrides(cmd *cobra.Command) error {
	flags := cmd.Flags()
	setString := func(name, env string, target *string) {
		if flags.Changed(name) {
			return
		}
		if v := os.Getenv(env); v != "" {
			*target = v
		}
	}

	setString("endpoint", "OPCUACTL_ENDPOINT", &connCfg.Endpoint)
	setString("security-policy", "OPCUACTL_SECURITY_POLICY", &connCfg.SecurityPolicy)
	setString("security-mode", "OPCUACTL_SECURITY_MODE", &connCfg.SecurityMode)
	setString("auth", "OPCUACTL_AUTH", &connCfg.Auth)
	setString("username", "OPCUACTL_USERNAME", &connCfg.Username)
	setString("auth-policy-id", "OPCUACTL_AUTH_POLICY_ID", &connCfg.AuthPolicyID)
	setString("token", "OPCUACTL_TOKEN", &connCfg.Token)
	setString("token-file", "OPCUACTL_TOKEN_FILE", &connCfg.TokenFile)
	setString("cert", "OPCUACTL_CERT", &connCfg.CertFile)
	setString("key", "OPCUACTL_KEY", &connCfg.KeyFile)
	setString("server-cert", "OPCUACTL_SERVER_CERT", &connCfg.ServerCertFile)
	setString("trust-list", "OPCUACTL_TRUST_LIST", &connCfg.TrustListDir)
	setString("reverse-listen", "OPCUACTL_REVERSE_LISTEN", &connCfg.ReverseListen)
	setString("reverse-server-uri", "OPCUACTL_REVERSE_SERVER_URI", &connCfg.ReverseServerURI)
	setString("tls-ca", "OPCUACTL_TLS_CA", &connCfg.TLSCAFile)
	setString("tls-cert", "OPCUACTL_TLS_CERT", &connCfg.TLSCertFile)
	setString("tls-key", "OPCUACTL_TLS_KEY", &connCfg.TLSKeyFile)
	setString("transport", "OPCUACTL_TRANSPORT", &transportFlag)
	setString("json-content-type", "OPCUACTL_JSON_CONTENT_TYPE", &jsonContentType)
	setString("return-diagnostics", "OPCUACTL_RETURN_DIAGNOSTICS", &returnDiagnostics)
	setString("format", "OPCUACTL_OUTPUT_FORMAT", &outputFormat)
	setString("format", "OPCUACTL_FORMAT", &outputFormat) // the canonical name wins
	setString("namespace", "OPCUACTL_NAMESPACE", &namespace)

	if !flags.Changed("trusted-cert") {
		if v := os.Getenv("OPCUACTL_TRUSTED_CERT"); v != "" {
			connCfg.TrustedCertFiles = splitCSV(v)
		}
	}

	setList := func(name, env string, target *[]string) {
		if v := os.Getenv(env); v != "" && !flags.Changed(name) {
			*target = splitCSV(v)
		}
	}
	setList("allow-obsolete-policy", "OPCUACTL_ALLOW_OBSOLETE_POLICY", &connCfg.AllowObsoletePolicies)
	setList("issuer-cert", "OPCUACTL_ISSUER_CERT", &connCfg.IssuerCertFiles)
	setList("crl", "OPCUACTL_CRL", &connCfg.CRLFiles)
	setList("locale", "OPCUACTL_LOCALE", &connCfg.Locales)

	if !flags.Changed("insecure-no-security") {
		if v := os.Getenv("OPCUACTL_INSECURE_NO_SECURITY"); v != "" {
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("invalid OPCUACTL_INSECURE_NO_SECURITY %q: %w", v, err)
			}
			connCfg.InsecureNoSecurity = b
		}
	}

	if !flags.Changed("tls-insecure-skip-verify") {
		if v := os.Getenv("OPCUACTL_TLS_INSECURE_SKIP_VERIFY"); v != "" {
			b, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("invalid OPCUACTL_TLS_INSECURE_SKIP_VERIFY %q: %w", v, err)
			}
			connCfg.TLSInsecureSkipVerify = b
		}
	}

	if !flags.Changed("timeout") {
		if v := os.Getenv("OPCUACTL_TIMEOUT"); v != "" {
			d, err := time.ParseDuration(v)
			if err != nil {
				return fmt.Errorf("invalid OPCUACTL_TIMEOUT %q: %w", v, err)
			}
			connCfg.Timeout = d
		}
	}
	return nil
}

// validateGlobalFlags checks the global flags that every command shares:
// the --return-diagnostics mask, the transport and the TLS files, so that a
// typo fails before anything is sent.
func validateGlobalFlags(cmd *cobra.Command) error {
	mask, err := parse.ReturnDiagnostics(returnDiagnostics)
	if err != nil {
		return exitCodef(exitUsage, "invalid --return-diagnostics: %v", err)
	}
	connCfg.ReturnDiagnostics = mask
	if connCfg.TransportProfile, err = conn.ParseTransport(transportFlag); err != nil {
		return exitCodef(exitUsage, "invalid --transport: %v", err)
	}
	if err := connCfg.ValidateTransport(); err != nil {
		return exitCode(exitUsage, err)
	}
	if connCfg.JSONContentType, err = conn.ParseJSONContentType(jsonContentType); err != nil {
		return exitCodef(exitUsage, "invalid --json-content-type: %v", err)
	}
	if err := connCfg.ValidateTrust(cmd.Name() == "serve"); err != nil {
		return exitCode(exitUsage, err)
	}
	if connCfg.OnUntrusted == conn.OnUntrustedAsk && !stdinIsTerminal() {
		return exitCodef(exitUsage, "--on-untrusted ask needs a terminal")
	}
	connCfg.AskUntrusted = askUntrusted
	if connCfg.SessionKeepAlive, err = parseKeepAlive(sessionKeepAlive); err != nil {
		return exitCode(exitUsage, err)
	}
	if connCfg.SessionTimeout < 0 {
		return exitCodef(exitUsage, "invalid --session-timeout %v", connCfg.SessionTimeout)
	}
	if _, err := connCfg.TLSConfig(); err != nil {
		return exitCode(exitUsage, err)
	}
	if connCfg.TLSInsecureSkipVerify {
		fmt.Fprintln(os.Stderr, "Warning: --tls-insecure-skip-verify: the TLS certificate of the server is not verified (INSECURE, development only)")
	}
	if connCfg.InsecureSkipVerify {
		fmt.Fprintln(os.Stderr, "Warning: --insecure-skip-verify: the application certificate of the server is not verified (INSECURE, development only)")
	}
	if connCfg.OnUntrusted == conn.OnUntrustedAccept {
		fmt.Fprintln(os.Stderr, "Warning: --on-untrusted accept-valid: any valid certificate is accepted, the server is not authenticated (INSECURE)")
	}
	return nil
}

// parseKeepAlive parses --session-keep-alive: nil for the library default,
// 0 for none.
func parseKeepAlive(s string) (*time.Duration, error) {
	var d time.Duration
	switch s {
	case "auto":
		return nil, nil
	case "off":
		return &d, nil
	}
	d, err := time.ParseDuration(s)
	if err != nil || d <= 0 {
		return nil, fmt.Errorf("invalid --session-keep-alive %q (auto|off|a duration such as 30s)", s)
	}
	return &d, nil
}

// askUntrusted asks on the terminal whether to connect to a server whose
// certificate is valid but not trusted.
func askUntrusted(chain []*x509.Certificate) bool {
	fmt.Fprintf(os.Stderr, "The certificate of the server is not trusted:\n%s\nCompare the fingerprint with the one the server shows. Connect? [y/N] ", conn.DescribeCertificate(chain[0]))
	line, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "y")
}

func splitCSV(s string) []string {
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// Execute runs the root command. An error the command did not print itself
// (flag validation, cobra's own errors) is printed on stderr, so that no
// command fails silently.
func Execute() error {
	format.ResetPrinted()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	rootCtx.Store(&ctx)
	err := rootCmd.ExecuteContext(ctx)
	if err != nil && !format.ErrPrinted(err.Error()) {
		format.Errf("%v", err)
	}
	printServiceDiagnostic(os.Stderr, err)
	return err
}
