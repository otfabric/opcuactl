// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/otfabric/go-opcua/id"
	"github.com/otfabric/go-opcua/pubsub/security"
	"github.com/otfabric/go-opcua/server"
	"github.com/otfabric/go-opcua/ua"
	"github.com/otfabric/opcuactl/internal/model"
)

// sksServer starts a Security Key Service with the SecurityGroup sg, which is
// a target of SetSecurityKeys for the group "pushed" too.
func sksServer(t *testing.T) (*security.KeyService, *security.KeyRing, []string) {
	t.Helper()
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	ks := security.NewKeyService(security.WithAuthorizer(security.AllowAll))
	if err := ks.AddSecurityGroup(security.SecurityGroupConfig{SecurityGroupID: "sg", SecurityPolicyURI: security.PolicyURIAes256CTR,
		KeyLifetime: time.Hour, MaxFutureKeyCount: 3, MaxPastKeyCount: 1}); err != nil {
		t.Fatal(err)
	}
	rings := &security.KeyRings{}
	ring := security.NewKeyRing("pushed", security.Aes256CTR())
	rings.Add(ring)
	s := startServerWith(t, func(srv *server.Server) {
		if _, err := srv.EnableSecurityKeyService(ks); err != nil {
			t.Fatal(err)
		}
		if err := srv.EnableSecurityKeyPush(rings, server.SKSAuthorizer(security.AllowAll)); err != nil {
			t.Fatal(err)
		}
	}, server.ApplicationIdentity(srvID.der, srvID.key), server.EnableSecurity("Basic256Sha256", ua.MessageSecurityModeSignAndEncrypt), trusting(cli),
		withRoles(ua.RoleSecurityAdmin, ua.RoleConfigureAdmin, ua.RoleSecurityKeyServerPush, ua.RoleSecurityKeyServerAdmin))
	return ks, ring, []string{"-e", s.url, "--security-policy", "Basic256Sha256", "--security-mode", "SignAndEncrypt",
		"--cert", cli.certFile, "--key", cli.keyFile, "--trusted-cert", srvID.certFile}
}

// TestE2E_SKSGroups manages the SecurityGroups of a Security Key Service.
func TestE2E_SKSGroups(t *testing.T) {
	ks, _, admin := sksServer(t)
	run := func(args ...string) string {
		t.Helper()
		return strings.TrimSpace(mustRun(t, append(append([]string{"pubsub", "sks"}, args...), admin...)...))
	}
	groups := func() map[string]model.SecurityGroup {
		t.Helper()
		m := map[string]model.SecurityGroup{}
		for _, g := range runJSON[[]model.SecurityGroup](t, append([]string{"pubsub", "sks", "groups"}, admin...)...) {
			m[g.Path] = g
		}
		return m
	}
	if g := groups()["sg"]; g.Kind != "group" || g.SecurityGroupID != "sg" || g.KeyLifetime != "1h0m0s" || g.MaxFutureKeyCount != 3 ||
		g.MaxPastKeyCount != 1 || g.SecurityPolicyURI != security.PolicyURIAes256CTR || g.Folder != sksRoot.String() {
		t.Errorf("sg: %+v", g)
	}
	folder := run("add-folder", "Plant", "--yes", "-q")
	run("add-folder", "Line", "--folder", "Plant", "--yes")
	wantContains(t, run("add-group", "sg2", "--folder", folder, "--key-lifetime", "30m", "--max-future-keys", "5", "--max-past-keys", "2", "--yes"), "sg2", "Good")
	run("add-group", "sg3", "--folder", "Plant/Line", "--policy", security.PolicyURIAes128CTR, "--yes")
	got := groups()
	if g := got["Plant/sg2"]; g.KeyLifetime != "30m0s" || g.MaxFutureKeyCount != 5 || g.MaxPastKeyCount != 2 {
		t.Errorf("sg2: %+v", g)
	}
	if g := got["Plant/Line/sg3"]; g.SecurityPolicyURI != security.PolicyURIAes128CTR || g.Folder != got["Plant/Line"].NodeID {
		t.Errorf("sg3: %+v", g)
	}
	wantContains(t, run("groups"), "Plant/Line/sg3", "folder", "1 past, 3 future")

	before, _ := ks.CurrentTokenID("sg")
	run("force-rotation", "sg", "--yes")
	if after, _ := ks.CurrentTokenID("sg"); after != before+1 {
		t.Errorf("force-rotation: token %d after %d", after, before)
	}
	run("invalidate-keys", got["sg"].NodeID, "--yes")
	if after, _ := ks.CurrentTokenID("sg"); after < before+4 {
		t.Errorf("invalidate-keys: token %d after %d", after, before)
	}
	wantContains(t, run("remove-group", "Plant/Line/sg3", "--yes"), "remove", "Good")
	run("remove-folder", "Plant", "--yes")
	if got := groups(); len(got) != 1 {
		t.Errorf("left: %+v", got)
	}

	fail := func(code int, args []string, want ...string) {
		t.Helper()
		refused(t, code, append(append([]string{"pubsub", "sks"}, args...), admin...), want...)
	}
	fail(exitSafety, []string{"add-group", "x"}, "--yes")
	fail(exitSafety, []string{"add-folder", "x"}, "--yes")
	fail(exitSafety, []string{"remove-group", "sg"}, "--yes")
	fail(exitUsage, []string{"add-group", "x", "--key-lifetime", "-1s", "--yes"}, "negative")
	fail(exitInvalidInput, []string{"add-group", "x", "--folder", "none", "--yes"}, `no security folder "none"`)
	fail(exitInvalidInput, []string{"add-folder", "x", "--folder", "none", "--yes"}, `no security folder "none"`)
	fail(exitInvalidInput, []string{"remove-group", "none", "--yes"}, `no security group "none"`)
	fail(exitProtocol, []string{"add-group", "sg", "--yes"}, "adding the SecurityGroup sg")
	run("add-folder", "Twice", "--yes")
	fail(exitProtocol, []string{"add-folder", "Twice", "--yes"}, "adding the folder Twice")
}

// TestE2E_SKSDenied: a service that lets nobody change it.
func TestE2E_SKSDenied(t *testing.T) {
	srvID, cli := newIdentity(t, "rsa", serverURI), newIdentity(t, "rsa", clientURI)
	ks := security.NewKeyService(security.WithAuthorizer(func(context.Context, *security.Caller, security.Operation, string) error {
		return ua.StatusBadUserAccessDenied
	}))
	if err := ks.AddSecurityGroup(security.SecurityGroupConfig{SecurityGroupID: "sg", SecurityPolicyURI: security.PolicyURIAes256CTR, KeyLifetime: time.Hour}); err != nil {
		t.Fatal(err)
	}
	s := startServerWith(t, func(srv *server.Server) {
		if _, err := srv.EnableSecurityKeyService(ks); err != nil {
			t.Fatal(err)
		}
	}, server.ApplicationIdentity(srvID.der, srvID.key), server.EnableSecurity("Basic256Sha256", ua.MessageSecurityModeSignAndEncrypt), trusting(cli))
	for _, a := range []string{"remove-group", "invalidate-keys", "force-rotation"} {
		refused(t, exitPermission, []string{"pubsub", "sks", a, "sg", "--yes", "-e", s.url, "--security-policy", "Basic256Sha256",
			"--security-mode", "SignAndEncrypt", "--cert", cli.certFile, "--key", cli.keyFile, "--trusted-cert", srvID.certFile},
			a+" sg", "SecurityKeyServerAdmin")
	}
}

// TestE2E_SKSSetKeys pushes keys from a file.
func TestE2E_SKSSetKeys(t *testing.T) {
	ks, ring, admin := sksServer(t)
	file := filepath.Join(t.TempDir(), "keys.json")
	out := mustRun(t, append([]string{"pubsub", "sks", "get-keys", "--security-group", "sg", "--future-keys", "2", "--show-keys", "--format", "json"}, admin...)...)
	write := func(s string) {
		t.Helper()
		if err := os.WriteFile(file, []byte(s), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	write(out)
	set := func(args ...string) []string {
		return append(append([]string{"pubsub", "sks", "set-keys", "--keys-file", file}, args...), admin...)
	}
	printed := mustRun(t, set("--security-group", "pushed", "--time-to-next-key", "10m", "--yes")...)
	wantContains(t, printed, "set-keys", "pushed", "Good")
	want, _ := ks.CurrentTokenID("sg")
	if got := ring.CurrentTokenID(); got != want {
		t.Errorf("token %d, want %d", got, want)
	}
	for _, k := range runJSONKeys(t, out) {
		if strings.Contains(printed, k) {
			t.Error("a key was printed")
		}
	}

	refused(t, exitSafety, set("--security-group", "pushed"), "--yes", "3 keys")
	refused(t, exitProtocol, set("--yes"), "SetSecurityKeys") // sg is not a group of the target
	refused(t, exitUsage, append([]string{"pubsub", "sks", "set-keys", "--yes"}, admin...), "--keys-file")
	refused(t, exitUsage, set("--time-to-next-key", "-1s", "--yes"), "negative")
	write(strings.Replace(out, `"keyLifetime":"1h0m0s"`, `"keyLifetime":"-1h"`, 1))
	if b, _ := os.ReadFile(file); string(b) == out {
		write(strings.Replace(out, `"keyLifetime": "1h0m0s"`, `"keyLifetime": "-1h"`, 1))
	}
	refused(t, exitInvalidInput, set("--yes"), "negative time")
	write(strings.Replace(out, `"sg"`, `""`, 1))
	refused(t, exitUsage, set("--yes"), "names no SecurityGroup")
	write(`{}`)
	refused(t, exitInvalidInput, set("--yes"), "no keys")
	write(`{`)
	refused(t, exitInvalidInput, set("--yes"), "keys.json")
}

func runJSONKeys(t *testing.T, out string) (keys []string) {
	t.Helper()
	for _, part := range strings.Split(out, `"key": "`)[1:] {
		keys = append(keys, part[:strings.Index(part, `"`)])
	}
	return keys
}

func TestSecurityGroupsOddServers(t *testing.T) {
	for ms, want := range map[float64]string{1500: "1.5s", 1e300: "1e+300ms", math.Inf(1): "+Infms"} {
		if got := millis(ms); got != want {
			t.Errorf("millis(%g) = %q, want %q", ms, got, want)
		}
	}
	if got := millis(math.NaN()); got != "NaNms" {
		t.Errorf("millis(NaN) = %q", got)
	}

	// A folder that is below itself, an object of another type and one
	// without a type, and properties that cannot be browsed.
	obj := func(n, typ uint32) *ua.ReferenceDescription {
		ref := &ua.ReferenceDescription{ReferenceTypeID: ua.NewNumericNodeID(0, id.Organizes), IsForward: true, NodeClass: ua.NodeClassObject,
			NodeID: ua.NewNumericExpandedNodeID(1, n), BrowseName: &ua.QualifiedName{NamespaceIndex: 1, Name: "x"}, DisplayName: &ua.LocalizedText{}}
		ref.TypeDefinition = ua.NewNumericExpandedNodeID(0, typ)
		return ref
	}
	browse := func(refs map[uint32][]*ua.ReferenceDescription) *testServer {
		return answering(t, id.BrowseRequestEncodingDefaultBinary, func(r ua.Request) ua.Response {
			res := &ua.BrowseResponse{ResponseHeader: answerHeader(r)}
			for _, d := range r.(*ua.BrowseRequest).NodesToBrowse {
				result := &ua.BrowseResult{References: refs[d.NodeID.IntID()]}
				if d.NodeID.IntID() == 9 {
					result.StatusCode = ua.StatusBadNodeIDUnknown
				}
				res.Results = append(res.Results, result)
			}
			return res
		})
	}
	s := browse(map[uint32][]*ua.ReferenceDescription{
		id.PublishSubscribeSecurityGroups: {obj(1, id.SecurityGroupFolderType), obj(2, id.FolderType)},
		1:                                 {obj(1, id.SecurityGroupFolderType)},
	})
	if got := runJSON[[]model.SecurityGroup](t, "pubsub", "sks", "groups", "-e", s.url); len(got) != 1 || got[0].Kind != "folder" {
		t.Errorf("groups: %+v", got)
	}
	s = browse(map[uint32][]*ua.ReferenceDescription{id.PublishSubscribeSecurityGroups: {obj(9, id.SecurityGroupType)}})
	refused(t, exitProtocol, []string{"pubsub", "sks", "groups", "-e", s.url}, "BadNodeIDUnknown")
	refused(t, exitProtocol, []string{"pubsub", "sks", "remove-group", "x", "--yes", "-e", s.url}, "reading the SecurityGroups")
	s = browse(map[uint32][]*ua.ReferenceDescription{id.PublishSubscribeSecurityGroups: {obj(9, id.SecurityGroupFolderType)}})
	refused(t, exitProtocol, []string{"pubsub", "sks", "groups", "-e", s.url}, "BadNodeIDUnknown")
}
