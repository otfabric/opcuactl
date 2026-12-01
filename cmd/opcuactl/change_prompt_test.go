// SPDX-License-Identifier: MIT

package opcuactl

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/otfabric/go-opcua/uafx"
	"github.com/otfabric/go-opcua/uafx/fxcm"
	"github.com/spf13/cobra"
)

// answerPrompt makes stdin a terminal that answers the confirmation prompt
// with answer, for the length of the test.
func answerPrompt(t *testing.T, answer string) {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin, isTerm := os.Stdin, stdinIsTerminal
	os.Stdin = r
	stdinIsTerminal = func() bool { return true }
	t.Cleanup(func() {
		os.Stdin, stdinIsTerminal = stdin, isTerm
		_ = r.Close()
	})
	go func() {
		_, _ = w.WriteString(answer + "\n")
		_ = w.Close()
	}()
}

// noTerminal makes stdin no terminal, for the length of the test.
func noTerminal(t *testing.T) {
	t.Helper()
	isTerm := stdinIsTerminal
	stdinIsTerminal = func() bool { return false }
	t.Cleanup(func() { stdinIsTerminal = isTerm })
}

// changeCommand is a command that changes a server, with arguments that are
// valid before connecting.
type changeCommand struct {
	path string
	args []string
	// readOnly are arguments that make it one that changes nothing.
	readOnly []string
	// broker: the peer is the one of --url.
	broker bool
}

// changeCommands are the commands that change a server.
func changeCommands(t *testing.T) []changeCommand {
	t.Helper()
	dir := t.TempDir()
	file := func(name, content string) string {
		f := filepath.Join(dir, name)
		if err := os.WriteFile(f, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return f
	}
	sets, err := fxcm.EncodeFile([]*uafx.ConnectionConfigurationSetConf{cmSetConf("A")})
	if err != nil {
		t.Fatal(err)
	}
	var (
		ca     = newTestCA(t)
		cert   = ca.certFile
		keys   = writeKeysFile(t)
		text   = file("secret.txt", "secret")
		config = file("pubsub.json", "{}")
		cm     = file("sets.bin", string(sets))
		change = file("connect.yaml", "commands: [CreateConnectionEndpoint]\nendpoints: [{functionalEntity: ns=1;i=1, name: A, mode: Publisher}]\n")
		verify = file("verify.yaml", "commands: [VerifyAsset, VerifyFunctionalEntity]\n")
	)
	const node, app, at = "ns=1;s=x", "ns=2;g=5f0c6a39-5f0c-4f0c-8f0c-5f0c6a395f0c", "2020-01-01T00:00:00Z"
	var cmds []changeCommand
	add := func(path string, args ...string) { cmds = append(cmds, changeCommand{path: path, args: args}) }
	for _, c := range []string{"ack", "confirm", "enable", "disable", "unshelve", "suppress", "unsuppress", "remove-from-service", "place-in-service", "silence", "reset"} {
		add("alarms "+c, node)
	}
	add("alarms comment", node, "-m", "x")
	add("alarms shelve", node, "--one-shot")
	add("alarms respond", node, "Yes")
	add("alarms metrics reset", node)
	cmds = append(cmds, changeCommand{path: "call method", args: []string{"--object", node, "--method", node}, readOnly: []string{"--introspect"}})
	add("diagnostics enable")
	add("diagnostics disable")
	add("diagnostics request-state", "running")
	add("discover register", "--server-uri", "urn:x", "--discovery-url", "opc.tcp://x:1")
	add("file put", text, "x")
	add("file mkdir", "x")
	add("file mv", "x", "y")
	add("file rm", "x")
	add("fx connect", "--ac", node, "--request", change)
	add("fx close", node, "--ac", node)
	add("fx cm process", "A", "--action", "enable")
	add("fx cm edit", "A", "--write", "x=1")
	add("fx cm import", "--file", cm, "--op", "add")
	add("fx vars set", node, node)
	add("fx vars clear", node, node)
	add("gds trustlist add", cert)
	add("gds trustlist remove", cert)
	add("gds trustlist set", cert)
	add("gds csr", "--regenerate")
	add("gds update-cert", cert)
	add("gds self-signed")
	add("gds delete-cert", "--type", "rsa")
	add("gds reset")
	add("gds apply")
	add("gds cancel")
	add("gds keycredential create", "x", "--resource", "urn:x")
	add("gds keycredential update", "x", "--id", "x", "--secret-file", text)
	add("gds keycredential delete", "x")
	add("gds pull register", "--uri", "urn:x", "--discovery-url", "opc.tcp://x:1")
	add("gds pull update", app, "--name", "x")
	add("gds pull unregister", app)
	add("gds pull request", app)
	add("gds pull finish", app, app)
	add("gds pull wait", app, app)
	add("gds pull revoke", app, cert)
	add("gds pull enroll", "--application-id", app, "--cert-out", filepath.Join(dir, "out.pem"))
	add("history annotate", "-n", node, "--at", at, "--message", "x")
	add("history delete-annotations", "-n", node, "--at", at)
	cmds = append(cmds,
		changeCommand{path: "history update-events", args: []string{"-n", node, "--event", `{"Message":"x"}`}},
		changeCommand{path: "history delete-events", args: []string{"-n", node, "--event-id", "0x01"}},
		changeCommand{path: "history update-values", args: []string{"-n", node, "--sample", at + "=1"}},
		changeCommand{path: "history delete-values", args: []string{"-n", node, "--start", at, "--end", "2020-01-02T00:00:00Z"}},
		changeCommand{path: "history delete-values", args: []string{"-n", node, "--at", at}},
	)
	add("nodes add", "--parent", "i=85", "--name", "1:X")
	add("nodes delete", node)
	add("nodes add-ref", node, node, "--ref", "Organizes")
	add("nodes delete-ref", node, node, "--ref", "Organizes")
	cmds = append(cmds, changeCommand{path: "pubsub call", args: []string{"--input", "A:Int32=1"}, broker: true})
	add("pubsub config add-connection", "--name", "x", "--url", "opc.udp://224.0.0.22:4840")
	add("pubsub config add-dataset", "--name", "x", "--var", "A="+node)
	add("pubsub config add-writer-group", "--connection", node, "--name", "x")
	add("pubsub config add-writer", "--group", node, "--name", "x", "--dataset", "x")
	add("pubsub config add-reader-group", "--connection", node, "--name", "x")
	add("pubsub config add-reader", "--group", node, "--name", "x", "--metadata-node", node, "--target", node)
	add("pubsub config add-action", "--name", "x", "--request", "A:Int32", "--target", "1:A")
	add("pubsub config remove", "connection", "--node", node)
	add("pubsub config enable")
	add("pubsub config enable", "--node", node)
	add("pubsub config disable")
	add("pubsub config diagnostics", "--reset")
	cmds = append(cmds, changeCommand{path: "pubsub config import", args: []string{config}, readOnly: []string{"--dry-run"}})
	add("pubsub sks add-group", "x")
	add("pubsub sks add-folder", "x")
	add("pubsub sks remove-group", "x")
	add("pubsub sks remove-folder", "x")
	add("pubsub sks invalidate-keys", "x")
	add("pubsub sks force-rotation", "x")
	add("pubsub sks set-keys", "--keys-file", keys, "--security-group", "x")
	add("roles add", "x")
	add("roles remove", "x")
	add("roles grant", "x", "--identity", "user:joe")
	add("roles revoke", "x", "--identity", "user:joe")
	add("roles set", "x", "--endpoints-exclude")
	cmds = append(cmds,
		changeCommand{path: "write value", args: []string{"-n", node, "--value", "1"}, readOnly: []string{"--dry-run"}},
		changeCommand{path: "write attr", args: []string{"-n", node, "--attr", "DisplayName", "--value", "x"}, readOnly: []string{"--dry-run"}},
		// What these do without the flag that changes something.
		changeCommand{path: "fx connect", readOnly: []string{"--ac", node, "--request", verify}},
		changeCommand{path: "gds csr", readOnly: []string{"--type", "rsa"}},
		changeCommand{path: "pubsub config diagnostics", readOnly: []string{"--node", node}},
	)
	return cmds
}

// readCommands are the commands that change no server: they read, subscribe
// for their own session, work on local files, or are a server, publisher,
// subscriber or responder of their own. The ids of pubsub config reserve-ids
// go with the session.
const readCommands = `alarms audit, alarms groups, alarms list, alarms metrics get, alarms watch,
browse children, browse path, browse refs, browse tree, browse views,
diagnostics sampling, diagnostics sessions, diagnostics subscriptions, diagnostics summary,
discover endpoints, discover lds, discover mdns, discover servers, discover watch-endpoints, discover watch-servers,
export nodes, export values, file get, file info, file ls, find namespace, find node, find type,
fx cm export, fx cm list, fx inspect, fx vars list,
gds certs, gds groups, gds keycredential list, gds props, gds rejected, gds transaction, gds trustlist get,
gds pull certs, gds pull check-revocation, gds pull find, gds pull get, gds pull groups, gds pull query,
gds pull query-servers, gds pull status, gds pull trustlist,
get attr, get log, get node, get permissions, get server, get value, get vars,
history annotations, history capabilities, history event, history value,
monitor alarm, monitor event, monitor server, monitor value, monitor watch, ping,
pubsub config export, pubsub config reserve-ids, pubsub config show, pubsub decode, pubsub discover,
pubsub publish, pubsub respond, pubsub sks get-keys, pubsub sks groups, pubsub subscribe,
roles list, roles show, serve, version, completion, help`

// TestEveryCommandIsClassified: each command either changes a server, and
// then is in changeCommands and has --yes, or is one of readCommands.
func TestEveryCommandIsClassified(t *testing.T) {
	var changes []string
	for _, c := range changeCommands(t) {
		changes = append(changes, c.path)
	}
	var reads []string
	for _, p := range strings.Split(readCommands, ",") {
		reads = append(reads, strings.TrimSpace(p))
	}
	var walk func(c *cobra.Command)
	walk = func(c *cobra.Command) {
		for _, s := range c.Commands() {
			walk(s)
		}
		path := strings.TrimSpace(strings.TrimPrefix(c.CommandPath(), rootCmd.Name()))
		group, _, _ := strings.Cut(path, " ")
		if !c.Runnable() || group == "completion" || group == "help" || strings.HasPrefix(group, "__") {
			return
		}
		yes := c.Flags().Lookup("yes") != nil
		switch change, read := slices.Contains(changes, path), slices.Contains(reads, path); {
		case change == read:
			t.Errorf("%s: in changeCommands %t, in readCommands %t", path, change, read)
		case change != yes:
			t.Errorf("%s: changes a server %t, has --yes %t", path, change, yes)
		}
	}
	walk(rootCmd)
}

// silentPeer accepts connections, counts and closes them.
func silentPeer(t *testing.T) (addr string, connections *atomic.Int32) {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = l.Close() })
	connections = new(atomic.Int32)
	go func() {
		for {
			c, err := l.Accept()
			if err != nil {
				return
			}
			connections.Add(1)
			_ = c.Close()
		}
	}()
	return l.Addr().String(), connections
}

// TestConfirmation runs each command that changes a server: without a
// terminal and --yes it exits 13, the answer no on a terminal ends it with 0,
// and neither sends anything. With the answer yes or --yes it connects.
func TestConfirmation(t *testing.T) {
	for _, c := range changeCommands(t) {
		run := func(t *testing.T, extra ...string) (errOut string, connections int32, err error) {
			t.Helper()
			addr, n := silentPeer(t)
			args := append(strings.Fields(c.path), c.args...)
			args = append(args, extra...)
			if c.broker {
				args = append(args, "--url", "mqtt://"+addr)
			} else {
				args = append(args, "-e", "opc.tcp://"+addr)
			}
			args = append(args, "--timeout", "2s")
			_, errOut, err = runCLI(t, args...)
			return errOut, n.Load(), err
		}
		sent := func(t *testing.T, errOut string, n int32, err error) {
			t.Helper()
			if n == 0 {
				t.Errorf("nothing was sent: %v\n%s", err, errOut)
			}
			if ExitCode(err) != exitTransport {
				t.Errorf("exit %d (%v), want %d\n%s", ExitCode(err), err, exitTransport, errOut)
			}
		}
		notSent := func(t *testing.T, n int32) {
			t.Helper()
			if n != 0 {
				t.Errorf("%d connections", n)
			}
		}
		name := strings.Join(append([]string{c.path}, c.args...), " ")
		if c.args != nil || c.readOnly == nil {
			t.Run(name+"/no terminal", func(t *testing.T) {
				noTerminal(t)
				errOut, n, err := run(t)
				if ExitCode(err) != exitSafety {
					t.Errorf("exit %d (%v), want %d\n%s", ExitCode(err), err, exitSafety, errOut)
				}
				wantContains(t, errOut, "nothing was sent", "--yes", "?")
				notSent(t, n)
			})
			t.Run(name+"/no", func(t *testing.T) {
				answerPrompt(t, "n")
				errOut, n, err := run(t)
				if err != nil {
					t.Errorf("exit %d (%v)", ExitCode(err), err)
				}
				wantContains(t, errOut, "? [y/N]", "Cancelled.")
				notSent(t, n)
			})
			t.Run(name+"/yes", func(t *testing.T) {
				answerPrompt(t, "y")
				errOut, n, err := run(t)
				wantContains(t, errOut, "? [y/N]")
				sent(t, errOut, n, err)
			})
			t.Run(name+"/--yes", func(t *testing.T) {
				noTerminal(t)
				errOut, n, err := run(t, "--yes")
				sent(t, errOut, n, err)
			})
		}
		if c.readOnly != nil {
			t.Run(name+"/"+strings.Join(c.readOnly, " "), func(t *testing.T) {
				noTerminal(t)
				errOut, n, err := run(t, c.readOnly...)
				if n == 0 || ExitCode(err) == exitSafety || strings.Contains(errOut, "[y/N]") {
					t.Errorf("%d connections, exit %d (%v)\n%s", n, ExitCode(err), err, errOut)
				}
			})
		}
	}
}

// TestConfirmInterrupted: Ctrl+C while the question is asked is exit 130.
func TestConfirmInterrupted(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdin, isTerm, saved := os.Stdin, stdinIsTerminal, rootCtx.Load()
	defer func() {
		_ = w.Close()
		os.Stdin, stdinIsTerminal = stdin, isTerm
		rootCtx.Store(saved)
	}()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	os.Stdin, stdinIsTerminal = r, func() bool { return true }
	rootCtx.Store(&ctx)
	ok, err := confirmChange(false, "Change it?")
	if ok || !errors.Is(err, context.Canceled) || ExitCode(err) != exitInterrupted {
		t.Errorf("%t, exit %d (%v)", ok, ExitCode(err), err)
	}
}

// TestConfirmAnswers: only an answer that begins with y goes ahead.
func TestConfirmAnswers(t *testing.T) {
	saved, ctx := rootCtx.Load(), context.Background()
	rootCtx.Store(&ctx)
	defer rootCtx.Store(saved)
	for answer, want := range map[string]bool{"y": true, " Yes ": true, "": false, "n": false, "no": false, "ok": false} {
		answerPrompt(t, answer)
		if ok, err := confirmChange(false, "q?"); ok != want || err != nil {
			t.Errorf("%q: %t, %v", answer, ok, err)
		}
	}
}

// Without a terminal only --yes confirms: exit 13 without it.
func TestConfirmNoTerminal(t *testing.T) {
	noTerminal(t)
	if ok, err := confirmChange(false, "go?"); ok || ExitCode(err) != exitSafety {
		t.Errorf("%t, exit %d (%v), want %d", ok, ExitCode(err), err, exitSafety)
	}
	if ok, err := confirmChange(true, "go?"); !ok || err != nil {
		t.Errorf("--yes: %t, %v", ok, err)
	}
}
