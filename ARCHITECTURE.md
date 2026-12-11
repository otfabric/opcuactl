# Architecture

opcuactl is a command-line client and test server for OPC UA, built on
[go-opcua](https://github.com/otfabric/go-opcua). The protocol is implemented
in go-opcua. opcuactl adds the commands, input parsing, output formats and exit
codes.

## Layout

| Path | Role |
|------|------|
| `main.go` | calls `opcuactl.Execute` and exits with `ExitCode` of its error |
| `cmd/opcuactl` | the cobra commands, usually one file per command group (`get.go`, `browse.go`, `monitor.go`, `pubsub_*.go`, `fx_*.go`, `gds*.go`, `serve.go`, …); global flags, environment overrides and the exit-code mapping (`root.go`, `errors.go`) |
| `internal/conn` | client configuration: endpoint and security selection, certificates and trust, user tokens, transports (opc.tcp, opc.wss, opc.https), timeouts |
| `internal/parse` | parsing of user input: node IDs, method arguments, timestamps, event IDs, roles, PubSub and GDS values |
| `internal/model` | the result types the commands print |
| `internal/format` | output writers: table, JSON, JSONL, YAML, CSV, and sanitising of server-supplied text |
| `internal/pki` | reading certificates, CRLs and trust lists from files |
| `internal/serve` | the `serve` test server: a go-opcua server with a demo address space, generated or given identities, and client logging |
| `internal/buildinfo` | version, tag, commit and build date |

## A command

1. cobra parses the flags. `applyEnvOverrides` and `validateGlobalFlags`
   (`root.go`) take the `OPCUACTL_*` environment and reject combinations that
   cannot work.
2. `internal/parse` turns arguments into go-opcua values. Invalid input is a
   usage error (exit 2) before anything is dialled.
3. `internal/conn` builds the go-opcua client: it selects the endpoint from
   GetEndpoints, checks the server certificate against the trust settings,
   and connects.
4. The command calls the OPC UA services through go-opcua and collects
   `internal/model` results.
5. `internal/format` writes the results to stdout in the chosen format.
   Diagnostics go to stderr.
6. `errors.go` maps the error to the exit code in [docs/exitcodes.md](docs/exitcodes.md).

A command that changes something on the server asks for confirmation, or needs
`--yes` when it is not on a terminal (README, "Confirmation of Changes").

## Long-running commands

`monitor`, `alarms watch`, `discover watch-*`, `pubsub subscribe` and `serve`
run until they are interrupted or their connection ends. `Execute`
(`root.go`) runs every command with a context that ends on SIGINT and
SIGTERM; `rootContext` returns it. Some long-running commands also take
their own `signal.NotifyContext` (`monitor.go`, `alarms.go`, `serve.go`, the
`pubsub_*.go` commands). Each goroutine such a command starts
ends with that context or with its subscription, and the leak checks in the
tests ([TESTING.md](TESTING.md)) fail when one keeps running.

## Interfaces

- The command reference is [docs/commands.md](docs/commands.md), kept equal to
  the code by docsync (`make docs-check`).
- The JSON output is described in [docs/json-output.md](docs/json-output.md).
- The exit codes are in [docs/exitcodes.md](docs/exitcodes.md).
