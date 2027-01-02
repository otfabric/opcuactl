// SPDX-License-Identifier: MIT

//go:build interop

package interop

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// InteropRelease is the opcua-interop release whose images and baseline
// fixture the suite uses. Override one image with
// OPCUACTL_INTEROP_<ADAPTER>_IMAGE (upper case, "-" as "_").
const InteropRelease = "v0.29.1"

// images pins the InteropRelease server images by multi-arch index digest
// (the release's manifest.json), so a re-pushed tag cannot change what the
// suite tests. dotnet-gds is left out: it is a GDS, not a fixture server.
var images = map[string]string{
	"open62541":   "ghcr.io/otfabric/opcua-interop-open62541@sha256:bb05a367d337cf6526eabd04210fa84308dd6f3029a7a1b14460af1bd21e459d",
	"milo":        "ghcr.io/otfabric/opcua-interop-milo@sha256:bf700c4b68c1c40cdeda8120bc9c1b8e6d0a5fd7bd4716b7134a58ede66f9f9a",
	"async-opcua": "ghcr.io/otfabric/opcua-interop-async-opcua@sha256:6d7d76650e2d5233f4ba3a83f91329a462e5483ba859b262b54fab2c2988fb99",
	"dotnet":      "ghcr.io/otfabric/opcua-interop-dotnet@sha256:189b8768ce919369eef5d4dc7e6868c4c97b5c99eee1e82716265438e6192168",
	"node-opcua":  "ghcr.io/otfabric/opcua-interop-node-opcua@sha256:c0d23c7b8b96aaef2ac002f32a0fec348f7d524892c6f6a67455830e2d5cc09d",
	"asyncua":     "ghcr.io/otfabric/opcua-interop-asyncua@sha256:515dd2cdb57ded031e6afa600db96530033c854a37ae546ec9f6a6e1f687d1e7",
	"o6-python":   "ghcr.io/otfabric/opcua-interop-o6-python@sha256:5f13c9b76f4184de685037edf614fb2d58deff0e0d559cdecc4dd468c701b7c4",
	"awcullen":    "ghcr.io/otfabric/opcua-interop-awcullen@sha256:1fa50870761f8c3b9bb36827764f7fdd86ece5abd8da19cf61edb35bec93f720",
}

var adapters = []string{"open62541", "milo", "async-opcua", "dotnet", "node-opcua", "asyncua", "o6-python", "awcullen"}

// modelURI is the namespace of the fixture's nodes.
const modelURI = "urn:otfabric:opcua-interop:model"

// binDir holds opcuactl built for Linux and the architecture of the Docker
// server; it runs in the network namespace of each server container, so the
// suite does not depend on how the host reaches published ports.
var binDir string

// dockerErr is set when Docker is not available: the tests skip, or fail
// with OPCUACTL_REQUIRE_INTEROP=1. setupErr is set when Docker is there but
// the binary could not be built: the tests fail.
var dockerErr, setupErr error

func TestMain(m *testing.M) {
	var stderr bytes.Buffer
	cmd := exec.Command("docker", "version", "--format", "{{.Server.Arch}}")
	cmd.Stderr = &stderr
	arch, err := cmd.Output()
	if err != nil {
		dockerErr = fmt.Errorf("%w: %s", err, strings.TrimSpace(stderr.String()))
		os.Exit(m.Run())
	}
	dir, err := os.MkdirTemp("", "opcuactl-interop-")
	if err != nil {
		setupErr = err
		os.Exit(m.Run())
	}
	binDir = dir
	setupErr = buildLinux(dir, goarch(strings.TrimSpace(string(arch))))
	code := m.Run()
	_ = os.RemoveAll(dir)
	os.Exit(code)
}

// goarch maps the architecture a Docker server reports to GOARCH; a
// daemon may report the kernel's name (aarch64, x86_64).
func goarch(arch string) string {
	switch arch {
	case "aarch64":
		return "arm64"
	case "x86_64":
		return "amd64"
	}
	return arch
}

// buildLinux builds opcuactl for Linux and arch into dir, which the
// container's user reads through a bind mount.
func buildLinux(dir, arch string) error {
	if err := os.Chmod(dir, 0o755); err != nil {
		return err
	}
	var out bytes.Buffer
	build := exec.Command("go", "build", "-o", filepath.Join(dir, "opcuactl"), "..")
	build.Env = append(os.Environ(), "GOOS=linux", "GOARCH="+arch, "CGO_ENABLED=0")
	build.Stdout, build.Stderr = &out, &out
	if err := build.Run(); err != nil {
		return fmt.Errorf("build opcuactl for linux/%s: %w\n%s", arch, err, out.Bytes())
	}
	return nil
}

func image(adapter string) string {
	key := "OPCUACTL_INTEROP_" + strings.ToUpper(strings.ReplaceAll(adapter, "-", "_")) + "_IMAGE"
	if v := os.Getenv(key); v != "" {
		return v
	}
	return images[adapter]
}

// skipf skips, or fails with OPCUACTL_REQUIRE_INTEROP=1.
func skipf(t *testing.T, format string, args ...any) {
	t.Helper()
	if os.Getenv("OPCUACTL_REQUIRE_INTEROP") == "1" {
		t.Fatalf("SKIP not allowed (OPCUACTL_REQUIRE_INTEROP=1): "+format, args...)
	}
	t.Skipf("SKIP: "+format, args...)
}

// server is a reference server container serving the baseline fixture.
type server struct {
	adapter, name, endpoint string
}

var containerSeq int

// startServer runs the adapter's server on the baseline fixture and returns
// it once the server wrote its readiness file.
func startServer(t *testing.T, adapter string) server {
	t.Helper()
	if dockerErr != nil {
		skipf(t, "docker not available: %v", dockerErr)
	}
	if setupErr != nil {
		t.Fatal(setupErr)
	}
	fixtures, err := filepath.Abs("testdata")
	if err != nil {
		t.Fatal(err)
	}
	containerSeq++
	name := fmt.Sprintf("opcuactl-interop-%s-%d-%d", adapter, os.Getpid(), containerSeq)
	run := exec.Command("docker", "run", "-d", "--rm", "--name", name,
		"-v", fixtures+":/fixtures:ro",
		image(adapter), "server",
		"--fixture", "/fixtures/baseline.json",
		"--advertised-host", "127.0.0.1")
	if out, err := run.CombinedOutput(); err != nil {
		t.Fatalf("start %s: %v\n%s", adapter, err, out)
	}
	t.Cleanup(func() {
		if t.Failed() {
			logs, _ := exec.Command("docker", "logs", name).CombinedOutput()
			t.Logf("%s server log:\n%s", adapter, logs)
		}
		_ = exec.Command("docker", "rm", "-f", name).Run()
	})
	deadline := time.Now().Add(3 * time.Minute)
	for exec.Command("docker", "exec", name, "test", "-f", "/run/opcua-interop/ready").Run() != nil {
		state, err := exec.Command("docker", "inspect", "-f", "{{.State.Running}}", name).Output()
		if err != nil || strings.TrimSpace(string(state)) != "true" {
			t.Fatalf("%s: the server container stopped before it was ready (%v)", adapter, err)
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s: no readiness file after 3 minutes", adapter)
		}
		time.Sleep(500 * time.Millisecond)
	}
	return server{adapter: adapter, name: name, endpoint: "opc.tcp://127.0.0.1:4840/opcua-interop"}
}

// opcuactl runs the binary in the server's network namespace with JSON
// output and decodes stdout into v.
func (s server) opcuactl(t *testing.T, v any, args ...string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	run := []string{"run", "--rm", "--network", "container:" + s.name,
		// The reference servers serve the fixture over SecurityPolicy None.
		"-e", "OPCUACTL_INSECURE_NO_SECURITY=true",
		"-v", binDir + ":/opcuactl:ro", "--entrypoint", "/opcuactl/opcuactl",
		image(s.adapter)}
	cmd := exec.CommandContext(ctx, "docker", append(append(run, args...), "--format", "json")...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("opcuactl %s: %v\nstdout: %s\nstderr: %s", strings.Join(args, " "), err, stdout.Bytes(), stderr.Bytes())
	}
	if v != nil {
		if err := json.Unmarshal(stdout.Bytes(), v); err != nil {
			t.Fatalf("opcuactl %s: decode %q: %v", strings.Join(args, " "), stdout.Bytes(), err)
		}
	}
}

type readResult struct {
	NodeID string          `json:"nodeId"`
	Value  json.RawMessage `json:"value"`
	Status string          `json:"status"`
}

func TestServers(t *testing.T) {
	for _, adapter := range adapters {
		t.Run(adapter, func(t *testing.T) {
			srv := startServer(t, adapter)
			ep := srv.endpoint

			var stages []struct{ Stage, Status string }
			srv.opcuactl(t, &stages, "ping", "-e", ep)
			for _, s := range stages {
				if s.Status != "ok" {
					t.Errorf("ping stage %s: %s", s.Stage, s.Status)
				}
			}

			var endpoints []struct {
				EndpointURL    string `json:"endpointUrl"`
				SecurityPolicy string `json:"securityPolicy"`
			}
			srv.opcuactl(t, &endpoints, "discover", "endpoints", "-e", ep)
			none := false
			for _, e := range endpoints {
				none = none || e.SecurityPolicy == "None"
			}
			if !none {
				t.Errorf("discover endpoints: no SecurityPolicy None endpoint in %+v", endpoints)
			}

			// opcuactl takes ns=<index> node IDs; the index of the model
			// namespace comes from the server's NamespaceArray (i=2255).
			var nsArray readResult
			srv.opcuactl(t, &nsArray, "get", "value", "-e", ep, "-n", "i=2255")
			var uris []string
			if err := json.Unmarshal(nsArray.Value, &uris); err != nil {
				t.Fatalf("NamespaceArray %s: %v", nsArray.Value, err)
			}
			ns := -1
			for i, u := range uris {
				if u == modelURI {
					ns = i
				}
			}
			if ns < 0 {
				t.Fatalf("NamespaceArray %v has no %s", uris, modelURI)
			}
			node := func(s string) string { return fmt.Sprintf("ns=%d;s=%s", ns, s) }

			t.Run("read", func(t *testing.T) {
				var got []readResult
				srv.opcuactl(t, &got, "get", "value", "-e", ep, "-n", node("Scalar.Int32"), "-n", node("Scalar.Boolean"))
				want := []string{"-123456789", "true"}
				if len(got) != len(want) {
					t.Fatalf("got %d results, want %d: %+v", len(got), len(want), got)
				}
				for i, r := range got {
					if r.Status != "Good" || string(r.Value) != want[i] {
						t.Errorf("%s = %s (%s), want %s (Good)", r.NodeID, r.Value, r.Status, want[i])
					}
				}
			})

			t.Run("browse", func(t *testing.T) {
				var refs []struct {
					NodeID string `json:"nodeId"`
				}
				srv.opcuactl(t, &refs, "browse", "children", "-e", ep, "--node", node("Scalars"))
				found := false
				for _, r := range refs {
					found = found || r.NodeID == node("Scalar.Int32")
				}
				if !found {
					t.Errorf("children of Scalars have no %s: %+v", node("Scalar.Int32"), refs)
				}
			})

			t.Run("write", func(t *testing.T) {
				var w struct{ Status string }
				srv.opcuactl(t, &w, "write", "value", "-e", ep, "--node", node("Access.ReadWrite"), "--value", "4242", "--type", "int32", "--yes")
				if w.Status != "Good" {
					t.Fatalf("write status %s", w.Status)
				}
				var r readResult
				srv.opcuactl(t, &r, "get", "value", "-e", ep, "-n", node("Access.ReadWrite"))
				if string(r.Value) != "4242" {
					t.Errorf("read back %s, want 4242", r.Value)
				}
			})

			t.Run("call", func(t *testing.T) {
				var c struct {
					Status          string            `json:"status"`
					OutputArguments []json.RawMessage `json:"outputArguments"`
				}
				srv.opcuactl(t, &c, "call", "method", "-e", ep, "--object", node("Methods"), "--method", node("Methods.Add"),
					"--arg", "2", "--arg", "3", "--types", "int32,int32", "--yes")
				if c.Status != "Good" || len(c.OutputArguments) != 1 || string(c.OutputArguments[0]) != "5" {
					t.Errorf("Methods.Add(2, 3) = %+v, want Good [5]", c)
				}
			})
		})
	}
}
