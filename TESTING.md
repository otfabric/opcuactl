# Testing

## Tiers

| Command | What it runs |
|---------|--------------|
| `make test` | every package with the race detector (`go test -race ./...`) |
| `make coverage-check` | the same with a coverage profile; fails below `COVER_MIN` (90 %) |
| `make coverage-pkg-check` | fails when a package is below `COVER_PKG_MIN` (90 %); `main.go` is left out |
| `make fuzz` | every `Fuzz` target for `FUZZTIME` (10 s); the targets are discovered, never listed |
| `make e2e` | builds the binary and runs the `e2e` build-tag suite against it (`e2e/`) |
| `make interop` | the opcuactl binary against the independent OPC UA servers of opcua-interop (`interop/`, build tag `interop`, needs Docker) |
| `make check` | `fmt lint lint-ci vet vuln test coverage-check coverage-pkg-check docs-check`: gofmt, staticcheck, golangci-lint, go vet (also of the `e2e` and `interop` build tags), govulncheck, the tests, the total and per-package coverage gates, docsync |

Most tests are in `cmd/opcuactl`. They run the commands in-process against a
go-opcua server started by the test, and each command's exit code, stdout and
stderr are checked. Some tests re-execute the test binary as the CLI
(`OPCUACTL_TEST_EXEC`) so that a whole process can be observed. `internal/serve`
starts the `serve` server and dials it.

## Prerequisites and REQUIRE switches

A test whose prerequisite is missing skips. With its switch set, it fails
instead:

| Variable | Prerequisite |
|----------|--------------|
| `OPCUACTL_REQUIRE_MULTICAST` | UDP multicast on the host (PubSub tests in `cmd/opcuactl`) |
| `OPCUACTL_REQUIRE_IPV6` | an IPv6 loopback (`internal/serve`) |
| `OPCUACTL_REQUIRE_INTEROP` | Docker for the interop suite: a local daemon that can bind-mount a host temporary directory (the suite mounts the binary it builds) |

CI's per-package coverage job sets the first two.

## Goroutine leaks

`cmd/opcuactl` and `internal/serve` start goroutines. After the tests passed,
the `TestMain` of `cmd/opcuactl` closes the idle connections of
`http.DefaultTransport` and runs `goleak.Find`. The `TestMain` of `internal/serve`
waits up to 5 s for every go-opcua and `internal/serve` goroutine to end. Either
check fails its package when a goroutine is still running after the tests.

## Interop

`interop/` pins the server images of an opcua-interop release by digest
(`InteropRelease` in `interop/interop_test.go`). `testdata/baseline.json` is
that release's baseline fixture. For each server the suite checks ping,
endpoint discovery, the NamespaceArray, scalar reads, browse, a write that is
read back, and a method call. Override one image with
`OPCUACTL_INTEROP_<ADAPTER>_IMAGE`. The Interop workflow runs the suite weekly,
on demand, and on a pull request that changes `interop/`, `go.mod` or
`go.sum`, on amd64 and arm64, with `OPCUACTL_REQUIRE_INTEROP=1`.

## Coverage

The 90 % total covers every package. CI computes it in the coverage-merged job,
over the merged profile of go-ci's packages and of `cmd/opcuactl`, because
go-ci leaves `cmd/opcuactl` out (see `.github/workflows/ci.yml`). The total
gates exclude nothing; the per-package gate leaves out `main.go`, which only
calls `Execute`.

## Fuzzing

The fuzz targets are in `internal/parse/fuzz_test.go`, the parsers of
user-supplied values. CI runs each target for 10 s. Add an input that fails to
`testdata/fuzz/<Target>/` of the package, so that it runs with every `go test`.
