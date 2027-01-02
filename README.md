# opcuactl — OPC UA Command-Line Client: Discover, Browse, Read, Write, Call Methods, Monitor, Alarms, History, Export, PubSub, GDS & OPC UA FX

[![Go](https://img.shields.io/badge/Go-1.26%2B-00ADD8?style=flat&logo=go)](https://go.dev/)
[![Go Reference](https://pkg.go.dev/badge/github.com/otfabric/opcuactl.svg)](https://pkg.go.dev/github.com/otfabric/opcuactl)
[![License](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)
[![CI](https://github.com/otfabric/opcuactl/actions/workflows/ci.yml/badge.svg)](https://github.com/otfabric/opcuactl/actions/workflows/ci.yml)
[![Codecov](https://codecov.io/gh/otfabric/opcuactl/graph/badge.svg)](https://codecov.io/gh/otfabric/opcuactl)
[![Release](https://img.shields.io/github/v/release/otfabric/opcuactl?label=release)](https://github.com/otfabric/opcuactl/releases)

**opcuactl is a command-line client for OPC UA, the interoperability standard of industrial automation.** It discovers servers and their endpoints, browses and searches the address space, reads and writes values, calls methods, subscribes to data changes, events and alarms, acknowledges and shelves alarms, reads the server diagnostics, manages the roles, the files and the nodes of a server, manages its trust list and certificates (GDS push) or gets them from a Global Discovery Server (GDS pull), inspects the OPC UA FX model of a server, establishes its FX connections and drives its ConnectionManager, reads historical data, exports whole subtrees, listens to, publishes and configures OPC UA PubSub, and runs a test server of its own — from a terminal, over `opc.tcp`, `opc.wss` or `opc.https`, and over anything from an unsecured lab connection to a signed and encrypted channel with user authentication and a trust list with revocation lists.

It is built for commissioning, troubleshooting and integration work on PLCs, gateways and SCADA servers, and for scripts and CI: every command can print a table, JSON, YAML, CSV or JSON Lines, and reports failures through stable exit codes. It is written in Go on top of [go-opcua](https://github.com/otfabric/go-opcua), whose client is interop-tested against open62541, Eclipse Milo, async-opcua, the OPC Foundation UA-.NETStandard stack, node-opcua and opcua-asyncio.

**Quick links:** [Install](#install) · [Quick start](#quick-start) · [Features](#features) · [Commands](#command-reference) · [Examples](#usage-examples) · [Security](#security) · [FAQ](#faq)

> **Responsible use:** opcuactl talks to real control systems. Only use it on servers and networks you own or are authorized to test. `write value` changes process values and `call method` runs server-side logic: know what a node controls before you write to it (`--dry-run` validates a write without sending it). Every command that changes a server asks first on a terminal, and needs `--yes` without one: without it nothing is sent (exit 13). Subscriptions and large browse or export runs add load to a server that may have limited sessions and resources.

## Install

```bash
curl -fsSL https://get.otfabric.io/opcuactl | sh
```

```powershell
irm https://get.otfabric.io/opcuactl.ps1 | iex
```

Linux (amd64, arm64, armv7), macOS (Intel, Apple silicon) and Windows (amd64, arm64). The installer verifies the release's SHA-256 checksum, installs per user without `sudo` (`~/.local/bin`, Windows `%LOCALAPPDATA%\OTFabric\bin`), and upgrades in place when run again. Pin a version with `OTF_VERSION=x.y.z`; for CI, containers and device images use `OTF_UNMANAGED_INSTALL=<dir>`; all options: [otfabric/install](https://github.com/otfabric/install#options). For offline machines, the archives and checksums are on [Releases](https://github.com/otfabric/opcuactl/releases).

From source (Go 1.26+): `go install github.com/otfabric/opcuactl@latest`

### Shell completion

Completion knows the commands and flags, the values of every enum flag (`--format`, `--security-policy`, `--security-mode`, `--auth`, `--transport`, `--capability`, …), the schemes of `--endpoint` and `--url`, and certificate, key, JSON and NodeSet files by extension.

```bash
# bash (needs the bash-completion package)
mkdir -p ~/.local/share/bash-completion/completions
opcuactl completion bash > ~/.local/share/bash-completion/completions/opcuactl

# zsh: a directory on your fpath, then restart the shell
mkdir -p ~/.zsh/completions && opcuactl completion zsh > ~/.zsh/completions/_opcuactl
# and once in ~/.zshrc:  fpath=(~/.zsh/completions $fpath); autoload -U compinit && compinit

# fish
mkdir -p ~/.config/fish/completions && opcuactl completion fish > ~/.config/fish/completions/opcuactl.fish
```

```powershell
# PowerShell: add this line to your profile ($PROFILE)
opcuactl completion powershell | Out-String | Invoke-Expression
```

---

## Why opcuactl?

- **Find what is there** — `discover servers`, `discover lds` and `discover endpoints` list the servers on a host, the ones registered with a Local Discovery Server or announced with mDNS, and every endpoint with its security policy, mode and user-token types; `--best` picks the most secure one. `discover mdns` finds servers without a discovery server, `discover watch-servers` and `watch-endpoints` report what appears and changes.
- **Explore the address space** — `browse children`, `browse tree`, `browse refs` and `browse path` walk the node hierarchy, in a View with `--view` (`browse views` lists them); `find node`, `find type` and `find namespace` search it.
- **Read anything** — values (with timestamps and array index ranges), full node summaries, any attribute, server status, every variable under an object in one batch, the records of a log object (`get log`), or who may do what with a node (`get permissions`). `--decode-types` decodes structures opcuactl has no type for with the DataTypeDefinition of the server.
- **Write and call, carefully** — typed writes of values and of attributes (DisplayName, Description, AccessLevel, …: `write attr`) with `--dry-run`; method calls with argument introspection. Every command that changes a server asks first, or takes `--yes`. `write value --type struct` and the JSON arguments of `call method` take structures as plain JSON, encoded by the DataTypeDefinition of the server; `write attr --attr RolePermissions` sets what each role may do with a node. `nodes add|delete|add-ref|delete-ref` change the address space of servers that allow it.
- **Watch a server live** — `monitor value`, `monitor event` and `monitor alarm` stay subscribed and print every change as it arrives, with queue size, sampling interval, deadband and trigger filters and event filters under your control; `--aggregate` lets the server calculate a Part 13 aggregate. `monitor watch` also works with a server without subscriptions, and `monitor server` follows the server state and leaves when it announces a shutdown.
- **Alarms and conditions** — `alarms list` shows the retained conditions of a server (ConditionRefresh) with their states, branches and EventIds; `alarms ack`, `confirm`, `comment`, `enable`, `disable`, `shelve`, `unshelve`, `suppress`, `unsuppress`, `remove-from-service`, `place-in-service`, `silence`, `reset` and `respond` call the Part 9 methods (with a comment where Part 9 1.05 allows one), `alarms groups` and `alarms metrics` read alarm groups and metrics, `alarms watch` streams the condition events and `alarms audit` the audit events of who did what.
- **Server diagnostics** — `diagnostics summary|sessions|subscriptions|sampling` read what the server counts about its sessions and subscriptions; `diagnostics enable|disable` switch it and `diagnostics request-state` asks for a shutdown or restart (administrators); `--return-diagnostics` prints the DiagnosticInfos the server returns for a failed request.
- **Certificate management** — `gds trustlist get|add|remove|set` read and change the trust lists of a server's certificate groups, `gds csr` and `gds update-cert` renew its certificates through your CA (PEM or PKCS #12 keys), `gds self-signed`, `gds delete-cert` and `gds reset` cover the rest of the push model of OPC UA Part 12 (as a SecurityAdmin over an encrypted channel); `gds pull` registers applications with a Global Discovery Server and gets their certificates and trust lists from it, `gds pull enroll` in one step. `gds keycredential` manages the credentials a server uses for brokers and services.
- **Roles and permissions** — `roles list|show|add|remove|grant|revoke|set` manage the RoleSet of a server (OPC UA Part 18): which users, applications and endpoints have which role.
- **Files** — `file ls|info|get|put|mkdir|mv|rm` work with the files and directories of a server (OPC UA Part 20).
- **History** — raw, modified, processed (aggregate) and at-time reads; historical events with a WhereClause (`--of-type`, `--severity-min|max`), BrowsePath fields and paging across continuation points, and `history update-events` / `delete-events` to insert, replace, update and delete them; `history update-values` / `delete-values` backfill, correct and delete historical values (OPC UA Part 11); `history annotations`, `annotate` and `delete-annotations` the notes operators leave in a history; `history capabilities` what the server keeps and how. Every standard aggregate of Part 13 for processed reads.
- **Export** — node metadata, value snapshots or historical time series for a whole subtree.
- **Security that connects** — anonymous, username, X.509 and issued-token identities over the RSA and the ECC security policies (NIST P-256/P-384, Brainpool P-256/P-384, Curve25519, Curve448, AES-GCM, ChaCha20-Poly1305); `--security-policy auto --security-mode auto` discovers the endpoints and configures the best match for your certificate. A trust list (`--trust-list`) with CRLs and issuers decides about the server; `--on-untrusted ask` shows an unknown certificate and asks; `--create-cert` makes the client certificate.
- **OPC UA FX** — `fx inspect` reads the UAFX information model of a server (OPC 10000-81): its AutomationComponents with their Assets, FunctionalEntities and ConnectionEndpoints, the ConnectionManager, and where the address space deviates from Part 81 (`--check` exits 1 on findings: a check of the model for CI, not certification). `fx connect` calls EstablishConnections on an AutomationComponent with a request from a JSON or YAML file (verify, create a ConnectionEndpoint, write ConfigurationData, set up and enable its PubSub communication), `fx close` calls CloseConnections. `fx cm` works with the ConnectionManager of a server (§6.7): `list` its ConnectionConfigurationSets with their state and diagnostics, `process` them (establish, enable, disable, remove), `edit` their configurable Variables and commit a new Version, and `export` and `import` them as the ConnectionConfigurationSet file of Annex F. `fx vars` lists, stores and clears the configuration Variables a FunctionalEntity keeps over a power cycle (§6.4.6).
- **PubSub** — `pubsub subscribe` prints the DataSets publishers send as UADP or JSON over UDP (unicast and multicast), Ethernet, MQTT 3.1.1 / 5.0 or AMQP 1.0, `pubsub publish` sends test DataSets (chunked if they are large, answering discovery probes), `pubsub discover` probes for publishers, their metadata and configuration, `pubsub call` calls a PubSub Action of a Responder and `pubsub respond` answers Action requests for testing, `pubsub decode` decodes a capture, `pubsub sks` fetches the keys of a SecurityGroup, manages the SecurityGroups of a Security Key Service, invalidates and rotates their keys and pushes keys (SetSecurityKeys), and `pubsub config` shows and changes the PubSub configuration of a server, exports it and imports it from a file (with `--validate` and `--dry-run`), and reads its diagnostics counters.
- **HTTPS and WebSocket** — `-e opc.wss://…` (OPC UA over a TLS WebSocket) and `-e opc.https://…` (UA Binary over HTTPS) work for every command, in UA Binary or with `--transport wss-uajson|https-uajson` in UA JSON; `--tls-ca`, `--tls-cert` / `--tls-key` (mutual TLS) set up the TLS, and endpoint listings show the transport of each endpoint.
- **A test server** — `serve` runs an OPC UA server with a demo address space (changing, writable and historized values, an alarm, an event history, a method) or your NodeSet2 models, over `opc.tcp`, `opc.wss` and `opc.https` (UA Binary and UA JSON), with self-signed or your own certificates, a client trust list and users — for trying things out, for CI, and for testing other clients.
- **Reach servers behind a firewall** — with `--reverse-listen` opcuactl waits for the server to connect (OPC UA reverse connect); every command works over it.
- **Standard encodings** — read and write values in the OPC UA JSON and XML DataEncodings to exchange them with other stacks.
- **Script-friendly** — `--format table|json|yaml|csv|jsonl`, `--quiet` for a bare value, stable exit codes and `OPCUACTL_*` environment variables.
- **One-line install** — Linux, macOS and Windows (x86-64 and ARM), checksum-verified, no runtime to install: see [Install](#install).

---

## Quick start

[Install](#install) opcuactl, then point it at a server — replace `opc.tcp://localhost:4840` with your endpoint:

```sh
# No server at hand? Start one in another terminal
opcuactl serve --insecure-no-security

# Discover servers on a network
opcuactl discover servers -e opc.tcp://localhost:4840

# List endpoints and their security configurations
opcuactl discover endpoints -e opc.tcp://localhost:4840

# Read a value without message security (lab servers): a deliberate choice
export OPCUACTL_INSECURE_NO_SECURITY=true
opcuactl get value -e opc.tcp://localhost:4840 -n i=2258

# Browse the address space
opcuactl browse children -e opc.tcp://localhost:4840

# Monitor live value changes
opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258

# Listen to OPC UA PubSub (UADP) on a UDP multicast group
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840
```

For production servers, use a secure connection. The first time, opcuactl makes its certificate and shows you that of the server; have the opcuactl certificate trusted on the server:

```sh
opcuactl get server -e opc.tcp://plc.example:4840 \
  --security-policy auto --security-mode auto \
  --cert ./pki/client.pem --key ./pki/client.key --create-cert \
  --on-untrusted ask
```

From then on name the CA or certificate you trust, instead of answering:

```sh
opcuactl get value -e opc.tcp://plc.example:4840 -n i=2258 \
  --auth username --username operator --password-file operator.txt \
  --security-policy auto --security-mode auto \
  --cert ./pki/client.pem --key ./pki/client.key \
  --trusted-cert ./pki/server-ca.pem
```

More workflows: [RECIPES.md](RECIPES.md). Captured outputs: [EXAMPLES.md](EXAMPLES.md).
---

## Use cases

- **Commissioning and acceptance tests** — check that every tag of a new PLC or gateway is reachable, has the expected type and access level, and carries a plausible value.
- **Troubleshooting** — is the server up, which endpoints and security policies does it offer, does this user get in, does this node update? `ping`, `discover endpoints` and `monitor value` answer in seconds.
- **Integration work** — find NodeIds by browse path or name, read a method's signature before wiring it into an application, capture values as JSON for a test fixture.
- **Data collection** — log live values as JSON Lines, pull historical data as CSV, snapshot a subtree before and after a change.
- **Certificate rollover** — renew a server's application certificate through your own CA (the server makes the key), trust a new client or CA, back up and restore the trust list, without the vendor's configuration tool.
- **Automation and CI** — smoke-test an OPC UA server in a pipeline using exit codes and JSON output.
- **OPC UA FX commissioning** — check that a controller's UAFX model follows Part 81 in CI (`fx inspect --check`), verify a FunctionalEntity and set up a persistent ConnectionEndpoint (`fx connect`), and drive the ConnectionConfigurationSets of a ConnectionManager (`fx cm`): process, edit, back up and restore them as the Annex F file.
- **PubSub commissioning** — see what is on the wire (publisher ids, writer ids, sequence numbers, security), check that a secured group decrypts with the SKS keys, feed a subscriber with test data, or reconfigure a publisher without its engineering tool.

---

## Table of Contents

- [Install](#install)
- [Why opcuactl?](#why-opcuactl)
- [Quick start](#quick-start)
- [Use cases](#use-cases)
- [Features](#features)
- [Command Reference](#command-reference)
- [Usage Examples](#usage-examples)
- [Global Flags](#global-flags)
- [Output Formats](#output-formats)
- [Confirmation of Changes](#confirmation-of-changes)
- [Exit Codes](#exit-codes)
- [Security](#security)
  - [Trust](#trust)
  - [Security policies](#security-policies)
  - [HTTPS and WebSocket](#https-and-websocket)
    - [UA JSON (wss-uajson, https-uajson)](#ua-json-wss-uajson-https-uajson)
  - [Reverse connect](#reverse-connect)
- [Test Server (serve)](#test-server-serve)
- [PubSub](#pubsub)
  - [PubSub Actions](#pubsub-actions)
- [NodeID Formats](#nodeid-formats)
- [Path Resolution](#path-resolution)
- [Monitoring Intervals](#monitoring-intervals)
  - [Data-change filters](#data-change-filters)
- [FAQ](#faq)
- [Development](#development)
- [Supported Value Types](#supported-value-types)
- [Built With](#built-with)
- [Documentation](#documentation)
- [License](#license)

## Features

- **Discovery** — find servers on a host, query a Local Discovery Server (registered servers and mDNS / FindServersOnNetwork with capability filter), register servers with it (RegisterServer2, secured), list endpoints, select the most secure configuration; mDNS without a discovery server (`discover mdns`), watch for new servers and changed endpoints
- **Browse** — explore address-space trees, child nodes, references, Views, and resolve browse paths
- **Search** — find nodes by name, display name, type definition, data type, or namespace (with the NamespaceMetadata and default permissions)
- **Read** — read values (including array IndexRange), node summaries, attributes, RolePermissions and AccessRestrictions, log records (Part 26), and server status; structures of unknown types with `--decode-types`; OPC UA JSON / XML output with `--ua-encoding`
- **Write** — write typed values and node attributes (`write attr`, typed by the attribute) with dry-run validation; any data type as OPC UA JSON / XML
- **Call** — invoke OPC UA methods with argument introspection
- **Monitor** — subscribe to live value changes, filtered events, and alarms (queue window + overflow, DataChangeFilter with absolute / percent deadband and trigger, IndexRange, aggregates), watch values on servers without subscriptions, and the server state with its shutdown announcement
- **Address space (Part 4 §5.8)** — add and delete objects, variables, views and references, to nodes on other servers too
- **Roles (Part 18)** — the RoleSet with identities, applications and endpoints of each role; add and remove roles, grant and revoke
- **Files (Part 20)** — list, read, write, create, move, copy and delete the files of a server
- **Alarms & Conditions** — list the retained conditions (ConditionRefresh) with their branches and optional states, acknowledge, confirm, comment (per branch), enable / disable, timed and one-shot shelving and unshelve (with a comment), suppress / unsuppress, remove from / place in service, silence, reset of latched alarms, dialog responses, alarm group memberships, alarm metrics (read and reset), stream condition events and the audit events of the condition methods, an AuditEntryId on every request (Part 9 1.05)
- **Server diagnostics** — ServerDiagnosticsSummary, session (with per-service counters), session security, subscription and sampling-interval diagnostics; switch the collection on and off; DiagnosticInfos of failed requests (`--return-diagnostics`)
- **Certificate management (GDS push, Part 12 §7)** — ServerConfiguration properties, read / add / remove / replace the trust list (certificates, issuers, CRLs; DER files in the `trusted/certs`, `issuer/crl`, … layout), certificate signing requests with a new or the current key, install a CA-issued certificate (with its chain or a private key, PEM or PKCS #12), the rejected certificates, ApplyChanges / CancelChanges; certificate groups (DefaultApplicationGroup, DefaultHttpsGroup, DefaultUserTokenGroup and the groups of the application), the certificates in use, self-signed certificates, DeleteCertificate, ResetToServerDefaults and the transaction diagnostics; KeyCredentials (§8.6)
- **Certificates from a GDS (pull, Part 12 §7.9)** — register, find, query, update and unregister applications at a Global Discovery Server; certificate requests from a CSR, a private key or a key pair the GDS generates; collect them (waiting for an approval), read the trust list, revoke, check the revocation status; `gds pull enroll` writes certificate, key and trust list in one step
- **History** — raw, modified, processed (all standard aggregates, or an aggregate NodeId), and at-time historical reads; insert, replace, update and delete historical values, events and annotations; modification info; aggregate configuration; the history capabilities of a server and a node
- **Export** — bulk export node metadata and value snapshots or historical time-series
- **AuthN/Z** — anonymous, username, X.509, and issued-token identities (a token file is read again when the session is activated); RSA and ECC security policies, obsolete ones only by name; `auto` endpoint security selection; trust lists with issuers and CRLs; a client certificate made on request, sent with its issuers
- **Transports** — `opc.tcp`, `opc.wss` (WebSocket over TLS) and `opc.https` (HTTPS), the latter two in UA Binary or UA JSON (wss-uajson, https-uajson), with TLS server verification against `--tls-ca` and client certificates for mutual TLS
- **Reverse connect** — let the server open the connection (`--reverse-listen`)
- **Test server** — `serve` runs a go-opcua server: opc.tcp, opc.wss and opc.https listeners with the UA JSON mappings, the RSA and ECC security policies with generated or given certificates, a client trust list, anonymous and user name logins, a demo namespace (simulated, writable and historized values, a level alarm, a method) and NodeSet2 import
- **OPC UA FX (Part 81)** — the UAFX namespaces and their versions, FxRoot, AutomationComponents (health, ConformanceName, Descriptors), Assets with their nameplate, FunctionalEntities and SubFunctionalEntities, ConnectionEndpoints (status, persistence, cleanup timeout, creation and modification time), the ConnectionManager, and findings with the clause they deviate from; establish and close connections (EstablishConnections, CloseConnections, including persistent endpoints), and the ConnectionManager: list, process and edit ConnectionConfigurationSets, export and import them as the Annex F file; list, store and clear the stored configuration Variables of a FunctionalEntity
- **PubSub** — subscribe to and publish UADP / JSON NetworkMessages over UDP (unicast, multicast), Ethernet (`opc.eth://`, UADP), MQTT 3.1.1 / 5.0 (QoS 0–2, user properties) and AMQP 1.0 (RabbitMQ, Artemis), chunked NetworkMessages, UADP discovery (probes and announcements), PubSub Actions (request / response: `pubsub call` and a test Responder, `pubsub respond`), decode captures, message security (PubSub-Aes128-CTR / Aes256-CTR) with keys from a Security Key Service, management of its SecurityGroups and keys, Part 14 diagnostics counters, and remote configuration (also from a file) and diagnostics of a server's PublishSubscribe object

All commands support **table**, **JSON**, **YAML**, **CSV**, and **JSONL** output formats.

See [RELEASE.md](RELEASE.md) for what changed in the latest release.

---

## Command Reference

Every command with all its flags is in [docs/commands.md](docs/commands.md).

```
opcuactl
├── discover
│   ├── servers        Find OPC UA servers via FindServers / FindServersOnNetwork
│   ├── lds            Query a Local Discovery Server (registered servers + mDNS)
│   ├── endpoints      List server endpoints and security configurations
│   ├── register       Register (or --offline: unregister) a server with a discovery server
│   ├── mdns           Find servers on the local network with mDNS
│   ├── watch-servers  Report the servers that appear at a discovery server
│   └── watch-endpoints Report the endpoints a server adds and removes
├── browse
│   ├── children       List direct child nodes
│   ├── refs           Inspect reference edges of a node
│   ├── tree           Recursively print an address-space tree
│   ├── path           Resolve dot-separated browse paths to NodeIDs
│   └── views          List the Views (--view of children, refs and tree browses in one)
├── find
│   ├── namespace      List and search namespaces (--metadata)
│   ├── node           Search nodes by name, display name, or pattern
│   └── type           Find nodes by type definition or data type
├── get
│   ├── value          Read one or more node values
│   ├── node           Read full node summaries
│   ├── attr           Read arbitrary node attributes by name or ID
│   ├── vars           Collect variables under a node (with batch read)
│   ├── permissions    Read who may do what with a node
│   ├── log            Read the records of a log object
│   └── server         Read server status and build info
├── write
│   ├── value          Write a typed value to a node
│   └── attr           Write another attribute (DisplayName, Description, AccessLevel, ...)
├── call
│   └── method         Invoke an OPC UA method
├── monitor
│   ├── value          Subscribe to live data changes
│   ├── event          Subscribe to event notifications
│   ├── alarm          Subscribe to alarm/condition events
│   ├── watch          Watch values, on servers without subscriptions too
│   └── server         Watch the state of the server
├── alarms
│   ├── list           List the retained conditions (ConditionRefresh)
│   ├── ack            Acknowledge a condition (EventId of its latest event by default)
│   ├── confirm        Confirm a condition
│   ├── comment        Add a comment to a condition
│   ├── enable / disable
│   ├── shelve         Shelve an alarm (--for <duration> or --one-shot; -m: with a comment)
│   ├── unshelve       Unshelve an alarm
│   ├── suppress / unsuppress
│   ├── remove-from-service / place-in-service
│   ├── silence        Silence an alarm
│   ├── reset          Reset a latched alarm
│   ├── respond        Respond to a dialog (option index or text)
│   ├── groups         Alarm groups an alarm is a member of
│   ├── metrics        Read or reset alarm metrics (get / reset)
│   ├── watch          Stream condition events (refresh, then live)
│   └── audit          Stream the audit events of the condition methods
├── diagnostics
│   ├── summary        ServerDiagnosticsSummary and EnabledFlag
│   ├── sessions       Sessions (--session <id>|self: details, --security: security diagnostics)
│   ├── subscriptions  Subscriptions (--session: of one session)
│   ├── sampling       Sampling intervals in use
│   ├── enable / disable  Switch the collection of server diagnostics (administrators)
│   └── request-state  Ask the server for another state: shutdown, restart (administrators)
├── nodes
│   ├── add            Add an object, variable or view (AddNodes)
│   ├── delete         Delete nodes (DeleteNodes)
│   └── add-ref / delete-ref  Add and delete references
├── roles              The RoleSet (Part 18; SecurityAdmin, SignAndEncrypt)
│   ├── list / show    Roles with their identities, applications and endpoints
│   ├── add / remove   Add and remove a role
│   ├── grant / revoke Identities, applications and endpoints of a role
│   └── set            Make the applications or endpoints an exclude list
├── file               The files of a server (Part 20)
│   ├── ls / info      List a directory; the properties of a file
│   ├── get / put      Read and write a file
│   └── mkdir / mv / rm
├── fx
│   ├── inspect        UAFX information model and deviations from Part 81 (--check, --max-*)
│   ├── connect        Establish a ConnectionEndpoint of an AutomationComponent (EstablishConnections)
│   ├── close          Close (--remove: and remove) ConnectionEndpoints (CloseConnections)
│   ├── vars           Stored configuration Variables of a FunctionalEntity: list, set, clear (§6.4.6)
│   └── cm             The ConnectionManager of a server (§6.7)
│       ├── list       ConnectionConfigurationSets with their state and diagnostics
│       ├── process    Establish, enable, disable or remove the Connections of sets (--wait)
│       ├── edit       Change configurable Variables and commit the next Version
│       ├── export     Read the sets as a ConnectionConfigurationSet file (Annex F)
│       └── import     Write a ConnectionConfigurationSet file and apply it (CloseAndUpdate)
├── gds                Certificate management by the push model (Part 12 §7; SecurityAdmin, SignAndEncrypt)
│   ├── props          ServerConfiguration properties (key formats, certificate types, MaxTrustListSize)
│   ├── trustlist
│   │   ├── get        List the trust list (--masks; --out writes DER files)
│   │   ├── add        Add trusted (or --issuer) certificates and CRLs
│   │   ├── remove     Remove certificates by thumbprint or file
│   │   └── set        Replace the trust list from files or a PKI directory
│   ├── groups         Certificate groups with their trust lists and certificate types
│   ├── certs          Certificates of a group (GetCertificates)
│   ├── csr            Certificate signing request (--group, --type, --regenerate, --subject, --out)
│   ├── update-cert    Install a new certificate (--group, --issuer, --private-key, --key-format pem|pfx)
│   ├── self-signed    Have the server create a new key and self-signed certificate
│   ├── delete-cert    Delete a certificate of a group (DeleteCertificate)
│   ├── reset          ResetToServerDefaults
│   ├── transaction    Diagnostics of the last certificate transaction
│   ├── rejected       Certificates the server rejected (--out)
│   ├── apply / cancel ApplyChanges / CancelChanges
│   ├── keycredential  Credentials for brokers and services: list, create, update, delete
│   └── pull           A Global Discovery Server (pull model, Part 12 §7.9)
│       ├── find / get / query / query-servers
│       ├── register / update / unregister
│       ├── request    Certificate request (--csr, --private-key, or a key pair the GDS generates)
│       ├── finish / wait  Collect the certificate (wait polls until approved)
│       ├── trustlist / groups / certs / status
│       ├── revoke / check-revocation
│       └── enroll     Register, request, wait; write certificate, key and trust list
├── history
│   ├── value          Read historical data values
│   ├── event          Read historical events (WhereClause, BrowsePath fields, paging)
│   ├── update-events  Insert, replace or update historical events (JSON)
│   ├── delete-events  Delete historical events by EventId
│   ├── update-values  Insert, replace or update historical values (--sample TIME=VALUE)
│   ├── delete-values  Delete historical values in a range or at times
│   ├── annotations    Read the annotations of a history
│   ├── annotate       Insert, replace or update annotations
│   ├── delete-annotations
│   └── capabilities   What history the server and a node keep, and how
├── export
│   ├── nodes          Export node metadata from a subtree
│   └── values         Export value snapshots or historical time-series
├── pubsub
│   ├── subscribe      Listen on UDP / Ethernet / MQTT / AMQP and print received DataSetMessages
│   ├── publish        Publish a DataSet built from the command line (testing)
│   ├── call           Call a PubSub Action of a Responder and print its result
│   ├── respond        Answer PubSub Action requests (a test Responder)
│   ├── discover       Send UADP discovery probes and print the announcements
│   ├── decode         Decode captured UADP or JSON NetworkMessages (chunks too)
│   ├── sks
│   │   ├── get-keys   Get the keys of a SecurityGroup (GetSecurityKeys)
│   │   ├── groups     List the SecurityGroups and their folders
│   │   ├── add-group / remove-group / add-folder / remove-folder
│   │   ├── invalidate-keys / force-rotation
│   │   └── set-keys   Push keys from a file to a publisher or subscriber (SetSecurityKeys)
│   └── config
│       ├── show       Show the PubSub components of a server
│       ├── add-connection / add-dataset / add-writer-group / add-writer
│       ├── add-reader-group / add-reader
│       ├── remove     Remove a connection, group, writer, reader or data set
│       ├── enable / disable
│       ├── diagnostics Read (and reset) the diagnostics counters of a component
│       ├── export     Read the PubSubConfiguration file of a server
│       ├── import     Add, update or remove what a file has (--validate, --dry-run; CloseAndUpdate)
│       ├── reserve-ids Reserve WriterGroupIds and DataSetWriterIds (ReserveIds)
│       └── add-action Add a PublishedAction data set (PubSubConfiguration CloseAndUpdate)
├── ping               Test connectivity to an OPC UA server
├── serve              Run an OPC UA test server (demo namespace, NodeSet2 import, opc.tcp/wss/https, UA JSON)
├── version            Print version, build, and runtime info
└── completion         Generate shell completion scripts (bash|zsh|fish|powershell)
```

## Usage Examples

### Discovery

```sh
# Find servers, including network discovery
opcuactl discover servers -e opc.tcp://localhost:4840 --on-network

# Servers on the network that offer data access and history (capability filter)
opcuactl discover servers -e opc.tcp://localhost:4840 --on-network --capability DA --capability HD

# Everything the Local Discovery Server of a host knows (port 4840):
# registered servers and, with the multicast extension, servers found with mDNS
opcuactl discover lds --host 192.168.1.10

# Find the most secure endpoint
opcuactl discover endpoints -e opc.tcp://localhost:4840 --best

# Filter endpoints by security policy
opcuactl discover endpoints -e opc.tcp://localhost:4840 --policy Basic256Sha256

# The best endpoint your certificate can use (an ECC key gets an ECC endpoint)
opcuactl discover endpoints -e opc.tcp://localhost:4840 --best --cert client-ecc.pem --key client-ecc.key

# Register a server with a Local Discovery Server, over a secured channel opened with
# the server's own certificate (its ApplicationUri is the ServerUri), and remove it again
opcuactl discover register -e opc.tcp://lds:4840 --security-policy Basic256Sha256 --security-mode SignAndEncrypt \
  --cert server.pem --key server.key --trusted-cert lds.pem \
  --discovery-url opc.tcp://myhost:4841 --server-name "en:Line 2 gateway" --capability DA --yes
opcuactl discover register -e opc.tcp://lds:4840 --security-policy Basic256Sha256 --security-mode SignAndEncrypt \
  --cert server.pem --key server.key --trusted-cert lds.pem --discovery-url opc.tcp://myhost:4841 --offline --yes

# Servers that announce themselves on this network, without a discovery server to ask
opcuactl discover mdns --duration 10s

# What appears at a discovery server; what changes in the endpoints of a server (a renewed certificate too)
opcuactl discover watch-servers -e opc.tcp://lds:4840 --interval 30s --jsonl
opcuactl discover watch-endpoints -e opc.tcp://plc:4840 --interval 1h
```

What these commands show comes without security: a hint where to look, not a server to trust.

`discover register` sends RegisterServer2 with an mDNS configuration (`--mdns-name`, `--capability`) and falls back to RegisterServer for a discovery server without it (`--legacy` sends RegisterServer right away). The ServerUri defaults to the ApplicationUri of `--cert`: discovery servers (open62541 v1.5.10 and later, go-opcua, `opcuactl serve --lds`) accept a registration only on a secured channel from the application that is registered. A registration expires unless it is renewed; a server does that itself (`opcuactl serve --register-with`).

### Browsing

```sh
# Browse children of the Objects folder (default)
opcuactl browse children -e opc.tcp://localhost:4840

# Browse children of a specific node, filter by class
opcuactl browse children -e opc.tcp://localhost:4840 -n "ns=2;i=1" --node-class variable

# Recursive tree from Objects, max depth 3
opcuactl browse tree -e opc.tcp://localhost:4840 --depth 3

# Resolve a browse path
opcuactl browse path -e opc.tcp://localhost:4840 --path Server.ServerStatus

# Resolve a path in a custom namespace
opcuactl browse path -e opc.tcp://localhost:4840 --path MyFolder.Sensor.Temperature --namespace 1

# List all references for a node
opcuactl browse refs -e opc.tcp://localhost:4840 -n i=2253 --direction both

# The Views of the server; browse in one
opcuactl browse views -e opc.tcp://localhost:4840
opcuactl browse tree -e opc.tcp://localhost:4840 -n "ns=2;s=Operators" --view "ns=2;s=Operators"
```

The recursive walks (`browse tree`, `get vars --recursive`, `find node`, `find type`, `export nodes`, `export values --start-node`) visit each node once, also where references loop (Part 3 allows loops of hierarchical references). `--depth 0` means no depth limit in each of them. A walk stops after `--max-nodes` nodes (default 100000; `0` is no limit) with the output so far, a message on stderr and exit 7, and ends after `--walk-timeout` (default 10m; `0` is no limit) with exit 5.

### Reading Values and Nodes

```sh
# Read a single value
opcuactl get value -e opc.tcp://localhost:4840 -n i=2258

# Read multiple values with timestamps
opcuactl get value -e opc.tcp://localhost:4840 -n i=2258 -n "ns=2;s=Temperature" --timestamps

# Read an array subset (IndexRange)
opcuactl get value -e opc.tcp://localhost:4840 -n "ns=2;s=ArrayNode" --index-range "0:2"

# Ask the server for source timestamps only; still print them with --timestamps
opcuactl get value -e opc.tcp://localhost:4840 -n i=2258 \
  --timestamps-to-return source --timestamps

# Get a full node summary (with extended attributes)
opcuactl get node -e opc.tcp://localhost:4840 -n i=2258 --full

# Read a specific attribute by name
opcuactl get attr -e opc.tcp://localhost:4840 -n i=2258 --attr DisplayName

# Read multiple attributes
opcuactl get attr -e opc.tcp://localhost:4840 -n i=2258 --attr Value --attr DataType --attr AccessLevel

# Get server status
opcuactl get server -e opc.tcp://localhost:4840

# Collect all variables under a PLC object
opcuactl get vars -e opc.tcp://localhost:4840 -n "ns=3;s=PLC"

# Recursive variable collection with paths
opcuactl get vars -e opc.tcp://localhost:4840 -n "ns=2;i=5001" --recursive --paths

# Metadata only (no value reads)
opcuactl get vars -e opc.tcp://localhost:4840 -n "ns=3;s=PLC" --no-read

# Filter by namespace
opcuactl get vars -e opc.tcp://localhost:4840 -n "ns=2;i=5001" --recursive --only-ns 3

# Decode a structure of a type opcuactl does not know, with the DataTypeDefinition of the server
opcuactl get value -e opc.tcp://localhost:4840 -n "ns=2;s=Recipe" --decode-types --format json

# Who may do what with a node; the defaults of its namespace
opcuactl get permissions -e opc.tcp://localhost:4840 -n "ns=2;s=Setpoint"
opcuactl find namespace -e opc.tcp://localhost:4840 --metadata

# The newest 50 records of a log object of Severity 500 and more
opcuactl get log -e opc.tcp://localhost:4840 -n "ns=2;s=Log" --min-severity 500 --max-records 50
```

### Writing

```sh
# Write a double value
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" --value 42.5 --type double --yes

# Write a boolean
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=2;s=Active" --value true --type bool --yes

# Write to an array element using index range
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=2;s=ArrayNode" --value 99 --type int32 --index-range "0" --yes

# Without --yes it asks first; where there is no terminal to ask on it exits 13 and sends nothing
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" --value 42.5 --type double

# Validate without writing
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" --value 42.5 --type double --dry-run

# Attributes other than Value, converted to the attribute's data type
opcuactl write attr -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" --attr DisplayName --value "en:Tank 1 temperature" --yes
opcuactl write attr -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" --attr Historizing --value true --dry-run

# Any data type as a Variant in the OPC UA JSON encoding: a whole array ...
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=2;s=ArrayNode" \
  --value '{"UaType":6,"Value":[1,2,3]}' --type ua-json --yes

# ... or a LocalizedText
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=2;s=Label" \
  --value '{"UaType":21,"Value":{"Locale":"en","Text":"Tank 1"}}' --type ua-json --yes
```

### OPC UA JSON and XML Encodings

`--format json` prints opcuactl's own, compact output. Its shapes are in [docs/json-output.md](docs/json-output.md). `--ua-encoding` prints the DataValue exactly as Part 6 of the OPC UA specification defines it, so it can be exchanged with other OPC UA stacks and tools:

```sh
# OPC UA JSON, 1.05 compact form (what open62541 reads and writes)
opcuactl get value -e opc.tcp://localhost:4840 -n "ns=2;s=ArrayNode" --ua-encoding json
# {"UaType":6,"Value":[1,2,3],"SourceTimestamp":"2026-10-12T09:15:02.118Z",...}

# Other forms: json-verbose, json-reversible and json-nonreversible (OPC UA 1.04), xml
opcuactl get value -e opc.tcp://localhost:4840 -n "ns=2;s=ArrayNode" --ua-encoding xml --pretty
```

One document is printed per `--node`. The `UaType` / `Value` pair of the JSON output is what `write value --type ua-json` accepts. This is a data encoding only: the connection to the server remains UA TCP with the binary encoding.

### Method Calls

```sh
# Introspect a method's signature
opcuactl call method -e opc.tcp://localhost:4840 --object "ns=2;i=1" --method "ns=2;i=2" --introspect

# Call a method with typed arguments
opcuactl call method -e opc.tcp://localhost:4840 --object "ns=2;i=1" --method "ns=2;i=2" \
  --arg 42 --arg hello --types int32,string --yes

# Call a method with arguments as JSON
opcuactl call method -e opc.tcp://localhost:4840 --object "ns=2;i=1" --method "ns=2;i=2" \
  --arg-json '[42, "hello"]' --yes

# Call a method with arguments from a file
opcuactl call method -e opc.tcp://localhost:4840 --object "ns=2;i=1" --method "ns=2;i=2" \
  --arg-file args.json --yes
```

The values of `--arg-json` and `--arg-file` are converted to the DataType and ValueRank of the method's InputArguments (the signature `--introspect` prints): `[2, 40]` calls a method of two Int32 arguments with two Int32, `[[1, 2]]` passes a UInt16 array to a UInt16 array argument. Integer types (SByte to UInt64) take integral numbers in their range, or a string holding one (an Int64 beyond 2^53); Float and Double take numbers and `"NaN"`, `"Infinity"`, `"-Infinity"`; DateTime an RFC 3339 string; ByteString base64; NodeId and ExpandedNodeId their text form; QualifiedName `"ns:Name"`; LocalizedText a string or `{"Locale": "en", "Text": "..."}`. A value that does not fit its argument (`2.5` or `3000000000` for an Int32, a string for a Boolean) is a usage error (exit 2) and the method is not called. When the method has no InputArguments, and for arguments of a structure type or BaseDataType, a JSON number is sent as a Double, a string as a String and `true`/`false` as a Boolean; `--arg` with `--types` sets the types explicitly.

`--introspect` exits 6 when the method node does not exist (`BadNodeIdUnknown`) or is not a Method (`BadNodeClassInvalid`).

### Monitoring

```sh
# Monitor a value until Ctrl+C
opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258

# Monitor for 30 seconds with JSONL output
opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258 --jsonl --duration 30s

# Monitor with custom sampling interval and queue window
opcuactl monitor value -e opc.tcp://localhost:4840 -n i=2258 \
  --interval 1s --sampling 100ms --queue-size 10 --discard-oldest

# Overflow is marked in table output as [OVERFLOW] and in JSON as "overflow": true
# when the server sets the DataValue Overflow InfoBit

# Absolute deadband: only report when the value moved more than 0.5
opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --deadband-type absolute --deadband 0.5

# Percent deadband: 2 % of the variable's EURange (AnalogItemType variables)
opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Level" \
  --deadband-type percent --deadband 2

# Also report when only the source timestamp changed (value unchanged)
opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --trigger status-value-timestamp

# Monitor a slice of an array; changes outside it do not notify
opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=ArrayNode" --index-range "0:3"

# Monitor events
opcuactl monitor event -e opc.tcp://localhost:4840 -n i=2253 \
  --select EventType --select Message --select Severity

# Monitor events with WhereClause filters (BaseEventType = i=2041)
opcuactl monitor event -e opc.tcp://localhost:4840 -n i=2253 \
  --of-type i=2041 --severity-min 500 --severity-max 1000

# Monitor alarms (event specialization with alarm-relevant defaults)
opcuactl monitor alarm -e opc.tcp://localhost:4840 -n i=2253

# The average of every 10 seconds, calculated by the server
opcuactl monitor value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" --aggregate average --processing-interval 10s

# Values of a server that may have no subscriptions: it reads them then
opcuactl monitor watch -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" --interval 2s

# The server state, until the connection is lost or the server announces its shutdown (exit 4)
opcuactl monitor server -e opc.tcp://localhost:4840 --jsonl
```

`monitor` does not reconnect: a lost connection ends it with exit 4, after what arrived before it. So does a subscription that the server ends (a StatusChangeNotification with a Bad status, e.g. `BadTimeout` when its lifetime expired) or transfers to another session (`GoodSubscriptionTransferred`); stderr names the status. So does an error after which the client publishes no more (`subscription lost: …`); a notification the client cannot decode is reported on stderr and the stream goes on.

### Alarms and Conditions

```sh
# The retained conditions: active, unacknowledged or unconfirmed (ConditionRefresh on the Server object)
opcuactl alarms list -e opc.tcp://localhost:4840
# CONDITION ID            NAME        SOURCE  SEVERITY  ACTIVE  ACKED  CONFIRMED  ENABLED  SHELVED  EVENT ID
# ns=2;s=Tank.LevelAlarm  LevelAlarm  Tank    700       yes     no     no         yes      no       +LbyRwxcuik8Tz1iutx3ug==
# ns=2;s=Tank.Info        Info        Tank    100       -       -      -          yes      -        LSnbjZ5FjcZQZujIajWaPw==

# Only what still needs an operator, with time and message
opcuactl alarms list -e opc.tcp://localhost:4840 --state unacked --severity-min 500 -v

# Acknowledge (the EventId of the latest event is looked up), then confirm, with comments
opcuactl alarms ack -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" -m "checking the level sensor" --yes
opcuactl alarms confirm -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" -m "sensor replaced" --yes

# Refer to a specific event by its EventId (base64 as printed, or 0x hex)
opcuactl alarms ack -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --event-id +LbyRwxcuik8Tz1iutx3ug== --yes

# Shelve for an hour or until the alarm goes inactive; unshelve; disable and enable
opcuactl alarms shelve -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --for 1h --yes
opcuactl alarms shelve -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --one-shot --yes
opcuactl alarms unshelve -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --yes
opcuactl alarms disable -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --yes

# Stream the condition events: the refresh first, then every change (JSON Lines)
opcuactl alarms watch -e opc.tcp://localhost:4840 --jsonl

# Shelve with a comment (TimedShelve2); the -m of unshelve calls Unshelve2
opcuactl alarms shelve -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --for 8h -m "sensor on order" --yes

# Maintenance: take an alarm out of service and back; suppress, silence, reset a latched alarm
opcuactl alarms remove-from-service -e opc.tcp://localhost:4840 "ns=2;s=Pump3.Overload" -m "pump 3 in repair" --yes
opcuactl alarms place-in-service -e opc.tcp://localhost:4840 "ns=2;s=Pump3.Overload" -m "repaired" --yes
opcuactl alarms suppress -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --yes
opcuactl alarms silence -e opc.tcp://localhost:4840 "ns=2;s=Tank.HornAlarm" --yes
opcuactl alarms reset -e opc.tcp://localhost:4840 "ns=2;s=Press.GuardOpen" -m "guard closed" --yes

# Branches (previous states that still need an acknowledgement) and the optional states
opcuactl alarms list -e opc.tcp://localhost:4840 --state branch -v
opcuactl alarms ack -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --branch "ns=1;g=..." -m "seen" --yes

# Answer a dialog by option text or index; alarm groups; alarm metrics
opcuactl alarms respond -e opc.tcp://localhost:4840 "ns=2;s=Line1.StartDialog" Yes -m "guard checked" --yes
opcuactl alarms groups -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm"
opcuactl alarms metrics get -e opc.tcp://localhost:4840 "ns=2;s=Plant.AlarmMetrics"
opcuactl alarms metrics reset -e opc.tcp://localhost:4840 "ns=2;s=Plant.AlarmMetrics" --yes

# Tag the requests with an AuditEntryId; follow the audit events of the condition methods
opcuactl alarms ack -e opc.tcp://localhost:4840 "ns=2;s=Tank.LevelAlarm" --audit-entry-id ticket-4711 --yes
opcuactl alarms audit -e opc.tcp://localhost:4840 --entry-id ticket-4711 --jsonl
```

`alarms watch` does not reconnect: a lost connection, or a subscription that the server ends or transfers to another session, ends it with exit 4, after what arrived before it. `--node` takes the events from another notifier than the Server object (an area, the source of the conditions). The table shows `-` for a state the condition does not have (a plain ConditionType has no ActiveState or AckedState). A BRANCH column appears when the server reports branches; `-v` adds the optional states (suppressed, out of service, silenced, latched, dialog). `-m` (also `--comment`) on `shelve`, `unshelve`, `suppress`, `unsuppress`, `remove-from-service`, `place-in-service`, `reset` and `respond` calls the Part 9 1.05 method variant that takes a comment. A refused method exits with code 6 (9 for `the user may not call this method`) and says why, e.g. `already acknowledged`, `the EventId is not one of the recent events of the condition`, or `the user may not call this method`.

### Server Diagnostics

```sh
# Summary counters and whether the server collects diagnostics
opcuactl diagnostics summary -e opc.tcp://localhost:4840

# Who is connected: sessions, clients, subscriptions, requests
opcuactl diagnostics sessions -e opc.tcp://localhost:4840

# One session in detail with the request counts per service (self: the session of opcuactl)
opcuactl diagnostics sessions -e opc.tcp://localhost:4840 --session self
opcuactl diagnostics sessions -e opc.tcp://localhost:4840 --session "ns=3;g=5f1c..." --auth username --username admin --password-file admin.txt

# User, authentication, transport and security of a session
opcuactl diagnostics sessions -e opc.tcp://localhost:4840 --security --session self

# Subscriptions (all counters with --format json) and sampling intervals
opcuactl diagnostics subscriptions -e opc.tcp://localhost:4840
opcuactl diagnostics sampling -e opc.tcp://localhost:4840

# Switch the collection off and on (resets the counters); needs an administrator
opcuactl diagnostics disable -e opc.tcp://localhost:4840 --auth username --username admin --password-file admin.txt --yes
opcuactl diagnostics enable -e opc.tcp://localhost:4840 --auth username --username admin --password-file admin.txt --yes

# DiagnosticInfos of a failed request: the server explains a Bad status
opcuactl get value -e opc.tcp://localhost:4840 -n "ns=2;s=Missing" --return-diagnostics all
# stderr:
# Diagnostic (read ns=2;s=Missing):
#   SymbolicId:      BadNodeIdUnknown
#   Text:            The node id refers to a node that does not exist in the server address space. [en]
#   AdditionalInfo:  ns=2;s=Missing, attribute Value
```

What a client may read is up to the server: usually everyone reads the summary, the session and subscription arrays and their own session; another session's details, the session security array and `enable` / `disable` need an administrator (SecurityAdmin or ConfigureAdmin), the security array also an encrypted channel. A refusal says so. An empty array with diagnostics switched off prints a hint on stderr.

`--return-diagnostics none|service|operation|all` (or a raw mask) asks the server for DiagnosticInfos with every request: a request the server rejects as a whole prints its service diagnostics; `get value`, `write value` and `call method` print the DiagnosticInfo of every failed operation (and failed method input argument). They go to stderr, so table and JSON output stay unchanged.


### OPC UA FX

```sh
# The UAFX model of a server: AutomationComponents, Assets, FunctionalEntities,
# ConnectionEndpoints, the ConnectionManager, and findings with their Part 81 clause
opcuactl fx inspect -e opc.tcp://localhost:4840

# The whole report for a script; exit 1 when the server is not a UAFX server or has findings
opcuactl fx inspect -e opc.tcp://localhost:4840 --format json --check

# Bound what a large server makes opcuactl read (exit 7 when the report is cut short)
opcuactl fx inspect -e opc.tcp://localhost:4840 --max-nodes 500 --max-depth 4
```

```sh
# Establish one side of a connection: the request file holds the commands and their arguments
opcuactl fx connect -e opc.tcp://localhost:4840 --ac "nsu=urn:example:uafx:controller;i=1000" --request connect.yaml --yes

# Verify a FunctionalEntity only, the results as JSON (exit 6 when the server aborts the call)
opcuactl fx connect -e opc.tcp://localhost:4840 --ac "ns=2;i=1000" --request verify.json --format json

# Close endpoints; --remove also removes what EstablishConnections created for them
opcuactl fx close -e opc.tcp://localhost:4840 --ac "ns=2;i=1000" "ns=2;i=5001" --remove --yes
```

```bash
# The ConnectionConfigurationSets of a ConnectionManager, their state and the result per Connection
opcuactl fx cm list -e opc.tcp://localhost:4856

# Add the sets of a ConnectionConfigurationSet file (Part 81 F.2), all or nothing
opcuactl fx cm import -e opc.tcp://localhost:4856 --file sets.bin --op add --require-complete --yes

# Change a configurable Variable of a set and commit it as the next Version
opcuactl fx cm edit -e opc.tcp://localhost:4856 Plant/Line1 --write Flow/PublishingInterval=250 --yes

# Establish the Connections of a set and wait for the outcome
opcuactl fx cm process -e opc.tcp://localhost:4856 --action establish-enabled Plant/Line1 --wait 30s --yes

# Read the sets as a file
opcuactl fx cm export -e opc.tcp://localhost:4856 --out sets.bin
```

`fx cm` takes the ConnectionManager and its two Methods at the NodeIds Part 81 §12.3 gives them in the CM namespace (FxRoot.ConnectionManager), and finds its ConnectionConfigurationSets (in their Folders), their members and the ConnectionManagerConfiguration file by browsing hierarchical references; a set is named by its NodeId or by the path `fx cm list` prints (Folders and Name joined by `/`), and a path two sets share is refused. `fx cm process` calls ProcessConnectionConfigurationSets (§6.7.5), which starts a run per set and returns; `--wait` then reads CurrentState.Id of each set until it leaves Processing, within one deadline on top of `--timeout`, and exits 0 only for sets read in Ready: 6 when one ended in Error or its state could not be established (`fx cm list` shows ConnectionsDiagnostics and the ProcessingResult per Connection) and 5 when `--wait` ran out, which stops the watching, not the run. The edit Lock of EditConnectionConfigurationSets (§6.7.4) belongs to the session, so `fx cm edit` runs StartEditing, the `--write`s and CommitUpdates in one session, renews the Lock in a long edit and calls DiscardUpdates when a step fails; a Good CommitUpdates is checked against the Version (read before StartEditing and after the commit, one higher) and the written values read back, since a server ignores the commit of an edit whose Lock expired; its `outcome` says whether the edit was committed, not committed (also: Good with the Version unchanged), or unknown when the commit cannot be established. When CommitUpdates gets no answer, the same check decides between committed and unknown: a Good DiscardUpdates after it proves nothing, since a server ignores it once the commit ended the edit. A `--write` path follows hierarchical references to a Variable, and a name two children share needs its namespace index (`2:Name`); a value is converted to the type of the Variable, or given as an OPC UA JSON Variant. A commit does not touch the Connections: process the set to apply the new Version. `fx cm import` checks that the file decodes and is at most 64 MiB, writes it and calls CloseAndUpdate (F.3.3) once, with one `--op` (`add`, `remove`, `replace`) for every set or one per set; with `--require-complete` the server applies all or none, and an answer whose ChangesApplied contradicts its results exits 6. These Methods usually need the Role ConfigureAdmin: a refusal exits 9. None of the pinned references of opcua-interop implements UAFX, so `fx cm` is tested against go-opcua only: a working ConnectionManager with two AutomationComponents (establish, data both ways, disable, enable, remove) and a hand-built one whose answers the tests choose.

`fx inspect` reads the model only. "UAFX server: yes" means the server has the namespaces of Part 81 §14.2 and FxRoot (§12.2): it is not a conformance statement. It shows whether an AutomationComponent supports persistent endpoints (SupportsPersistence of its ComponentCapabilities, §6.2.6 Table 26) and, per endpoint, IsPersistent, the CleanupTimeout ("never" when negative) and the CreationTime and ModificationTime of its Diagnostics (§6.6.2 Table 74). An endpoint that a go-opcua AutomationComponent with a store restored after a restart keeps its NodeId and its CreationTime. A persistent endpoint whose CleanupTimeout is not negative, or on a component without SupportsPersistence TRUE, is a finding.

`fx connect` sends the request file to EstablishConnections (Part 81 §6.2.4). A UAFX connection has an endpoint on each AutomationComponent, so a connection takes a call on each. The file (JSON or YAML) has the fields of Part 81 §10:

```yaml
commands: [VerifyFunctionalEntity, CreateConnectionEndpoint, SetConfigurationData,
           SetCommunicationConfiguration, EnableCommunication]
endpoints:
  - functionalEntity: "nsu=urn:example:line;i=1200"
    name: ToLine                     # a new endpoint; or node: an existing one
    mode: PublisherSubscriber        # Publisher, Subscriber
    inputs: ["nsu=urn:example:line;i=1221"]
    outputs: ["nsu=urn:example:line;i=1231"]
    cleanupTimeoutMs: 5000           # absent: -1, no cleanup
    # persistent: true               # IsPersistent; needs a negative cleanupTimeoutMs (§6.6.2)
    expectedVerificationVariables:
      - {node: "nsu=urn:example:line;i=1201", type: String, value: Motion-1}
    configurationData:
      - {node: "nsu=urn:example:line;i=1241", type: Double, value: 2.5}
    communicationLinks:
      dataSetReader: {mask: [ReferenceReader], connection: 1}
      dataSetWriter: {mask: [ReferenceWriter]}
communicationConfigurations:
  - pubsubConfigurationFile: pubsub.json   # OPC UA JSON, as pubsub config export writes it
    references:
      - {mask: [ElementAdd, ReferencePubDataset]}
      - {mask: [ElementAdd, ReferenceConnection], connection: 0}
```

NodeIds take the namespace index (`ns=2;i=5`) or URI (`nsu=<uri>;i=5`, resolved with the NamespaceArray of the server); **NodeIds inside the PubSub configuration are not resolved: they keep their namespace indexes, which must be those of the target server** (read them with `pubsub config export` or the NamespaceArray). A value has a built-in `type` (Int32, Double, String, ...) or `ua-json` for a Variant in the OPC UA JSON encoding; a pair without a value checks only that the node exists. `assetVerifications` and `reserveCommunicationIds` complete the request (`opcuactl fx connect --help` shows every field); an unknown field is an error. When a command fails, the server aborts the call and returns Uncertain; the results show which element failed, and `fx connect` exits 6, also when the failure was BadUserAccessDenied (a refusal of the call itself exits 9). The rollback follows Part 81 Table 21, which leaves the ConfigurationData the call wrote and the ids it reserved: an aborted call may leave changes on the server. `fx close` exits 7 when some endpoints could not be closed and 6 when none was. Part 81 recommends the Role ConnectionAdmin for EstablishConnections and CloseConnections (§6.2.4.1, §6.2.5.1), and go-opcua servers from v1.50.0 grant the two Methods to that Role only: `fx connect` and `fx close` need a user that has it (`--auth`), and exit 9 without one. The same holds for the identity a ConnectionManager uses on the AutomationComponents of its sets (`fx cm process`).

go-opcua's `examples/uafx/server` is a server to try these against: its Motion FunctionalEntity has a preconfigured endpoint (`ns=6;i=1300` there) to verify and close.

### Address Space

```sh
# A folder and a writable variable in it; --quiet prints the NodeId of the new node only
FOLDER=$(opcuactl nodes add -e opc.tcp://localhost:4840 --parent i=85 --name 2:Recipes --type-def FolderType --yes -q)
opcuactl nodes add -e opc.tcp://localhost:4840 --parent "$FOLDER" --name 2:Speed --class variable \
  --value 12.5 --type double --writable --yes

# References; a target on another server is named by its namespace URI and the ApplicationUri of that server
opcuactl nodes add-ref -e opc.tcp://localhost:4840 "ns=2;s=Line1" "ns=2;s=Speed" --ref Organizes --yes
opcuactl nodes delete -e opc.tcp://localhost:4840 "ns=2;s=Speed" --yes
```

Few servers let clients change their address space (AddNodes, DeleteNodes, AddReferences, DeleteReferences, Part 4 §5.8); one without them exits 8. `opcuactl serve --node-management` does.

### Roles

```sh
# SEC: a SecurityAdmin session over a SignAndEncrypt channel, as for gds below
opcuactl roles list "${SEC[@]}"
opcuactl roles show Operator "${SEC[@]}"

# Give the role to two users, to everyone with a certificate, take it away again
opcuactl roles grant Operator "${SEC[@]}" --identity user:joe --identity user:ann --yes
opcuactl roles grant Observer "${SEC[@]}" --identity trusted-application --yes
opcuactl roles revoke Operator "${SEC[@]}" --identity user:joe --yes

# Only from one engineering station
opcuactl roles grant Engineer "${SEC[@]}" --application urn:plant:engineering --yes
opcuactl roles set Engineer "${SEC[@]}" --applications-exclude=false --yes
```

### Files

```sh
# The FileSystem object of a server, or a directory or file of it by NodeId
opcuactl file ls -e opc.tcp://localhost:4840 --recursive
opcuactl file get -e opc.tcp://localhost:4840 reports/day.csv --out day.csv
opcuactl file put -e opc.tcp://localhost:4840 recipe.json recipes/recipe.json --yes
opcuactl file info -e opc.tcp://localhost:4840 "ns=2;s=Firmware"
```

### Certificate Management (GDS Push)

```sh
# A SecurityAdmin session over an encrypted channel; opcuactl's certificate must be trusted by the server
SEC=(-e opc.tcp://plc:4840 --security-policy Basic256Sha256 --security-mode SignAndEncrypt
     --cert client.pem --key client.key --trusted-cert plc-ca.pem
     --auth username --username secadmin --password-file secadmin.txt)

# What the server supports: private key formats, certificate types, MaxTrustListSize
opcuactl gds props "${SEC[@]}"

# The trust list; --out saves it as trusted/certs, trusted/crl, issuer/certs, issuer/crl
opcuactl gds trustlist get "${SEC[@]}"
opcuactl gds trustlist get "${SEC[@]}" --out ./plc-pki

# A client the server refused: find it, trust it
opcuactl gds rejected "${SEC[@]}" --out ./rejected
opcuactl gds trustlist add "${SEC[@]}" ./rejected/3F2A...C01B.der --yes

# Trust what a CA issued: the CA with its CRL. Or the CA for chain validation only
opcuactl gds trustlist add "${SEC[@]}" ca.pem ca.crl --yes
opcuactl gds trustlist add "${SEC[@]}" --issuer root.pem root.crl --yes

# Remove a certificate again
opcuactl gds trustlist remove "${SEC[@]}" 3F2A...C01B --yes

# Write the edited trust list back (all four lists; --masks for fewer)
opcuactl gds trustlist set "${SEC[@]}" ./plc-pki --yes

# Renew the server certificate: request with a new key, the CA signs, install
opcuactl gds csr "${SEC[@]}" --type rsa --regenerate --out plc.csr --yes
opcuactl gds update-cert "${SEC[@]}" plc.pem --issuer ca.pem --yes

# Certificate groups; the certificates the server uses
opcuactl gds groups "${SEC[@]}"
opcuactl gds certs "${SEC[@]}" --group https --out ./plc-certs

# The HTTPS certificate and the user-token trust list: --group https|usertoken|<NodeId>
opcuactl gds csr "${SEC[@]}" --group https --type https --regenerate --out plc-https.csr --yes
opcuactl gds update-cert "${SEC[@]}" --group https plc-https.pem --issuer ca.pem --yes
opcuactl gds trustlist add "${SEC[@]}" --group usertoken idp-ca.pem idp-ca.crl --yes

# A certificate made elsewhere, with its key as PKCS #12
opcuactl gds update-cert "${SEC[@]}" plc.pem --private-key plc.pfx --key-format pfx --pfx-password-file plc-pfx.txt --yes

# A self-signed certificate made by the server (--replace: instead of the one it has); delete one; back to the defaults
opcuactl gds self-signed "${SEC[@]}" --type ecc-p256 --replace --subject "CN=plc" --dns plc --yes
opcuactl gds delete-cert "${SEC[@]}" --type ecc-p256 --yes
opcuactl gds reset "${SEC[@]}" --yes

# What the last ApplyChanges did (TransactionDiagnostics)
opcuactl gds transaction "${SEC[@]}"

# The credential the server uses for a broker (the secret from a file, - for stdin)
opcuactl gds keycredential create "${SEC[@]}" broker --resource urn:broker --url mqtts://broker:8883 --yes
opcuactl gds keycredential update "${SEC[@]}" broker --id plc-4 --secret-file broker-secret.txt --yes
```

AddCertificate takes application certificates only, and no CRLs (Part 12 §7.8.2.6): `trustlist add` adds issuer and CA certificates and CRLs by reading the lists and writing them back in one transaction. Give a CA together with its CRL: a server may refuse every certificate of a CA whose CRL it does not have. A server checks the uses of the certificates it is given (Certificate Usage, Part 4 §6.1.3 Table 100); go-opcua servers from v1.52.0 refuse with `Bad_CertificateUseNotAllowed` (exit 6) a certificate whose critical keyUsage or extendedKeyUsage lacks a use of Part 6 §6.2.2 Table 50, such as a self-signed application certificate without keyCertSign. Where `trustlist add` writes the lists back, and with `trustlist set`, the server checks every certificate of the new trust list, also those that were in it before.

The commands that change something call ApplyChanges in their own session (a server keeps the transaction per session); `--no-apply` leaves the change pending. A refusal names what is missing: the SecurityAdmin role (`Bad_UserAccessDenied`), a SignAndEncrypt channel (`Bad_SecurityModeInsufficient`), the server's ApplicationUri in the certificate. Thumbprints are SHA-1 in hexadecimal; case, colons and spaces do not matter. A server refuses to delete a certificate its endpoints use (`Bad_InvalidState`).

### Certificates from a GDS (Pull)

```sh
# A session at the GDS over an encrypted channel: DiscoveryAdmin registers, CertificateAuthorityAdmin
# issues; an application may also manage its own record and certificates in its own session
GDS=(-e opc.tcp://gds:58810 --security-policy Basic256Sha256 --security-mode SignAndEncrypt
     --cert client.pem --key client.key --trusted-cert gds.pem
     --auth username --username gdsadmin --password-file gdsadmin.txt)

# One step: register (or find) the application, request a certificate, wait for the approval,
# write certificate, private key and trust list
opcuactl gds pull enroll "${GDS[@]}" --uri urn:plant:line4 --name "Line 4" --type client \
    --new-key ecc-p256 --cert-type ecc-p256 --cert-out line4.pem --trust-out ./pki --yes

# The application directory
opcuactl gds pull register "${GDS[@]}" --uri urn:plant:line4 --name "en:Line 4" --discovery-url opc.tcp://line4:4840 --capability DA --yes
opcuactl gds pull find "${GDS[@]}" urn:plant:line4
opcuactl gds pull query "${GDS[@]}" --type server
opcuactl gds pull query-servers "${GDS[@]}" --capability DA
opcuactl gds pull update "${GDS[@]}" "ns=2;g=5f0c..." --discovery-url opc.tcp://line4.plant:4840 --yes

# Step by step: a request (from a CSR, a private key, or a key pair the GDS generates), then collect it
ID=$(opcuactl gds pull request "${GDS[@]}" "ns=2;g=5f0c..." --csr line4.csr -q --yes)
opcuactl gds pull finish "${GDS[@]}" "ns=2;g=5f0c..." "$ID" --cert-out line4.pem --yes   # exit 6 while it waits
opcuactl gds pull wait "${GDS[@]}" "ns=2;g=5f0c..." "$ID" --cert-out line4.pem --wait-timeout 1h --yes

# Trust list, renewal, revocation
opcuactl gds pull trustlist "${GDS[@]}" "ns=2;g=5f0c..." --out ./pki
opcuactl gds pull status "${GDS[@]}" "ns=2;g=5f0c..." --type rsa
opcuactl gds pull revoke "${GDS[@]}" "ns=2;g=5f0c..." line4.pem --yes
opcuactl gds pull check-revocation "${GDS[@]}" line4.pem   # exit 1 when not Good
```

The GDS returns a private key it generated only once: `finish`, `wait` and `enroll` write it next to `--cert-out` with the extension `.key` (mode 0600) unless `--key-out` names the file. A GDS may hold a request for an administrator; `finish` then exits with 6 (`Bad_NothingToDo`, waits for approval), `wait` and `enroll` poll (`--poll`, `--wait-timeout`). A go-opcua GDS from v1.50.0 holds the first certificate of every application for an administrator, also with AutoApprove, which approves only the renewal of a certificate an administrator approved before: plan for the wait.

### Historical Data

```sh
# Read historical values (raw mode, default)
opcuactl history value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z

# Read modified historical values
opcuactl history value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z --mode modified

# Read processed (aggregated) historical values
opcuactl history value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z \
  --mode processed --interval 1h --aggregate average

# Read historical values at specific timestamps
opcuactl history value -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --mode attime --at 2026-03-10T12:00:00Z --at 2026-03-10T13:00:00Z

# Read historical events of an event notifier (EventId, EventType, SourceName, Time, Message, Severity)
opcuactl history event -e opc.tcp://localhost:4840 -n "ns=1;s=Demo" \
  --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z

# Alarms of Severity 500 and more, newest first, with condition fields, in pages of 100
opcuactl history event -e opc.tcp://localhost:4840 -n "ns=1;s=Demo" \
  --start 2026-03-11T00:00:00Z --end 2026-03-10T00:00:00Z \
  --of-type AlarmConditionType --severity-min 500 \
  --select EventId --select Time --select ConditionId --select ActiveState/Id --num-values 100

# The last 10 events before a time
opcuactl history event -e opc.tcp://localhost:4840 -n "ns=1;s=Demo" --end 2026-03-11T00:00:00Z --max-events 10

# Insert an event, correct it, delete it (the notifier needs HistoryWrite)
opcuactl history update-events -e opc.tcp://localhost:4840 -n "ns=1;s=Demo" --yes \
  --event '{"EventId":"0x0a01","Time":"2026-03-10T08:00:00Z","Message":"shift handover","Severity":100}'
opcuactl history update-events -e opc.tcp://localhost:4840 -n "ns=1;s=Demo" --yes --mode replace \
  --event '{"EventId":"0x0a01","Message":"shift handover, line 2","Severity":200}'
opcuactl history delete-events -e opc.tcp://localhost:4840 -n "ns=1;s=Demo" --event-id 0x0a01 --yes

# Backfill two samples, correct one, delete a range (the variable needs HistoryWrite)
opcuactl history update-values -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Sine" --yes \
  --sample 2026-03-10T08:00:00Z=0.25 --sample 2026-03-10T08:01:00Z=0.5
opcuactl history update-values -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Sine" --yes --mode replace \
  --sample 2026-03-10T08:01:00Z=0.55
opcuactl history delete-values -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Sine" --yes \
  --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z

# Annotations: what operators noted in the history of a variable
opcuactl history annotations -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Sine" \
  --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z
opcuactl history annotate -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Sine" --at 2026-03-10T08:00:00Z \
  --message "sensor replaced" --yes

# What history the server keeps, its aggregate functions, and the configuration of one node
opcuactl history capabilities -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Sine"
```

`history event` reads with ReadEventDetails (Part 11 §6.5.2): `--start` after `--end` reads backward (newest first); one of them is enough with `--num-values` or `--max-events`. `--select` takes BrowsePaths (`AckedState/Id`, `2:Temperature`) and `ConditionId`; EventIds print in base64. `--of-type`, `--severity-min` and `--severity-max` build the WhereClause, combined with And. `--num-values` is the page size: opcuactl follows the continuation points until the history is read, `--max-events` events were returned or, with `--continuation single`, after one page, and releases the continuation point it leaves. A Bad status of the node (unknown node, no event history) exits 6; an empty range is success.

`history update-events` (UpdateEventDetails, Part 11 §6.9.4) takes events as JSON objects (`--event`, repeatable, or `--events-file`, `-` for stdin) with `--mode insert|replace|update`: EventId in base64 or 0x hex (insert and update make one when missing and print it), EventType and SourceNode as NodeIds, Time in RFC 3339 (default now), Message, SourceName, Severity, and any other field as a string, boolean, number or OPC UA JSON Variant (`{"UaType":7,"Value":42}`). `history delete-events` (DeleteEventDetails, §6.9.7) takes `--event-id` (repeatable); an unknown EventId is `Bad_NoData`. Both print the result of each event, ask before changing anything (`--yes` does not ask and is required without a terminal, `--dry-run` only prints) and exit 7 when some events failed, 6 when all did.

`update-events` with `replace` keeps the fields that are not given (§6.9.4.3); `insert` and `update` fill in the fields an event needs: ReceiveTime (the Time), SourceNode (`--node`), Severity 1, and a null SourceName or Message, for which the server chooses the value (§6.9.4.2).

`history update-values` (UpdateDataDetails, Part 11 §6.9.2) takes samples as `--sample TIME=VALUE` (repeatable; TIME in RFC 3339 or `now`, VALUE converted with `--type` as `write value` does, default double) or `--samples-file` (a JSON array of `{"time": ..., "value": ...}`, `-` for stdin) with `--mode insert|replace|update`. `history delete-values` deletes a range (`--start`, `--end`; DeleteRawModifiedDetails, §6.9.5; `--modified` the modified values of the range) or the samples at `--at` times (DeleteAtTimeDetails, §6.9.6). They print the result of each sample, ask in the same way (`--yes`, `--dry-run`) and exit 7 when some failed, 6 when all did.

`--aggregate` of `history value --mode processed` and `export values` takes every standard aggregate (`average`, `min`, `max`, `count`, `timeaverage`, `total`, `range`, `delta`, `start`, `end`, `durationgood`, `percentgood`, `worstquality`, …; see `history value --help`) or the NodeId of an aggregate function of the server. The server calculates with its own configuration unless `--treat-uncertain-as-bad`, `--percent-data-bad`, `--percent-data-good` or `--sloped-extrapolation` give another (Part 13 §4.2.1.2). `--mode modified` shows when, how and by whom each value was modified.

### Export

```sh
# Export node metadata as JSON
opcuactl export nodes -e opc.tcp://localhost:4840 --depth 3 -f json

# Export nodes with extended attributes to a file
opcuactl export nodes -e opc.tcp://localhost:4840 --depth 3 -f json --include-attrs --output nodes.json

# Export current value snapshots
opcuactl export values -e opc.tcp://localhost:4840 -n i=2258 -n "ns=2;s=Temperature"

# Export values for nodes listed in a file
opcuactl export values -e opc.tcp://localhost:4840 --nodes-file nodes.txt --output values.csv -f csv

# Export historical values for nodes in a subtree
opcuactl export values -e opc.tcp://localhost:4840 --start-node "ns=2;i=1" --depth 2 \
  --history --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z

# Export processed history
opcuactl export values -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --history --mode processed --interval 1h --aggregate average \
  --start 2026-03-10T00:00:00Z --end 2026-03-11T00:00:00Z

# Export at-time history (same modes as `history value`)
opcuactl export values -e opc.tcp://localhost:4840 -n "ns=2;s=Temperature" \
  --history --mode attime \
  --at 2026-03-10T12:00:00Z --at 2026-03-10T13:00:00Z
```

### Searching

```sh
# Find nodes by display name (substring)
opcuactl find node -e opc.tcp://localhost:4840 --display-name Temperature

# Find nodes by regex pattern
opcuactl find node -e opc.tcp://localhost:4840 --name "Temp.*" --regex --limit 10

# Find nodes by data type
opcuactl find type -e opc.tcp://localhost:4840 --data-type Double

# List all namespaces
opcuactl find namespace -e opc.tcp://localhost:4840

# Search namespaces by URI
opcuactl find namespace -e opc.tcp://localhost:4840 --filter example.org
```

### PubSub

```sh
# Everything that arrives on a UDP multicast group (UADP), one line per DataSetMessage
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840 --interface eth0

# Name the fields: UADP carries no names (and with RawData no types)
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840 --field Temperature:Double --field Time:DateTime

# ... or take the DataSetMetaData from the publishing server's PublishedDataSet
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840 -e opc.tcp://plc:4840 --metadata-node "ns=2;i=175"

# One publisher, one writer, as JSON Lines
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840 --publisher-id 2234 --writer-id 1 --jsonl

# JSON (or UADP) through an MQTT broker; announced ua-metadata is used automatically
opcuactl pubsub subscribe --url mqtt://broker:1883 --topic 'plant/#' --show-metadata

# Secured UADP: keys of SecurityGroup sg1 from the Security Key Service (SignAndEncrypt session)
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840 --security-group sg1 --message-security sign-and-encrypt \
  -e opc.tcp://sks:4840 --security-policy Basic256Sha256 --security-mode SignAndEncrypt --trusted-cert sks.der \
  --cert client.pem --key client.key --auth username --username subscriber --password-file subscriber.txt

# Publish a test DataSet: 10 messages, one every 500 ms
opcuactl pubsub publish --url opc.udp://224.0.0.22:4840 --publisher-id 2234 --writer-group-id 100 --writer-id 1 \
  --field Counter:UInt32=42 --field Temp:Double=21.5 --count 10 --interval 500ms

# JSON over MQTT, with a retained ua-metadata message first
opcuactl pubsub publish --url mqtt://broker:1883 --topic plant/line1 --encoding json \
  --field Temp:Double=21.5 --metadata-topic plant/line1/meta

# MQTT 5.0 with QoS 1 and broker credentials: content type, UAMessageType and user properties are shown
OPCUACTL_BROKER_PASSWORD="$(cat broker.txt)" opcuactl pubsub subscribe --url mqtts://broker:8883 --mqtt-version 5.0 --qos 1 \
  --broker-username plant --topic 'plant/#'

# AMQP 1.0: a RabbitMQ queue (vhost via connection-hostname) and an Artemis anycast queue
opcuactl pubsub subscribe --url amqp://rabbit:5672 --topic /queues/plant --transport-property connection-hostname=vhost:plant
opcuactl pubsub publish --url amqp://artemis:5672 --topic plant.line1 --encoding json --field Temp:Double=21.5 \
  --transport-property target-capabilities=queue

# Raw Ethernet (UADP; needs root or CAP_NET_RAW)
sudo opcuactl pubsub subscribe --url opc.eth://01-00-5E-00-00-01 --interface eth0

# NetworkMessages above 512 bytes are sent as chunks; subscribe reassembles them
opcuactl pubsub publish --url opc.udp://224.0.0.22:4840 --field "Readings:String=$(seq -s, 1 500)" --max-message-size 512

# UADP discovery: who publishes here, and the DataSetMetaData of writer 1 of publisher 2234
opcuactl pubsub discover --url opc.udp://224.0.0.22:4840
opcuactl pubsub discover --url opc.udp://224.0.0.22:4840 --probe metadata,writers --publisher-id 2234 --writer-id 1
# A publisher that answers probes and announces its metadata every 10 s; a subscriber that probes for it
opcuactl pubsub publish --url opc.udp://224.0.0.22:4840 --field Temp:Double=21.5 --count 0 --answer-probes --announce-interval 10s
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840 --probe

# PubSub Actions: a test Responder that echoes two inputs, and a call through the same MQTT broker
opcuactl pubsub respond --url mqtt://broker:1883 --input A:Int32 --input B:Int32
opcuactl pubsub call --url mqtt://broker:1883 --input A:Int32=2 --input B:Int32=3 --output A:Int32 --output B:Int32 --yes
# ... over UDP: the Requestor listens on --url, the request goes to the Responder's address
opcuactl pubsub call --url opc.udp://10.0.0.5:4841 --request-address opc.udp://10.0.0.9:4840 --input Speed:Double=1450 \
  --resend-interval 200ms --format json --yes

# Diagnostics counters (Part 14 §9.1.11) every 10 s and on exit
opcuactl pubsub subscribe --url opc.udp://224.0.0.22:4840 --diagnostics-interval 10s --diagnostics-level advanced

# Decode a captured message (raw bytes, hex or base64; UADP or JSON); chunks as separate files
opcuactl pubsub decode capture.hex --field Counter:UInt32 --field Temp:Double
opcuactl pubsub decode chunk1.bin chunk2.bin chunk3.bin

# Keys of a SecurityGroup; --show-keys --format json writes a --keys-file
opcuactl pubsub sks get-keys -e opc.tcp://sks:4840 --security-group sg1 --future-keys 2 \
  --security-policy Basic256Sha256 --security-mode SignAndEncrypt --trusted-cert sks.der --cert client.pem --key client.key \
  --auth username --username subscriber --password-file subscriber.txt --show-keys --format json > keys.json

# The PubSub configuration of a server, and changing it
opcuactl pubsub config show -e opc.tcp://localhost:4840
opcuactl pubsub config add-connection -e opc.tcp://localhost:4840 --name Diag --url opc.udp://224.0.0.22:4840 --publisher-id 2234 --yes
opcuactl pubsub config add-dataset -e opc.tcp://localhost:4840 --name Diag --var Temperature="ns=1;s=Temperature" --yes
opcuactl pubsub config add-writer-group -e opc.tcp://localhost:4840 --connection "ns=2;i=166" --name DiagGroup --writer-group-id 100 --interval 500ms --yes
opcuactl pubsub config add-writer -e opc.tcp://localhost:4840 --group "ns=2;i=179" --name DiagWriter --writer-id 1 --dataset Diag --yes
opcuactl pubsub config disable -e opc.tcp://localhost:4840 --node "ns=2;i=179" --yes
opcuactl pubsub config remove connection -e opc.tcp://localhost:4840 --node "ns=2;i=166" --yes
opcuactl pubsub config add-connection -e opc.tcp://localhost:4840 --name Broker --url mqtt://broker:1883 --mqtt-version 5.0 --encoding json --yes
opcuactl pubsub config diagnostics -e opc.tcp://localhost:4840 --node "ns=2;i=179"
opcuactl pubsub config add-action -e opc.tcp://localhost:4840 --security-mode SignAndEncrypt --security-policy Basic256Sha256 --cert client.pem --key client.key --trusted-cert server.der --name Calc --request A:Int32 --request B:Int32 --response Sum:Int32 --target 1:Add --yes
opcuactl pubsub config reserve-ids -e opc.tcp://localhost:4840 --url mqtt://broker:1883 --writer-groups 1 --writers 1
opcuactl pubsub config export -e opc.tcp://localhost:4840 --security-mode SignAndEncrypt --security-policy Basic256Sha256 --cert client.pem --key client.key --trusted-cert server.der --out pubsub.json
opcuactl pubsub config import pubsub.json -e opc.tcp://localhost:4840 --security-mode SignAndEncrypt --security-policy Basic256Sha256 --cert client.pem --key client.key --trusted-cert server.der --mode update --dry-run
opcuactl pubsub config import pubsub.json -e opc.tcp://localhost:4840 --security-mode SignAndEncrypt --security-policy Basic256Sha256 --cert client.pem --key client.key --trusted-cert server.der --mode update --yes
```

See [PubSub](#pubsub) for the flags and how security works.

## Global Flags

Every networked command supports these connection and output flags:

| Flag | Env Variable | Description |
|------|-------------|-------------|
| `-e, --endpoint` | `OPCUACTL_ENDPOINT` | OPC UA server endpoint: `opc.tcp://host:4840`, `opc.wss://host:port` or `opc.https://host:port` (see [HTTPS and WebSocket](#https-and-websocket)) |
| `--security-policy` | `OPCUACTL_SECURITY_POLICY` | Security policy (`None`, `Basic256Sha256`, `ECC_nistP256`, …, or `auto`; see [Security](#security)) |
| `--security-mode` | `OPCUACTL_SECURITY_MODE` | Security mode (`None`, `Sign`, `SignAndEncrypt`, or `auto`) |
| `--auth` | `OPCUACTL_AUTH` | Auth mode (`anonymous`, `username`, `certificate`, `issued`) |
| `--username` | `OPCUACTL_USERNAME` | Username for username auth |
| `--password` | `OPCUACTL_PASSWORD` | Password for username auth (visible in the process list) |
| `--password-file` | `OPCUACTL_PASSWORD_FILE` | File with the password for username auth, `-` for stdin |
| `--auth-policy-id` | `OPCUACTL_AUTH_POLICY_ID` | User token PolicyId (usually set via security `auto`) |
| `--token` | `OPCUACTL_TOKEN` | Issued token (raw or base64) for `--auth issued` |
| `--token-file` | `OPCUACTL_TOKEN_FILE` | Issued token file for `--auth issued`, read again for each session |
| `--cert` | `OPCUACTL_CERT` | Client certificate file (RSA, ECDSA incl. Brainpool, Ed25519 or Ed448; channel and/or certificate auth) |
| `--key` | `OPCUACTL_KEY` | Client private key file |
| `--server-cert` | `OPCUACTL_SERVER_CERT` | Server certificate file (overrides endpoint cert; skips the endpoint lookup for an explicit policy) |
| `--cert-issuer` | — | CA certificate to send after `--cert` (repeatable), for servers that do not have it |
| `--create-cert` | — | Create `--cert` and `--key`, a self-signed certificate and its RSA key, when neither file exists |
| `--trusted-cert` | `OPCUACTL_TRUSTED_CERT` | Trusted CA / self-signed cert (repeatable; env is CSV) |
| `--trust-list` | `OPCUACTL_TRUST_LIST` | Trust list: a directory with `trusted/certs`, `trusted/crl`, `issuer/certs`, `issuer/crl` (see [Trust](#trust)) |
| `--issuer-cert` | `OPCUACTL_ISSUER_CERT` | CA certificate (or certificate and CRL) that completes chains without being trusted (repeatable; env is CSV) |
| `--crl` | `OPCUACTL_CRL` | Certificate revocation list of a CA (repeatable; env is CSV) |
| `--suppress-revocation-unknown`, `--suppress-issuer-revocation-unknown` | — | Accept a server (CA) certificate whose CA has no current CRL |
| `--on-untrusted` | — | A valid certificate that is not trusted: `reject` (default), `ask` on a terminal, `accept-valid` (INSECURE) |
| `--allow-obsolete-policy` | `OPCUACTL_ALLOW_OBSOLETE_POLICY` | Allow `Basic128Rsa15` or `Basic256` (repeatable; see [Security policies](#security-policies)) |
| `--insecure-skip-verify` | — | Skip server certificate verification (INSECURE) |
| `--tls-ca` | `OPCUACTL_TLS_CA` | `opc.wss` / `opc.https`: PEM file with the roots the server's TLS certificate is verified against (default: the system roots) |
| `--tls-cert` / `--tls-key` | `OPCUACTL_TLS_CERT` / `OPCUACTL_TLS_KEY` | `opc.wss` / `opc.https`: client TLS certificate and key (PEM) for mutual TLS |
| `--tls-insecure-skip-verify` | `OPCUACTL_TLS_INSECURE_SKIP_VERIFY` | `opc.wss` / `opc.https`: do not verify the server's TLS certificate (INSECURE, development only; warns on stderr) |
| `--transport` | `OPCUACTL_TRANSPORT` | Transport mapping: `tcp`, `wss`, `https` (UA Binary, the default for the scheme of `--endpoint`), `wss-uajson` or `https-uajson` (UA JSON, see [UA JSON](#ua-json-wss-uajson-https-uajson)) or a transport profile URI |
| `--json-content-type` | `OPCUACTL_JSON_CONTENT_TYPE` | https-uajson: Content-Type of the requests, `standard` (`application/json`, default) or `legacy` (`application/opcua+uajson`, for UA-.NETStandard) |
| `--return-diagnostics` | `OPCUACTL_RETURN_DIAGNOSTICS` | Ask for DiagnosticInfos (`none`, `service`, `operation`, `all` or a mask) and print them on failures (see [Server Diagnostics](#server-diagnostics)) |
| `--reverse-listen` | `OPCUACTL_REVERSE_LISTEN` | Reverse connect: listen on `host:port` and wait for the server to connect |
| `--reverse-server-uri` | `OPCUACTL_REVERSE_SERVER_URI` | Reverse connect: only accept the server announcing this ApplicationUri |
| `--locale` | `OPCUACTL_LOCALE` | Locales for the texts of the server, in order of preference (`de,en`) |
| `--session-timeout` | — | Session timeout to ask for (default: the library's) |
| `--session-keep-alive` | — | How long the session may go without a request before a keep-alive: `auto` (half the session timeout, default), `off` or a duration |
| `--decode-types` | — | Decode structures of types opcuactl does not know with the DataTypeDefinition of the server (costs reads per type) |
| `--timeout` | `OPCUACTL_TIMEOUT` | Dial / request / connect timeout, and how long to wait for a reverse connection (default: `10s`) |
| `--namespace` | `OPCUACTL_NAMESPACE` | Default namespace index for node IDs |
| `-f, --format` | `OPCUACTL_FORMAT` | Output format: `table`, `json`, `yaml`, `csv`, `jsonl` |
| `--pretty` | — | Pretty-print JSON / YAML output |
| `-v, --verbose` | — | Verbose diagnostics on stderr (plain lines; only errors have the `Error:` prefix) |
| `-q, --quiet` | — | Emit only the primary value (scripting) |

## Output Formats

| Format | Description |
|--------|-------------|
| `table` | Human-readable tabular output (default) |
| `json` | Stable JSON for scripts and automation |
| `yaml` | YAML output |
| `csv` | Comma-separated values: a header row, then a row per item; a nested structure or array is a cell holding its JSON |
| `jsonl` | Newline-delimited JSON |

All data goes to stdout, all errors go to stderr.

Text output escapes the control characters in strings from the server or the network: `table` output, `--quiet`, the lines of `monitor`, `alarms watch` and `pubsub`, and the messages on stderr show C0 and C1 control characters (TAB, CR and LF included), DEL, the bidirectional embeddings, overrides and isolates and bytes that are not UTF-8 as `\x1b`, `\t`, `\r`, `\n`, `\u009b`, `\u202e`. A value stays on its line, and the terminal shows it instead of acting on it. `json`, `jsonl`, `yaml` and `csv` keep the value as it is: use `-f json` for the raw value.

In `table` output (and `--quiet`), values are printed as `json` prints them: arrays as comma-separated elements, a ByteString in base64, a DateTime in RFC 3339, a StatusCode by its name, a NodeId, QualifiedName or LocalizedText by its text. An ExtensionObject is the name of its decoded type and its fields as JSON, e.g. `ServerStatusDataType {"StartTime":"2026-10-26T10:00:00Z",...,"BuildInfo":{"ProductName":"opcuactl",...}}`; one whose type opcuactl cannot decode is `ExtensionObject{TypeId: ns=2;i=5001, binary, 24 bytes}`.

## Confirmation of Changes

Every command that changes a server asks on a terminal before it connects, and needs `--yes` without one (in a script, a pipe, cron or CI). Without a terminal and without `--yes` it sends nothing and exits 13. Any answer but yes on the terminal sends nothing either, prints `Cancelled.` and exits 0; Ctrl+C at the question exits 130.

| Commands | That ask |
|---|---|
| `write` | `value`, `attr` (not with `--dry-run`) |
| `call method` | always, since opcuactl cannot know what a method does (not with `--introspect`) |
| `alarms` | `ack`, `confirm`, `comment`, `enable`, `disable`, `shelve`, `unshelve`, `suppress`, `unsuppress`, `remove-from-service`, `place-in-service`, `silence`, `reset`, `respond`, `metrics reset` |
| `history` | `update-events`, `delete-events`, `update-values`, `delete-values` (not with `--dry-run`), `annotate`, `delete-annotations` |
| `nodes`, `roles`, `file` | `nodes add`, `delete`, `add-ref`, `delete-ref`; `roles add`, `remove`, `grant`, `revoke`, `set`; `file put`, `mkdir`, `mv`, `rm` |
| `diagnostics`, `discover` | `diagnostics enable`, `disable`, `request-state`; `discover register` |
| `gds` | `trustlist add`, `remove`, `set`; `csr --regenerate`; `update-cert`, `self-signed`, `delete-cert`, `reset`, `apply`, `cancel`; `keycredential create`, `update`, `delete` |
| `gds pull` | `register`, `update`, `unregister`, `request`, `finish`, `wait`, `revoke`, `enroll` |
| `fx` | `connect` (not for a request that only verifies), `close`; `cm process`, `edit`, `import`; `vars set`, `clear` |
| `pubsub` | `call`; `config add-*`, `remove`, `enable`, `disable`, `import` and `diagnostics --reset`; `sks add-group`, `add-folder`, `remove-group`, `remove-folder`, `invalidate-keys`, `force-rotation`, `set-keys` |

Reads, subscriptions, files on this computer, `serve`, `pubsub publish` and `pubsub respond` (opcuactl itself is the Publisher or Responder) and `pubsub config reserve-ids` (the reservation ends with the session) do not ask.

## Exit Codes

| Code | Meaning |
|------|---------|
| `0` | Success |
| `1` | A finding: `gds pull check-revocation` (the certificate is not valid), `fx inspect --check`, `pubsub config import --validate` / `--dry-run` (see [docs/exitcodes.md](docs/exitcodes.md)) |
| `2` | Usage or validation error |
| `3` | Input file that cannot be read |
| `4` | Connection or transport failure, also a connection lost during a service, `monitor` or `alarms watch`, a subscription of `monitor` or `alarms watch` that the server ends or transfers or whose output does not keep up (delivery failed), a server that announces its shutdown to `monitor server`, and a server whose CreateSession endpoints differ from its GetEndpoints answer (`BadSecurityChecksFailed`) |
| `5` | Timeout |
| `6` | OPC UA service or status-code failure, also a response with another number of results than the request asked for |
| `7` | Partial success (batch/export operations, `history update-events` / `delete-events` with some failed events, a recursive walk that reached `--max-nodes`) |
| `8` | Service not supported by the server |
| `9` | Permission: `Bad_UserAccessDenied`, or the operating system refused |
| `13` | A change of a server without `--yes` where there is no terminal to ask on: nothing was sent |
| `130` | Interrupted by SIGINT or SIGTERM before a result |

The table follows the organisation table; [docs/exitcodes.md](docs/exitcodes.md) has the mapping from older versions. `OPCUACTL_FORMAT` sets the default of `--format`; `OPCUACTL_OUTPUT_FORMAT` is accepted too.

## Security

`opcuactl` supports the same client authN/Z options as [go-opcua](https://github.com/otfabric/go-opcua) so you can reach as many servers as possible.

| Concern | How to set it |
|---------|----------------|
| User identity | `--auth anonymous\|username\|certificate\|issued` |
| Channel crypto | `--security-policy` / `--security-mode` (`auto`, or a policy and mode). No message security needs `--insecure-no-security` or `OPCUACTL_INSECURE_NO_SECURITY=true`; otherwise opcuactl refuses to connect over opc.tcp. Discovery (`discover`, `GetEndpoints`) and `opc.wss` / `opc.https` need no opt-in |
| Who opens the connection | the client by default; the server with `--reverse-listen` ([reverse connect](#reverse-connect)) |
| Transport | the scheme of `--endpoint`: `opc.tcp`, `opc.wss` or `opc.https` ([HTTPS and WebSocket](#https-and-websocket)); `--transport wss-uajson\|https-uajson` for UA JSON ([UA JSON](#ua-json-wss-uajson-https-uajson)) |
| TLS (`opc.wss` / `opc.https`) | `--tls-ca`, `--tls-cert` + `--tls-key` (mutual TLS), or `--tls-insecure-skip-verify` (dev only) |
| Client application cert | `--cert` + `--key` (required for Sign / SignAndEncrypt) |
| Trust the server | `--trusted-cert` (repeatable) is the trust list: only those certificates are trusted, not the system CA pool. A secure channel needs it, or `--insecure-skip-verify` (dev only). `--server-cert` names the certificate to encrypt to and adds no trust. `--trust-list`, `--issuer-cert` and `--crl` add issuers and revocation lists ([Trust](#trust)) |
| User token PolicyId | usually filled by `auto`; override with `--auth-policy-id` if needed |

### Trust

`--trusted-cert` alone trusts the certificates it names, as CAs or servers; no revocation is checked. With a trust list (`--trust-list`, `--issuer-cert` or `--crl`) go-opcua also checks the chain up to the root and its revocation (Part 4 §6.1.3): every CA of the chain must be there, and **every CA needs a current CRL**. Without one the connection is refused and the message names the flag that accepts it: `--suppress-revocation-unknown` for the CA of the server, `--suppress-issuer-revocation-unknown` for the CAs above it. A certificate a CRL revokes is refused in any case.

```sh
# The trust list of the plant: the layout that gds trustlist get --out and gds pull --trust-out write
opcuactl get server -e opc.tcp://plc:4840 --security-policy auto --security-mode auto \
  --cert client.pem --key client.key --trust-list ./pki

# The same from single files
opcuactl get server -e opc.tcp://plc:4840 --security-policy auto --security-mode auto \
  --cert client.pem --key client.key --trusted-cert line-ca.pem --crl line-ca.crl --issuer-cert root.pem --crl root.crl

# An unknown server: look at its certificate, then decide, for this run only
opcuactl get server -e opc.tcp://plc:4840 --security-policy auto --security-mode auto \
  --cert client.pem --key client.key --trust-list ./pki --on-untrusted ask
```

`--on-untrusted ask` prints subject, issuer, ApplicationUri, validity and thumbprints and asks once; it needs a terminal (exit 2 without one). The answer must come within `--timeout` (default 10s); otherwise the certificate is refused and opcuactl exits 5. Raise `--timeout` when you need longer. Only a certificate that is valid in every other way gets that far. `accept-valid` accepts them without asking, which stops no one who makes a certificate: for laboratories.

`--create-cert` writes a self-signed certificate and its key (mode 0600) where neither file exists, so that a first secure connection needs no openssl; a CA-issued certificate is better for anything that stays. `serve` checks its clients with `--trusted-cert`, `--trust-dir` and the same trust list flags, and refuses every client without them; the clients of a CA then need its CRL.

### Security policies

| Policy | Certificate key | Notes |
|--------|-----------------|-------|
| `Basic256Sha256`, `Aes128Sha256RsaOaep`, `Aes256Sha256RsaPss` | RSA | The widely deployed RSA policies |
| `ECC_nistP256`, `ECC_nistP384` | ECDSA P-256 / P-384 | ECC with ephemeral key agreement (OPC UA 1.05) |
| `ECC_nistP256_AesGcm`, `ECC_nistP256_ChaChaPoly` | ECDSA P-256 | Authenticated encryption (OPC UA 1.05.07) |
| `ECC_curve25519` | Ed25519 | Curve25519 key agreement, ChaCha20-Poly1305 |
| `ECC_brainpoolP256r1`, `ECC_brainpoolP384r1` | ECDSA brainpoolP256r1 / P384r1 | Brainpool curves; the Go implementation is not constant time, so prefer the NIST policies where the server offers them |
| `ECC_curve448` | Ed448 | Curve448 key agreement, ChaCha20-Poly1305 |
| `Basic128Rsa15`, `Basic256` | RSA | Obsolete (SHA-1); only for legacy servers, with `--allow-obsolete-policy` naming the policy. `auto` does not choose one |

The key type of `--cert` decides which policies you can use: an RSA certificate cannot open an ECC channel and the other way round. `auto`, and `discover endpoints --best --cert …`, therefore only consider endpoints that fit your certificate — a server that offers both gets an ECC channel from a client with an ECC certificate and an RSA channel otherwise. With an explicit policy the server certificate is taken from the matching endpoint (or from `--server-cert`).

In the security mode `Sign`, `ECC_nistP256`, `ECC_nistP384`, `ECC_brainpoolP256r1` and `ECC_brainpoolP384r1` derive only the signing keys, as OPC UA Part 6 §6.8.1 asks (since opcuactl v0.19.0; open62541 v1.5.10 does the same). Servers that still derive the longer key material of v1.5.9 and earlier refuse such a channel: use `SignAndEncrypt` with them, or `--ecc-sign-legacy-key-length` (also a flag of `serve`).

**Recommended production pattern:** set `--security-policy auto --security-mode auto`, provide a client cert/key, and trust the server CA with `--trusted-cert`. `auto` discovers endpoints, picks the best match, and applies channel settings, remote certificate, and user-token PolicyId for you. The endpoints come from GetEndpoints, which the server answers without security; over the secured channel opcuactl compares that list with the endpoints of CreateSession and refuses a server whose two lists differ before it activates a session, so no user token is sent (exit 4, `BadSecurityChecksFailed`). An explicit `--security-policy` without `--server-cert` selects from the same list and is compared the same way. A server that answers the two differently, for example because it lists the endpoints of a URL and `--endpoint` names it with another letter case or a trailing slash, is reached with `--security-policy`, `--security-mode` and `--server-cert`, which do not use GetEndpoints.

```sh
# 1) Inspect what the server offers
opcuactl discover endpoints -e opc.tcp://host:4840 --best -v

# 2) Username over auto-selected secure endpoint
opcuactl get value -e opc.tcp://host:4840 -n i=2258 \
  --auth username --username operator --password-file operator.txt \
  --security-policy auto --security-mode auto \
  --cert client.pem --key client.key \
  --trusted-cert server-ca.pem

# Explicit policy/mode (skip auto) — keep username off None/None channels
opcuactl get value -e opc.tcp://host:4840 -n i=2258 \
  --auth username --username operator --password-file operator.txt \
  --security-policy Basic256Sha256 --security-mode SignAndEncrypt \
  --cert client.pem --key client.key \
  --trusted-cert server.der

# ECC: an ECDSA P-256 certificate over an authenticated-encryption policy
opcuactl get value -e opc.tcp://host:4840 -n i=2258 \
  --security-policy ECC_nistP256_AesGcm --security-mode SignAndEncrypt \
  --cert client-ecc.pem --key client-ecc.key \
  --trusted-cert server-ca.pem

# X.509 user identity (same cert used for channel + user token)
opcuactl get value -e opc.tcp://host:4840 -n i=2258 \
  --auth certificate --cert client.pem --key client.key \
  --security-policy auto --security-mode auto \
  --trusted-cert server-ca.pem

# Issued token (JWT / SAML / opaque — format depends on the server policy)
opcuactl get value -e opc.tcp://host:4840 -n i=2258 \
  --auth issued --token-file ./token.jwt \
  --security-policy auto --security-mode auto \
  --cert client.pem --key client.key \
  --trusted-cert server-ca.pem
```

`--trusted-cert` takes the server certificate (`server.der`) or the CA certificate that issued it (`server-ca.pem`). Get it from the operator of the server, or from the server itself (`opcuactl serve --cert-out`, a GDS trust list with `gds trustlist get`). `opcuactl discover endpoints -v` shows the SHA-1 thumbprint of the certificate of each endpoint: compare it with the one the operator gives you. Without a matching `--trusted-cert` the connection fails with exit 4 and `server certificate not trusted`, naming that thumbprint; `--on-untrusted ask` shows the certificate and asks instead.

Keep secrets off the command line, where the process list and the shell history show them: `--password-file` (`-` reads stdin), `--token-file`, `--pfx-password-file` and `--key-password-file` read them from a file, and the environment variables `OPCUACTL_PASSWORD`, `OPCUACTL_TOKEN`, `OPCUACTL_PFX_PASSWORD`, `OPCUACTL_KEY_PASSWORD` and `OPCUACTL_BROKER_PASSWORD` hold them (`OPCUACTL_PASSWORD_FILE`, `OPCUACTL_PFX_PASSWORD_FILE` and `OPCUACTL_KEY_PASSWORD_FILE` name a file). The command line wins over the environment. `--password`, `--token`, `--pfx-password`, `--key-password` and `--broker-password` still take the secret itself, visible to other users of the machine. See [RECIPES.md](RECIPES.md) for copy-paste `CONN=(...)` blocks.

### HTTPS and WebSocket

Besides `opc.tcp`, opcuactl connects to `opc.wss://` endpoints (OPC UA Secure Conversation over a TLS WebSocket, Part 6 §7.5, transport profile wss-uasc-uabinary) and `opc.https://` endpoints (UA Binary requests as HTTPS POSTs, Part 6 §7.4, https-uabinary). The scheme of `--endpoint` picks the transport; every command works over it, subscriptions included (over HTTPS a Publish is a long poll).

TLS is separate from the OPC UA security: the server's TLS certificate is verified against `--tls-ca` (or the system roots) and the host name of the URL, while `--cert`, `--key` and `--trusted-cert` remain the application instance certificates of the secure channel and session. `--tls-cert` / `--tls-key` present a client TLS certificate to servers that require mutual TLS.

```sh
# Endpoints of a WebSocket listener; the TRANSPORT column shows opc.tcp, opc.wss or opc.https
opcuactl discover endpoints -e opc.wss://plc.example:4843 --tls-ca ./pki/tls-ca.pem

# Read over HTTPS: TLS protects the connection, the None endpoint is usual there
opcuactl get value -e opc.https://plc.example:4443 -n i=2258 --tls-ca ./pki/tls-ca.pem \
  --auth username --username operator --password-file operator.txt

# Secure channel over a WebSocket; auto selects among the opc.wss endpoints
opcuactl get value -e opc.wss://plc.example:4843 -n i=2258 --tls-ca ./pki/tls-ca.pem \
  --security-policy auto --security-mode auto --cert client.pem --key client.key --trusted-cert server-ca.pem

# Mutual TLS
opcuactl browse children -e opc.wss://plc.example:4843 --tls-ca ./pki/tls-ca.pem \
  --tls-cert ./pki/tls-client.pem --tls-key ./pki/tls-client.key
```

`--security-policy auto` and `discover endpoints --best` select among the endpoints of the transport the client uses: `--transport`, or else the one of `--endpoint` (`discover endpoints --transport-profile tcp|wss|https|wss-uajson|https-uajson` names another). Over HTTPS there is no secure channel: the policy only signs the session, and the AEAD ECC policies are not offered. `ping` checks the TCP connection first; the TLS handshake is part of its secure stage.

#### UA JSON (wss-uajson, https-uajson)

Both transports also have a UA JSON mapping with a transport profile of its own: every service message is a JSON message (Part 6 §5.4.9) and there is no secure conversation. Over HTTPS (https-uajson, Part 6 §7.4.5) each request is a POST with the Content-Type `application/json`; over a WebSocket (wss-uajson, Part 6 §7.5.2) the sub-protocol is `opcua+uajson`. The URL is the same as for UA Binary, so `--transport` (or `OPCUACTL_TRANSPORT`) selects the mapping; the default stays UA Binary. A server lists its JSON endpoints next to the binary ones; `discover endpoints` shows them as `opc.wss (json)` and `opc.https (json)`.

```sh
# The JSON endpoints of a server
opcuactl discover endpoints -e opc.wss://plc.example:4843 --tls-ca ./pki/tls-ca.pem --transport-profile wss-uajson

# Read and subscribe over wss-uajson (None only: TLS protects it)
opcuactl get value -e opc.wss://plc.example:4843 --transport wss-uajson -n i=2258 --tls-ca ./pki/tls-ca.pem
opcuactl monitor value -e opc.wss://plc.example:4843 --transport wss-uajson -n "ns=2;s=Temp" --tls-ca ./pki/tls-ca.pem

# https-uajson with the session signed by the best https policy
opcuactl get server -e opc.https://plc.example:4443 --transport https-uajson --tls-ca ./pki/tls-ca.pem \
  --security-policy auto --security-mode auto --cert client.pem --key client.key --trusted-cert server-ca.pem

# UA-.NETStandard 2.0.1 takes JSON over HTTPS only as application/opcua+uajson
opcuactl get value -e opc.https://dotnet.example:62540 --transport https-uajson --json-content-type legacy -n i=2258 --tls-ca ./pki/tls-ca.pem
```

- TLS is the only protection. A WebSocket cannot name a security policy, so wss-uajson endpoints are None / None; over https-uajson the policy only decides how the session nonces are signed, as over https-uabinary. `--security-policy auto` selects among the endpoints of `--transport`.
- `--transport` must fit the scheme of `--endpoint` (`wss-uajson` an `opc.wss://` URL, `https-uajson` an `opc.https://` one); a mismatch is a usage error (exit 2). There is no reverse connect over UA JSON.
- NodeIds of other namespaces than 0 go over the wire with their namespace URI (`nsu=`); the commands take and print them as usual.
- go-opcua servers serve UA JSON with `server.EnableUAJSON`; of the other stacks, UA-.NETStandard 2.0.1 implements both mappings.

### Reverse connect

Some servers cannot be reached from where you sit — they are behind a firewall or NAT — but can open connections themselves. With OPC UA reverse connect the server dials the client. Configure the server with the address opcuactl listens on, then add `--reverse-listen` to any command:

```sh
# Wait (up to --timeout) for the server to connect to port 4841, then read
opcuactl get value --reverse-listen 0.0.0.0:4841 --timeout 60s -n i=2258

# Several servers may dial in: name the one you want by its ApplicationUri
opcuactl get value --reverse-listen 0.0.0.0:4841 --timeout 60s -n i=2258 \
  --reverse-server-uri urn:plant1:plc7

# Everything else works unchanged, including discovery and secure channels
opcuactl discover endpoints --reverse-listen 0.0.0.0:4841 --timeout 60s
opcuactl monitor value --reverse-listen 0.0.0.0:4841 --timeout 60s -n "ns=2;s=Temperature" \
  --security-policy auto --security-mode auto --cert client.pem --key client.key --trusted-cert server-ca.pem
```

`--endpoint` is optional with reverse connect: without it opcuactl uses the endpoint URL the server announces; with it the announcement has to match. The announcement itself is not authenticated — anyone who can reach the listener can send one — so use a security mode other than `None` and validate the server certificate when the network is not trusted. `ping` skips its TCP stage, as there is nothing to dial.

## Test Server (serve)

`opcuactl serve` runs an OPC UA server built on [go-opcua](https://github.com/otfabric/go-opcua): to try the commands without a PLC, to give a CI job a server, or to test another client against a known server, over UA Binary and UA JSON. It runs until Ctrl+C or SIGTERM (or for `--duration`), then closes its listeners, secure channels and sessions and exits with 0.

```sh
# Port 4840 with None and Basic256Sha256 endpoints; save the self-signed certificate it makes;
# trust the client certificate client.pem on the secure endpoints
opcuactl serve --insecure-no-security --cert-out server.pem --key-out server.key --trusted-cert client.pem --user operator:secret

# In another terminal: the demo namespace is ns=1
export OPCUACTL_INSECURE_NO_SECURITY=true
opcuactl get value -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Counter"
opcuactl write value -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.Level" --value 90 --type double --yes
opcuactl alarms list -e opc.tcp://localhost:4840
opcuactl call method -e opc.tcp://localhost:4840 --object "ns=1;s=Demo" --method "ns=1;s=Demo.Add" --arg 2 --arg 3 --types int32,int32 --yes
opcuactl get value -e opc.tcp://localhost:4840 -n "ns=1;s=Demo.String" \
  --security-policy Basic256Sha256 --security-mode SignAndEncrypt --cert client.pem --key client.key \
  --trusted-cert server.pem --auth username --username operator --password-file operator.txt

# opc.wss and opc.https next to opc.tcp, with their UA JSON mappings; the RSA certificate serves TLS.
# wss-uajson exists without message security only, so it needs --insecure-no-security
opcuactl serve --wss 0.0.0.0:4843 --https 0.0.0.0:4443 --uajson --insecure-no-security --cert-out server.pem
opcuactl get value -e opc.wss://localhost:4843 --transport wss-uajson --tls-ca server.pem -n "ns=1;s=Demo.Sine"
opcuactl monitor value -e opc.https://localhost:4443 --transport https-uajson --tls-ca server.pem -n "ns=1;s=Demo.Counter"

# Next time the same certificate; only trusted clients; your information model instead of the demo
opcuactl serve --cert server.pem --key server.key --trust-dir ./pki/trusted --no-demo --nodeset machine.NodeSet2.xml

# An isolated test network where any client may connect, as serve did before v0.30.0 (INSECURE)
opcuactl serve --listen 127.0.0.1:4840 --insecure-accept-untrusted-clients

# For scripts: the server as JSON, or just the endpoint URLs
opcuactl serve --listen 127.0.0.1:0 --format json
opcuactl serve --listen 127.0.0.1:0 -q
```

| Flag | Default | Description |
|------|---------|-------------|
| `--listen` | `opc.tcp://0.0.0.0:4840` | opc.tcp address (`opc.tcp://host:port` or `host:port`; port 0 picks a free one) |
| `--hostname` | host of `--listen` | Host of the endpoint URLs; for a wildcard `--listen` the name of the machine |
| `--wss`, `--https` | off | Also listen for `opc.wss` (WebSocket over TLS) and `opc.https` (UA Binary over HTTPS) on `host:port` |
| `--uajson` | off | Serve wss-uajson and https-uajson on those listeners as well; wss-uajson has no message security (TLS protects it) and is offered with `--insecure-no-security` only |
| `--tls-cert`, `--tls-key` | the RSA application certificate | TLS certificate of `opc.wss` / `opc.https` (PEM) |
| `--insecure-no-security` | off | Offer endpoints without message security; needed for `--security-policy None` and adds None to the default policies |
| `--security-policy` | `Basic256Sha256` | Policies to offer (repeatable or comma-separated): `None`, `Basic256Sha256`, `Aes128Sha256RsaOaep`, `Aes256Sha256RsaPss`, `ECC_nistP256`, …, `ECC_curve448` |
| `--security-mode` | `Sign,SignAndEncrypt` | Modes of the policies other than None |
| `--cert`, `--key` | self-signed | Application instance certificate and key (PEM or DER, repeatable; a file may hold several, matched by key) |
| `--cert-out`, `--key-out` | — | Write the application certificates (for clients to trust) and their keys (mode 0600, to reuse with `--cert` / `--key`) |
| `--application-uri` | from `--cert`, else `urn:<hostname>:opcuactl:serve` | ApplicationUri of the server and its self-signed certificates |
| `--trusted-cert`, `--trust-dir` | no client | Trusted client certificates or CAs (files, or a directory of `*.der`, `*.pem`, `*.crt`, `*.cer`); other clients are rejected. The clients of a CA need its current CRL |
| `--trust-list`, `--issuer-cert`, `--crl` | — | Trust list of the clients, as for a connection; `--suppress-revocation-unknown` accepts the clients of a CA without a CRL |
| `--insecure-accept-untrusted-clients` | off | Accept the application certificate of every client, as `serve` did before v0.30.0 (INSECURE); prints a warning; a usage error (exit 2) with `--trusted-cert`, `--trust-dir`, `--trust-list`, `--issuer-cert` or `--crl`, and without a secure `--security-policy` |
| `--allow-obsolete-policy` | — | Allow Basic128Rsa15 or Basic256 for a registration (`--register-with`) |
| `--allow-anonymous` | `true` | Anonymous sessions (`--allow-anonymous=false` requires a user) |
| `--user` | — | `name:password` (repeatable); `OPCUACTL_SERVE_USERS` (comma-separated) when not given |
| `--nodeset` | — | Import a NodeSet2 XML file (repeatable) |
| `--no-demo` | — | Leave out the demo namespace |
| `--sim-interval` | `1s` | Update interval of the simulated values |
| `--log-level` | `error` | Server log on stderr: `debug`, `info`, `warn`, `error`, `off` |
| `--log-clients` | off | A line on stderr for each client connection (with its duration), session (activated, closed and why) and refused request (an untrusted certificate, a wrong password, a token type not offered), whatever `--log-level` |
| `--max-operations` | `32` | Operations of one service call at most, e.g. the nodes of a Read (`BadTooManyOperations`); `0` is no limit |
| `--max-sessions` | `100` | Sessions the server keeps at most, activated or not. One client address (IPv4, or an IPv6 /64) gets an eighth of them, at least 1: 12 of 100. Beyond either limit CreateSession is `BadTooManySessions` (the client exits 4). Several clients on one host, a test bench on 127.0.0.1 for example, need `--max-sessions` of 8 × the sessions they open |
| `--max-subscriptions` | `1024` | Subscriptions of all sessions together at most; the clients of one address have a quarter of them, or `--max-subscriptions-per-session` if that is more, up to half. Beyond, CreateSubscription is `BadTooManySubscriptions` |
| `--max-subscriptions-per-session` | `64` | Subscriptions of one session at most (`BadTooManySubscriptions`) |
| `--lds` | off | Be a Local Discovery Server: accept RegisterServer and RegisterServer2 on secured channels from the registered application, list the registered servers in FindServers |
| `--lds-allow-insecure-registration`, `--lds-skip-server-uri-check` | off | `--lds` lab settings: accept registrations without security, or of another ServerUri than the client certificate's |
| `--register-with` | — | Register with the discovery server at this URL (repeatable), renewed every `--register-interval` (10m), unregistered on stop; `--register-insecure` allows a channel without security |
| `--node-management` | off | Let clients add and delete nodes and references (AddNodes, DeleteNodes, AddReferences, DeleteReferences) outside namespace 0 |
| `--ecc-sign-legacy-key-length` | off | Security mode Sign with ECC_nistP256/P384 or ECC_brainpoolP256r1/P384r1: derive the keys as open62541 v1.5.9 and earlier do |
| `--duration` | until Ctrl+C / SIGTERM | Stop after this time |

The demo namespace `urn:otfabric:opcuactl:demo` (ns=1; the namespaces of `--nodeset` files come after it) has the object `Demo` under Objects with string NodeIds. `Demo` is an event notifier with an event history (EventNotifier SubscribeToEvents, HistoryRead and HistoryWrite): it keeps the last 1000 events reported on it, an event "opcuactl serve started" (Severity 100) and the LevelAlarm transitions, for `history event`, `history update-events` and `history delete-events`.

| Node | Type | |
|------|------|-|
| `Demo.Boolean`, `Demo.Int32`, `Demo.Double`, `Demo.String`, `Demo.DateTime`, `Demo.Int32Array` | Boolean, Int32 (42), Double, String, DateTime, Int32[5] | read-only |
| `Demo.Counter` | UInt32 | counts up every `--sim-interval` (subscriptions) |
| `Demo.Sine` | Double | a sine wave between -1 and 1 over 60 intervals, historized (`history value`); HistoryWrite (`history update-values`, `delete-values`); with annotations (`history annotations`, `annotate`) |
| `Demo.Level` | Double (50) | writable (`--type double`), and its DisplayName and Description (`write attr`) |
| `Demo.LevelAlarm` | ExclusiveLevelAlarmType | on `Demo.Level`: High at 80, HighHigh at 95; acknowledge and shelve with `alarms` |
| `Demo.Add` | method of `Demo` | `Add(a, b Int32) -> sum` |

- **Certificates.** Every security policy gets an application certificate: one of `--cert`, or a self-signed one made at start (RSA for the RSA policies, ECDSA P-256 / P-384 and Ed25519 for the ECC ones; Brainpool and Curve448 need `--cert`). Its SHA-1 thumbprint is printed. The self-signed certificates name the hostname, `localhost`, `127.0.0.1` and `::1`, so clients can verify them as TLS certificates too. Without `--cert-out` a restart makes new ones.
- **Client trust.** On its secure endpoints the server accepts only the clients whose application certificate `--trusted-cert`, `--trust-dir` or `--trust-list` trusts (OPC 10000-4 §6.1.3); without them it trusts none and refuses every client with `BadSecurityChecksFailed`: at OpenSecureChannel over `opc.tcp` and `opc.wss`, at CreateSession over `opc.https` and the UA JSON mappings. A client of `opcuactl` then exits 4. The endpoints of `--security-policy None` take no client certificate and are not affected. `--insecure-accept-untrusted-clients` accepts every client certificate instead, as `serve` did before v0.30.0: it decides trust only (the client still has to prove that it holds the key of its certificate, whose ApplicationUri has to be its own), and its sessions do not get the Role TrustedApplication. The client trust is in the output: `N certificate(s)`, `none`, or `any` with the flag.
- **Users.** User names are offered on the secure endpoints and on opc.https, where TLS protects them; `--user` with only `--security-policy None` and no `--https` is a usage error. Anonymous and authenticated users may read, write and call.
- **Output.** On start the server prints its ApplicationUri, the demo namespace, its certificates, the client trust and the users, then the endpoint table of `discover endpoints`. `--format json|yaml` prints all of it as one document (with `endpoints`, `certificates` and `namespaces`), `--format csv` the endpoint table and `-q` the endpoint URLs; "Serving" and "Server stopped" go to stderr.
- **Exit codes.** 2 for an invalid flag, 3 for a file that cannot be read (before anything listens), 4 when a listener cannot start (port in use). The connection flags of the client (`-e`, `--auth`, `OPCUACTL_*` of the client) do not apply to `serve`; its `--security-policy`, `--security-mode`, `--cert`, `--key`, `--trusted-cert`, `--tls-cert` and `--tls-key` configure the server.
- **For tests only.** The user list and passwords live on the command line or in the environment, and `--insecure-accept-untrusted-clients` lets any client connect.

## PubSub

OPC UA PubSub (Part 14) sends DataSets from publishers to subscribers without sessions. The `pubsub` commands work with the UADP and JSON message mappings over these transports (`--url`):

| Transport | URL | Mappings | Notes |
|-----------|-----|----------|-------|
| UDP | `opc.udp://host:port` | UADP | unicast or multicast; `--interface` picks the interface for multicast |
| Ethernet | `opc.eth://MAC[:VID[.PCP]]` | UADP | `--interface` required; Linux, macOS, FreeBSD; needs root or `sudo setcap cap_net_raw+ep "$(command -v opcuactl)"` |
| MQTT | `mqtt://`, `mqtts://` | UADP, JSON, gzip compressed JSON | `--mqtt-version 3.1.1\|5.0\|BestAvailable`, `--qos 0..2`, `--topic`; `--retain` on publish; `--json-compression gzip` on publish, call, respond and `config add-connection` (MQTT 5.0; subscribers decompress on their own) |
| AMQP 1.0 | `amqp://`, `amqps://` | UADP, JSON | `--topic` is the AMQP address: RabbitMQ `/queues/<q>` (vhost with `--transport-property connection-hostname=vhost:<name>`), Artemis a plain address (anycast with `source-capabilities=queue` / `target-capabilities=queue`); `--qos 2` acts as 1 |

Broker credentials are `--broker-username`, `--broker-password` (or `OPCUACTL_BROKER_PASSWORD`; `OPCUACTL_MQTT_PASSWORD` still works) and `--broker-client-id` (MQTT client id, AMQP container-id). `--username` and `--password` are the OPC UA session's. The 0.4 flags `--mqtt-username`, `--mqtt-password` and `--mqtt-client-id` still work but are deprecated. `--transport-property key=value` (repeatable) passes connection properties to the transport: MQTT 5.0 `connection-*` properties, AMQP `source-capabilities`, `target-capabilities`, `connection-hostname`, and so on.

| Concern | Flags |
|---------|-------|
| Transport | `--url`, `--interface`, `--topic`, `--qos`, `--mqtt-version`, `--json-compression`, `--broker-*`, `--transport-property` |
| Chunks | publish `--max-message-size`; subscribe `--chunk-max-message-size`, `--chunk-max-pending`, `--chunk-max-pending-bytes`, `--chunk-timeout` |
| Discovery | `pubsub discover`; subscribe `--probe`; publish `--answer-probes`, `--announce-metadata`, `--announce-interval`; `--discovery-url`, `--discovery-layout spec\|dotnet` |
| Diagnostics | `--diagnostics`, `--diagnostics-interval`, `--diagnostics-level basic\|advanced\|info\|log\|debug`; `pubsub config diagnostics` |
| Message mapping | `--encoding auto\|uadp\|json` (subscribe and decode detect it) |
| Which DataSets | `--publisher-id`, `--writer-group-id` (UADP), `--writer-id` |
| Field names and types | `--field Name:Type` (repeatable, `Type[]` for arrays), `--metadata file`, `--metadata-node NodeId`, or announced on the wire (kept for `--max-learned-metadata` writers, default 1024; the one used least recently makes room, and one with more than 4096 fields is not kept) |
| Message security | `--security-group`, `--message-security none\|sign\|sign-and-encrypt`, `--keys-file` |
| Actions | `pubsub call` and `pubsub respond`, see [PubSub Actions](#pubsub-actions) |
| Session (SKS, metadata, config) | the [global flags](#global-flags): `-e`, `--security-*`, `--auth`, `--cert`, … |

**PublisherIds** are written as a number (a UInt16, the usual choice), `byte:N`, `u32:N`, `u64:N` or a string (`str:name`, or any non-number). UADP subscribers match PublisherIds by value, publishers send the type you give.

**DataSetMetaData.** UADP messages carry no field names and, with the RawData field encoding, no types. `subscribe` and `decode` print unnamed fields as `#0`, `#1`, … unless they know the metadata: from `--field`, from a file (`--metadata`: a `ua-metadata` JSON message or a `DataSetMetaDataType` in the OPC UA JSON encoding), from a server (`--metadata-node`: the `DataSetMetaData` property of a PublishedDataSet or DataSetReader), or announced by the publisher (`ua-metadata` messages on a broker, UADP DataSetMetaData announcements). `publish` announces its own with `--announce-metadata` (UDP) or `--metadata-topic` (MQTT).

**Message security.** Secured UADP messages (Sign or SignAndEncrypt with PubSub-Aes128-CTR or PubSub-Aes256-CTR) need the keys of their SecurityGroup. `--security-group` pulls them with GetSecurityKeys from the Security Key Service at `--endpoint` and keeps them fresh; the SKS only hands out keys over a SignAndEncrypt session, usually not to anonymous users. `--keys-file` reads keys saved with `pubsub sks get-keys --show-keys --format json` instead — treat that file like a password. A subscriber's `--message-security` is the minimum it accepts; weaker messages are reported on stderr and not printed. With `--security-group` or `--keys-file` and no `--message-security`, `subscribe` takes `sign` as the minimum; `--message-security none` accepts unsigned messages next to secured ones. JSON messages have no message security.

**Configuration.** `pubsub config` calls the methods of the server's PublishSubscribe object (AddConnection, AddPublishedDataItems, AddWriterGroup, AddDataSetWriter, AddReaderGroup, AddDataSetReader, the Remove methods, Enable / Disable); components are addressed by the NodeIds `config show` and the add commands print (`-q` prints only the NodeId). It works with go-opcua (`server.WithPubSub`) and open62541 servers. `config export` reads the server's PubSubConfiguration file (the whole configuration in the OPC UA JSON or XML encoding), `config reserve-ids` reserves WriterGroupIds and DataSetWriterIds and shows the default PublisherId, and `config add-action` adds a PublishedAction with CloseAndUpdate (Part 14 §9.1.3.7; go-opcua servers v1.11.0 and later). A go-opcua server from v1.45.0 gives and takes the file over an encrypted channel only (`--security-mode SignAndEncrypt`), and opcuactl sends the credentials of a broker (a `--transport-property` such as a password) over such a channel only.

**Broker messages.** `subscribe` shows the topic, content type, UAMessageType (`ua-data`, `ua-metadata`, …) and the user properties (MQTT 5.0, AMQP application properties) of each broker message, and picks the decoder by content type (`application/opcua+uadp`, `application/json`), falling back to detecting it. `publish` sends the UAMessageType of its data and metadata messages; the content type comes from the transport.

**Chunked NetworkMessages.** UADP NetworkMessages larger than `--max-message-size` (default: the transport's limit, such as the UDP datagram size) are split into chunks (Part 14 §7.2.4.4.4), each secured on its own. `subscribe` and `decode` reassemble them; `--chunk-max-message-size` (default 2 MiB), `--chunk-max-pending` (512), `--chunk-max-pending-bytes` (32 MiB) and `--chunk-timeout` (5 s) bound the memory the reassembly uses. JSON messages have no chunks.

**Discovery.** UADP discovery (Part 14 §7.2.4.6) works on UDP and Ethernet. `pubsub discover` sends probes (`--probe applications|endpoints|metadata|writers|group|connections`) and prints the announcements; `subscribe --probe` asks for the DataSetMetaData of writers it sees without one (at most 1024 writers at a time, each while its messages arrive); `publish --answer-probes` answers probes for its application state, DataSetMetaData, writer and group configuration and connection, and `--announce-metadata` / `--announce-interval` announce the DataSetMetaData. Probes go to the multicast group or Ethernet address of `--url`, or to `--discovery-url` (the DiscoveryAddress). A unicast DiscoveryAddress is bound by the publisher, so other tools on the same host only send probes to it. `--discovery-layout dotnet` speaks the layout of the OPC Foundation .NET stack 2.x (which has no group and connections probes).

**Diagnostics.** `subscribe`, `publish` and `discover` count what they send and receive with the counters of the Part 14 diagnostics objects (§9.1.11: SentNetworkMessages, FailedTransmissions, ReceivedNetworkMessages, ReceivedInvalidNetworkMessages, DecryptionErrors, …) plus counters for chunks and discovery messages, and print them on stderr when done (`--diagnostics`), every `--diagnostics-interval`, as a JSON line with `--format json`. `--diagnostics-level` selects the counters by DiagnosticsLevel. `pubsub config diagnostics [--node X] [--reset]` reads the diagnostics object of a server's PublishSubscribe object, connection, group, writer or reader: the totals, every counter with its classification, level and first change, and the LiveValues.

**Output.** `subscribe` streams one line per DataSetMessage (`--jsonl` or `--format json` for JSON Lines) until Ctrl+C, `--count` or `--duration`; messages that cannot be decoded are reported on stderr (the first 10, or all with `--show-errors`). When the output is slower than the messages arrive, the queue in between (1024 messages) drops what does not fit, and stderr says how many: at once, then at most every 10 s, and the total at the end. gzip-compressed JSON (`application/json+gzip`, or a gzip stream without a content type) is decompressed before decoding.

### PubSub Actions

PubSub Actions (Part 14 §6.2.11.2 in 1.05) call a function of another PubSub application: a Requestor sends an ActionRequest, a Responder runs the Action target and answers with an ActionResponse. `pubsub call` is a Requestor: it prints the status and outputs of the response. `pubsub respond` is a Responder for testing Requestors: it answers every request with fixed outputs or by echoing the inputs and prints each request it serves. Both run go-opcua's PubSub runtime.

| Transport | Mappings | Request goes to | Response comes back on |
|-----------|----------|-----------------|------------------------|
| UDP (`opc.udp://`) | UADP, optionally signed and encrypted | `--request-address` (the Responder's `--url`); default the caller's `--url`, e.g. a shared multicast group | the caller's `--url` |
| MQTT 3.1.1 / 5.0 | UADP, JSON | the request queue `--request-address`, default `<prefix>/<encoding>/action-request/<publisher-id>/<writer-group-name>` | `--response-address`, default the matching `action-response` topic |
| AMQP 1.0 | UADP, JSON | as MQTT (an AMQP address) | as MQTT |

The defaults of `--topic-prefix` (`opcua`), `--publisher-id` (`1`), `--writer-group-name` (`Actions`), `--writer-id` (`1`) and `--target-id` / `--target` (`1`) are the same in both commands, so `call` reaches a `respond` on the same broker without addressing flags.

| Flag | call | respond |
|------|------|---------|
| `--url`, `--interface`, `--broker-*`, `--mqtt-version`, `--transport-property` | the Requestor's connection | the Responder's connection |
| `--encoding uadp\|json` | message mapping (JSON needs a broker) | same |
| `--publisher-id` | PublisherId of the Responder | its own PublisherId |
| `--writer-id`, `--writer-group-name`, `--topic-prefix` | address the Responder's Action writer and request queue | its Action writer and request queue |
| `--request-address` | where the request goes (queue or `opc.udp://` address) | the request queue (brokers) |
| `--target-id N` / `--target ID[:Name]` | the Action target to call | the Action targets it serves (repeatable) |
| `--input` | `Name:Type=Value` inputs, in order | `Name:Type` request DataSetMetaData; wrong inputs get Bad_ArgumentsMissing / Bad_TooManyArguments / Bad_TypeMismatch |
| `--output` | `Name:Type` names (and RawData types) of the outputs | `Name:Type=Value` fixed outputs; without them the inputs are echoed |
| `--requestor-id`, `--response-address` | its own PublisherId (default random), where the response goes | |
| `--response-topic` | | broker: topics besides the action-response topic that a request may name as its ResponseAddress (repeatable, MQTT filters or AMQP addresses; `#` = any); others are rejected |
| `--timeout` | TimeoutHint of the request and how long to wait | |
| `--resend-interval` | UDP: resend the request and acknowledgement while nothing is heard | |
| `--status`, `--delay` | | answer with another StatusCode (no outputs if Bad), after a delay |
| `--max-concurrent`, `--rate`, `--burst`, `--max-timeout` | | ActionOptions: concurrent exchanges (64), new requests per second and burst (50, 50; more are dropped), cap of the TimeoutHint (60 s) |
| `--interval` | | how often a datagram response is repeated until acknowledged (100 ms on UDP) |
| `--count`, `--duration`, `--jsonl` | | stop after N requests served or a time; JSON Lines output |
| `--message-security`, `--security-group`, `--keys-file` | security of the UADP messages | security its writer group requires |
| `--diagnostics*` | ActionRequestsSent, ActionResponsesReceived, ActionTimeouts | ActionRequestsReceived, ActionRequestsRejected, ActionResponsesSent |

`call` exits with 0 for a Good result, 6 for a Bad result of the Action (the result is printed too) and 5 when no response arrives within `--timeout`. A Responder answers nothing to a request it cannot address, that is for another writer or target, or that lacks the security of its writer group (§6.2.11.2.2), so such calls time out. On a broker a request sent before the Responder subscribed is lost. `respond` exits with 8 when the broker does not have the delivery guarantee it needs: that of `--qos`, and at least once for the requests. `subscribe` and `decode` show action messages as `action-request` and `action-response` DataSetMessages with their ActionTargetId, RequestId, ActionState, RequestorId, TimeoutHint and the status of the response.

A request or response larger than the transport's NetworkMessage limit goes in chunks (UADP, Part 14 §7.2.4.4.4). `pubsub config add-action` adds a PublishedAction to a server through its PubSubConfiguration file (CloseAndUpdate, §9.1.3.7), with `--method ID=OBJECT@METHOD` a PublishedActionMethod whose targets call Methods of the server; a DataSetWriter of it (`config add-writer`) makes the server the Responder. `config show` lists a server's PublishedActions as data sets.

Not supported: discovering the ActionMetaData of a Responder in `call` (give `--target-id`, `--input` and `--output`).

## NodeID Formats

`opcuactl` accepts standard OPC UA NodeID string formats:

| Format | Example |
|--------|---------|
| Numeric | `i=2258` |
| Numeric with namespace | `ns=2;i=1001` |
| String | `ns=2;s=Temperature` |
| GUID | `ns=3;g=12345678-1234-1234-1234-123456789abc` |
| Opaque (base64) | `ns=4;b=dGVzdA==` |

> **Shell quoting:** Node IDs that contain semicolons (`;`) **must** be quoted, otherwise the shell interprets `;` as a command separator.
>
> ```sh
> # Wrong — the shell splits this into two commands
> opcuactl get value -e opc.tcp://host:4840 -n ns=2;i=1001
>
> # Correct
> opcuactl get value -e opc.tcp://host:4840 -n "ns=2;i=1001"
> opcuactl get value -e opc.tcp://host:4840 -n 'ns=2;i=1001'
> ```
>
> This applies to all `--node` / `-n` arguments as well as `--object`, `--method`, and `--start-node` flags.
> Numeric IDs without a namespace prefix (e.g. `i=2258`) do not need quoting.

## Path Resolution

`browse path` resolves dot-separated browse paths to NodeIDs. It supports four resolution modes, chosen automatically based on the flags and path syntax you provide.

### Default (namespace 0, from Objects)

Segments are resolved in namespace 0, starting from the Objects folder (`i=85`).

```sh
opcuactl browse path -e opc.tcp://host:4840 --path Server.ServerStatus
# Resolves: Objects → Server → ServerStatus → i=2256
```

### Single namespace (`--namespace`)

All segments are resolved in the specified namespace.

```sh
opcuactl browse path -e opc.tcp://host:4840 --path MyFolder.Sensor.Temperature --namespace 2
# Resolves: Objects → ns2:MyFolder → ns2:Sensor → ns2:Temperature
```

### Qualified path (per-segment namespace)

Prefix each segment with `ns:` to mix namespaces in one path. The tool detects this format automatically.

```sh
opcuactl browse path -e opc.tcp://host:4840 --path "0:Server.0:ServerStatus.0:CurrentTime"
# Each segment specifies its own namespace index
```

### Custom start node (`--start-node`)

Begin resolution from an arbitrary node instead of Objects.

```sh
opcuactl browse path -e opc.tcp://host:4840 --path Sensor.Temperature \
  --start-node "ns=2;i=100" --namespace 2
# Resolves from ns=2;i=100 instead of Objects
```

### Summary

| Path syntax | Flags | Starts from |
|-------------|-------|-------------|
| `Server.ServerStatus` | *(none)* | Objects (`i=85`), namespace 0 |
| `Folder.Sensor` | `--namespace 2` | Objects, all segments in ns 2 |
| `0:Server.2:Custom` | *(auto-detected)* | Objects, per-segment namespace |
| `Seg1.Seg2` | `--start-node "ns=2;i=100"` | custom node |

## Monitoring Intervals

OPC UA subscriptions separate three concerns — how often the server samples the underlying data source, how many changes it buffers, and how often it delivers notifications to the client.

| Concept | Flag | Default | Description |
|---------|------|---------|-------------|
| **Publishing interval** | `--interval` | `100ms` | How often the server sends a batch of queued notifications to the client. |
| **Sampling interval** | `--sampling` | server-decided | How often the server reads the underlying data source. Must be ≤ the publishing interval for meaningful results. |
| **Queue size** | `--queue-size` | `10` | Maximum number of data-change notifications the server queues between publish cycles. |
| **Discard oldest** | `--discard-oldest` | `true` | When the queue is full, discard oldest samples (`true`) or keep the oldest window and drop newest intermediates (`false`). |

**Example:** With `--interval 1s --sampling 100ms --queue-size 10`, the server samples every 100 ms, queues up to 10 changes, and delivers them every 1 s. If the queue overflows, table output shows `[OVERFLOW]` and JSON includes `"overflow": true`.

```sh
# Fast sampling with batched delivery
opcuactl monitor value -e opc.tcp://host:4840 -n i=2258 \
  --interval 1s --sampling 100ms --queue-size 10 --discard-oldest

# Match sampling to publishing (one notification per cycle)
opcuactl monitor value -e opc.tcp://host:4840 -n i=2258 \
  --interval 1s --sampling 1s

# Default publishing interval (100ms), server-decided sampling
opcuactl monitor value -e opc.tcp://host:4840 -n i=2258
```

### Data-change filters

By default the server reports every change of value or status. A DataChangeFilter narrows that down on the server, which saves bandwidth on noisy analog signals:

| Flag | Values | Description |
|------|--------|-------------|
| `--trigger` | `status`, `status-value` (default), `status-value-timestamp` | What counts as a change: the status only, status or value, or also a new source timestamp with an unchanged value. |
| `--deadband-type` | `none` (default), `absolute`, `percent` | `absolute`: report when the value moved more than `--deadband` away from the last reported value. `percent`: `--deadband` is a percentage (0–100) of the variable's `EURange`. |
| `--deadband` | number | The deadband value. |
| `--index-range` | e.g. `0:3`, `1,0:1` | Monitor part of an array or matrix; changes outside the range do not notify. |

Deadbands need a numeric variable, and a percent deadband needs an `EURange` property (AnalogItemType). The server answers per item: rejected items are reported on stderr with their status (`BadFilterNotAllowed`, `BadMonitoredItemFilterUnsupported`, `BadDeadbandFilterInvalid`, `BadIndexRangeInvalid`) while the others keep running; the command exits with code 6 when no item could be created. The filter is only sent when one of the flags is given, so servers without filter support are unaffected.

> **Tip:** If the server revises your publishing interval (shown on stderr with `-v`), it cannot sustain the requested rate. Increase `--interval` until the revised value matches.
## FAQ

### What is opcuactl?

A single-binary OPC UA client for the terminal. It covers discovery, browsing, reading, writing, method calls, subscriptions, history and export, with output for people (tables) and for programs (JSON, YAML, CSV, JSON Lines).

### How do I find the NodeId of a tag?

Browse to it (`opcuactl browse tree -e <endpoint> --depth 3`), resolve its browse path (`opcuactl browse path`), or search by name (`opcuactl find node`). See [NodeID Formats](#nodeid-formats) and [Path Resolution](#path-resolution).

### Which security settings should I use?

Start with `opcuactl discover endpoints -e <endpoint> --best -v` to see what the server offers. For anything but a lab server use `--security-policy auto --security-mode auto` with a client certificate (`--create-cert` makes one) and `--trust-list` or `--trusted-cert` for the server's CA or certificate; see [Security](#security) and [Trust](#trust).

### The server rejects my certificate. What should I check?

Most servers only accept application certificates an administrator has trusted: after the first attempt, move the opcuactl certificate from the server's *rejected* to its *trusted* store (on a server with push certificate management: `opcuactl gds rejected --out dir` and `opcuactl gds trustlist add`, as a SecurityAdmin over an already trusted connection). Also check that the certificate's application URI and validity period are what the server expects.

### opcuactl refuses the server's certificate. What should I check?

The message names the reason and the flag that answers it: not trusted (`--trusted-cert`, `--trust-list`, or `--on-untrusted ask`), a missing CA of the chain (`--issuer-cert`), no current CRL of a CA (`--crl`), or a revoked certificate, which no flag overrides. `BadSecurityPolicyRejected` and `obsolete security policy` with a server that has only Basic128Rsa15 or Basic256 need `--security-policy` and `--allow-obsolete-policy`.

### Connection refused, timeouts, or a wrong host in the endpoint. What should I check?

Run `opcuactl ping -e <endpoint>` first. A server often advertises endpoints with an internal hostname that your machine cannot resolve; connect with the address you can reach and let `--security-policy auto --security-mode auto` take the security settings from the advertised endpoint. Raise `--timeout` on slow links.

### Will monitoring a live server disturb it?

A subscription is a normal OPC UA client session and costs the server one session, one subscription and the monitored items you create. Keep sampling intervals realistic and close sessions you no longer need; servers with a low session limit can run out.

### How do I use opcuactl in scripts and CI?

Use `--format json` (or `jsonl` for streams), `--quiet` when you only need the value, put connection settings in `OPCUACTL_*` environment variables, and branch on the [exit code](#exit-codes).

### Which servers has it been tested with?

The client library underneath, [go-opcua](https://github.com/otfabric/go-opcua), runs an interoperability suite against seven independent OPC UA stacks — open62541, Eclipse Milo, async-opcua (Rust), UA-.NETStandard (C#), node-opcua, opcua-asyncio (Python) and awcullen/opcua (Go) — and o6-python, a Python layer over open62541, see its [interop evidence](https://github.com/otfabric/go-opcua#interop-evidence) — including the ECC security policies, reverse connect, discovery, data-change filters, the JSON / XML encodings and PubSub (UADP and JSON, UDP and MQTT, message security, SKS and the configuration methods, against open62541); [EXAMPLES.md](EXAMPLES.md) shows outputs captured against a WAGO PLC. opcuactl itself runs against the same adapters with `make interop`; see [LIMITATIONS.md](LIMITATIONS.md) for what is verified against independent implementations.

## Development

### Prerequisites

- Go 1.26+
- [staticcheck](https://staticcheck.dev/) (for linting)
- [golangci-lint](https://golangci-lint.run/) (for CI linting)

### Build & Test

```sh
# Run all checks (format, lint, vet, test)
make check

# Run tests with race detector
make test

# Build for current platform (output: ./bin/opcuactl)
make build

# Build for all platforms
make build-all

# Install to /usr/local/bin
make install
```

### Project Structure

```
cmd/opcuactl/          Command implementations (one file per command group)
internal/conn/         Client connection management and auth/security options
internal/format/       Output formatting (table, JSON, YAML)
internal/model/        Output data models
internal/parse/        NodeID parsing, type coercion, security policy handling
internal/serve/        The server of `opcuactl serve`: configuration, certificates, demo namespace
```

## Supported Value Types

`write value` supports these `--type` values:

| Type | Example |
|------|---------|
| `bool` / `boolean` | `true`, `false` |
| `sbyte`, `byte` | `-5`, `200` |
| `int16`, `uint16` | `42`, `65535` |
| `int32`, `uint32` | `100` |
| `int64`, `uint64` | `100` |
| `float` | `3.14` |
| `double` | `3.14159265` |
| `string` | `hello` |
| `bytes` | `aGVsbG8=` (base64) |
| `datetime` | `2026-01-01T00:00:00Z` |
| `guid` | `12345678-1234-1234-1234-123456789012` |
| `nodeid` | `i=2258`, `ns=2;s=Temp` |
| `json` | `{"key":"val"}` |
| `ua-json` | `{"UaType":6,"Value":[1,2,3]}` — a Variant in the OPC UA JSON encoding |
| `ua-xml` | `<Variant xmlns="http://opcfoundation.org/UA/2008/02/Types.xsd"><Value><Double>1.5</Double></Value></Variant>` |

## Built With

- [otfabric/go-opcua](https://github.com/otfabric/go-opcua) — Pure Go OPC UA client library
- [spf13/cobra](https://github.com/spf13/cobra) — CLI framework

## Documentation

- [docs/commands.md](docs/commands.md) — Every command and flag
- [docs/exitcodes.md](docs/exitcodes.md) — Exit codes
- [docs/json-output.md](docs/json-output.md) — JSON output
- [RECIPES.md](RECIPES.md) — End-to-end workflows for common operator tasks
- [EXAMPLES.md](EXAMPLES.md) — Real command outputs captured against a WAGO PLC
- [RELEASE.md](RELEASE.md) — Release notes
- [CONTRIBUTING.md](CONTRIBUTING.md) — How to contribute
- [SECURITY.md](SECURITY.md) — Security policy and vulnerability reporting

## License

This project is licensed under the MIT License. See [LICENSE](./LICENSE).
