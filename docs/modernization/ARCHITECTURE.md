# IBSng Next — architecture baseline (proposed, not implemented)

## Goals and decisions
A portable AAA, subscriber management and billing platform with complete legacy parity, modular monolith Laravel, separate Python RADIUS engine, first-class extension SDK, replaceable database. Favor small deployable units over microservice sprawl.

```mermaid
flowchart LR
 NAS[NAS and clients] <-->|RADIUS| R[Python PyRad engine]
 R <-->|private versioned API| L[Laravel domain modules]
 UI[Admin and subscriber UI] --> L
 API[External clients] --> L
 L --> DB[(Selectable SQL database)]
 L --> O[Durable inbox / outbox]
 O --> W[Queue workers]
 W --> L
 L <-->|SDK contracts| M[Trusted modules]
 R <-->|adapter contracts| V[NAS / protocol adapters]
```

- Laravel is sole authority for business rules and durable data. Python owns UDP, authenticators, dictionaries, vendor translation and wire encoding; no SQL access. Internal HTTP/JSON OpenAPI v1 initially, authenticated service identity, TLS across hosts, bounded concurrency/timeouts and correlation IDs. Benchmark before optimizing. Private API must not be exposed publicly.
- Authentication is synchronous, never queued: evaluate policies, group, balance, simultaneous-use, NAS, validity and reservations atomically. Explicit Accept/Reject/Challenge semantics; unavailable mandatory policy fails closed. Optional module failure cannot bypass policy. Credential storage depends on verified PAP/CHAP/MS-CHAP/EAP requirements; one-way hashes cannot satisfy every method. Minimize secret exposure; admin passwords strongly hashed; sensitive recoverable material encrypted and audited.
- Accounting Start/Interim/Stop, On/Off and any discovered legacy events: acknowledge only after durable acceptance; transactional inbox/outbox, retry/replay, semantic idempotency (not RADIUS packet ID alone), session identity scoped to NAS and session, duplicates/out-of-order/counter rollover/reset handling, backpressure, bounded queues and crash recovery. No exactly-once claim. If durable store unavailable do not falsely acknowledge.
- Billing: transactional ledger, exact decimal or integer monetary values, explicit rounding/timezone/units, preserve legacy calculation order, discounts, usage and balance rules. Reconcile sessions and totals; protect against double charge and simultaneous sessions. Cache never source of financial truth.
- CoA/Disconnect and device operations: capability-driven adapters, authorized requests, bounded retries, correlation, explicit ACK/NAK/timeout, audit. Do not claim successful disconnect without evidence.
- Public REST API versioned, OpenAPI, scoped tokens (Sanctum baseline), RBAC, rate limits, pagination; browser session + CSRF. Legacy XML-RPC and other interfaces retained through compatibility modules. Additive event schema and backwards-compatible API policy.
- Cache/Queue/Scheduler: Laravel database-backed defaults; Redis optional; durable outbox and idempotent consumers. Multi-instance correctness must be tested before advertising HA. Optional distributed cache cannot change results.
- Observability: redacted structured logs, trace IDs, health/readiness, metrics for latency/accept/reject/backlog/dedup/CoA/queue age; bounded cardinality, retention, graceful shutdown.
- UI: Laravel + Vue 3/TypeScript + Inertia + Tailwind candidate; design tokens, keyboard accessibility, responsive layouts, RTL/LTR, Persian/English plus all legacy languages, module contributions, user/admin separation, complete feature discoverability. Do not silently lose legacy settings in redesign.

## Database portability
PostgreSQL, MariaDB and MySQL are production targets; SQLite must pass functional gates for supported small deployments and disclose concurrency limits. SQL Server is an additional target after certification. All Laravel official drivers remain architecturally possible; do not advertise untested drivers. Eloquent/Query Builder/Schema Builder and module-owned migrations only; audited engine-specific adapter only with equivalent semantics. Convert legacy functions, sequences, triggers, constraints, case/collation/date/locking semantics into portable equivalents. Matrix tests actual engines, not SQLite as proxy. Connection selected by config/environment; changing driver requires explicit data migration, verification, rollback, not simply changing DB_CONNECTION for existing installations. No mandatory external broker. Import/export supports row counts, checksums, financial totals, foreign keys, sequences, dry-run, resumability and encrypted backups.

## Technology baseline
Laravel 13 candidate + supported PHP 8.4/8.5; Python 3.13/3.14 candidates; PyRad upstream 2.6.0 candidate (verify vendored diff and wire compatibility before switching). Pin compatible versions/lockfiles in phase 01; track support windows and license obligations, never assume latest is safe. Keep vendor-specific IBSng changes in documented adapter or minimal maintained patch when required; upstream-first, no protocol rewrite. OS independence: configurable paths, native foreground CLI services, graceful signals with Windows equivalents, no fork/syslog/systemd assumptions, Docker OCI optional. Native packages/service wrappers optional; Linux/Windows/macOS targets subject to actual CI and runtime tests. Installer must be explicit, idempotent, non-destructive, non-root where possible, and never modify network/firewall globally.

## Repository target (incremental, preserve original paths until parity)
backend/ (Laravel core + modules), radius/ (Python package + adapter SDK), packages/ (shared PHP contracts and module SDK), modules/ (first-party distributable packages), contracts/ (OpenAPI, JSON schemas, event versions), dictionaries/, migration/, deployment/, tests/ (cross-service fixtures and E2E), docs/, .github/. Legacy tree stays available and reproducible; isolate only after coverage, no deletion to disguise gaps.

## Standards references
- Laravel database/migrations/packages: https://laravel.com/docs/13.x/database ; https://laravel.com/docs/13.x/migrations ; https://laravel.com/docs/13.x/packages
- PyRad: https://github.com/pyradius/pyrad ; https://pypi.org/project/pyrad/
- RADIUS RFC 2865, 2866, 2869, 5080, 5176, 6929 and applicable updates: https://www.rfc-editor.org/ ; evaluate Message-Authenticator/Blast-RADIUS mitigations with safe device compatibility; evaluate RFC 9765 RADIUS/1.1 and RadSec as additions, not replacements.
- OWASP ASVS 5.0 (web controls), WCAG 2.2 AA (UI), OpenAPI 3.1, Semantic Versioning 2.0, SPDX/CycloneDX SBOM, Conventional Commits. Map applicable requirements during audit; no claim of certification.
