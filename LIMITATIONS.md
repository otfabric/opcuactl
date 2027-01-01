# Limitations

## Not implemented

- **Namespace URIs in node IDs.** A node ID is `ns=<index>;…`
  (README, "NodeID Formats"). The `nsu=<uri>;…` form is refused with a usage
  error, because it is never resolved against the server's NamespaceArray. To
  find the index, read the NamespaceArray (`opcuactl get value -n i=2255`).
- **Reconnection.** `monitor` and `alarms watch` do not reconnect. A lost
  connection, a subscription the server ends or transfers, or one whose
  output fell so far behind that go-opcua's delivery queue filled (the
  library then deletes the subscription), ends them with exit 4 (README,
  "Usage Examples").
- **The protocol itself.** opcuactl implements no OPC UA encoding, security or
  service of its own. Whatever go-opcua does not support, opcuactl does not
  support either ([ARCHITECTURE.md](ARCHITECTURE.md)).

## Timing

opcuactl is not a real-time tool. Sampling and publishing intervals are
requests to the server, which may revise them. The timestamps opcuactl prints
are the server's and the source's. Latencies that `ping` reports are
measurements of one run, not guarantees.

## Platforms

The release workflow (otfabric/.github go-binary-release) publishes archives
for linux/amd64, linux/arm64, linux/armv7, darwin/amd64, darwin/arm64,
windows/amd64 and windows/arm64; the assets of
[v0.35.1](https://github.com/otfabric/opcuactl/releases/tag/v0.35.1) are those
seven. CI runs the tests on linux/amd64, linux/arm64, macOS (Apple silicon)
and windows/amd64; the linux/armv7, darwin/amd64 and windows/arm64 binaries are
built, not tested. On Windows a private key file that opcuactl writes has the
permissions of its folder: there are no file modes. The PubSub multicast tests need UDP multicast on the host,
and the IPv6 tests of `serve` need an IPv6 loopback. Where those are missing the tests skip (see
[TESTING.md](TESTING.md)).

## What is verified against independent implementations

The interop suite (`make interop`) runs opcuactl, as a client over
SecurityPolicy None with anonymous login, against the servers of the
opcua-interop release it pins: open62541, Eclipse Milo, async-opcua,
UA-.NETStandard, node-opcua, asyncua, open62541 Python and awcullen/opcua. It checks ping,
`discover endpoints`, reading the NamespaceArray and scalar values,
`browse children`, `write value` read back, and `call method`.

Not verified against an independent implementation by this repository:

- message security (Sign, SignAndEncrypt), user name and certificate login;
- subscriptions (`monitor`), events and alarms (`alarms`);
- history (`history`), node management (`nodes`), file transfer (`file`),
  roles (`roles`), diagnostics (`diagnostics`);
- the GDS commands (`gds`) and PubSub (`pubsub`);
- UAFX (`fx`), which none of the pinned opcua-interop images implements;
- `serve` as a server for independent clients;
- the opc.wss and opc.https transports.

These are tested against go-opcua clients and servers in this repository's
tests. go-opcua's own interop suite covers much of this at the library level,
but those results do not cover opcuactl's commands.
