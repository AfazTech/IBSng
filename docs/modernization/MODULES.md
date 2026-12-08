# Built-in module system and SDK — normative target

[ADR-0003](adr/ADR-0003-go-single-binary.md) supersedes runtime-installable extension planning. All executable modules are statically compiled into the same Go binary. There is no runtime plugin installation, dynamic code loading, Go plugin ABI, WASM runtime, external module process or marketplace requirement. External systems integrate via documented REST/webhooks; they are not modules.

## Design
Core is the smallest stable runtime: module registry/dependency resolver, configuration/secrets, identity/RBAC, event dispatcher, transactions/outbox, job/scheduler interfaces, audit, health, API and UI registries. Domain modules expose typed contracts; no direct access to other modules' private models/tables. Required AAA, ledger, subscriber, policy and session dependencies cannot be disabled while needed; module graph acyclic. Optional built-in features independently configurable and enableable/disableable when safe. All contributed modules use the same public Go contracts and explicit build-time registration; adding one requires a new binary build, not modification of existing core implementation. No hidden hooks. Do not confuse modularity with distributing every module as a service.

## Mandatory built-in operations modules
Register logging/audit, migration, legacy XML-RPC compatibility, native REST, health/diagnostics and their UI contributions as built-in modules or kernel services with the same typed contracts. Legacy compatibility cannot be omitted from release; optional enablement controls exposure, not implementation. Additional notification, reporting and automation modules follow [OPERATIONS](OPERATIONS.md); all compiled at build time.

## Module kinds and extension points
| Kind | Examples / contracts |
|---|---|
| Domain | users, groups, tariffs, credit, billing, accounting, sessions, IP pools, bandwidth, reports |
| NAS | MikroTik, Cisco, legacy RAS drivers, device capability, CoA, disconnect, vendor attributes |
| Authentication/policy | credential method, eligibility, attribute enrichment, quota, concurrent sessions |
| Financial | charge calculators, payment adapters, invoices, taxes, exact rounding |
| UI | navigation, pages, widgets, table columns, filters, settings, translations, themes |
| Integration | REST routes, legacy XML-RPC, webhooks, notifications, CRM, import/export |
| Background | jobs, schedules, event consumers, reports, retention |
| Protocol/dictionary | Go adapters, embedded vendor dictionaries, approved transport capabilities |

Each hook has typed input/output, version, order, timeout, failure semantics and permissions. Before/after domain events, strategy interfaces, scoped command/query buses. Deterministic ordering (priority + stable ID), prohibit recursive cycles, trace execution. Mandatory auth/policy failures reject; optional enrichment failure follows declared safe fallback; critical financial handlers transactional; asynchronous listeners use outbox + idempotency. Optional UI failure cannot break base dashboard. No module can bypass authentication, accounting, RBAC or ledger invariants through a public hook.

## Build-time package format
Each module is a Go package with typed constructor, descriptor and explicit registration at the composition root. Host exposes semantically versioned Go contracts, schemas, extension registry, test kit, sample packages, CLI and author documentation. UI contributions are compiled into the Vue application and embedded, never dynamically loaded remote scripts. No runtime package manager.

Illustrative descriptor (schema to implement and validate):
```json
{
  "schemaVersion": 1,
  "id": "builtin.nas-monitor",
  "name": "NAS Monitor",
  "version": "1.0.0",
  "sdk": "^1.0",
  "requires": {"core.nas": "^1.0"},
  "conflicts": {},
  "capabilities": ["nas.read", "events.subscribe", "ui.widget"],
  "permissions": ["nas-monitor.view", "nas-monitor.manage"],
  "configSchema": "config.schema.json",
  "events": ["nas.status.changed.v1"],
  "required": false
}
```
Descriptors include supported schema versions, dependencies, health checks, module-owned embedded migrations, retention/export hooks, routes and capabilities. Namespaces for permissions, routes, tables, jobs, events, keys and assets; validate collision and dependency DAG. Secrets are host-managed references. Register Go code and Vue components statically at build time; descriptor/config cannot load executable code.

## Lifecycle
Build -> validate registration, dependencies, conflicts, provenance and capabilities -> ship executable -> preflight database/migrations -> explicit administrator enable/configure optional modules -> health check. Required modules cannot be disabled while needed. CLI and panel support list/info/configure/enable/disable/health where applicable; no install/uninstall/download of executable code at runtime. Disable blocks new jobs and drains/cancels safely; active dependents, critical role or in-flight financial work prevent disable. Preserve module data by default; explicit purge only with separate confirmation and tested backup/restore. Module code upgrade is a whole-binary upgrade; migrations are versioned, resumable, backed up and qualified for rollback/recovery. Contributions require rebuild/release; no core file edits other than composition/wiring and necessary build registration.

## Security model
Statically linked Go modules are trusted executable code; permission declarations are NOT a sandbox. Review source, dependencies, lockfiles, licenses and supply chain before build; no arbitrary executable uploads, remote code loading or untrusted runtime extension support. External API clients use scoped authentication and explicit permissions, never direct code execution inside the host. Module web routes enforce host RBAC/CSRF/rate-limit; secrets encrypted/redacted; module jobs tenant/scope aware. No runtime self-update without explicit admin action.

## SDK acceptance
Ship schema and validator, dependency resolver, CLI generator (proposed: ibs module:new), test harness for hooks and permissions, compatible compiled sample notification + NAS adapter + UI widget modules, lifecycle tests (registration/enable/disable/binary upgrade/rollback/export), dependency conflicts/cycles, negative capability tests, API compatibility checks. Demonstrate adding a new module via Go package and composition-root registration, without changing core implementation, optional module failure isolation, mandatory module disable rejection, preservation of data across upgrade. Support source-level contributions using public Go contracts and documentation; compile into a new release. Public REST/OpenAPI remains the supported runtime integration surface.
