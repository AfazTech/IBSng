# Netrix — approved architecture baseline (not implemented)

Product/CLI: Netrix / `netrix`; legacy compatibility target: IBSng. [Operations, migration and dual API](OPERATIONS.md) and [ADR-0004](adr/ADR-0004-netrix-operations-compatibility.md) are binding. The HTTP server hosts versioned REST and legacy XML-RPC adapters over the same domain services. Include independent structured log sinks, durable audit and a built-in IBSng migration engine. Prior `ibsng` CLI naming is superseded; preserve baseline paths and historical references.

Binding stack and rationale: [ADR-0003](adr/ADR-0003-go-single-binary.md).

## Goals and decisions
A portable AAA, subscriber management and billing platform with complete legacy parity. Single Go executable per OS/architecture, modular monolith, built-in modules only, embedded Vue 3/TypeScript UI and replaceable SQL database. No mandatory external runtime or broker. Prefer in-process typed calls; design for optional horizontal scaling without splitting into mandatory services.

```mermaid
flowchart LR
 NAS[NAS and clients] <-->|RADIUS| R
 UI[Browser] <-->|HTTPS| H
 API[External clients] <-->|REST API| H
 subgraph B[Single Go executable]
 H[HTTP server / embedded Vue UI]
 R[Go RADIUS engine]
 H --> K[Kernel / domain services]
 R --> K
 K <-->|typed Go contracts| M[Built-in modules]
 R <-->|typed adapters| V[NAS / protocol adapters]
 K --> O[Durable inbox / outbox / jobs]
 O --> W[Built-in workers / scheduler]
 W --> K
 K --> S[Persistence interfaces]
 end
 S --> DB[(Selectable SQL database)]
```

- Go domain services are the sole authority for business rules and durable data. RADIUS transport owns UDP, authenticators, dictionaries, vendor translation and wire encoding; calls typed in-process application contracts, never bypasses policy or writes private domain tables. HTTP, CLI and RADIUS share domain invariants. No mandatory internal HTTP/gRPC; bounded concurrency/timeouts and correlation IDs. Explicit lifecycle, cancellation, graceful shutdown, dependency graph and composition root. Benchmark before optimizing; scale through coordinated database transactions, durable jobs and leases, not per-process cache correctness.
- Authentication is synchronous, never queued: evaluate policies, group, balance, simultaneous-use, NAS, validity and reservations atomically. Explicit Accept/Reject/Challenge semantics; unavailable mandatory policy fails closed. Optional module failure cannot bypass policy. Credential storage depends on verified PAP/CHAP/MS-CHAP/EAP requirements; one-way hashes cannot satisfy every method. Minimize secret exposure; admin passwords strongly hashed; sensitive recoverable material encrypted and audited.
- Accounting Start/Interim/Stop, On/Off and any discovered legacy events: acknowledge only after durable acceptance; transactional inbox/outbox, retry/replay, semantic idempotency (not RADIUS packet ID alone), session identity scoped to NAS and session, duplicates/out-of-order/counter rollover/reset handling, backpressure, bounded queues and crash recovery. No exactly-once claim. If durable store unavailable do not falsely acknowledge.
- Billing: transactional ledger, exact decimal or integer monetary values, explicit rounding/timezone/units, preserve legacy calculation order, discounts, usage and balance rules. Reconcile sessions and totals; protect against double charge and simultaneous sessions. Cache never source of financial truth.
- CoA/Disconnect and device operations: capability-driven adapters, authorized requests, bounded retries, correlation, explicit ACK/NAK/timeout, audit. Do not claim successful disconnect without evidence.
- Public REST API versioned, OpenAPI, scoped API tokens (hashed at rest where applicable, expiration/revocation/rotation), RBAC, rate limits, pagination; browser session + CSRF. Legacy XML-RPC and other interfaces retained through compatibility modules. Additive event schema and backwards-compatible API policy.
- Cache/Queue/Scheduler: bounded in-memory cache by default; Redis optional. Database-backed durable queue/inbox/outbox, in-process Go workers and scheduler, leases/recovery and idempotent consumers. Multi-instance correctness must be tested before advertising HA. Optional distributed cache cannot change results. Never use ephemeral cache as financial truth.
- Observability: redacted structured logs, trace IDs, health/readiness, metrics for latency/accept/reject/backlog/dedup/CoA/queue age; bounded cardinality, retention, graceful shutdown.
- UI: Vue 3 + TypeScript + Vite + Tailwind CSS; compiled SPA assets served by Go via embed.FS, same-origin REST API, no Node.js in production; design tokens, keyboard accessibility, responsive layouts, RTL/LTR, Persian/English plus all legacy languages, module contributions, user/admin separation, complete feature discoverability. Do not silently lose legacy settings in redesign.

## Database portability
PostgreSQL, MariaDB and MySQL are production targets; SQLite must pass functional gates for supported small deployments and disclose concurrency limits. SQL Server is an additional target after certification. Additional drivers remain architecturally possible; do not advertise untested drivers. Go database/sql-compatible or equivalent typed persistence interfaces, module-owned repositories and embedded versioned migrations; select maintained pure-Go drivers and query/migration tooling in P01/P03. Audited engine-specific adapter only with equivalent semantics. Convert legacy functions, sequences, triggers, constraints, case/collation/date/locking semantics into portable equivalents. Matrix tests actual engines, not SQLite as proxy. Connection selected by config/environment; changing driver requires explicit data migration, verification, rollback, not simply changing the configured database driver for existing installations. No mandatory external broker. Import/export supports row counts, checksums, financial totals, foreign keys, sequences, dry-run, resumability and encrypted backups.

## Technology baseline
Supported Go toolchain, maintained Go RADIUS implementation/library selected by compatibility, security, license and performance evidence; Vue 3/TypeScript/Vite/Tailwind build toolchain. Pin exact supported versions, Go modules/checksums and frontend lockfile in P01. Preserve existing PyRad characterization and historical wire fixtures as reference evidence; Python/PyRad are not production dependencies. Prefer maintained protocol libraries and documented adapters over inventing a protocol stack; benchmark and verify all legacy packet methods and vendor extensions before replacement. Build with CGO disabled where supported, qualify pure-Go database drivers (including SQLite), embed UI output, migrations, dictionaries and essential assets with go:embed. No Go/PHP/Python/Node.js toolchain, Redis, Docker, reverse proxy or FreeRADIUS required at runtime; PostgreSQL/MySQL/MariaDB deployments need the selected database server. SQLite requires only the executable and a writable data directory. Config, secrets, database, logs and backups remain external mutable data. OS independence: configurable paths, native foreground CLI services, graceful signals with Windows equivalents, no fork/syslog/systemd assumptions, Docker OCI optional. Native packages/service wrappers optional; Linux/Windows/macOS targets subject to actual CI and runtime tests. Installer must be explicit, idempotent, non-destructive, non-root where possible, and never modify network/firewall globally.

## Repository target (incremental, preserve original paths until parity)
cmd/netrix/ (entrypoint and CLI), internal/kernel/, internal/radius/, internal/http/, internal/database/, internal/cache/, internal/queue/, internal/scheduler/, internal/config/, internal/logging/, modules/ (statically linked built-in domain/NAS/integration packages), pkg/ (versioned public Go contracts and build-time SDK), web/ (Vue source and compiled assets), migrations/, dictionaries/, contracts/ (OpenAPI, JSON schemas, event versions), deployment/, tests/ (protocol, cross-module and E2E), docs/, .github/. Place embedded files under appropriate Go packages or stage them deterministically during build; do not use parent traversal in embed patterns. Preserve old source paths and frozen audit artifacts; choose noncolliding new paths. Legacy tree stays available and reproducible; isolate only after coverage, no deletion to disguise gaps.

## Standards references
- Go standard library references: https://pkg.go.dev/embed ; https://pkg.go.dev/net/http ; https://pkg.go.dev/database/sql ; https://pkg.go.dev/context
- Frontend: https://vuejs.org/ ; https://vite.dev/ ; https://www.typescriptlang.org/ ; https://tailwindcss.com/
- Historical PyRad reference: https://github.com/pyradius/pyrad (audit/reference only, not production dependency).
- RADIUS RFC 2865, 2866, 2869, 5080, 5176, 6929 and applicable updates: https://www.rfc-editor.org/ ; evaluate Message-Authenticator/Blast-RADIUS mitigations with safe device compatibility; evaluate RFC 9765 RADIUS/1.1 and RadSec as additions, not replacements.
- OWASP ASVS 5.0 (web controls), WCAG 2.2 AA (UI), OpenAPI 3.1, Semantic Versioning 2.0, SPDX/CycloneDX SBOM, Conventional Commits. Map applicable requirements during audit; no claim of certification.
