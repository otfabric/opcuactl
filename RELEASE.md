# opcuactl Releases

## v0.58.2

**Date:** 2027-01-02
**Previous release:** v0.58.1

### Fixed

- `serve`: a client that monitors the ServerStatus, such as `monitor value -n i=2258` (the clock) or `-n i=2259` (the State), gets the changes; before it got the first value only. From go-opcua v1.98.1.

### Documentation

- `serve --uajson`: the examples of the help, the README and RECIPES.md have `--insecure-no-security`, without which `serve` offers no wss-uajson endpoint.

### Dependencies

- go-opcua v1.98.1 (was v1.98.0).

---

## v0.58.1

**Date:** 2027-01-02
**Previous release:** v0.58.0

### Fixed

- `monitor watch` ends with exit code 4 (transport) and "connection lost" whenever the connection is lost, as its help says. When the watch ended before the client had told of the loss, the command ended with exit code 0 if it had printed a value, and otherwise with exit code 4 and another message.

### Tests

- The interop suite pins opcua-interop v0.29.1 (Eclipse Milo 1.2.1, node-opcua 2.199.3).

---

## v0.58.0

**Date:** 2027-01-01
**Previous release:** v0.57.3

### Behaviour changes

- `write --type` and `call --types` refuse a type they do not know with exit code 2. Before, the value was written as a String without an error.
- `--type guid` writes a Guid. Before, it wrote the text of the Guid as a String.
- Structured output (`-f json`, `yaml`, `jsonl`) shows a Guid as its text, for example `"72962B91-FA75-4AE6-8D28-B404DC7DAF63"`, and no longer as an object of its parts.

### Added

- The types `sbyte` and `byte` for `--type` and `--types`.

### Changed

- go-opcua v1.98.0 (was v1.97.0). For `serve` this means that the clients of one address have a share of what the server keeps, for example 256 of 1024 Subscriptions and 25000 of 100000 MonitoredItems; the [go-opcua release notes](https://github.com/otfabric/go-opcua/releases/tag/v1.98.0) list them.

### Fixed

- PubSub: a field of type ByteString with a MaxStringLength published the text of its Base64 form instead of its bytes.
- Windows: a connection that the system aborted ends a command with exit code 4 (transport), not 6 (protocol).

### Tests

- The tests run on linux/arm64, macOS and Windows as well, and `docs/commands.md` is compared with the flags of every command.
- The interop suite pins opcua-interop v0.29.0.
- `make vuln` uses a pinned govulncheck.

---

## v0.57.3

**Date:** 2026-12-31
**Previous release:** v0.57.2

A patch release: no command, flag or output format changes.

### Changed

- go-opcua v1.97.0 (was v1.96.4): `serve` takes much less CPU time when clients monitor many values, and no longer drops changes under that load; every command encodes, decodes, signs and encrypts messages faster. The measurements are in the [go-opcua release notes](https://github.com/otfabric/go-opcua/releases/tag/v1.97.0).

### Fixed

- The linux/armv7 binary no longer panics at the first message of a connection ("unaligned 64-bit atomic operation"; fixed in go-opcua by [MatthewReed303](https://github.com/MatthewReed303)).

### Tests

- The interop suite pins opcua-interop v0.28.0 and runs against an eighth independent server, awcullen/opcua 1.5.0.

---

## v0.57.2

**Date:** 2026-12-26
**Previous release:** v0.57.1

A patch release: no command, flag or output format changes.

### Fixed

- go-opcua v1.96.4 (was v1.96.3): after a restart, a restored UAFX connection with PubSub security could start to publish one key too early when its key source installed new keys while they were being read. It now waits for the next key as intended.


---

## v0.57.1

**Date:** 2026-12-17
**Previous release:** v0.57.0

### Fixed

- go-opcua v1.96.3 (was v1.96.0): `monitor server` could fail to connect with Bad_SessionIdInvalid when the server reported the state Shutdown at the first state read, which went out while the connection still read the namespace table; the state is now read only once the connection is established. v1.96.1 and v1.96.2 change documentation and tests only.

---

## v0.57.0

**Date:** 2026-12-17
**Previous release:** v0.56.10

Documentation and behaviour aligned with go-opcua v1.96.0 after a review of every document against the code.

### Changed

- **`get value` prints the timestamp columns only with `--timestamps`**, as documented. Since v0.25 they were printed whenever `--timestamps-to-return` was `source`, `server` or `both`, so always by default, and `--timestamps` did nothing. Scripts that read the table columns of `get value` without `--timestamps` see two columns fewer; JSON, YAML and CSV output is unchanged.
- **`monitor` and `alarms watch` end with exit 4 when go-opcua deletes their subscription because its delivery queue filled** (the output did not keep up although publishing was suspended), with `subscription lost: delivery failed`. Before, the stream hung silently until Ctrl+C and exited 0.
- **`--on-untrusted ask` waits for the answer as long as `--timeout`** allows. go-opcua waits at most 30 s by default; the connection waited at most `--timeout` (10 s by default), so a slow answer refused the certificate with exit 5. Raise `--timeout` for more time.

### Documentation

- `serve --max-sessions`, README and SECURITY.md: one client address (IPv4, or an IPv6 /64) gets an eighth of the sessions, at least 1 (12 of 100); a test bench on 127.0.0.1 needs `--max-sessions` of 8 × the sessions it opens.
- README: `--on-untrusted ask` answers within `--timeout`; exit code 1 lists every finding command; the stream exit 4 includes a failed delivery; the tested stacks are seven, linked to go-opcua's interop evidence.
- LIMITATIONS.md: a stream whose output falls far behind ends with exit 4.
- EXAMPLES.md: the `discover endpoints` samples have the TRANSPORT column; `certThumbprint` is the SHA-1 thumbprint.
- docs/json-output.md: only `maxOperations` of the serve limits may be 0.

### Tests

- `get value` without `--timestamps` prints no timestamp column; `streamLoss` and a failed delivery end a stream with exit 4; `--on-untrusted ask` with `--timeout` sets the wait.

---

## v0.56.10

**Date:** 2026-12-17
**Previous release:** v0.56.9

Moves to go-opcua v1.96.0 (was v1.95.0) ([go-opcua v1.96.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1960)): a server of the library keeps admission capacity for audit events in its event stages and its PubSub event queues, and counts their losses apart; a KeyPusher reports push errors on their own lane. opcuactl uses none of the changed PubSub event or key-push interfaces, and its PubSub commands and `opcuactl serve` work as before. No command or flag changes.

---

## v0.56.9

**Date:** 2026-12-16
**Previous release:** v0.56.8

Moves to go-opcua v1.95.0 (was v1.94.0) ([go-opcua v1.95.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1950)): a server of the library asks the NameSpaces, value functions and service handlers of the application off its own locks and its shared sampler, with deadlines. The demo server of `opcuactl serve` uses the library's own NodeNameSpace and fixed values, so it serves as before. No command or flag changes.

---

## v0.56.8

**Date:** 2026-12-16
**Previous release:** v0.56.7

Moves to go-opcua v1.94.0 (was v1.93.0) ([go-opcua v1.94.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1940)): the library runs application code (key sources, codecs, observers and access decisions) off its own locks and workers, with deadlines. The key sources opcuactl uses are the library's own and are called as before. A structure value given as JSON (`write`, `call`) now loads the DataTypes of the server it needs before each decode, not from inside the decoder, so a slow server is not cut off by the one-second deadline of the library's type lookup. No command or flag changes.

---

## v0.56.7

**Date:** 2026-12-16
**Previous release:** v0.56.6

Moves to go-opcua v1.93.0 (was v1.92.0) ([go-opcua v1.93.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1930)): the client sends no request while a lock of the client is held, and its waits end with their context. The notifications of a subscription now wait in a bounded queue of the library; when a consumer falls behind, the client suspends publishing on the server until it catches up, instead of the publish loop waiting. `opcuactl monitor` and `opcuactl alarms` read their notifications as they arrive, so they are not suspended in normal use. No command or flag changes.

---

## v0.56.6

**Date:** 2026-12-15
**Previous release:** v0.56.5

Moves to go-opcua v1.92.0 (was v1.82.0) ([go-opcua v1.92.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1920)): the callback-isolation releases v1.83.0 to v1.92.0. In them, the stores of the RoleSet, Push Management, the PubSub configuration, the GDS and UAFX are called without the library's locks, and their waits are bounded. opcuactl configures none of these stores. A server that opcuactl talks to may now answer a configuration or certificate change made while another is being written with Bad_ServerTooBusy instead of making it wait; opcuactl reports that status as before. No command or flag changes.

---

## v0.56.5

**Date:** 2026-12-15
**Previous release:** v0.56.4

Moves to go-opcua v1.82.0 (was v1.81.0) ([go-opcua v1.82.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1820)): the Close of a PubSub runtime waits at most 10 seconds for its goroutines and transports. `opcuactl pubsub action`, `call` and `respond` close their runtime at exit and ignore its error, so a transport that does not close no longer holds the command past that. No command or flag changes.

---

## v0.56.4

**Date:** 2026-12-15
**Previous release:** v0.56.3

Moves to go-opcua v1.81.0 (was v1.80.0) ([go-opcua v1.81.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1810)): the PubSub runtime reads the DataSource outside the lock of its publish cycle, with a deadline. opcuactl sets no DataSource; no command, flag or behaviour of opcuactl changes.

---

## v0.56.3

**Date:** 2026-12-15
**Previous release:** v0.56.2

Moves to go-opcua v1.80.0 (was v1.79.0) ([go-opcua v1.80.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1800)): the PubSub runtime calls the TargetWriter on a write lane per reader with a deadline. opcuactl sets no TargetWriter; no command, flag or behaviour of opcuactl changes.

---

## v0.56.2

**Date:** 2026-12-15
**Previous release:** v0.56.1

Moves to go-opcua v1.79.0 (was v1.78.2) ([go-opcua v1.79.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1790)): the PubSub runtime gives received DataSets to the DataSetHandlers on a bounded goroutine per reader. opcuactl sets no DataSetHandler; no command, flag or behaviour of opcuactl changes.

---

## v0.56.1

**Date:** 2026-12-15
**Previous release:** v0.56.0

Moves to go-opcua v1.78.2 (was v1.78.0) ([go-opcua v1.78.1](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1781), [v1.78.2](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1782)): the PubSub runtime encodes the JSON Action announcements and asks the KeySources of its replay check without its locks. No command, flag or behaviour of opcuactl changes.

---

## v0.56.0

**Date:** 2026-12-14
**Previous release:** v0.55.0

Moves to go-opcua v1.78.0 (was v1.77.0) ([go-opcua v1.78.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1780)): the PubSub runtime asks the FieldMetaDataResolver, the default Security Key Services and the NamespaceArray before it takes its lock. opcuactl sets none of them; no command, flag or behaviour of opcuactl changes.

---

## v0.55.0

**Date:** 2026-12-14
**Previous release:** v0.54.1

Moves to go-opcua v1.77.0 (was v1.76.1) ([go-opcua v1.77.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1770)): the PubSub runtime calls its `WithTransportConfig` and `WithKeyCredentials` hooks without its lock, with a copy of the configuration of the connection. The hook of `opcuactl pubsub action` only sets the transport configuration it is given from the flags, so no command, flag or behaviour of opcuactl changes.

---

## v0.54.1

**Date:** 2026-12-14
**Previous release:** v0.54.0

Moves to go-opcua v1.76.1 (was v1.76.0) ([go-opcua v1.76.1](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1761)): the HTTPS transport of a go-opcua server closes its connections without the lock of its connection limit. opcuactl runs no such server; no command, flag or behaviour of opcuactl changes.

---

## v0.54.0

**Date:** 2026-12-14
**Previous release:** v0.53.0

Moves to go-opcua v1.76.0 (was v1.75.0) ([go-opcua v1.76.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1760)): a go-opcua server samples the MonitoredItems of its own Nodes after the change, on another goroutine. opcuactl runs no such server; no command, flag or behaviour of opcuactl changes.

---

## v0.53.0

**Date:** 2026-12-14
**Previous release:** v0.52.0

Moves to go-opcua v1.75.0 (was v1.74.0) ([go-opcua v1.75.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1750)): a go-opcua server reserves the Value of a Variable from its read to its write instead of locking it, and a write that waits for another ends its wait with its context. opcuactl runs no such server; no command, flag or behaviour of opcuactl changes.

---

## v0.52.0

**Date:** 2026-12-14
**Previous release:** v0.51.0

Moves to go-opcua v1.74.0 (was v1.73.0) ([go-opcua v1.74.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1740)): a go-opcua server calls its ServerMetrics without the lock of the requests, for different requests concurrently. opcuactl runs no such server outside its tests, whose metrics are safe for concurrent use; no command, flag or behaviour of opcuactl changes.

---

## v0.51.0

**Date:** 2026-12-14
**Previous release:** v0.50.0

Moves to go-opcua v1.73.0 (was v1.72.0) ([go-opcua v1.73.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1730)): a go-opcua server with managed KeyCredentials reserves their changes instead of locking them, and a KeyCredential Method that waits for another one ends its wait with its context. opcuactl runs no such server; no command, flag or behaviour of opcuactl changes.

---

## v0.50.0

**Date:** 2026-12-14
**Previous release:** v0.49.1

Moves to go-opcua v1.72.0 (was v1.71.1) ([go-opcua v1.72.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1720)): a go-opcua server with PubSub runs its PubSub configuration changes in a reservation instead of under a lock, and a call that waits for another change ends its wait with its context. opcuactl runs no such server; no command, flag or behaviour of opcuactl changes.

---

## v0.49.1

**Date:** 2026-12-14
**Previous release:** v0.49.0

Moves to go-opcua v1.71.1 (was v1.71.0) ([go-opcua v1.71.1](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1711)): a go-opcua server with push management opens the TrustList files of its certificate groups without the lock of push management. opcuactl runs no such server; no command, flag or behaviour of opcuactl changes.

---

## v0.49.0

**Date:** 2026-12-14
**Previous release:** v0.48.1

Moves to go-opcua v1.71.0 (was v1.70.1) ([go-opcua v1.71.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1710)): a TrustList that a go-opcua server serves with `ServeTrustList` answers a call that meets another one it cannot run with with `Bad_TooManyOperations` instead of waiting. opcuactl serves no such TrustList; no command, flag or behaviour of opcuactl changes.

---

## v0.48.1

**Date:** 2026-12-14
**Previous release:** v0.48.0

Moves to go-opcua v1.70.1 (was v1.70.0) ([go-opcua v1.70.1](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1701)): a NodeSet import calls the namespace it adds nodes to without a lock of the server. No command, flag or behaviour of opcuactl changes.

---

## v0.48.0

**Date:** 2026-12-13
**Previous release:** v0.47.0

Moves to go-opcua v1.70.0 (was v1.69.0) ([go-opcua v1.70.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1700)). The namespaces `serve` reports come from `Server.NamespaceURIs`, the names the server keeps, instead of asking each namespace; the list is the same. No command, flag or behaviour of opcuactl changes.

---

## v0.47.0

**Date:** 2026-12-13
**Previous release:** v0.46.0

Moves to go-opcua v1.69.0 (was v1.68.0) ([go-opcua v1.69.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1690)). No command, flag or behaviour of opcuactl changes: `serve` keeps its demo Nodes in a `NodeNameSpace` of the server, which the change does not concern.

---

## v0.46.0

**Date:** 2026-12-13
**Previous release:** v0.45.0

Moves to go-opcua v1.68.0 (was v1.67.0) ([go-opcua v1.68.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1680)). No command, flag or behaviour of opcuactl changes: `serve` adds no file system.

---

## v0.45.0

**Date:** 2026-12-13
**Previous release:** v0.44.0

Moves to go-opcua v1.67.0 (was v1.66.0) ([go-opcua v1.67.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1670)). No command, flag or behaviour of opcuactl changes: `serve` adds no file objects.

---

## v0.44.0

**Date:** 2026-12-13
**Previous release:** v0.43.0

Moves to go-opcua v1.66.0 (was v1.65.0) ([go-opcua v1.66.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1660)). No command, flag or behaviour of opcuactl changes: `serve` registers no NameSpace of its own.

---

## v0.43.0

**Date:** 2026-12-12
**Previous release:** v0.42.0

Moves to go-opcua v1.65.0 (was v1.64.0) ([go-opcua v1.65.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1650)). No command, flag or behaviour of opcuactl changes: the Variables of `serve` store their values.

---

## v0.42.0

**Date:** 2026-12-12
**Previous release:** v0.41.0

Moves to go-opcua v1.64.0 (was v1.63.0) ([go-opcua v1.64.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1640)). No command or flag of opcuactl changes.

### Changed

- `serve --log-clients`: the records of client connections and sessions are written after the events, in their order, by a goroutine of the server; a slow log no longer holds up a client. They may appear slightly after other output.

---

## v0.41.0

**Date:** 2026-12-12
**Previous release:** v0.40.0

Moves to go-opcua v1.63.0 (was v1.62.0) ([go-opcua v1.63.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1630)). No command or flag of opcuactl changes; `serve` registers no serial Methods of its own.

---

## v0.40.0

**Date:** 2026-12-12
**Previous release:** v0.39.0

Moves to go-opcua v1.62.0 (was v1.61.0) ([go-opcua v1.62.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1620)). No command or flag of opcuactl changes.

### Changed

- `serve`: a client whose access decision a concurrent change of Roles, permissions, Nodes or Method handlers overtook gets a single `Bad_UserAccessDenied` (or the status of a deleted Node) instead of the decision being made again; it retries the operation.

---

## v0.39.0

**Date:** 2026-12-12
**Previous release:** v0.38.0

Moves to go-opcua v1.61.0 (was v1.60.0) ([go-opcua v1.61.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1610)). No command or flag of opcuactl changes.

### Changed

- The log records of the client and of `serve` are written by a goroutine of the logger, after the call that logged them and in order: on stderr they may appear slightly after other output. A log handler that blocks no longer holds up requests; records that do not fit its queue are dropped and counted.

---

## v0.38.0

**Date:** 2026-12-11
**Previous release:** v0.37.0

Moves to go-opcua v1.60.0 (was v1.59.2) ([go-opcua v1.60.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1600)). No command, flag or output of opcuactl changes.

### Changed

- `serve`: the audit events the server generates are not dropped for the bound of the undelivered events, and the requests of audited services wait for room for their audit records instead of losing them.

---

## v0.37.0

**Date:** 2026-12-11
**Previous release:** v0.36.0

Moves to go-opcua v1.59.2 (was v1.58.0) ([go-opcua v1.59.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1590), [v1.59.1](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1591), [v1.59.2](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1592)). No command, flag or output of opcuactl changes.

### Changed

- `serve`: the events of the server — the start event of Demo, the LevelAlarm transitions, audit events and ConditionRefresh — are delivered after the call that made them, in the order they were made, by a dispatcher of the server. A client may get one after the call that caused it returned.
- `serve`: a MonitoredItem of events, the event history of Demo and a PubSub subscription get the events made after they were created or enabled.

---

## v0.36.0

**Date:** 2026-12-11
**Previous release:** v0.35.1

Moves to go-opcua v1.58.0 (was v1.57.3) ([go-opcua v1.58.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1580)). No command, flag or output of opcuactl changes.

### Changed

- `serve`: GeneralModelChangeEvents, SemanticChangeEvents and the ModelChangeEvents of Views are delivered after the change, in the order the changes were made, by a dispatcher of the server, no longer on the goroutine of the change. A client may get one after the call that made the change returned. Under a burst the changes not yet delivered are merged per source, and past the bounds a BaseModelChangeEvent without Changes tells the client to read the address space again (OPC 10000-3 9.32.5).

---

## v0.35.1

**Date:** 2026-12-10
**Previous release:** v0.35.0

Moves to go-opcua v1.57.3 (was v1.57.0) ([go-opcua v1.57.3](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1573), [v1.57.2](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1572)). No command, flag or output of opcuactl changes.

### Changed

- `serve`: an operation on a node that is deleted while the server decides about it, or while it carries it out, has the status of the service for a node that does not exist, not `Bad_UserAccessDenied`. That is `Bad_NodeIdUnknown` for Read, Write, HistoryRead, HistoryUpdate, the samples of data MonitoredItems, Query, BrowseNext and DeleteNodes; `Bad_ParentNodeIdInvalid` for the parent of AddNodes; `Bad_SourceNodeIdInvalid` and `Bad_TargetNodeIdInvalid` for AddReferences and DeleteReferences (OPC 10000-4 5.8, 5.11). A node that another node replaced meanwhile is still `Bad_UserAccessDenied`.

---

## v0.35.0

**Date:** 2026-12-10
**Previous release:** v0.34.0

Moves to go-opcua v1.57.0 (was v1.56.0), whose specification corrections change what a connection accepts and what `serve` refuses ([go-opcua v1.57.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1570)).

### Changed

- Connecting: the client compares only the endpoints of its transport in the GetEndpoints and CreateSession lists, and no longer their certificates (OPC 10000-4 5.7.2.2). A server that lists opc.https or opc.wss endpoints in only one of them, or whose endpoints carry other certificates than the chosen one, is no longer refused with `Bad_SecurityChecksFailed`.
- `discover servers --on-network --start-record`: the help now says what the server does: it returns the records after that record id (OPC 10000-4 5.5.3.2), so the next page starts at the id of the last record; open62541 1.5.10 returns that record again.
- `serve`: a CreateSession with a client nonce of fewer than 32 or more than 128 bytes is `Bad_NonceInvalid`; AddReferences (`nodes add-ref` against it) refuses references the NodeClasses of their ends do not allow (`Bad_ReferenceNotAllowed`, OPC 10000-3 7), for example HasComponent from a View; a TrimmedString with leading or trailing whitespace is `Bad_TypeMismatch`; SetTriggering links of a subscription are bounded; the Server object has `UrisVersion`, and the capabilities `MaxSelectClauseParameters` and `MaxWhereClauseParameters`.
- `gds pull finish` / `wait` against a go-opcua GDS: FinishRequest must come from the client certificate that started the request (OPC 10000-12 7.9.5), else `Bad_UserAccessDenied`; their help says so.

### Tests

- `TestE2E_ViewFolders` adds HasEventSource as the second reference from its view instead of HasComponent, which a View may not be the source of.

---

## v0.34.0

**Date:** 2026-12-10
**Previous release:** v0.33.2

Moves to go-opcua v1.56.0 (was v1.55.2). No changes to commands or flags.

### Changed

- `--transport wss-uajson`: a connection keeps its session on one `opcua+uajson` WebSocket and sends its requests over it side by side, matched by their RequestHandle, instead of a WebSocket per request. Sessions and subscriptions (`watch`, `subscribe`) now work over wss-uajson with UA-.NETStandard 2.0.3 servers, which bind a session to its WebSocket. Such a server answers one request of a WebSocket at a time, so a command can wait behind a pending Publish up to its keep-alive time. A lost WebSocket fails the requests that were waiting, which are not sent again, and the session is restored on a new one ([go-opcua v1.56.0](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1560)).

---

## v0.33.2

**Date:** 2026-12-09
**Previous release:** v0.33.1

Moves to go-opcua v1.55.2 (was v1.55.1). No changes to commands, flags or behaviour: go-opcua v1.55.2 changes only its interoperability tests and documentation ([go-opcua v1.55.2](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1552)).

---

## v0.33.1

**Date:** 2026-12-09
**Previous release:** v0.33.0

Moves to go-opcua v1.55.1 (was v1.55.0). No changes to commands or flags.

### Fixed

- `opcuactl serve`: a monitored item that SetMonitoringMode enables again, from Disabled to Sampling or Reporting, reports its first sample at once (OPC 10000-4 §5.13.1.3). A triggering item that a client creates Disabled, links with SetTriggering and then enables brings the first samples of the items it triggers with its own ([go-opcua v1.55.1](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1551)).

---

## v0.33.0

**Date:** 2026-12-07
**Previous release:** v0.32.0

Moves to go-opcua v1.55.0 (was v1.53.0), by way of v1.54.0 to v1.54.2.

### Breaking

- `opcuactl serve` gives one source of clients (an IPv4 address, an IPv6 /64) a share of its sessions and connections: by default an eighth of `--max-sessions` (at least 1), 12 of the default 100 sessions. At its share a source makes room only from its own sessions that are not activated; else its CreateSession gets `Bad_TooManySessions`. Many clients behind one address (a gateway, a NAT) may need a larger `--max-sessions`.
- With auditing on, the audit events of requests made before authentication are paced, 16 a second for one source by default; the rest are counted and reported in a summary audit event. A channel without security beyond this pace is closed after its OpenSecureChannel response.

### Changed

- Built on go-opcua v1.55.0 ([release notes](https://github.com/otfabric/go-opcua/blob/main/RELEASE.md#v1550)): the event history is written off the goroutines that serve clients, connections use TCP keep-alive, and on Linux TCP_USER_TIMEOUT.

---

## v0.32.0

**Date:** 2026-12-04
**Previous release:** v0.31.0

**Correction (2026-12-09):** the tag v0.32.0 and its binaries were made from commit a3049e2, after the move to go-opcua v1.55.0 had been merged: this release builds with go-opcua v1.55.0, not v1.53.0, and contains the changes of v0.33.0 as well, which is the same commit. The notes below describe the changes from v0.31.0 to go-opcua v1.53.0 (commit ea1c350).

Moves to go-opcua v1.53.0 (was v1.52.1), by way of v1.52.2 and v1.52.3. The client of every command and `opcuactl serve` now validate the uses of the application instance certificate of their peer, and a certificate needs the authority of a CA to issue another.

### Breaking

- Every command that connects with a `--security-mode` other than None refuses a server whose application instance certificate has a critical keyUsage or extendedKeyUsage without a use of OPC 10000-6 §6.2.2 Table 50, or a keyUsage without digitalSignature (RSA: also keyEncipherment): `Bad_CertificateUseNotAllowed` (OPC 10000-4 §6.1.3 Table 100). A non-critical or missing extension is accepted with a warning. `opcuactl serve` refuses such client certificates the same way.
- A peer certificate with the cA flag TRUE is refused when its revocation is not checked, for example with `--trusted-cert` and no `--crl`. Issue application instance certificates with `basicConstraints=critical,CA:FALSE`, or trust them through their CA with its revocation list.
- A chain whose issuer has not the authority of a CA is refused with `Bad_CertificateIssuerUseNotAllowed`, also when that issuer is trusted: a trusted application instance certificate never makes the certificates its key signed trusted (go-opcua v1.52.3, Security).

### Changed

- Built on go-opcua v1.53.0 ([upgrading to v1.52.3](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1523), [to v1.53.0](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1530)). The certificate `opcuactl serve` makes for itself already has the uses of Table 50 and the cA flag FALSE.

---

## v0.31.0

**Date:** 2026-12-03
**Previous release:** v0.30.0

Moves to go-opcua v1.52.1 (was v1.50.0), by way of v1.51.0 and v1.52.0. A server of go-opcua from v1.52.0 checks the uses of the certificates that `gds trustlist add`, `gds trustlist set` and `gds update-cert` give it.

### Changed

- Built on go-opcua v1.52.1 ([upgrading to v1.51.0](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1510), [to v1.52.0](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1520); v1.52.1 needs nothing).
- `opcuactl serve` with `--log-level warn`, `info` or `debug` no longer writes the AuthenticationToken a client sends into the warning it logs for a request or CloseSession that names no session (go-opcua v1.52.1; OPC 10000-4 §7.35): the warning names the request by its `secure_channel_id` and `request_id`.
- A `--type ua-xml` value whose XmlElement holds an XML declaration (`<?xml …?>`) or a document type declaration (`<!DOCTYPE …>`, `<!ENTITY …>`) is refused as a value that cannot be decoded, before anything is sent: the content of an XmlElement is an element (OPC 10000-6 §5.3.1.9). The same holds for such an XmlElement in a PubSubConfiguration file in XML. `serve --nodeset` leaves such a Value out with a warning. A declaration before the `<Variant>` itself is accepted as before.
- `gds trustlist add`, `gds trustlist set` and `gds update-cert` against a go-opcua server from v1.52.0 exit 6 with `Bad_CertificateUseNotAllowed` (or `Bad_CertificateIssuerUseNotAllowed` for an issuer) when a critical keyUsage or extendedKeyUsage of a certificate lacks a use of OPC 10000-6 §6.2.2 Table 50: digitalSignature, for RSA also nonRepudiation, keyEncipherment, dataEncipherment and the extendedKeyUsage serverAuth or clientAuth, and keyCertSign for a self-signed certificate (which does not make it a CA). `trustlist add` of a CA certificate or a CRL, and `trustlist set`, write the whole trust list, and the server checks every certificate of it (Part 12 §7.8.2.5): one already in the list that lacks a use refuses the change too. Certificates made with Go's `crypto/x509` mark keyUsage critical. `openssl x509 -noout -ext keyUsage,extendedKeyUsage` shows the uses.

### Tests

- The application instance certificates the tests make have the uses of OPC 10000-6 §6.2.2 Table 50; the self-signed ones lacked keyCertSign, and the ECC ones had keyEncipherment and dataEncipherment, which Table 50 does not recommend. `TestTestCertificatesTable50` checks them.

---

## v0.30.0

**Date:** 2026-12-03
**Previous release:** v0.29.0

Moves to go-opcua v1.50.0 (was v1.49.0): `opcuactl serve` trusts only the client applications it is told to trust, and `--insecure-accept-untrusted-clients` restores the earlier behaviour where that is wanted.

### Breaking

- `opcuactl serve` without `--trusted-cert`, `--trust-dir` or `--trust-list` trusts no client application certificate. Its secure endpoints refuse every client with `BadSecurityChecksFailed` (OPC 10000-4 §6.1.3, Table 100): at OpenSecureChannel over opc.tcp and opc.wss, at CreateSession over opc.https and https-uajson; a client of opcuactl exits 4. Until v0.29.0 it accepted every client certificate. The endpoints of `--security-policy None` are not affected. Name the clients with `--trusted-cert`, `--trust-dir` or `--trust-list`.
- Restore: `serve --insecure-accept-untrusted-clients` accepts the application certificate of every client, as before, and prints a warning on stderr. It decides trust only: a client still proves that it holds the key of its certificate, and its sessions do not get the Role TrustedApplication. It is a usage error (exit 2) together with `--trusted-cert`, `--trust-dir`, `--trust-list`, `--issuer-cert` or `--crl`, and without a secure `--security-policy`. Use it on an isolated test network only.
- `clientTrust` in the description `serve` prints (`--format json|yaml`) is `"none"` without trust flags, where it was `"any"`; `"any"` now means `--insecure-accept-untrusted-clients`. The `Client trust:` line of the table says the same.

### Changed

- Built on go-opcua v1.50.0 ([upgrading](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1500)).
- `fx connect` and `fx close`: a go-opcua server from v1.50.0 grants EstablishConnections and CloseConnections to the Role ConnectionAdmin only (OPC 10000-81 §6.2.4.1, §6.2.5.1). Without it both exit 9, as for any refusal, and the message names the Role. A ConnectionManager (`fx cm process`) needs the Role for its identity on the AutomationComponents of its sets.
- `gds certs`, `gds self-signed` and `gds delete-cert` need the Role SecurityAdmin on a go-opcua server from v1.50.0 (GetCertificates, CreateSelfSignedCertificate and DeleteCertificate get the RolePermissions of UpdateCertificate, OPC 10000-12 §7.2), as the other push commands do; without it they exit 9.
- `gds pull enroll` and `gds pull wait` against a go-opcua GDS from v1.50.0 with AutoApprove wait for an administrator to approve the first certificate of an application: AutoApprove approves only the renewal of a certificate that was approved before.
- Against a go-opcua server from v1.50.0 whose application decides access (an AccessController or Guards), a command gets the result the specification gives every user where one applies, such as `BadNodeIdUnknown`, `BadNotWritable` or `BadSecurityModeInsufficient`, with its exit code, where it got `BadUserAccessDenied` (exit 9) before. `opcuactl serve` has no such decision points.

---

## v0.29.0

**Date:** 2026-12-02
**Previous release:** v0.28.0

Moves to go-opcua v1.49.0 (was v1.47.0): `opcuactl serve` gets the bounds that go-opcua v1.48.0 and v1.49.0 set on a server's memory and work.

### Changed

- Built on go-opcua v1.49.0, by way of v1.48.0 ([upgrading to v1.48.0](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1480), [to v1.49.0](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1490)).
- `opcuactl serve` revises subscriptions to a lifetime of at most one hour (RevisedPublishingInterval × RevisedLifetimeCount, OPC 10000-4 §5.14.2.2). At `--max-sessions` a new session closes the oldest one that is not activated (§5.7.2), and a SecureChannel holds at most 4 sessions that are not activated.
- `opcuactl serve` bounds what its subscriptions hold together (3 GiB): beyond it queues overflow, and while it is used up CreateSubscription and new monitored items are `Bad_OutOfMemory` (Part 4 §7.38.2). Requests in flight over all transports wait at about 1 GiB of decoded requests, and the asymmetric cryptography of clients that have not authenticated yet is paced at 200 a second after a burst of 2400; a new connection that waits 10 s in vain gets `Bad_TcpServerTooBusy` (OPC 10000-6 §7.1.5).
- The client commands are unchanged.

---

## v0.28.0

**Date:** 2026-12-02
**Previous release:** v0.27.0

Moves to go-opcua v1.47.0 (was v1.46.0): a Responder answers PubSub Actions only at the topics it is configured for.

### Changed

- `pubsub respond` over a broker answers at the `action-response` topic of the request queue (OPC 10000-14 §7.3.4.7.10) and no longer at any other ResponseAddress a request names: such a request is rejected before its Action runs. This is a policy of go-opcua v1.47.0; Part 14 lets a Requestor name any ResponseAddress (Table 204).
- Built on go-opcua v1.47.0 ([upgrading](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1470)).

### Added

- `pubsub respond --response-topic FILTER` (repeatable) also answers at the topics that match an MQTT topic filter, for Requestors that name their own ResponseAddress; `--response-topic '#'` takes any topic except those of the runtime and those beginning with `$`. Over UDP it is a usage error: a response goes to the address of the Requestor.

---

## v0.27.0

**Date:** 2026-12-01
**Previous release:** v0.26.0

Moves to go-opcua v1.46.0 (was v1.45.0): PubSub over MQTT never lowers a delivery guarantee.

### Changed

- `pubsub respond` exits 8 when the broker does not have the delivery guarantee it needs: that of `--qos`, and at least once for the requests (OPC 10000-14 §6.4.2.3.4, Table 85). On a broker that grants a subscription QoS 0 only it answered before.
- `pubsub publish --qos` above the Maximum QoS of an MQTT 5.0 broker is an error; nothing is sent.
- Built on go-opcua v1.46.0 ([upgrading](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1460)).

---
## v0.26.0

**Date:** 2026-12-01
**Previous release:** v0.25.0

Moves to go-opcua v1.45.0 (was v1.44.0), a security release. Upgrading is recommended to everybody. Commands, flags and output do not change; some commands need an encrypted channel or another role now.

Changes that need attention when upgrading:

- **An encrypted channel for PubSub configurations with secrets.** A server of go-opcua v1.45.0, `serve` too, gives and takes its PubSubConfiguration file over an encrypted channel only: use `--security-mode SignAndEncrypt` with `pubsub config export`, `import` and `add-action`. Over one that is not encrypted they exit 6. opcuactl does not send the credentials of a broker (`--transport-property` and the configurations of `pubsub config` and `fx` commands) over such a channel to any server.
- **An encrypted channel for `gds` requests.** `gds csr`, `update-cert`, `keycredential create` and `update` and `gds pull request`, `wait` and `enroll` send nothing over a channel that is not encrypted and exit 6, where the answer of the server decided before.
- **`get log` of OPC UA FX.** The logs of a server of go-opcua v1.45.0 need the role SecurityAdmin, ConfigureAdmin or ConnectionAdmin (exit 9 without one). `get log` of more than 100000 records is an error: use `--start` and `--end`.
- **`serve` bounds what clients may hold**, such as 1000 connections and 16 MiB of history for each variable.

### Changed

- Built on go-opcua v1.45.0 ([upgrading](https://github.com/otfabric/go-opcua/blob/main/docs/upgrading.md#to-v1450)).
- The errors say which of these is missing.

---
## v0.25.0

**Date:** 2026-12-01
**Previous release:** v0.24.1

Every command that changes a server now asks on a terminal and needs `--yes` without one. Scripts are affected in two ways, see below.

Changes that need attention when upgrading:

- **Exit 13 instead of 2.** A change without `--yes` where there is no terminal to ask on (a script, a pipe, cron, CI) exits 13 (safety); it was 2 (usage) for the commands that required `--yes` in v0.24: `nodes`, `roles`, `file`, `gds keycredential`, `diagnostics request-state`, `history annotate` and `delete-annotations`, `fx vars set` and `clear`, `pubsub config import` and `pubsub sks`. Exit 2 is now an invalid flag, argument or value only. The message starts with `nothing was sent: confirm the change with --yes`.
- **The older commands need `--yes` too.** Without a terminal and without `--yes` these now exit 13 and send nothing, where they went ahead before; on a terminal the second and third group newly ask. Add `--yes` to scripts that use them:
  - asked on a terminal before, and went ahead without one: `write value`, `write attr`, `history update-events`, `delete-events`, `update-values` and `delete-values`, `gds trustlist set`, `gds update-cert`, `self-signed`, `delete-cert` and `reset`, `gds pull unregister` and `revoke`;
  - never asked before: `call method`; `alarms ack`, `confirm`, `comment`, `enable`, `disable`, `shelve`, `unshelve`, `suppress`, `unsuppress`, `remove-from-service`, `place-in-service`, `silence`, `reset`, `respond` and `metrics reset`; `diagnostics enable` and `disable`; `discover register`; `pubsub call`; `pubsub config add-connection`, `add-dataset`, `add-writer-group`, `add-writer`, `add-reader-group`, `add-reader`, `add-action`, `remove`, `enable`, `disable` and `diagnostics --reset`;
  - never asked before, of the management of certificates and OPC UA FX: `gds trustlist add` and `remove`, `gds csr --regenerate`, `gds apply` and `cancel`; `gds pull register`, `update`, `request`, `finish`, `wait` and `enroll`; `fx connect` (not for a request that only verifies), `fx close`, `fx cm process`, `edit` and `import`.

### Changed

- One confirmation for all of them: the question names the change and where it goes, comes after the arguments are checked and before opcuactl connects, and an answer other than yes prints `Cancelled.`, sends nothing and exits 0, as before. `--dry-run`, `call method --introspect` and reads do not ask. [README.md](README.md#confirmation-of-changes) lists the commands.
- `pubsub config add-reader` asks before it reads `--metadata-node` from the server; without a terminal and `--yes` an invalid `--field` or `--metadata` is therefore exit 13.
- `--yes` is described the same way everywhere, and the examples of the help, README, EXAMPLES and RECIPES have it.

### Fixed

- Ctrl+C at the question of a change ends the command with 130; it was not noticed until the question was answered.

---
## v0.24.1

**Date:** 2026-12-01
**Previous release:** v0.24.0

Moves to go-opcua v1.44.0 (was v1.43.0), which has stricter limits on what peers send. Upgrading is recommended to everybody. Commands, flags, output and exit codes do not change.

### Changed

- Built on go-opcua v1.44.0 (go-opcua RELEASE.md, v1.44.0): bounds on certificate chains, event filters, partial messages, DataTypes and discovery answers, and corrections of secure conversation, reconnection and PubSub. `serve` and the client commands have them.
- `serve` refuses a WebSocket that a browser opens for a page of another host, and a Hello with a ReceiveBufferSize below 1024 bytes (OPC 10000-6 §7.1.2.3).

---
## v0.24.0

**Date:** 2026-12-01
**Previous release:** v0.23.0

Moves to go-opcua v1.43.0 (was v1.41.0) and shows what it can do from a client: trust lists with revocation lists, roles, permissions, files, node management, views, annotations, log records, KeyCredentials, aggregates in subscriptions, mDNS and discovery watches, PubSub configurations from a file, SecurityGroups, stored UAFX Variables and structures from plain JSON. Changes that need attention when upgrading: the policies Basic128Rsa15 and Basic256 need `--allow-obsolete-policy`; `gds trustlist add` and `set`, and `serve` for its clients, take a CA with its CRL; `gds self-signed` needs `--replace` where the server has a certificate; RawData String and ByteString fields of `pubsub` need a MaxStringLength.

### Added

- Trust lists. `--trust-list <dir>` (`trusted/certs`, `trusted/crl`, `issuer/certs`, `issuer/crl`, as `gds trustlist get --out` writes them), `--issuer-cert` and `--crl` check the server certificate against a whole trust list: the chain up to the root, and a current CRL of every CA. `--suppress-revocation-unknown` and `--suppress-issuer-revocation-unknown` accept a certificate whose CA has no current CRL; a revoked one is refused in any case. A refusal names the flag that answers it. `serve` checks its clients with the same flags. Environment: `OPCUACTL_TRUST_LIST`, `OPCUACTL_ISSUER_CERT`, `OPCUACTL_CRL`.
- `--on-untrusted ask` shows a server certificate that is valid but not trusted (subject, issuer, ApplicationUri, validity, thumbprints) and asks; `accept-valid` accepts it (INSECURE). The default, `reject`, is as before.
- `--create-cert` creates the client certificate and key of `--cert` and `--key` when neither exists; `--cert-issuer` sends the CA certificates of `--cert` with it.
- `--locale`, `--session-timeout` and `--session-keep-alive` set up the session (`OPCUACTL_LOCALE`); `--token-file` is read again for each session.
- `--decode-types` decodes structures opcuactl has no type for with the DataTypeDefinition of the server, in every command that prints values.
- `roles list|show|add|remove|grant|revoke|set` manage the RoleSet of a server (Part 18 §4).
- `get permissions` reads RolePermissions, UserRolePermissions and AccessRestrictions; `find namespace --metadata` the NamespaceMetadata with the default permissions.
- `file ls|info|get|put|mkdir|mv|rm` work with the files and directories of a server (Part 20).
- `nodes add|delete|add-ref|delete-ref` add and delete nodes and references (Part 4 §5.8), references to nodes on other servers too.
- `browse views` lists the views; `browse children`, `refs` and `tree` browse in one with `--view`.
- `history annotations`, `annotate` and `delete-annotations` read and change the annotations of a history (Part 11 §6.9.3); `history capabilities` shows the HistoryServerCapabilities, the aggregate functions and the configuration of a node. `history value --mode modified` shows when, how and by whom a value was modified. `--treat-uncertain-as-bad`, `--percent-data-bad`, `--percent-data-good` and `--sloped-extrapolation` configure the aggregates of `history value` and `export values`.
- `monitor value --aggregate --processing-interval` subscribes to an aggregate; `monitor watch` watches values, by reading them when the server has no subscriptions; `monitor server` follows the server state and ends with exit 4 when the server announces its shutdown.
- `discover mdns` finds servers without a discovery server; `discover watch-servers` and `watch-endpoints` report new servers and changed endpoints.
- `get log` reads the records of a LogObject (Part 26), also those of a UAFX AutomationComponent and ConnectionManager.
- `gds keycredential list|create|update|delete` manage the KeyCredentials of a server (Part 12 §8.6); the secret comes from a file.
- `pubsub config import` adds, updates or removes the PubSub components of a file, as `pubsub config export` writes it (CloseAndUpdate, Part 14 §9.1.3.7.6). `--validate` checks the file without a server, `--dry-run` compares it with the server; both exit 1 when there is a problem. The server makes all changes or none, unless `--partial`.
- `pubsub sks groups`, `add-group`, `remove-group`, `add-folder` and `remove-folder` manage the SecurityGroups of a Security Key Service (Part 14 §8.5), `invalidate-keys` and `force-rotation` their keys (§8.4), and `set-keys` pushes keys from a file to a publisher or subscriber (§9.1.3.3).
- `fx vars list|set|clear` work with the configuration Variables a FunctionalEntity stores (OPC 10000-81 §6.4.6).
- `write value --type struct` (`--data-type`) and the JSON arguments of `call method` take structures as plain JSON, encoded by the DataTypeDefinition of the server.
- `write attr --attr RolePermissions` takes the array `get permissions` prints.
- `diagnostics request-state` calls RequestServerStateChange (Part 5 §9.4).
- The new commands that change a server ask on a terminal and need `--yes` without one (exit 2).
- `serve`: `Demo.Sine` keeps annotations.

### Changed

- Built on go-opcua v1.43.0 (go-opcua RELEASE.md, v1.42.0 and v1.43.0). Basic128Rsa15 and Basic256 are obsolete: a connection, a registration and `--security-policy auto` use one only when `--allow-obsolete-policy` names it. `--trusted-cert` alone works as before and checks no revocation.
- `serve` with `--trusted-cert` or `--trust-dir` refuses the clients of a CA without a current CRL (`--crl`, `--trust-list`), unless `--suppress-revocation-unknown`.
- `gds trustlist add` adds issuer and CA certificates and CRLs by reading the lists and writing them back in one transaction, since AddCertificate takes application certificates only (Part 12 §7.8.2.6). It takes CRLs, also with `--issuer`.
- `gds self-signed` gives the certificate the host of `--endpoint` when no `--dns` or `--ip` names one, and `--replace` deletes the certificate the server has first, in the same transaction; the server refuses to make a second one.
- `history update-events`: `insert` and `update` send the fields an event requires (ReceiveTime, SourceNode, Severity, and a null SourceName or Message); with `replace` the server keeps the fields that are not given (Part 11 §6.9.4.2, §6.9.4.3).
- `history value` follows the continuation points of modified, processed and at-time reads too, and lets the server use its own aggregate configuration, where it sent one with zero percentages.
- PubSub: `pubsub publish` numbers its messages from 0; a String or ByteString field with RawData encoding has a MaxStringLength, `--field Name:String/64` (Part 14 §7.2.4.5.11), with `decode` and `subscribe` too.
- A missing file of the security configuration (`--cert` with `--security-policy auto`, `--trusted-cert`, …) exits 3 in every command; some exited 4.

---
## v0.23.0

**Date:** 2026-11-27
**Previous release:** v0.22.0

Moves to go-opcua v1.41.0 (was v1.39.1). `fx inspect` shows the persistence of UAFX AutomationComponents and their ConnectionEndpoints (OPC 10000-81 §6.2.6, §6.6.2), and `fx connect` refuses a persistent endpoint without a negative CleanupTimeout. Changes that need attention when upgrading: a negative CleanupTimeout is now `cleanupTimeoutMs: -1` in the JSON of `fx inspect` (it was 0), and `fx inspect` reports two new kinds of finding, which make `--check` exit 1.

### Added

- `fx inspect` shows the ComponentCapabilities of each AutomationComponent (§6.2.6 Table 26): whether it supports persistent endpoints (SupportsPersistence) and MaxConnections, MaxConnectionsPerCall, MaxFunctionalEntities, MinConnections and CommandBundleRequired when it has them (text: `capabilities:`; JSON: `capabilities` of `FxAutomationComponent`, record `FxCapabilities`).
- `fx inspect` shows the CreationTime and ModificationTime of the Diagnostics of each ConnectionEndpoint (§6.6.2 Table 74; JSON: `creationTime`, `modificationTime` of `FxConnectionEndpoint`, RFC 3339 in UTC). A go-opcua AutomationComponent with a store keeps the NodeId and CreationTime of a persistent endpoint across a restart, so the two show whether an endpoint was restored or created again.
- The end-to-end tests drive a go-opcua AutomationComponent with a store through the CLI only: `fx inspect` shows SupportsPersistence, `fx connect` creates a persistent endpoint, `fx inspect` shows it with `cleanup timeout never` and its CreationTime, and after a restart of the server on the same store `fx inspect` shows it Operational at the same NodeId with the same CreationTime and no persistence finding. Without a store SupportsPersistence is absent and `fx connect` with `persistent: true` gets `BadNotSupported` (Table 12, exit 6). None of the pinned references of opcua-interop implements UAFX, so this is tested against go-opcua only.

### Changed

- `fx inspect` shows a negative CleanupTimeout, the value of an endpoint that is never cleaned up, as `cleanup timeout never` and as a negative `cleanupTimeoutMs` (rounded down to whole milliseconds), where it showed `0s` and 0, the same as an endpoint cleaned up at once.
- `fx inspect` reports a persistent endpoint whose CleanupTimeout is not negative, 0 and NaN included ("For a persistent ConnectionEndpoint, the CleanupTimeout shall be set to a negative number", §6.6.2), and a persistent endpoint on an AutomationComponent that does not announce SupportsPersistence TRUE (§6.2.6 Table 26), as findings with their clause; `--check` exits 1 for them.
- `fx connect` refuses a request with `persistent: true` and a `cleanupTimeoutMs` that is not negative (§6.6.2) before it connects (exit 2); without `cleanupTimeoutMs` an endpoint has -1 as before.
- Built on go-opcua v1.41.0 (go-opcua RELEASE.md, v1.40.0 and v1.41.0): v1.41.0 adds the capabilities, the Diagnostics times and the findings to the report of `uafx.Inspect`. v1.40.0 brings persistent UAFX endpoints on go-opcua servers; a DateTime at or after 9999-12-31 23:59:59 UTC now encodes as the maximum value and one at or before 1601-01-01 as 0 (OPC 10000-6 §5.2.2.5), where the library wrote a wrapped value before, for every DateTime opcuactl writes (a `write` or `call` argument, for one); and a go-opcua AutomationComponent answers an EstablishConnections it cannot persist with `Bad_InvalidState` (Part 81 Table 9), which `fx connect` reports as before (exit 6).

---
## v0.22.0

**Date:** 2026-11-26
**Previous release:** v0.21.1

Moves to go-opcua v1.39.1 (was v1.38.0) and adds `fx cm`, which works with the ConnectionManager of a server (OPC 10000-81 §6.7): it lists, processes and edits ConnectionConfigurationSets and reads and writes them as the file of Annex F. The existing commands, their output and exit codes are unchanged; no changes need attention when upgrading.

### Added

- `fx cm list` lists the ConnectionConfigurationSets of the ConnectionManager (§6.7.2), in their Folders as well, with the state of each (§6.9.2: Ready, Processing, Error), LastTransition, Version, Edit, RollbackOnError, its Connections with their ProcessingResult and the ConnectionsDiagnostics of the last run (§6.8.2), and the AggregatedCurrentState of the ConnectionManager. It finds them by browsing, so it works with any server that has the CM model. At most 10000 sets, 8 Folder levels and 100000 Objects are read; more exits 7. Values are read in requests of at most the server's MaxNodesPerRead; a value the server does not return, or a ConnectionsDiagnostics entry that does not decode, is named in `unread` (JSON: `FxCMList`).
- `fx cm process --action <establish-enabled|establish-disabled|establish|enable|disable|remove> <set>... [--wait <duration>]` calls ProcessConnectionConfigurationSets (§6.7.5) and prints the result per set; `--wait` then reads CurrentState.Id of the started sets, in one request per poll, until each left Processing, within one deadline that comes on top of `--timeout`. Only a set read in Ready counts as done. It exits 7 when some sets were started and 6 when none was; with `--wait` 6 when a set ended in Error or its state could not be established (unreadable, or not a state of §6.9.2) and 5 when the wait ran out, which stops the watching and not the run (JSON: `FxCMCallResult`). A refusal of the Method itself exits 9, a server without it 8. A set is named by its NodeId or by the path `fx cm list` prints; a path two sets share, or one in a listing a bound cut short, is refused.
- `fx cm edit <set> --write <path>=<value>...` edits a set in one session (§6.7.4): StartEditing, the writes of the configurable Variables (named by their BrowseNames below the set; the value is converted to the type of the Variable, or given as an OPC UA JSON Variant) and CommitUpdates, with DiscardUpdates when a step fails. The Lock belongs to the session, so the steps cannot be split over commands. A `--write` path follows hierarchical references and must end at a Variable; a name two children share needs its namespace index (`2:Name`). opcuactl renews the Lock (RenewLock) in an edit that takes more than a few seconds. A Good CommitUpdates alone is not taken for a commit, since a server ignores the commit of a set whose edit ended (§6.7.4), for one when the Lock expired after the last write: `outcome` is `committed` only when the Version read after it is the one read before StartEditing plus one and the written Variables read the values written; `not-committed` when the edit ended before the commit, the server refused it, or answered Good with the Version unchanged; `unknown` when the commit cannot be established (the Version cannot be read or went up by more than one, or a Variable reads another value). When CommitUpdates gets no answer, the answer may be lost after the commit, and a Good DiscardUpdates proves nothing, since a server ignores it once the commit ended the edit: opcuactl reads the Version and the values within the cleanup bound, reports `committed` (exit 0) when they show the commit and `unknown` otherwise, never `not-committed`, and `discarded` stays FALSE. A DiscardUpdates that fails is reported in `cleanupError`. It exits 6 when a step failed or the commit was ignored or cannot be established, 4 or 5 when the server stopped answering, and 2 when a `--write` names no Variable or an ambiguous one (JSON: `FxCMEdit`).
- `fx cm export [--out <file>]` reads the ConnectionManagerConfiguration file (F.3, Open for Read) and writes it, a ConnectionConfigurationSet file (F.2), to `--out`; it prints a summary of the sets (JSON: `FxCMExport`). A file larger than 64 MiB exits 7.
- `fx cm import --file <file> --op <add|remove|replace>[,...] [--require-complete]` checks that the file decodes, writes it to ConnectionManagerConfiguration (Write with EraseExisting) and applies its sets with CloseAndUpdate (F.3.3), with one operation for every set or one per set; it prints ChangesApplied (Table F.39), the result of each operation and the set Objects. It exits 7 when some operations were applied and 6 when none was, or when the answer does not fit Table F.39 (output types, one result per operation, ChangesApplied consistent with the results and RequireCompleteUpdate) (JSON: `FxCMImport`). CloseAndUpdate is called once and never retried. The Operations go as a ByteString, which a server takes where an array of Byte is expected (OPC 10000-4 §5.12.2.4) and the only form go-opcua v1.39.0 accepted (v1.39.1 takes both). A file larger than 64 MiB is refused before it is sent (exit 3).
- `fx cm` against a server without a ConnectionManager exits 8, and so do `export` and `import` against one without the ConnectionManagerConfiguration file. A refusal of the user (most servers grant these Methods to the Role ConfigureAdmin) exits 9.
- The end-to-end tests drive a go-opcua ConnectionManager with two working AutomationComponents through the CLI only: import a set, establish it with `--wait` (Ready, an endpoint on each AC, ConfigurationData written, data both ways), disable (the data stops), enable (it resumes) and remove (no endpoints left). They also run every command against one whose AutomationComponents are not running (a run that ends in Error, one still Processing when `--wait` runs out, the bounds, files in many chunks, file Methods that fail or answer what OPC 10000-20 §4.2 and Table F.39 do not allow) and against a hand-built ConnectionManager whose answers the tests choose: unknown, localised and unreadable states, a read slower than `--wait`, refusals of the Method itself, shared set paths, ambiguous and non-hierarchical `--write` paths, a commit that is refused, gets no answer (applied or not, with a DiscardUpdates answered Good and ignored), is answered Good and ignored (the edit expired before CommitUpdates), or cannot be established, a failing DiscardUpdates and a lost Lock. None of the pinned references of opcua-interop implements UAFX, so this is tested against go-opcua only.

### Changed

- Built on go-opcua v1.39.1 (go-opcua RELEASE.md, v1.39.0 and v1.39.1): v1.39.1 shows the state of a set and its Lock before ProcessConnectionConfigurationSets and EditConnectionConfigurationSets return, so `--wait` and `edit` read the run and the edit they started. The output of `fx inspect`, `fx connect` and `fx close` is unchanged.

---
## v0.21.1

**Date:** 2026-11-24
**Previous release:** v0.21.0

Moves to go-opcua v1.38.0 (was v1.37.0). The commands' options, output and exit codes are unchanged; no changes need attention when upgrading.

### Changed

- Built on go-opcua v1.38.0 (go-opcua RELEASE.md, v1.38.0): the library generates the OPC UA FX DataTypes and their binary encoding from the Part 81 NodeSets; the arguments of EstablishConnections encode to the same bytes as before. A go-opcua server now serves ControlGroups (Part 81 §6.5): the `establishControl` and `reassignControl` commands and the `controlGroups` of a `fx connect` request, which such a server answered with `Bad_NotSupported`, are carried out there, and by default only a session with the Role ConnectionAdmin may use them (otherwise `Bad_UserAccessDenied`, exit 6). opcuactl sends the request as before.
- The tests cover the remaining lines of `fx connect` and `fx close`: output that cannot be written, a NamespaceArray that cannot be read, `fx close` against a server without UAFX, values the request decoder lets through and YAML without a JSON form.

---
## v0.21.0

**Date:** 2026-11-23
**Previous release:** v0.20.0

Moves to go-opcua v1.37.0 (was v1.36.0) and adds `fx connect` and `fx close`, which call EstablishConnections and CloseConnections on an AutomationComponent (OPC 10000-81 §6.2.4, §6.2.5). The existing commands, their output and exit codes are unchanged; no changes need attention when upgrading.

### Added

- `fx connect --ac <AutomationComponent> --request <file>` calls EstablishConnections with the request in a JSON or YAML file: the commands of the CommandMask by name, and the AssetVerifications, ConnectionEndpointConfigurations (a new PubSubConnectionEndpoint with its parameters, or the NodeId of an existing one; expected verification values, ControlGroups, ConfigurationData, the CommunicationLinks), ReserveCommunicationIds and the PubSub configuration of Part 81 §10. NodeIds take a namespace index or URI (`nsu=`), resolved with the NamespaceArray of the server; values have a built-in type or are OPC UA JSON Variants; the PubSub configuration is a PubSubConfiguration2DataType in the OPC UA JSON encoding, inline or in a file, as `pubsub config export` writes it. An unknown field or command is a usage error (exit 2), before connecting where it can be. It prints the result of every element; when the server aborts the call (Uncertain) or returns Bad it exits 6 (JSON: `FxConnectResult`). An aborted call is rolled back as Part 81 Table 21 says, which keeps the ConfigurationData written and the ids reserved: some changes may remain, and the error says so.
- `fx close --ac <AutomationComponent> <endpoint>... [--remove]` calls CloseConnections and prints one result per endpoint; it exits 7 when some endpoints were not closed and 6 when none was (JSON: `FxCloseResult`).
- The end-to-end tests establish a connection with `fx connect` against a go-opcua server, see the data flow over UDP PubSub and close it with `fx close`; the binary suite verifies and closes the preconfigured endpoint of go-opcua's `examples/uafx/server` run as a process of its own. None of the pinned references of opcua-interop implements UAFX, so this is tested against go-opcua only.

---
## v0.20.0

**Date:** 2026-11-23
**Previous release:** v0.19.1

Moves to go-opcua v1.36.0 (was v1.35.0) and adds `fx inspect`, which reads the OPC UA FX information model of a server (OPC 10000-81). The existing commands, their output and exit codes are unchanged; no changes need attention when upgrading.

### Added

- `fx inspect` reads the UAFX model of a server: the DI, Data, AC and CM namespaces with their NamespaceMetadata versions, the ServerCapabilities, FxRoot (Part 81 §12.2), the AutomationComponents (§6.2.2) with their ConformanceName, AggregatedHealth and Descriptors, their Assets with the nameplate (§6.3.2), FunctionalEntities and SubFunctionalEntities (§6.4.2) and ConnectionEndpoints (§6.6.2: Status, IsPersistent, CleanupTimeout), and the ConnectionManager (§12.3). It lists where the address space deviates from Part 81 as findings, each with its clause. "UAFX server: yes" means the namespaces of §14.2 and FxRoot are there; it is not a conformance statement. It reads the model only: the Methods that establish, verify and close connections are not called. `--max-components`, `--max-children`, `--max-depth` and `--max-nodes` bound what a large or hostile server makes it read; a report cut short exits 7. `--check` exits 1 when the server is not a UAFX server or has findings, for scripts and CI: a check of the model, not OPC UA FX certification. Every `--format` works; YAML and CSV hold the fields of the JSON record. Text output escapes the control characters of server strings (JSON: `FxReport`).

---

## v0.19.0

**Date:** 2026-11-20
**Previous release:** v0.18.1

Moves to go-opcua v1.35.0 (was v1.34.0) and adds commands and flags: `write attr`, `history update-values` and `delete-values`, `discover register`, every standard aggregate for processed history, and discovery and node management for `opcuactl serve`. The existing commands and exit codes are unchanged, with one change that needs attention: SecureChannels in the security mode `Sign` with `ECC_nistP256`, `ECC_nistP384`, `ECC_brainpoolP256r1` or `ECC_brainpoolP384r1` derive their keys as OPC UA Part 6 §6.8.1 asks.

### Added

- `write attr` writes an attribute other than Value (DisplayName, Description, BrowseName, WriteMask, AccessLevel, Historizing, MinimumSamplingInterval, ArrayDimensions, …). `--value` is converted to the data type of the attribute (`[locale:]text` for a LocalizedText, `[ns:]name` for a QualifiedName, hex or decimal masks), `--type ua-json|ua-xml` takes any Variant. It has `--dry-run`, which shows the current value, and `--yes`.
- `history update-values` inserts, replaces or updates historical values (UpdateDataDetails, Part 11 §6.9.2), from `--sample TIME=VALUE` (repeatable) or `--samples-file` (JSON). `history delete-values` deletes a time range (`--start`, `--end`; `--modified` for the modified values) or the samples at `--at` times (DeleteRawModifiedDetails and DeleteAtTimeDetails, §6.9.5 and §6.9.6). Both print the result of each sample and exit 7 when some failed, 6 when all did (JSON: `HistoryValueUpdate`).
- `discover register` registers a server with a discovery server, or removes it with `--offline`. It sends RegisterServer2 with the mDNS name and capabilities, and falls back to RegisterServer. It uses a SecureChannel without a session, secured with the global `--security-*`, `--cert` and `--key`. The ServerUri defaults to the ApplicationUri of `--cert`, as discovery servers require (JSON: `RegisterResult`).
- `--aggregate` (`history value --mode processed`, `export values`) takes every standard aggregate go-opcua names (timeaverage, total, range, delta, start, end, durationgood, durationbad, percentgood, percentbad, worstquality, …), and the NodeId of an aggregate function. It was average, min, max and count. Shell completion lists them all.
- `opcuactl serve --lds` makes the test server a Local Discovery Server, with `--lds-allow-insecure-registration` and `--lds-skip-server-uri-check` for the lab. `--register-with URL` (repeatable, with `--register-interval` and `--register-insecure`) registers it with a discovery server. The registrations are logged on stderr; the JSON output has `lds` and `registeredWith`.
- `opcuactl serve --node-management` lets clients add and delete nodes and references (AddNodes, DeleteNodes, AddReferences, DeleteReferences) outside namespace 0.
- `--ecc-sign-legacy-key-length`, a global flag and a flag of `serve`, derives the ECC Sign keys as before (see Changed), for peers that have not moved yet.
- `opcuactl serve` demo: the history of `Demo.Sine` can be written (AccessLevel HistoryWrite), and `Demo.Level` lets clients write its DisplayName and Description (WriteMask), to try out the new commands.
- `get attr` accepts the names DataTypeDefinition, RolePermissions, UserRolePermissions, AccessRestrictions and AccessLevelEx (attributes 23 to 27).

### Changed

- The client commands and `opcuactl serve`, with `--security-mode Sign` and one of the four ECC policies above, derive the signing keys alone. Part 6 §6.8.1 Step 1 leaves the encrypting key and IV out of L in Sign mode; open62541 does the same since v1.5.10. Such a channel works with open62541 v1.5.10 and later and with go-opcua v1.35.0 and later. Against open62541 v1.5.9 or earlier, or opcuactl v0.18.1 or earlier, it now fails when the first message is verified. Use `SignAndEncrypt` with those peers, or `--ecc-sign-legacy-key-length`; `SignAndEncrypt` and the other security policies are not affected.

### Fixed

- The help of `history event`, `history update-events` and `history delete-events` named exit codes 3 and 4 for failures that exit with 6 (protocol) and 7 (partial).

---

## v0.18.1

**Date:** 2026-11-19
**Previous release:** v0.18.0

Moves to go-opcua v1.34.0 (was v1.33.0), with server fixes contributed by Matthew Reed. The commands and their exit codes are unchanged; `opcuactl serve` answers two services as OPC UA Part 4 requires.

### Fixed

- `opcuactl serve`: a Write of the Value of a Variable that is not writable now fails with `Bad_NotWritable`, or with `Bad_UserAccessDenied` when only the user's access level rules it out (Part 3 §5.6.2, Part 4 §5.10.4), also when the client sends a StatusCode or timestamps with the value. Before, it answered `Bad_WriteNotSupported`.
- `opcuactl serve`: SetTriggering now keeps the links it is given. The samples queued by a linked item in Sampling mode are published with the notifications of its triggering item (Part 4 §5.12.1.6). A request with nothing to add or remove is answered with `Bad_NothingToDo`.

---

## v0.18.0

**Date:** 2026-11-15
**Previous release:** v0.17.0

Moves to go-opcua v1.33.0 (was v1.32.1). The endpoints that `--security-policy auto`, `--security-mode auto` and an explicit `--security-policy` without `--server-cert` select from are compared with those of CreateSession, and reads take a response only with one result per node. Changes that need attention when upgrading: a server whose two endpoint lists differ is refused with exit 4, and a Read answered with another number of results ends with exit 6 (see Breaking).

### Breaking

- **`--security-policy auto`, `--security-mode auto` and an explicit `--security-policy` without `--server-cert` refuse a server whose CreateSession endpoints differ from its GetEndpoints answer.** These options take the endpoint, and with it the server certificate, from the GetEndpoints answer, which the server sends without security. opcuactl now compares that whole answer with the endpoints the server returns in CreateSession over the secured channel (OPC UA Part 4 §5.6.2): the security policy, mode and level, transport profile, user token policies, application URI and certificate of each endpoint, not their order or URLs. When they differ, the client closes the session before ActivateSession, so no user token is sent, and the command ends with exit 4 and `the endpoints of GetEndpoints and CreateSession differ (BadSecurityChecksFailed), no session was activated; …` on stderr, followed by the endpoint that differs. Before, opcuactl used the GetEndpoints answer as it came. A server that lists other endpoints in the two answers is refused; one case is a server that selects its endpoints by the URL of the request in two different ways, such as `opcuactl serve` of v0.17.0 with `--wss` or `--https` when the client names it with the host in another letter case or with a trailing slash. `opcuactl serve` of this release answers both in the same way. The way back: give `--security-policy`, `--security-mode` and `--server-cert` explicitly; opcuactl then does not use GetEndpoints and there is nothing to compare. There is no option to turn the comparison off.
- **A Read that the server answers with another number of results than nodes ends with exit 6**, with `BadUnknownResponse` on stderr (`opcua: N results for M nodes to read`, or `attributes to read`) and no result on stdout: `get vars`, `get node`, `get attr`, `export values` and `pubsub config diagnostics`. Before, the count was not checked. There is no way to keep the old behaviour.

### Changed

- Built on go-opcua v1.33.0 (go-opcua RELEASE.md, v1.33.0). Besides the two changes above: `opcuactl serve` answers GetEndpoints and CreateSession with the endpoints of the URL the client names in the same way (scheme and host without regard to letter case, one trailing slash ignored), so a client that compares the two, as opcuactl now does, connects over opc.tcp, opc.wss and opc.https with the host in any letter case and with or without a trailing slash; commands that read attributes only to describe or select the nodes they list (`browse`, `find`, `export nodes`, and the node details of `write value`) handle a Read with another number of results as a Read that failed; and go-opcua refuses a PubSub JSON message with a String PublisherId or RequestorId of more than 4096 bytes, as it does in UADP.
- README (Security, exit codes), SECURITY.md and docs/exitcodes.md describe the comparison of the endpoints and the exit codes above.

---

## v0.17.0

**Date:** 2026-11-15
**Previous release:** v0.16.1

Secrets from files, bounded recursive walks and PubSub state, text output that shows control characters as escapes, and streams that end when their subscription ends. Some exit codes and outputs change; each item under Breaking says what a script sees and whether there is a way to keep the old behaviour.

### Breaking

- **`monitor value`, `monitor event`, `monitor alarm` and `alarms watch` end with exit 4 when the server ends their subscription or transfers it to another session**, after printing what arrived before it, as README "Monitoring" and "Alarms and Conditions" and docs/exitcodes.md (code 4) say for a lost connection. The server reports it with a StatusChangeNotification: a Bad status such as `BadTimeout` (the lifetime of the subscription expired) or `GoodSubscriptionTransferred`; stderr names it. An error after which the client publishes no more ends the stream the same way (`subscription lost: …`); a notification the client cannot decode is still reported and the stream goes on. Before, the stream kept running without output until `--duration` or Ctrl+C. There is no way to keep the old behaviour: restart the stream to continue.
- **`pubsub subscribe` with `--security-group` or `--keys-file` requires signed UADP messages** when `--message-security` is not given: an unsigned message is reported on stderr (`message security MessageSecurityModeNone, required MessageSecurityModeSign`) and not printed. `--message-security none` keeps the old behaviour and prints unsigned messages next to the secured ones.
- **Recursive walks are bounded and visit each node once**: `get vars --recursive`, `browse tree`, `find node`, `find type`, `export nodes` and `export values --start-node`. They stop after `--max-nodes` nodes (default 100000) with the output so far and exit 7, and end after `--walk-timeout` (default 10m) with exit 5. A node reached over several references appears once, so `get vars --recursive` and `browse tree --format json|yaml` can print fewer entries than before for an address space with loops or shared nodes. `--max-nodes 0 --walk-timeout 0` removes both limits; there is no way to get a node printed once per path.
- **Text and table output show control characters as escapes.** A string from the server or the network (values, display names, browse names, event fields, PubSub fields, messages on stderr) is printed with its C0 and C1 control characters, DEL, the bidirectional controls U+202A-U+202E and U+2066-U+2069, and bytes that are not UTF-8 replaced by `\t`, `\r`, `\n`, `\xNN` or `\uNNNN`, so each value stays on its line. `get value -q` does the same. JSON, JSONL, YAML and CSV output are unchanged: use `--format json` (or `csv`) for the value as the server sent it.
- **`discover endpoints -v` prints the SHA-1 thumbprint of the server certificate** (the first certificate of the chain, 40 upper-case hex digits), the value `serve` and the GDS commands print, in the CERT THUMBPRINT column and as `certThumbprint` in JSON and YAML. It was 16 hex digits of a SHA-256 over the whole chain. There is no option for the old value.
- **`write value` exits 6 when the response does not carry exactly one result**, with `writing value to <node>: N results for 1 write` on stderr. It exited 0 and printed `Good 0`. There is no way to keep the old behaviour.
- **`get vars --only-ns` and `--exclude-ns` take 0 to 65535, or -1**; another value is a usage error (exit 2) before anything is browsed. Before, a larger value was taken modulo 65536. The value is read in 64 bits, also on 32-bit builds. There is no way to keep the old behaviour.

### Added

- `--password-file` (`-` reads stdin) and `OPCUACTL_PASSWORD_FILE` for the password of `--auth username`.
- `gds update-cert --pfx-password-file`, `OPCUACTL_PFX_PASSWORD` and `OPCUACTL_PFX_PASSWORD_FILE`; `gds pull --key-password-file`, `OPCUACTL_KEY_PASSWORD` and `OPCUACTL_KEY_PASSWORD_FILE`. The command line wins over the environment; a flag and its `-file` flag together are a usage error (exit 2), a file that cannot be read is exit 3, and the message names the flag, variable or file, never the secret.
- `--max-nodes` and `--walk-timeout` on `get vars`, `browse tree`, `find node`, `find type`, `export nodes` and `export values` (above).
- `pubsub subscribe --max-learned-metadata` (default 1024, at least 1): the writers whose DataSetMetaData learned from the network is kept; the one used least recently makes room, and stderr gives the number dropped at the end.
- `.github/workflows/e2e.yml` runs `make e2e` weekly and on dispatch. The suite of the built binary checks exit 4 for a server that cannot be reached, 6 for a Bad write, 130 for SIGINT before a result and 0 for a `monitor` stream ended by SIGINT.

### Changed

- `--insecure-skip-verify` prints `Warning: --insecure-skip-verify: the application certificate of the server is not verified (INSECURE, development only)` on stderr, as `--tls-insecure-skip-verify` does. stdout is unchanged.
- A server certificate that is not in the trust list fails with exit 4 and `server certificate not trusted`, the SHA-1 thumbprint of the certificate, and how to trust it with `--trusted-cert`.
- `pubsub subscribe` reports messages dropped because the output is slower than they arrive on stderr without `--verbose`: `N message(s) dropped: output too slow` at once, then at most every 10 s, and the total at the end. stdout is unchanged.
- `pubsub subscribe` keeps the DataSetMetaData of a writer only up to 4096 fields; a larger one is reported on stderr. `--probe` probes for at most 1024 writers at a time, each until its DataSetMetaData arrives or a minute after its last message.
- The help of `--password`, `--token`, `--pfx-password` and `--key-password` says that their value is visible in the process list and names the file and environment alternatives. The flags work as before.
- An invalid `serve --user` entry (or `OPCUACTL_SERVE_USERS` entry) is named by its position: `invalid --user value 2: want name:password`.
- The examples in the help, README, RECIPES and EXAMPLES read secrets from files or the environment, and those with an explicit secure `--security-mode` pass `--trusted-cert`. README says how to get the certificate to trust. SECURITY.md describes the file and environment options, `--broker-password` / `OPCUACTL_BROKER_PASSWORD`, PubSub input, the defaults of `serve` and the flags that change them, the escaped text output and the walk limits.

---

## v0.16.1

**Date:** 2026-11-14
**Previous release:** v0.16.0

Moves to go-opcua v1.32.1 (was v1.32.0). The commands' options and output are unchanged.

### Changed

- Built on go-opcua v1.32.1 (go-opcua RELEASE.md, v1.32.1): the library bounds the work and memory of decoding Variant arrays, AMQP 1.0 messages, PubSub metadata, chunk reassembly and PKCS #12 files, and 32-bit builds handle lengths, enumeration names and NodeSet2 integer attributes as 64-bit builds do. For the tool this means that a message or file the library now refuses ends the command with the library's decode error.

---

## v0.16.0

**Date:** 2026-11-14
**Previous release:** v0.15.1

### Added

- `serve --max-operations` (default 32, `0` is no limit): the operations one service call may carry, such as the nodes of a Read or the monitored items of a CreateMonitoredItems. The server publishes it as every OperationLimit of its ServerCapabilities and refuses a larger call with `BadTooManyOperations`. The description of `serve` shows it (`limits.maxOperations` in JSON).

### Changed

- Built on go-opcua v1.32.0. As a server, `opcuactl serve` limits the operations per call (above), no longer serves AddNodes, AddReferences, DeleteNodes, DeleteReferences, QueryFirst and QueryNext (`BadServiceUnsupported`), serves a session only on the secure channel it was activated on, bounds monitored items, continuation points and event queues, and authorizes history per node: a node without history access, such as `Demo.Int32`, answers HistoryRead with `BadNotReadable` (was `BadHistoryOperationUnsupported`; exit codes are unchanged). As a client, opcuactl checks the endpoints a server returns at CreateSession against the endpoint it chose, and fails with `BadSecurityChecksFailed` when they differ. go-opcua's release notes have the full list.
- `pubsub config diagnostics` reads the diagnostics in Reads of at most 32 nodes, so it works with servers that limit the nodes per Read.
- Subscribers built on the PubSub runtime of go-opcua v1.32.0 (not `pubsub subscribe`, which shows every message it can decode) ignore secured messages whose MessageNonce sequence number is not newer than the last one of the same publisher and SecurityTokenId (OPC UA Part 14 §7.2.3). `pubsub publish` numbers its messages from 1 in every run, as Part 14 Table 156 says, so such a subscriber that took an earlier run on the same security token ignores the next run until its record of the publisher expires (twice the MessageReceiveTimeout). Use another `--publisher-id` or `--writer-group-id` to be taken at once.

---

## v0.15.1

**Date:** 2026-11-08
**Previous release:** v0.15.0

### Changed

- Release binaries are built with the latest Go 1.26 patch release; v0.15.0 was built with go1.26.0.

---

## v0.15.0

**Date:** 2026-11-07
**Previous release:** v0.14.1

### Added

- `version --json`: the build information as one JSON object, keys `name`, `version`, `tag`, `commit`, `built`, `libraries`, `go`, `platform`, always present and in this order. `--format json` and `--format jsonl` print the same.
- Shell completion completes the value of every flag that takes one: besides the enum flags that already completed, `--endpoint` (`opc.tcp://`, `opc.wss://`, `opc.https://`), the PubSub `--url` schemes, `--capability` (the capability identifiers of OPC 10000-12, with descriptions), `--qos`, `--encoding` and `--ua-encoding` where they had none, `--type` of `gds pull query` and `gds pull status`, `--session` (`self`), `--event-id` (`latest`), network interfaces for `--interface`; certificate, key, CSR, JSON and NodeSet XML files by extension for `--cert`, `--key`, `--trusted-cert`, `--tls-*`, `--issuer`, `--private-key`, `--csr`, `--arg-file`, `--events-file`, `--keys-file`, `--metadata` and `--nodeset`; directories for `--trust-dir`, `--trust-out` and `--out` where it names a directory; certificate files for the `<cert>` arguments of `gds trustlist add`/`remove`, `gds update-cert`, `gds pull revoke` and `check-revocation`. Numbers, durations, node IDs and other free values no longer complete file names. The bash script is cobra's V2 script, with descriptions.

### Changed

- **Breaking for scripts that read `version`:** `version` prints one line, `opcuactl 0.15.0 (tag v0.15.0, commit <sha>, built <date>, go-opcua 1.31.0, go1.26.10, linux/amd64)`, with the OT Fabric libraries it is built with,, instead of a `tag:`/`commit:`/`built:`/`go version:` block, and its JSON is one line with the keys above instead of `version`, `tag`, `commit`, `buildDate`, `goVersion`. The version has no leading `v`. A development build reports `dev` and the commit from the Go VCS stamp (`-dirty` for a modified tree) instead of `dev`/`none`/`unknown`; `go install …@vX.Y.Z` reports that version. `--format yaml` and `csv` print the text line.
- `make build` stamps a version and tag only when HEAD is a tag (a build off a tag reports `dev`), and the full commit SHA.

---

## v0.14.1

**Date:** 2026-11-07
**Previous release:** v0.14.0

### Fixed

- The `--format` help listed `table|json|yaml`; it now names all accepted formats, `table|json|yaml|csv|jsonl`.

### Documentation

- `docs/commands.md`: a reference of every command and its flags (docsync).

---

## v0.14.0

**Date:** 2026-11-03
**Previous release:** v0.13.0

### Added

- `serve --max-sessions` (default 100), `--max-subscriptions` (default 1024, all sessions) and `--max-subscriptions-per-session` (default 64): the session and subscription limits of go-opcua v1.31.0, with its defaults. Each must be positive. The server publishes them in ServerCapabilities `MaxSessions`, `MaxSubscriptions` and `MaxSubscriptionsPerSession`, and the description of `serve` shows them (`limits` in JSON).

---

## v0.13.0

**Date:** 2026-11-03
**Previous release:** v0.12.0

### Changed

- Built on go-opcua v1.31.0. As a server, `opcuactl serve` now limits clients to 100 sessions, 1024 subscriptions in all and 64 per session (`BadTooManySessions`, `BadTooManySubscriptions`), and clients can write attributes other than Value only where the node's WriteMask allows it, else `BadNotWritable`: its built-in nodes have none, nodes from `--nodeset` files keep the WriteMask of the file. Both the server and the client keep to the message size and chunk count the other side announced; a response that is too large for the client is aborted by the server with `BadResponseTooLarge`. go-opcua's release notes have the full list.

---

## v0.12.0

**Date:** 2026-11-02
**Previous release:** v0.11.4

### Added

- `serve --log-clients`: a line on stderr for each client connection (remote address, how long it lasted), session (activated or reactivated with its name, client application, identity and security; closed by the client, timed out or closed by the server) and refused request (an untrusted client certificate at OpenSecureChannel, a refused CreateSession, a wrong password or a token type the server does not offer), whatever `--log-level`. It uses the session observer of go-opcua v1.30.0.

### Changed

- Built on go-opcua v1.30.0. As a server, `opcuactl serve` now refuses a login type its endpoints do not offer: with `--allow-anonymous=false` an anonymous client gets `BadIdentityTokenRejected` instead of a session, and a user name over an unsecured channel is refused. A session no longer keeps the password of its user. go-opcua's release notes have the full list.

---

## v0.11.4

**Date:** 2026-11-02
**Previous release:** v0.11.3

### Changed

- Built on go-opcua v1.29.5, which takes in v1.29.4. As a server peer this changes what `opcuactl` sees: a Value whose AccessLevel does not allow reading or writing answers `BadNotReadable` or `BadNotWritable` instead of `BadUserAccessDenied`; a server on a published port other than its listen port is accepted; written values carry a SourceTimestamp; `history delete-events` against `opcuactl serve` reports an EventId without an event as `BadNoEntryExists`, and still `BadNoData` when none matched. go-opcua's release notes have the full list.

---

## v0.11.3

**Date:** 2026-11-01
**Previous release:** v0.11.2

### Changed

- Built on go-opcua v1.29.3.

---

## v0.11.2

**Date:** 2026-10-31
**Previous release:** v0.11.1

### Changed

- Policy 1.2: build output in `bin/` and `release/`, a per-package coverage floor, and more tests and CI. No change in behaviour.
- Built on go-opcua v1.29.2.

---

## v0.11.1

**Date:** 2026-10-30
**Previous release:** v0.11.0

### Fixed

- A lost connection now ends `monitor value`, `event` and `alarm` with exit code 4 instead of hanging silently.

---

## v0.11.0

**Date:** 2026-10-30  
**Previous release:** v0.10.4

### Summary

Exit codes converge on the organisation table (ADR-0006). **Every script that tests an exit code must change.**

Built on go-opcua v1.29.0, whose defaults are secure. Running without message security is now a choice made by name. **Scripts that connect to servers without security must add the opt-in.**

A connection lost after the session is up exits 4 (transport), as the organisation table says, and ends `monitor` and `alarms watch` instead of leaving them waiting silently.

| Case | Old | New |
|---|---|---|
| Certificate not valid (`check-revocation`) | 4 | 1 |
| Usage or validation | 1 | 2 |
| Unreadable file | 1 | 3 |
| Connection or transport | 2 | 4 |
| Timeout | 2 or 3 | 5 |
| Service or status failure | 3 | 6 |
| Partial success | 4 | 7 |
| Service unsupported | 3 | 8 |
| Access denied | 3 | 9 |
| Interrupted | killed by the signal | 130 |

### Breaking

- **`--insecure-no-security`** (`OPCUACTL_INSECURE_NO_SECURITY=true`) is required to connect over `opc.tcp` without message security. Without it opcuactl refuses, and the error names the choices. Discovery (`discover`) and `opc.wss` / `opc.https` need no opt-in.
- **`--trusted-cert` is the trust list.** Server certificates are checked against it only; the system CA pool is not used. A secure channel needs it, or `--insecure-skip-verify` for development.
- **A server that presents no certificate is refused** under Sign and SignAndEncrypt.
- **`serve` offers `Basic256Sha256` by default**, no longer None. `--insecure-no-security` adds None to the default, and `--security-policy None` needs it.
- **A connection lost during a service exits 4, not the code of a service failure.** EOF from a dropped connection no longer reads as a protocol error. A Bad status from the server stays 6. Applies to `ping` too, whose browse stage now also reports timeout (5), unsupported (8) and permission (9).
- **`alarms watch` ends with exit 4 when the connection is lost**, after printing what arrived before it. It no longer reconnects: the client retried forever with nothing on stderr, and `--duration` then exited 0 as if the watch had seen everything. Restart it, with a refresh, to continue.
- **`monitor value`, `monitor event` and `monitor alarm` end with exit 4 when the connection is lost**, the same way: they print what arrived before it and no longer reconnect. They waited in silence while the client retried, and `--duration` then exited 0. Restart them to continue. Ctrl+C now cancels the subscription on the server, which a cancelled context skipped.

### Changed

- SIGINT and SIGTERM cancel every command through a root context, not only the streaming commands.

### Added

- `OPCUACTL_OUTPUT_FORMAT` is accepted besides `OPCUACTL_FORMAT`, the canonical name, which wins.

---

## v0.10.4

**Date:** 2026-10-26  
**Previous release:** v0.10.3

### Summary

`browse tree --format json|yaml` reports a node that cannot be browsed, and `serve --nodeset` gets go-opcua's reference fixes.

### Fixed

- **`browse tree --format json` and `--format yaml` exit 3 for a node that cannot be browsed.** The table form already failed with `BadNodeIdUnknown` (exit 3) for an unknown start node, but the JSON and YAML forms ignored the browse error and printed the node alone with exit 0; a browse that fails deeper in the tree was skipped silently. Both forms now report the error, as `browse children` and `browse refs` do since v0.10.2.
- **`serve --nodeset`: references of imported nodesets are recorded once and on both ends** (go-opcua v1.28.0): a symmetric reference is visible from its target, a reference already in the address space is not added again, and a ReferenceType of another namespace keeps its namespace. A client's AddReferences of an existing reference is answered `Bad_DuplicateReferenceNotAllowed`, and DeleteNodes honours `deleteTargetReferences`.

### Changed

- Internal: unused code removed (an unused parameter of the export collector).

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.27.0 → [v1.28.0](https://github.com/otfabric/go-opcua/releases/tag/v1.28.0)

---

## v0.10.3

**Date:** 2026-10-26  
**Previous release:** v0.10.2

### Summary

A patch release for `call method` and the text output: JSON method arguments take the types of the method's InputArguments, `--introspect` of a node that is not a method fails, ExtensionObjects are readable in table output, `--format csv` works for every command, and `--verbose` lines are no longer printed as errors.

### Fixed

- **`call method --arg-json` / `--arg-file` send the types of the InputArguments.** Every JSON number was sent as a Double, so a method of integer arguments (`Demo.Add` of `serve`, Int32 and Int32) failed with `BadTypeMismatch`. The values are converted to the DataType and ValueRank of the method's InputArguments: the integer types SByte to UInt64 (an integral number in range, or a string holding one), Float, Double, Boolean, String, DateTime (RFC 3339), ByteString (base64), Guid, NodeId, ExpandedNodeId, QualifiedName (`"ns:Name"`), LocalizedText (a string or `{"Locale": .., "Text": ..}`), StatusCode, XmlElement, their common subtypes (Duration, UtcTime, ...) and arrays of them. A value that does not fit its argument (`2.5` or `3000000000` for an Int32, a string for a Boolean, an array for a scalar) is a usage error (exit 1) and the method is not called. Without InputArguments, and for arguments of a structure type or BaseDataType, the plain JSON mapping is kept (a number is a Double).
- **`call method --introspect` exits 3 for a node that is not a method.** A Variable or Object printed an empty signature with exit 0; it is `BadNodeClassInvalid` now, and a node that does not exist `BadNodeIdUnknown`, both exit 3.
- **Table output prints ExtensionObjects readably**, not as Go pointers (`&{1 i=864 0x... []}`): a decoded one as its type name and its fields as JSON prints them (`ServerStatusDataType {"StartTime":"...","State":0,"BuildInfo":{...},...}`), one whose type cannot be decoded as `ExtensionObject{TypeId: ns=2;i=5001, binary, 24 bytes}`. This applies to `get value|attr|node|vars`, `--quiet`, `export values`, `history`, `call method`, `write value`, `monitor` and the PubSub field output, in arrays as well.
- **`--format csv` works for every command.** Commands that print structured data (`get value|attr|node|server|vars`, `browse`, `find`, `diagnostics`, `discover`, `ping` and others) failed with `use WriteTable for table format`. Such data is now written as CSV with one row per item and a column per field, in the order of the JSON output; a nested structure or array is a cell holding its JSON.
- **`pubsub respond` and `pubsub call` are ready only once they are subscribed.** They waited until their connection was Operational, which go-opcua reports before the subscriptions are made, so `respond` could print `responding as ...` (and `call` send its request) before it could receive: a request or response sent at once could be lost. They now wait with go-opcua's `PubSub.Ready`, still bounded by `--timeout`.
- **`--verbose` and informational lines are not printed as errors.** The progress lines of `-v` (`resolved ...`, `found N node(s)`, `exported ...`, `returned ...`, `subscription N started ...`), the revised publishing interval of `monitor`, and the warnings and hints of successful commands (`gds`, `gds pull`, `diagnostics`) had an `Error:` prefix; they are plain lines on stderr now, as the PubSub commands already printed theirs. Errors keep the prefix.

### Changed

- **Value rendering in table, CSV and `--quiet` output** follows the JSON output: a ByteString is base64 (was a list of byte values), a DateTime RFC 3339 (`2026-10-26T10:00:00Z`, was `2026-10-26 10:00:00 +0000 UTC`), a StatusCode its name, a Variant or DataValue its value, other structures their type name and JSON. `monitor` text output prints arrays as comma-separated elements, as the other commands do.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.26.1 → [v1.27.0](https://github.com/otfabric/go-opcua/releases/tag/v1.27.0)

---

## v0.10.2

**Date:** 2026-10-26  
**Previous release:** v0.10.1

### Summary

Built on **[go-opcua v1.26.1](https://github.com/otfabric/go-opcua/releases/tag/v1.26.1)**, which fixes three bugs the v0.10.1 test pass found in the library.

### Fixed

- **`browse children`, `browse refs` and `find` exit 3 for a start node that does not exist.** go-opcua's browse helpers dropped the Bad status of the BrowseResult, so an unknown node printed an empty result with exit 0; the `BadNodeIdUnknown` is reported now.
- **`serve`: the Demo object has its inverse references.** Browsing Demo with `--direction inverse` or `both` now returns the Organizes reference from the Objects folder (go-opcua records the inverse of a reference on its target, Part 3 §7.1).
- **`serve`: the HistoricalEventFilter Property of Demo has a well-formed NodeId**, `ns=1;s=Demo.HistoricalEventFilter` instead of `ns=1;s=ns=1;s=Demo/HistoricalEventFilter`.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.26.0 → [v1.26.1](https://github.com/otfabric/go-opcua/releases/tag/v1.26.1)

---

## v0.10.1

**Date:** 2026-10-26  
**Previous release:** v0.10.0

### Summary

A patch release from a test-coverage pass over the commands: end-to-end tests against `opcuactl serve` for every command family, and the bugs they found.

### Fixed

- **`ping` exits 2 when the server cannot be reached and 3 when it cannot be browsed.** The stages are still printed, but a failed TCP or secure stage exited 0, so `ping` could not be used as a check in scripts and CI.
- **`call method` exits 3 on a Bad method result.** The result is still printed, but a Bad StatusCode of the call (`BadTypeMismatch`, `BadArgumentsMissing`, `BadMethodInvalid`, ...) now exits 3, as `write value` does since v0.10.0, instead of 0.
- **`get node` exits 3 for a node that does not exist.** go-opcua's `Node.Summary` leaves out the attributes it could not read, so an unknown node printed an empty summary (`NodeClassUnspecified`) with exit 0; the status of the NodeClass read (`BadNodeIdUnknown`) is reported now.
- **`monitor event` and `monitor alarm` exit 3 when the server rejects the notifier.** The subscription builder they used does not look at the result of the monitored item, so an unknown node (`BadNodeIdUnknown`) was waited on silently until `--duration` with exit 0. They create the item as `alarms watch` does and report its status.
- **`browse refs --direction`.** `forward`, `inverse` and `both` (the documented values, and the default `both`) were passed to a case-sensitive parser that only knew `Forward`, `Inverse` and `Both`, so every lowercase value browsed forward only. They are now case-insensitive, and an unknown direction is a usage error (exit 1).
- **`browse refs --refs`.** A value that is not a numeric reference type NodeId of namespace 0 was ignored silently (all references were returned); it is now a usage error (exit 1).
- **`--node-class` / `--class` of `browse`, `find` and `export nodes`.** `objecttype`, `variabletype`, `referencetype` and `datatype` (offered by the shell completion) were not recognised: `browse` returned every class and `find` nothing. They are recognised in any case now, and an unknown class is a usage error (exit 1) instead of being ignored.
- **`--depth` of `browse tree` (table) and `find node` / `find type`.** `--depth 1` went two levels down; it is now the children of the start node, as in `browse tree --format json`, `export nodes` and `get vars`.
- **`find node --name --regex`** matches the bare BrowseName as well as `ns:Name`, so `^Temp` anchors at the name.
- **`export nodes --node-class` exported nothing, and `export values --start-node` found no variables** ("no variable nodes found"). The class filter compared the NodeClass as a string (`NodeClassVariable`) through `ua.NodeClassFromString`, which does not know that form; it uses the NodeClass of the summary now.
- **`history value --mode modified|processed|attime` exits 3 on a Bad status of the node** (`BadHistoryOperationUnsupported`, `BadNodeIdUnknown`, ...), as `--mode raw` and `history event` do. The result was dropped and an empty list printed with exit 0. An empty range (`GoodNoData`) is still success.
- **`export values --history` exits 4 when the history of some nodes could not be read, 3 when of none.** A failed node (no history, unknown node, mode not supported) was reported on stderr and skipped with exit 0; the values of the others are still exported.

### Tests

- **CI runs the `cmd/opcuactl` tests.** The shared Go workflow leaves out packages under `/cmd/` by default, which here is the CLI with most of the tests, the e2e suite included; `ci.yml` now passes its own `test-exclude-regex`.
- **Coverage 79.1 % → 92.7 %** (`make coverage`; `cmd/opcuactl` 76.8 → 91.9 %, `internal/conn` 86.8 → 96.8 %, `internal/format` 86.9 → 99.0 %). New end-to-end tests run `browse`, `find`, `get node|attr|server|vars`, `history value`, `export nodes|values`, `call method`, `monitor event|alarm`, `ping`, `write value`, `version` and `completion` in-process against `opcuactl serve` and go-opcua test servers, with their output formats and the exit codes 1, 2, 3 and 4; unit tests cover certificate loading, endpoint and security selection, and the error handling of the output writers.
- **`TestE2E_ServeSignals` no longer races** on the endpoint URL: stdout and stderr of the child are copied separately, so it waits for the URL on stdout as well as for "Serving".

---

## v0.10.0

**Date:** 2026-10-26  
**Previous release:** v0.9.0

### Summary

`opcuactl serve` runs an OPC UA test server built on **[go-opcua v1.26.0](https://github.com/otfabric/go-opcua/releases/tag/v1.26.0)**: opc.tcp, opc.wss and opc.https with the UA JSON mappings of `server.EnableUAJSON`, generated or given certificates, a client trust list and users, and a demo address space with changing, writable and historized values, an alarm with an event history and a method, or your own NodeSet2 models. The client commands can now be tried, and other clients tested, without a PLC. Historical events (Part 11) get a full client: `history event` reads them with a WhereClause, BrowsePath fields and paging, `history update-events` and `history delete-events` change them.

### Added

- **`serve`.** Runs until Ctrl+C or SIGTERM (or `--duration`) and shuts down gracefully, closing the sessions; exit 1 for an invalid flag or file, 2 when a listener cannot start.
  - **Endpoints.** `--listen` (opc.tcp, default `opc.tcp://0.0.0.0:4840`, port 0 picks a free one), `--wss` and `--https` for opc.wss and opc.https, `--uajson` for wss-uajson and https-uajson on them, `--tls-cert` / `--tls-key` for their TLS certificate (default: the RSA application certificate) and `--hostname` for the endpoint URLs.
  - **Security.** `--security-policy` (repeatable or comma-separated, default `None,Basic256Sha256`, all policies of the client) and `--security-mode` (default `Sign,SignAndEncrypt`). `--cert` / `--key` give the application certificates; every other policy gets a self-signed one at start (RSA, ECDSA P-256 / P-384, Ed25519), printed with its thumbprint. `--cert-out` / `--key-out` save them for the clients and the next run. `--trusted-cert` and `--trust-dir` restrict the clients to a trust list.
  - **Users.** `--allow-anonymous` (default true) and `--user name:password` (repeatable, or `OPCUACTL_SERVE_USERS`).
  - **Address space.** The demo namespace `urn:otfabric:opcuactl:demo` (ns=1): read-only values of the common types, `Demo.Counter` and `Demo.Sine` changing every `--sim-interval` (Sine historized for `history value`), the writable `Demo.Level` with the exclusive level alarm `Demo.LevelAlarm`, and the method `Demo.Add`. `--nodeset` imports NodeSet2 files; `--no-demo` leaves the demo out.
  - **Output.** The server and its endpoints (the table of `discover endpoints`) on start; `--format json|yaml` as one document, `-q` the endpoint URLs. `--log-level` shows the server log on stderr.
  - **Event history.** `Demo` is a HistoricalEventNode (EventNotifier SubscribeToEvents | HistoryRead | HistoryWrite, `Server.EnableEventHistory`): it keeps its last 1000 events, an "opcuactl serve started" event (Severity 100) and the LevelAlarm transitions, for `history event`, `update-events` and `delete-events`.
- **`history event`: event history reads as Part 11 §6.5.2 has them.** HistoryRead with ReadEventDetails on an event notifier.
  - `--start` after `--end` reads backward (newest first); one of them is enough with `--num-values` or `--max-events` (two of StartTime, EndTime and NumValuesPerNode).
  - `--select` takes BrowsePaths (`AckedState/Id`, `2:Temperature`) and `ConditionId`; the default fields are EventId, EventType, SourceName, Time, Message and Severity; EventIds print in base64.
  - `--of-type`, `--severity-min` and `--severity-max` build the WhereClause, combined with And (`[And(1,2), OfType, GreaterThanOrEqual]`, only the elements needed).
  - `--num-values` is the page size (NumValuesPerNode): the continuation points are followed until the history is read, `--max-events` events were returned or, with `--continuation single`, after one page; a continuation point left over is released.
  - A Bad status of the node (`BadNodeIdUnknown`, `BadHistoryOperationUnsupported`, ...) exits 3; an empty range (`GoodNoData`) is success.
- **`history update-events`.** Insert, replace or update events (HistoryUpdate with UpdateEventDetails, Part 11 §6.9.4, `--mode insert|replace|update`) given as JSON objects (`--event`, repeatable, or `--events-file`, `-` for stdin): EventId in base64 or 0x hex (made for insert and update when missing), EventType / SourceNode as NodeIds, Time in RFC 3339 (default now), Message, SourceName, Severity, other fields as JSON or OPC UA JSON Variants. Events with the same fields share one UpdateEventDetails.
- **`history delete-events`.** Delete events by `--event-id` (HistoryUpdate with DeleteEventDetails, Part 11 §6.9.7); an unknown EventId is `BadNoData`.
  - Both print the result of each event, confirm on a terminal like `write value` (`--yes`, `--dry-run`) and exit 4 when some events failed, 3 when all failed or the HistoryUpdate did.
- **Shell completion** of the `serve` values of `--security-policy`, `--security-mode` and `--log-level`, of `history update-events --mode` and of the common `history event --select` fields.

### Changed

- **`history event`.** `--max-events` is the number of events to return across pages (it was NumValuesPerNode of one request, without paging; that is now `--num-values`), the default fields start with EventId, the range may run backward, and a Bad status of the node exits 3 (it was printed and skipped with exit 0).

### Fixed

- **`--format jsonl` writes one line per item for every list.** Lists of typed results (`history value`, `history event`, ...) were written as one JSON array on one line.
- **`write value` exits 3 on a Bad write status.** The result is still printed, but a Bad StatusCode from the server (for example `BadUserAccessDenied` or `BadTypeMismatch`) now exits 3, the README's status-code failure, instead of 0.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.25.0 → [v1.26.0](https://github.com/otfabric/go-opcua/releases/tag/v1.26.0)
  - Event history in the server: `Server.EnableEventHistory`, `Historian.EnableEvents`, HistoryRead ReadEventDetails and HistoryUpdate UpdateEventDetails / DeleteEventDetails, which `serve` offers on `Demo` and the `history` commands use with `HistoryReadEvent`, `HistoryUpdateEvents` and `HistoryDeleteEvents`.
  - `serve` uses the server package: `server.EnableUAJSON`, `WebSocketEndPoint` / `HTTPSEndPoint`, `ApplicationIdentity`, `WithClientCertificateTrustList`, `WithUsernameValidator`, `AddCondition`, `NewHistorian`, `EnableEventHistory`, `RegisterMethod` and `ImportNodeSetXML`.

---

## v0.9.0

**Date:** 2026-10-25  
**Previous release:** v0.8.1

### Summary

The UA JSON mappings of WebSockets and HTTPS, wss-uajson (Part 6 §7.5.2) and https-uajson (Part 6 §7.4.5), on **[go-opcua v1.25.0](https://github.com/otfabric/go-opcua/releases/tag/v1.25.0)**: `--transport wss-uajson|https-uajson` runs every command over them, and `discover endpoints` lists and selects the JSON endpoints.

### Added

- **`--transport`** (`OPCUACTL_TRANSPORT`): `tcp`, `wss`, `https`, `wss-uajson`, `https-uajson` or a transport profile URI. The URL scheme alone still means UA Binary; `wss-uajson` on an `opc.wss://` endpoint and `https-uajson` on an `opc.https://` endpoint use UA JSON instead, for every command (subscriptions included). A transport that does not fit the scheme of `--endpoint`, an unknown one, or UA JSON with `--reverse-listen` is a usage error (exit 1).
- **`--json-content-type standard|legacy`** (`OPCUACTL_JSON_CONTENT_TYPE`): the Content-Type of https-uajson requests, `application/json` (Part 6 §7.4.5, the default) or `application/opcua+uajson`, the only one UA-.NETStandard 2.0.1 takes.
- **`discover endpoints`** shows the JSON endpoints as `opc.wss (json)` and `opc.https (json)` in the TRANSPORT column, and `--transport-profile` filters by `wss-uajson` and `https-uajson`.
- **Shell completion** of `--transport`, `--json-content-type` and the new `--transport-profile` values.

### Changed

- **Endpoint selection follows `--transport`.** `--security-policy auto`, `--security-mode auto` and `discover endpoints --best` choose among the endpoints of the transport the client uses: `--transport`, or else the one of the `--endpoint` URL as before. wss-uajson endpoints are None / None (TLS protects them); over https-uajson the https policies sign the session.
- **`--transport-profile https-uajson` / `wss-uajson`** select the JSON profiles. They matched "https" and "wss" and selected the UA Binary ones.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.24.0 → **[v1.25.0](https://github.com/otfabric/go-opcua/releases/tag/v1.25.0)**
  - `opcua.TransportProfile`, `opcua.HTTPSJSONContentType` and the JSON endpoints of `SecurityFromEndpoint`.

---

## v0.8.1

**Date:** 2026-10-25  
**Previous release:** v0.8.0

### Summary

Built on **[go-opcua v1.24.0](https://github.com/otfabric/go-opcua/releases/tag/v1.24.0)**: secure connections to servers that send their certificate with its issuer chain (UA-.NETStandard by default) sign over the leaf certificate, as Part 4 §6.1.8 specifies.

### Changed

- **`github.com/otfabric/go-opcua`**: v1.23.1 → **[v1.24.0](https://github.com/otfabric/go-opcua/releases/tag/v1.24.0)**
  - The session signatures (ClientSignature, the X.509 user token signature) cover the leaf of a server certificate chain.

---

## v0.8.0

**Date:** 2026-10-25  
**Previous release:** v0.7.0

### Summary

Alarms and conditions, server diagnostics, certificate management by the push and the pull model of Part 12, OPC UA over HTTPS and WebSockets, and Brainpool and Ed448 certificates, on **[go-opcua v1.23.1](https://github.com/otfabric/go-opcua/releases/tag/v1.23.1)**. It also fixes `--timestamps-to-return`, which ignored most of its documented values.

### Added

- **`opc.wss://` and `opc.https://` endpoints.** Every command takes them in `-e`. `--tls-ca` gives the roots for the server's TLS certificate, `--tls-cert` / `--tls-key` set up mutual TLS, and `--tls-insecure-skip-verify` skips the check with a warning; all of them can also come from `OPCUACTL_TLS_*`. `discover endpoints` shows a TRANSPORT column and filters with `--transport-profile tcp|wss|https`. `--best` and `--security-policy auto` choose among the endpoints of the transport you dialed, and `ping` dials the TCP port of these URLs.
- **Brainpool and Ed448 certificates.** `--cert`, `--key` and `--trusted-cert` take ECDSA keys on brainpoolP256r1 / brainpoolP384r1 and Ed448 keys, which crypto/tls cannot load. That opens the ECC_brainpoolP256r1, ECC_brainpoolP384r1 and ECC_curve448 security policies.
- **`alarms` (Part 9).**
  - `alarms list` calls ConditionRefresh and shows the retained conditions with their states, branches (BranchId) and the EventId of their latest event (`--state`, `--severity-min`, `--node`). `-v` adds the optional states: suppressed, out of service, silenced, latched, dialog.
  - `alarms ack`, `confirm` and `comment` take the latest EventId by default; `--event-id` names another event and `--branch` names a branch.
  - `enable`, `disable`, `shelve --for|--one-shot` and `unshelve` call the condition methods.
  - The Part 9 1.05 methods are commands too: `suppress`, `unsuppress`, `remove-from-service`, `place-in-service`, `silence`, `reset` (latched alarms) and `respond` (dialogs, by option index or text). With `-m` / `--comment`, the commands that have a `…2` variant (Suppress2, TimedShelve2, Respond2, …) call it.
  - `alarms groups` lists the alarm groups of an alarm, and `alarms metrics get|reset` reads and resets AlarmMetricsType objects.
  - `alarms watch` streams the condition events. `alarms audit` streams the audit events of the condition methods; `--entry-id` filters it, and `--audit-entry-id` sets the AuditEntryId of the requests of every `alarms` command.
  - A refused method exits with 3 and gives the reason.
- **`diagnostics`.** Reads Server.ServerDiagnostics:
  - `summary` (with EnabledFlag);
  - `sessions`: `--session <id>|self` shows the details with the counters per service, and `--security` the security diagnostics;
  - `subscriptions` and `sampling`.
  
  `enable` and `disable` switch the collection on and off. The global `--return-diagnostics none|service|operation|all` asks the server for DiagnosticInfos and prints them on stderr for a failed request or operation.
- **`gds`: push certificate management (Part 12 §7).**
  - `props` shows the ServerConfiguration properties.
  - `trustlist get|add|remove|set` reads and changes the trust list. `--out` and the PKI directory layout come with it, and `--group https|usertoken|<NodeId>` selects the trust list of another certificate group.
  - `csr` and `update-cert` renew a certificate of a group. update-cert sends the private key as PEM or PKCS #12 (`--key-format pfx`, `--pfx-password`).
  - `groups` lists the certificate groups, and `certs` shows the certificates in use (GetCertificates).
  - `self-signed` has the server create a certificate (CreateSelfSignedCertificate), and `delete-cert` deletes one (DeleteCertificate).
  - `reset` calls ResetToServerDefaults, and `transaction` shows the TransactionDiagnostics.
  - `rejected` lists the rejected certificates, and `apply` and `cancel` call ApplyChanges and CancelChanges.
  - The changing commands apply in their own session unless you pass `--no-apply`.
- **`gds pull`: certificates from a Global Discovery Server (Part 12 §7.9).**
  - `find`, `get`, `query`, `query-servers`, `register`, `update` and `unregister` manage the application directory.
  - `request` starts a certificate request from a CSR, from a private key (`--private-key`), or for a key pair the GDS generates. `finish` collects the certificate; while the request waits for approval it exits with 3. `wait` polls until the certificate is issued.
  - `trustlist`, `groups`, `certs`, `status` (renewal due?), `revoke` and `check-revocation` (exit 4 when the certificate is not Good) cover the rest.
  - `enroll` registers or finds the application, requests the certificate with a key made here (`--new-key rsa|ecc-p256|ecc-p384|ed25519`), from `--private-key`, or by the GDS, waits, and writes the certificate, the private key (mode 0600) and the trust list.

### Changed

- **Exit code 4** also means that `gds pull check-revocation` found the certificate revoked or not valid.

### Fixed

- **`--timestamps-to-return` / `--timestamps`** (`get value`, `monitor value`). Only the capitalized names were recognized, so the documented lowercase values became Source without any warning, including the default `both`. Any case works now, and an unknown value is an error.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.11.0 → **[v1.23.1](https://github.com/otfabric/go-opcua/releases/tag/v1.23.1)**

---

## v0.7.0

**Date:** 2026-10-25  
**Previous release:** v0.6.0

### Summary

PubSub Actions on a server, on **[go-opcua v1.11.0](https://github.com/otfabric/go-opcua/releases/tag/v1.11.0)**. `pubsub config add-action` adds a PublishedAction through the server's PubSubConfiguration file. `pubsub config export` and `pubsub config reserve-ids` read that file, and Action requests and responses go in chunks when they are large.

### Added

- **`pubsub config add-action`.** Adds a PublishedAction to a server with CloseAndUpdate on its PubSubConfiguration file (Part 14 §9.1.3.7). You give the request fields (`--request Name:Type`), the response fields (`--response`) and the targets (`--target ID:NAME`). With `--method ID=OBJECT@METHOD` for every target, it is a PublishedActionMethod whose targets call those Methods of the server. A DataSetWriter of the data set (`config add-writer`) makes the server the Responder.
- **`pubsub config export`.** Reads the server's whole PubSub configuration from the file (a PubSubConfiguration2DataType) and prints it in the OPC UA JSON or XML encoding (`--ua-encoding`), or writes it to `--out`.
- **`pubsub config reserve-ids`.** Reserves WriterGroupIds and DataSetWriterIds (`--writer-groups`, `--writers`) and shows the server's default PublisherId for the transport of `--url` / `--encoding`.

### Changed

- **`pubsub call` and `pubsub respond`: chunked Actions.** A UADP request or response larger than the NetworkMessage limit of the transport goes in chunks (Part 14 §7.2.4.4.4) and is reassembled on the other side. Before, such a call failed.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.10.0 → **[v1.11.0](https://github.com/otfabric/go-opcua/releases/tag/v1.11.0)**

---

## v0.6.0

**Date:** 2026-10-25  
**Previous release:** v0.5.1

### Summary

gzip compressed JSON PubSub over MQTT 5.0 (`application/json+gzip`, Part 14 §7.3.4.9.1), on **[go-opcua v1.10.0](https://github.com/otfabric/go-opcua/releases/tag/v1.10.0)**.

### Added

- **`--json-compression none|gzip`** on `pubsub publish`, `pubsub call`, `pubsub respond` and `pubsub config add-connection`: JSON messages over MQTT 5.0 go out gzip compressed with the Content Type `application/json+gzip` (data, metadata and action messages; on a server connection the go-opcua property `JsonCompression`). It needs `--encoding json` and an MQTT broker; a connection that ends up on MQTT 3.1.1 (`--mqtt-version BestAvailable`) sends uncompressed, with a warning.
- **`pubsub subscribe` and `pubsub decode` decompress gzip compressed JSON**: by the content type on MQTT 5.0, by the gzip header without one (MQTT 3.1.1), up to 16 MiB per message. The content type shown stays `application/json+gzip`. Before, such messages were reported as unsupported.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.9.1 → **[v1.10.0](https://github.com/otfabric/go-opcua/releases/tag/v1.10.0)**

---

## v0.5.1

**Date:** 2026-10-24  
**Previous release:** v0.5.0

### Summary

Patch release: bump to **[go-opcua v1.9.1](https://github.com/otfabric/go-opcua/releases/tag/v1.9.1)** for its PubSub, MQTT, NodeId and secure channel fixes. No CLI flags, commands or output formats changed.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.9.0 → **[v1.9.1](https://github.com/otfabric/go-opcua/releases/tag/v1.9.1)**
- No source changes were needed.

### What the library update brings to the CLI

- **`pubsub subscribe` with discovery:** a reader that learns its DataSetMetaData from an announcement keeps the sequence numbers of its writers, so a late or duplicated datagram is no longer printed again out of order.
- **`pubsub publish`:** the first message of a writer group is sent once the connection's own subscriptions are in place, so a one-shot publish to a group the same process listens on is not lost.
- **SKS key timing:** a key from a Security Key Service changes when the SKS changes it, so `pubsub subscribe --security-group` verifies messages right after a key change.
- **MQTT:** two connections with one client identifier no longer take the session from each other in a tight loop; the client waits its back-off after the broker disconnects it.
- **NodeIds with `nsu=`:** a namespace URI with a `;` or `%` is escaped in the JSON and XML encodings (`--encoding json|xml`) and read back correctly.
- **Servers closing channels:** a go-opcua server now ends a secure channel with an Error message (`Bad_SecureChannelClosed`), so `monitor` and other long-running commands report why the server closed the connection.

---

## v0.5.0

**Date:** 2026-10-24  
**Previous release:** v0.4.1  

### Summary

Feature release on **[go-opcua v1.9.0](https://github.com/otfabric/go-opcua/releases/tag/v1.9.0)**, which brings the PubSub transports and features of OPC UA Part 14 that v0.4 lacked. The `pubsub` commands now speak raw Ethernet, MQTT 5.0 and AMQP 1.0. They send and reassemble chunked NetworkMessages, probe for publishers and answer probes with UADP discovery (and a new `pubsub discover` command), call PubSub Actions and answer them (`pubsub call`, `pubsub respond`), and count what they do with the Part 14 diagnostics counters. `pubsub config diagnostics` reads the diagnostics objects of a server.

Existing commands and output formats are unchanged. The `--mqtt-*` broker flags are deprecated in favour of `--broker-*` but keep working.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.8.1 → **[v1.9.0](https://github.com/otfabric/go-opcua/releases/tag/v1.9.0)**: PubSub Ethernet, MQTT 5.0 and AMQP 1.0 transports, chunked NetworkMessages, UADP discovery, Part 14 diagnostics counters, and the PubSub diagnostics objects in the server. PubSub Actions (`PubSub.CallAction`, `PublishedActions`, `WithActionHandler`, `ActionOptions`).

### Added: transports

- **Ethernet (`opc.eth://MAC[:VID[.PCP]]`)**: UADP in Ethernet frames, optionally VLAN tagged, on Linux, macOS and FreeBSD. `--interface` is required. A missing raw-socket permission gets a hint (run as root, or `sudo setcap cap_net_raw+ep "$(command -v opcuactl)"`); JSON over Ethernet (or UDP) is rejected with a clear error.
- **AMQP 1.0 (`amqp://`, `amqps://`)**: UADP and JSON through brokers such as RabbitMQ 4 (`--topic /queues/<name>`, vhost via `--transport-property connection-hostname=vhost:<name>`) and ActiveMQ Artemis (plain addresses, anycast with `source-capabilities=queue` / `target-capabilities=queue`).
- **MQTT 5.0**: `--mqtt-version 3.1.1|5.0|BestAvailable` (default 3.1.1), `--qos 0|1|2` (QoS 2 is exactly-once on MQTT, at-least-once on AMQP).
- **Broker credentials**: `--broker-username`, `--broker-password` (or `OPCUACTL_BROKER_PASSWORD`; `OPCUACTL_MQTT_PASSWORD` still works) and `--broker-client-id` (MQTT client id, AMQP container-id) for MQTT and AMQP. `--mqtt-username`, `--mqtt-password` and `--mqtt-client-id` remain as deprecated aliases. `--username` and `--password` stay with the OPC UA session.
- **`--transport-property key=value`** (repeatable): connection properties for the transport (MQTT 5.0 `connection-*`, AMQP capabilities and hostname, ...).

### Added: messages

- **Broker message headers in `subscribe`**: each line (and the JSON output) shows the topic, content type, UAMessageType and user properties (MQTT 5.0 user properties, AMQP application properties). The decoder is picked by content type (`application/opcua+uadp`, `application/json`), with detection as the fallback.
- **`publish` sets the UAMessageType** of its data and metadata messages (`ua-data`, `ua-metadata`); the transport fills the content type.
- **Chunked NetworkMessages (Part 14 §7.2.4.4.4)**: `publish --max-message-size N` (default: the transport's limit) splits larger UADP messages into chunks, each secured on its own. `subscribe` reassembles them, bounded by `--chunk-max-message-size`, `--chunk-max-pending`, `--chunk-max-pending-bytes` and `--chunk-timeout`. `decode` accepts several files, so chunks captured separately reassemble too.

### Added: discovery

- **`pubsub discover`**: sends UADP discovery probes (`--probe applications|endpoints|metadata|writers|group|connections`, filtered by `--publisher-id`, `--writer-id`, `--writer-group-id`, `--transport-profile`, with `--include-writers` / `--include-groups`) to a multicast group, an Ethernet address or a DiscoveryAddress, and prints the announcements for `--duration` (`--listen-url` adds addresses to listen on).
- **`subscribe --probe`**: probes for the DataSetMetaData of writers seen without one, with a growing back-off. `--publisher-id` and `--writer-id` without metadata probe right away.
- **`publish --answer-probes`**: answers probes for its application state, DataSetMetaData, writer and group configuration and connection (endpoint probes get Bad_NotSupported: it has no server), rate-limited per probe. `--announce-interval` repeats the DataSetMetaData announcement (or the `--metadata-topic` message on a broker).
- **`--discovery-url`** sets the DiscoveryAddress (default: `--url` if it is a multicast group or Ethernet address); **`--discovery-layout spec|dotnet`** speaks the probe layout of the OPC Foundation .NET stack 2.x.

### Added: PubSub Actions

- **`pubsub call`**: a Requestor for PubSub Actions (Part 14 §6.2.11.2 in 1.05). It calls the Action target addressed by `--publisher-id`, `--writer-id` and `--target-id` with typed `--input Name:Type=Value` fields and prints the status and outputs of the response as text, JSON or YAML (`--quiet`: the output values). `--output Name:Type` names the outputs. Exit code 0 for a Good result, 3 for a Bad result, 2 when no response arrives within `--timeout` (the TimeoutHint of the request).
- **`pubsub respond`**: a test Responder with a PublishedAction of `--target ID[:Name]` targets and the request DataSetMetaData of `--input Name:Type`. It answers with the fixed `--output Name:Type=Value` values or echoes the inputs, optionally with another `--status` or after a `--delay`, and prints every request it serves (JSON Lines with `--jsonl`) until Ctrl+C, `--count` or `--duration`. `--max-concurrent`, `--rate`, `--burst` and `--max-timeout` set its ActionOptions.
- **Transports**: UDP (UADP, optionally signed and encrypted with `--message-security` and the keys of `--security-group` or `--keys-file`), MQTT 3.1.1 / 5.0 and AMQP 1.0 (UADP and JSON), with the transport and broker flags of the other `pubsub` commands. On a broker both commands default to the request queue `<prefix>/<encoding>/action-request/<publisher-id>/<writer-group-name>` (`--topic-prefix`, `--writer-group-name`; `--request-address` and `--response-address` override it); over UDP `call` sends to `--request-address` and listens on `--url`, with `--resend-interval` for lossy networks.
- **Action messages in `subscribe` and `decode`**: ActionRequest and ActionResponse NetworkMessages (UADP and JSON) are shown as `action-request` and `action-response` DataSetMessages with their ActionTargetId, RequestId, ActionState, RequestorId, TimeoutHint, ResponseAddress and CorrelationData, and the status of the response.
- **Diagnostics**: `--diagnostics` on `call` and `respond` prints the Action counters of the runtime (ActionRequestsSent, ActionResponsesReceived, ActionTimeouts; ActionRequestsReceived, ActionRequestsRejected, ActionResponsesSent).

### Added: diagnostics

- **`--diagnostics`, `--diagnostics-interval`, `--diagnostics-level`** on `subscribe`, `publish` and `discover`: the Part 14 diagnostics counters (§9.1.11) of the component the command plays (SentNetworkMessages, FailedTransmissions, ReceivedNetworkMessages, ReceivedInvalidNetworkMessages, DecryptionErrors, ...) plus chunk and discovery counters, with totals by classification. They are printed on stderr on exit and every interval, as text or a JSON line with `--format json`.
- **`pubsub config diagnostics [--node X] [--reset]`**: reads the diagnostics object of a server's PublishSubscribe object, connection, group, writer or reader: DiagnosticsLevel, totals, SubError, every counter with classification, level, Active and TimeFirstChange, and the LiveValues. `--reset` calls the Reset method first.

### Changed

- **`pubsub config add-connection`** accepts Ethernet, MQTT and AMQP connections, with `--interface`, `--mqtt-version` and `--transport-property` (written as ConnectionProperties).
- **`pubsub decode`** takes several files.

### Not supported yet

- Adding a PublishedAction to a server with `pubsub config`: Part 14 defines no method for it (`config show` lists a server's PublishedActions as data sets). PublishedActionMethod targets, Actions discovery announcements and ActionMetaData messages, and chunked action messages are not supported by go-opcua either.
- The gzip-compressed JSON content type.

### Documentation

- **README**: transports table, broker credentials, chunks, discovery and diagnostics; Features list and Command Reference updated.
- **README**: PubSub Actions section with the transports, defaults and flags of `pubsub call` and `pubsub respond`.
- **RECIPES**: new recipes 17 to 21 for MQTT 5.0 and AMQP brokers, Ethernet, chunks, discovery and diagnostics; recipe 22 for PubSub Actions through an MQTT broker and over UDP.
- **EXAMPLES**: live captures against Mosquitto, RabbitMQ, Artemis, raw Ethernet between Linux containers, and the go-opcua v1.9.0 PubSub example server; `pubsub call` against `pubsub respond` over UDP and through Mosquitto.

---

## v0.4.1

**Date:** 2026-10-24  
**Previous release:** v0.4.0

### Summary

Patch release: bump to **[go-opcua v1.8.1](https://github.com/otfabric/go-opcua/releases/tag/v1.8.1)** for its secure channel, client and interoperability fixes. No CLI flags, commands or output formats changed.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.7.0 → **[v1.8.1](https://github.com/otfabric/go-opcua/releases/tag/v1.8.1)**
- No source changes were needed.

### What the library update brings to the CLI

- **Secured channels stay up (v1.8.0, v1.8.1):** a request that fails to encode or is cancelled no longer leaves a gap in the sequence numbers (the server then refused every later chunk), and a security token replaced early is not renewed a second time (servers such as opcua-asyncio closed the channel). This matters for long-running `monitor` and `export` sessions.
- **Aes256_Sha256_RsaPss with UA-.NETStandard servers (v1.8.1):** the asymmetric block size is correct, so connecting with `--security-policy Aes256_Sha256_RsaPss` to an OPC Foundation .NET server works.
- **Fewer spurious reconnects (v1.8.0):** a fault for a session the client already left, or a stale `Bad_NoSubscription`, no longer reconnects or recreates subscriptions of `monitor` commands.
- **Republish recovery (v1.8.1):** a server that answers Republish without the requested message no longer makes `monitor` loop on recovery.
- **Errors instead of panics (v1.8.0):** malformed browse and attribute responses are reported as errors.
- **PubSub keys (v1.7.1):** keys from a Security Key Service are refetched in time, so `pubsub subscribe --security-group` keeps verifying messages across key changes.

### Documentation

- **README**: go-opcua's interop suite now covers six OPC UA stacks.
- **RECIPES**: aligned with v0.4.1.

---

## v0.4.0

**Date:** 2026-10-24  
**Previous release:** v0.3.0

### Summary

Feature release on **[go-opcua v1.7.0](https://github.com/otfabric/go-opcua/releases/tag/v1.7.0)**: a new `pubsub` command group brings OPC UA PubSub (Part 14) to the CLI — listen to and publish UADP and JSON NetworkMessages over UDP and MQTT, decode captured messages, verify and decrypt secured messages with keys from a Security Key Service, and show and change the PubSub configuration of a server through its PublishSubscribe methods. All of it is covered by end-to-end tests against the go-opcua PubSub runtime and server.

Existing commands, flags and output formats are unchanged.

### Added — `pubsub` commands

- **`pubsub subscribe`**: listens on `opc.udp://host:port` (unicast, or a multicast group with `--interface`) or an MQTT broker (`mqtt://`, `mqtts://`, `--topic` with wildcards, `--qos`, `--mqtt-username` / `--mqtt-password` / `OPCUACTL_MQTT_PASSWORD`, `--mqtt-client-id`) and prints one line per DataSetMessage (publisher, writer group, writer, sequence number, message type, security, fields), or JSON Lines with `--jsonl` / `--format json`. UADP and JSON are detected per message (`--encoding` forces one); `--publisher-id`, `--writer-group-id` and `--writer-id` filter; `--count`, `--duration` or Ctrl+C stop it. Undecodable messages are reported on stderr (`--show-errors` for all of them).
- **DataSetMetaData for field names and RawData types:** `--field Name:Type` (repeatable), `--metadata` (a `ua-metadata` message or a `DataSetMetaDataType` in the OPC UA JSON encoding), `--metadata-node` (the `DataSetMetaData` of a PublishedDataSet or DataSetReader, read from the server at `--endpoint`), and the metadata publishers announce on the wire (`ua-metadata` messages, UADP DataSetMetaData announcements), which is learned and used for later messages; `--show-metadata` prints the announcements and `ua-status` messages.
- **`pubsub publish`**: sends a key-frame DataSet built from `--field Name:Type=Value` (all scalar built-in types) as UADP (UDP or MQTT) or JSON (MQTT), with the Variant, DataValue or RawData field encoding (`--field-encoding`), `--publisher-id` (`N`, `byte:N`, `u32:N`, `u64:N` or a string), `--writer-group-id`, `--writer-id`, `--interval`, `--count` (default 1, 0 = until Ctrl+C) and `--duration`. `--announce-metadata` (UDP) and `--metadata-topic` (MQTT, retained) announce the DataSetMetaData first.
- **`pubsub decode [file|-]`**: decodes one captured message — raw bytes, hex or base64 (`--input`, detected by default) — as ua-data, ua-metadata, ua-status or a UADP metadata announcement, with the same metadata, filter and key flags as `subscribe`.
- **Message security:** `--security-group` pulls the keys of a SecurityGroup from the Security Key Service at `--endpoint` (GetSecurityKeys over the session flags, refreshed before they rotate); `--keys-file` reads saved keys instead. Subscribers verify and decrypt Sign / SignAndEncrypt UADP messages (PubSub-Aes128-CTR, PubSub-Aes256-CTR) and reject messages weaker than `--message-security`; publishers sign or sign and encrypt.
- **`pubsub sks get-keys`**: GetSecurityKeys for `--security-group` (`--starting-token`, `--future-keys`): security policy, token ids, key lengths, TimeToNextKey and KeyLifetime. Key material only with `--show-keys`; its JSON output is the `--keys-file` format.
- **`pubsub config`** (any Part 14 server: go-opcua with `server.WithPubSub`, open62541):
  - `show`: the PublishSubscribe tree — connections, writer groups, writers, reader groups, readers and published data sets with NodeIds, states and main properties (PublisherId, transport, WriterGroupId, PublishingInterval, security, DataSetWriterId, field lists); `--format json` nests them.
  - `add-connection` (UDP or MQTT, UADP or JSON), `add-dataset` (AddPublishedDataItems, with the per-variable status), `add-writer-group` (UADP or JSON, `--queue`, `--keep-alive`, `--message-security` / `--security-group`), `add-writer` (`--key-frame-count`, `--field-encoding`, `--queue`, `--metadata-queue`), `add-reader-group`, `add-reader` (filters, metadata flags, `--target` variables, `--message-receive-timeout`); `-q` prints only the new NodeId.
  - `remove connection|group|writer|reader|dataset`, `enable` and `disable` (a component, or the whole PubSub without `--node`).

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.6.0 → **[v1.7.0](https://github.com/otfabric/go-opcua/releases/tag/v1.7.0)**. No new module dependencies: the MQTT client is part of go-opcua. opcuactl remains a pure-Go, statically linked binary.

### What the library update brings to existing commands

- **Reverse connect:** a server that was refused while opcuactl waited is reported, instead of only "context canceled" at the timeout.
- **`call method` against go-opcua v1.7.0 servers:** they accept subtypes of the declared argument types (IntegerId, Duration, …) and empty arrays.
- **Structures:** several generated structures whose Go name differs from the OPC UA name (`ReadValueID`, `NetworkAddressURLDataType`, …) are now registered, so they decode instead of arriving empty.

### Fixed

- **Silent failures:** a command that failed on a missing or invalid flag, an unknown flag or an unknown command exited with status 1 without a message. Every error is now printed on stderr, once.

### Tests

- Every command is checked to print exactly one error line when it fails.
- End-to-end tests run the CLI in-process against the go-opcua PubSub runtime and server: UADP over UDP in both directions (Variant, DataValue and RawData fields, metadata announcements, filters), JSON and UADP through an in-test MQTT 3.1.1 broker (retained metadata, QoS 1), a Security Key Service with a Basic256Sha256 SignAndEncrypt session and a username identity (GetSecurityKeys, refused callers, Aes256-CTR secured messages both ways, keys files), and the configuration methods of a server with `WithPubSub` (a reader writing what a writer publishes to a target variable, enable / disable, removal, error paths).
- Unit tests for the new parsers (built-in types, field specs, PublisherIds, message security, encodings) and output helpers.

### Known limitations

- What go-opcua v1.7.0 does not implement is not available: Ethernet (`opc.eth://`) and AMQP transports, chunked NetworkMessages, UADP discovery requests.
- `pubsub publish` sends key frames only; its sequence numbers start at 1 with every run.
- UDP multicast needs a route for the group; on macOS loopback-only setups pass `--interface lo0`.

### Documentation

- **README**: PubSub feature overview, command tree, usage examples and a PubSub section (transports, PublisherIds, metadata, message security, configuration).
- **EXAMPLES**: live captures of `pubsub config`, `subscribe`, `publish` and `decode` against the go-opcua v1.7.0 PubSub example server.
- **RECIPES**: finding out what a publisher sends, secured messages with keys from an SKS, testing a subscriber, reconfiguring a server's PubSub.

---

## v0.3.0

**Date:** 2026-10-12  
**Previous release:** v0.2.1

### Summary

Feature release on **[go-opcua v1.6.0](https://github.com/otfabric/go-opcua/releases/tag/v1.6.0)**: the CLI gains the ECC security policies, reverse connect, Local Discovery Server and mDNS queries, data-change filters (deadband, trigger) and the OPC UA JSON / XML data encodings. All new functionality is covered by end-to-end tests that run the CLI against a go-opcua server.

Existing commands, flags and output formats keep working; see **Behaviour changes** for the three things that differ.

### Behaviour changes

- **Minimum Go version is 1.26** for `go install` and source builds (required by go-opcua v1.6.0). Pre-built binaries are unaffected.
- **An explicit secure `--security-policy` now looks up the server certificate.** `--security-policy Basic256Sha256 --security-mode SignAndEncrypt` used to fail unless `--server-cert` was given; opcuactl now takes the certificate (and the user-token PolicyId) from the matching endpoint, as `auto` does. This costs one GetEndpoints round trip; pass `--server-cert` to skip it.
- **`auto` and `discover endpoints --best` respect the key type of `--cert`.** With a client certificate only endpoints that key can use are considered: an RSA certificate no longer selects an ECC endpoint it cannot open. `--best` with `--mode` alone no longer assumes `Basic256Sha256`.
- `discover servers --on-network` has a new first table column `RECORD` (JSON output is unchanged).

### Added — security

- **ECC security policies:** `ECC_nistP256`, `ECC_nistP384`, `ECC_nistP256_AesGcm`, `ECC_nistP256_ChaChaPoly` and `ECC_curve25519` for `--security-policy`, `discover endpoints --policy` and shell completion.
- **ECDSA and Ed25519 certificates** for `--cert` / `--key`, for the secure channel and for `--auth certificate` (previously RSA only).

### Added — reverse connect

- **`--reverse-listen host:port`** (`OPCUACTL_REVERSE_LISTEN`): opcuactl listens and waits for the server to connect, for servers behind a firewall or NAT. Works with every command, including discovery and secured sessions. `--endpoint` becomes optional: the endpoint URL announced by the server is used.
- **`--reverse-server-uri`** (`OPCUACTL_REVERSE_SERVER_URI`): only accept the server announcing this ApplicationUri.
- `--timeout` bounds the wait for the server. `ping` skips its TCP stage with reverse connect.

### Added — discovery

- **`discover lds --host <host>`**: asks the Local Discovery Server of a host (port 4840 by default) for the servers registered with it and, with the multicast extension, the servers it found with mDNS.
- **`discover servers --on-network`**: `--capability` (repeatable server capability filter, e.g. `DA`, `HD`), `--start-record` and `--max-records` for paging.

### Added — monitoring

- **DataChangeFilter on `monitor value`:** `--trigger status|status-value|status-value-timestamp`, `--deadband-type none|absolute|percent`, `--deadband <value>`.
- **`monitor value --index-range`** to monitor part of an array.
- Monitored items the server rejects are reported on stderr with their status code while the others keep running; the command exits with code 3 when none could be created. Before, a rejected item was silently never reported.

### Added — data encoding

- **`get value --ua-encoding json|json-verbose|json-reversible|json-nonreversible|xml`** prints DataValues in the OPC UA JSON (Part 6 §5.4) or XML (§5.3) DataEncoding; `--pretty` indents.
- **`write value --type ua-json|ua-xml`** takes a Variant in those encodings, which reaches every data type (arrays, LocalizedText, structures).

### Fixed

- A failed connection attempt now releases its resources before the command returns.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.5.0 → **[v1.6.0](https://github.com/otfabric/go-opcua/releases/tag/v1.6.0)**
- **Go**: 1.25 → 1.26; CI runs on Go 1.26 and 1.27.
- `golang.org/x/crypto` v0.58.0 (new, indirect; ChaCha20-Poly1305 for the ECC policies), `golang.org/x/sys` v0.49.0, `golang.org/x/term` v0.47.0. opcuactl remains a pure-Go, statically linked binary.

### What the library update brings to existing commands

- **Stricter channel security:** sequence numbers of secured channels are verified, so replayed or reordered messages are rejected.
- **Subscriptions survive more failures:** `monitor` sessions recreate subscriptions that went silent or lost their session, and no longer deliver a republished notification twice.
- **Clearer errors:** a server's error at OpenSecureChannel surfaces with its status code instead of `EOF`; malformed responses no longer crash the client.

### Documentation

- **README**: security policy table, reverse connect, data-change filters, OPC UA JSON / XML encodings, new flags.
- **EXAMPLES**: live captures of the new features against a go-opcua v1.6.0 server.
- **RECIPES**: ECC and reverse-connect connection presets, LDS discovery, deadband monitoring, copying a value between servers in the OPC UA JSON encoding.

---

## v0.2.1

**Date:** 2026-10-11  
**Previous release:** v0.2.0

### Summary

Patch release: bump to **[go-opcua v1.5.0](https://github.com/otfabric/go-opcua/releases/tag/v1.5.0)** for its client hardening (reconnect, subscriptions, handshake timeouts, SecureChannel tokens), and rework the README with installation instructions for Linux, macOS and Windows. No CLI flags, commands or output formats changed.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.3.1 → **[v1.5.0](https://github.com/otfabric/go-opcua/releases/tag/v1.5.0)**
- **`golang.org/x/sys`** (indirect): v0.42.0 → v0.44.0 (fixes [GO-2026-5024](https://pkg.go.dev/vuln/GO-2026-5024); Windows-only code path)
- No source changes were needed.

### What the library update brings to the CLI

- **Reconnect and subscriptions (v1.5.0):** `monitor value|event|alarm` sessions that use auto-reconnect no longer come back "connected" with dead subscriptions after a connection drop; subscriptions that expire on the server are recreated.
- **No more hangs on a silent peer (v1.5.0):** the HEL/ACK handshake honours the timeout, so connect and close return when a host accepts TCP but never answers.
- **SecureChannel token handling (v1.5.0):** renewal is race-free and superseded tokens are retired, which matters for long-running `monitor` and `export` sessions on secured endpoints.
- **Quiet library logging (v1.4.0):** go-opcua no longer writes to `slog.Default()`, so library log lines do not leak onto stderr.
- **Schema UA-1.05.07 (v1.5.0):** new status codes (`UncertainOverRange`, `UncertainUnderRange`) and node ids are known by name.

### Documentation

- **README**: installation instructions for Linux, macOS and Windows (pre-built binaries with checksum verification), "Why opcuactl?", use cases and an FAQ.

---

## v0.2.0

**Date:** 2026-07-25  
**Previous release:** v0.1.1

### Summary

Minor release for operators: bump to **[go-opcua v1.3.1](https://github.com/otfabric/go-opcua/releases/tag/v1.3.1)**, finish incomplete CLI flags against that API, and expose the interop-era client capabilities — IndexRange reads, event WhereClause filters, monitored-item queue windows, history attime/processed aggregates, export history mode parity, and full authN/Z coverage so `opcuactl` can talk to as many servers as possible.

### Dependency

- **`github.com/otfabric/go-opcua`**: v1.0.2 → **v1.3.1**
- No intentional public API signature breaks for the client helpers opcuactl already used (`FindServers` / `GetEndpoints`, `Read`/`Write`, `NewSubscription` / `MonitorEvents`, `HistoryRead*`)
- Behavioural notes from go-opcua v1.3.0 still apply to peers: Write EncodingMask is value-only; subscription queues / monitoring modes follow Part 4 against go-opcua servers

### Authentication and security

- **`--auth anonymous|username|certificate|issued`** — all go-opcua user identity modes (`issued` is new; aliases `issuedtoken` / `token` accepted)
- **`--token` / `--token-file`** — issued-token data (raw or base64)
- **`--auth-policy-id`** — optional override when not using security `auto`
- **`--trusted-cert`** (repeatable) — trust private CAs / self-signed server certs
- **`--security-policy auto` / `--security-mode auto`** — discover endpoints and apply the best matching secure configuration (including user-token PolicyId)
- Certificate auth presents both the secure-channel cert/key and the X.509 user identity token
- `--timeout` also drives dial and request timeouts (`DialTimeout` / `RequestTimeout`)
- Connection-related env vars apply when the matching flag is not set on the CLI, including defaults such as `auth` / `security-*`:
  `OPCUACTL_ENDPOINT`, `OPCUACTL_AUTH`, `OPCUACTL_USERNAME`, `OPCUACTL_PASSWORD`, `OPCUACTL_AUTH_POLICY_ID`, `OPCUACTL_TOKEN`, `OPCUACTL_TOKEN_FILE`, `OPCUACTL_CERT`, `OPCUACTL_KEY`, `OPCUACTL_SERVER_CERT`, `OPCUACTL_TRUSTED_CERT` (CSV), `OPCUACTL_SECURITY_POLICY`, `OPCUACTL_SECURITY_MODE`, `OPCUACTL_TIMEOUT`, `OPCUACTL_FORMAT`, `OPCUACTL_NAMESPACE`

### Correctness fixes

- **`monitor value --queue-size`** — previously logged only; now applied via `MonitorItems` / `RequestedParameters.QueueSize`
- **`history value --mode attime`** — was advertised but rejected; now implemented with `Client.HistoryReadAtTime` and repeatable `--at`
- **`history value --mode processed`** — now sets `ReadProcessedDetails.AggregateType` (default Average) via `--aggregate`

### New and improved commands

#### `get value`
- **`--index-range`** — array/matrix Value subset reads via `ReadRequest.IndexRange`
- **`--timestamps-to-return`** — `source|server|both|neither` (server-side); `--timestamps` still controls display

#### `monitor value`
- **`--discard-oldest`** (new; default `true`) and **`--queue-size`** are applied to monitored-item create parameters (Part 4 window semantics)
- **Overflow** is surfaced in table (`[OVERFLOW]`) and JSON (`overflow: true`) when the DataValue Overflow InfoBit is set

#### `monitor event`
- **`--of-type <NodeId>`**, **`--severity-min`**, **`--severity-max`** build a WhereClause via `ua.NewEventFilter` / `ua.OfType` / Severity comparisons

#### `history value` / `export values --history`
- **`--mode attime`** with repeatable **`--at`** RFC3339 timestamps (`HistoryReadAtTime`; `--start`/`--end` not required)
- **`--mode processed`** requires **`--interval`** and accepts **`--aggregate average|min|max|count`** (`AggregateType`)
- Export history supports the same `raw|modified|processed|attime` modes (including `--at` / `--aggregate` / `--interval`)

### Documentation

- [README.md](README.md) — security/auth table, global flags, IndexRange / history / monitor examples, tables of contents
- [RECIPES.md](RECIPES.md) — connection presets for all auth modes, env-var recipe, history/export and event-filter workflows
- [EXAMPLES.md](EXAMPLES.md) — still captured against a WAGO PLC (`None`/`anonymous`); adds a **v0.2.0 syntax** section for secure auth, IndexRange, event filters, and history modes not available on that device

### Packaging

- MIT license retained; `// SPDX-License-Identifier: MIT` on first-party Go sources
- README badge block standardized (Go version, pkg.go.dev, License, CI, Go Report Card, tokenless Codecov, Release)

### Compatibility

No intentional breaking CLI flag removals. Defaults preserve prior behaviour (`auth=anonymous`, `security-policy/mode=None`, `queue-size=10`, `discard-oldest=true`, history mode `raw`, aggregate `average`, `timestamps-to-return=both`). CLI flag semantics for the three correctness fixes above become effective. Certificate auth now also presents an X.509 identity token (required by servers that advertise `UserTokenTypeCertificate`).

---

## v0.1.1

**Date:** 2026-03-25  
**Previous release:** v0.1.0

### Summary

This release migrates the CLI to the renamed **go-opcua** module (v1.0.2), aligns with upstream v1 API moves, and replaces file-based versioning with **link-time `main.*` build metadata** (including optional **tag** in `opcuactl version`). CI and release automation are updated to shared organization workflows.

### Dependency and imports

- **Primary library:** `github.com/otfabric/opcua` → [`github.com/otfabric/go-opcua`](https://github.com/otfabric/go-opcua) **v1.0.2**.
- Upstream v1.0+ uses idiomatic generated identifiers (CamelCase, Go initialisms). This repo did not rely on legacy `id.Foo_Bar` names; no mechanical renames were required in application code beyond import paths.

### API adjustments for go-opcua v1

The following symbols are used from the **`ua`** package (or moved there) instead of the root client package:

| Area | Change |
|------|--------|
| Symbolic standard node names | `opcua.StandardNodeID` → **`ua.StandardNodeID`** (`internal/parse`) |
| Endpoint selection | `opcua.SelectEndpoint` → **`ua.SelectEndpoint`** (`discover`) |
| Display helpers | `opcua.DataTypeDisplayName`, `TypeDefinitionDisplayName`, `ReferenceTypeDisplayName` → **`ua.*`** (`browse`, `export`, `find`, `get`, `vars`, `write`) |

### Version and build metadata

- **Removed** root **`version.txt`**. Version strings for local/release builds come from Git and the linker.
- **`main` package** defines `version`, `tag`, `commit`, `buildDate`; **`init`** calls `opcuactl.SetBuildInfo` so the `version` subcommand stays in `cmd/opcuactl`.
- **Makefile** `LDFLAGS`: **`-s -w`** plus  
  `-X main.version=… -X main.tag=… -X main.commit=… -X main.buildDate=…`  
  **`VERSION`** defaults to `git describe --tags --always --dirty` (or `dev`); **`TAG`** to a tag pointing at `HEAD` when present.
- **`opcuactl version`**: table and JSON output include **`tag`** when non-empty.

### CI and release

- **CI:** reusable workflow **`otfabric/.github/.github/workflows/go-ci.yml@v2`** (Go **1.25** and **1.26**).
- **Release:** **`release.yml`** dispatches **`go-binary-release.yml@v2`** with the `main.*` ldflags above and **`run-tests: true`**.

### Documentation

- **README** links updated to **otfabric/go-opcua**.
- **EXAMPLES** version sample updated for current `version` output.

### Migration (for forks or custom builds)

1. Run **`go mod tidy`**; require **`github.com/otfabric/go-opcua v1.0.2`** (or newer compatible v1).
2. Replace imports **`github.com/otfabric/opcua/...`** with **`github.com/otfabric/go-opcua/...`**.
3. When bulk-replacing paths, **do not** substitute the substring inside **`github.com/otfabric/opcuactl`** (it contains `opcua` and would corrupt the module path).
4. Point release/build scripts at **`main.version` / `main.tag` / `main.commit` / `main.buildDate`** instead of `cmd/opcuactl.*` or `version.txt`.

---
