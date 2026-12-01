// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/opcuactl/internal/model"
)

func TestE2E_KeyCredential(t *testing.T) {
	var mu sync.Mutex
	var saved []server.KeyCredential
	_, admin := adminServer(t, server.WithPubSub(nil), server.WithManagedKeyCredentials(func(_ context.Context, creds []server.KeyCredential) error {
		mu.Lock()
		defer mu.Unlock()
		saved = creds
		return nil
	}))
	args := func(a ...string) []string { return append(append([]string{"gds", "keycredential"}, a...), admin...) }
	secret := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(secret, []byte("s3cret-value\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	refused(t, exitSafety, args("create", "broker", "--resource", "urn:broker"), "--yes")
	wantContains(t, mustRun(t, args("create", "broker", "--resource", "urn:broker", "--url", "mqtts://broker:8883", "--profile", "urn:profile", "--yes")...), "create", "broker", "Good")
	list := runJSON[[]model.KeyCredential](t, args("list")...)
	if len(list) != 1 || list[0].Name != "broker" || list[0].ResourceURI != "urn:broker" || list[0].ProfileURI != "urn:profile" || len(list[0].EndpointURLs) != 1 {
		t.Fatalf("list = %+v", list)
	}
	wantContains(t, mustRun(t, args("list")...), "RESOURCE", "mqtts://broker:8883")

	for name, extra := range map[string][]string{"broker": nil, list[0].NodeID: {"--encrypt", "--encrypt-policy", "Basic256Sha256"}} {
		refused(t, exitSafety, args("update", name, "--id", "plc7", "--secret-file", secret), "--yes")
		out, errOut, err := runCLI(t, args(append([]string{"update", name, "--id", "plc7", "--secret-file", secret, "--yes", "--verbose"}, extra...)...)...)
		if err != nil {
			t.Fatalf("%v\n%s", err, errOut)
		}
		if strings.Contains(out+errOut, "s3cret") {
			t.Errorf("the output has the secret:\n%s%s", out, errOut)
		}
		mu.Lock()
		if len(saved) != 1 || saved[0].CredentialID != "plc7" || saved[0].Secret != "s3cret-value" {
			t.Errorf("saved %d credentials, %q", len(saved), saved[0].CredentialID)
		}
		saved = nil
		mu.Unlock()
	}

	for _, a := range [][]string{
		{"create", "x"}, {"update", "broker", "--id", "x"}, {"update", "broker", "--secret-file", secret},
		{"update", "broker", "--id", "x", "--secret-file", secret, "--encrypt-policy", "Basic256Sha256"},
	} {
		refused(t, exitUsage, args(append(a, "--yes")...))
	}
	refused(t, exitSafety, args("update", "broker", "--id", "x", "--secret-file", "-"), "needs --yes")
	refused(t, exitInvalidInput, args("update", "broker", "--id", "x", "--secret-file", secret+"-none", "--yes"), "--secret-file")
	refused(t, exitInvalidInput, args("update", "nothing", "--id", "x", "--secret-file", secret, "--yes"), "no KeyCredential")
	refused(t, exitInvalidInput, args("delete", "nothing", "--yes"), "no KeyCredential")
	refused(t, exitProtocol, args("create", "broker", "--resource", "urn:broker", "--yes"), "creating the KeyCredential")
	refused(t, exitSafety, args("delete", "broker"), "--yes")
	wantContains(t, mustRun(t, args("delete", "broker", "--yes")...), "delete", "Good")
	refused(t, exitProtocol, args("delete", list[0].NodeID, "--yes"), "deleting the KeyCredential")
	refused(t, exitProtocol, args("update", list[0].NodeID, "--id", "x", "--secret-file", secret, "--yes"), "updating the KeyCredential")

	plain := startServer(t)
	refused(t, exitProtocol, []string{"gds", "keycredential", "create", "x", "--resource", "urn:x", "--yes", "-e", plain.url}, "SignAndEncrypt")
	_, user := adminServer(t, server.WithPubSub(nil), withRoles())
	refused(t, exitPermission, append([]string{"gds", "keycredential", "create", "x", "--resource", "urn:x", "--yes"}, user...))
}
