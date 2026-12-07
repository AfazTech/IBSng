# Extension platform and SDK — normative target

## Design
Core is the smallest stable runtime: module registry/dependency resolver, configuration/secrets, identity/RBAC, event dispatcher, transactions/outbox, job/scheduler interfaces, audit, health, API and UI registries. Domain modules expose typed contracts; no direct access to other modules' private models/tables. Required AAA, ledger, subscriber, policy and session dependencies cannot be disabled while needed; module graph acyclic. Optional features independently installable. First-party modules use same SDK as third-party modules; no special hidden hooks. Do not confuse modularity with distributing every module as a service.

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
| Protocol/dictionary | Python adapters, vendor dictionaries, approved transport capabilities |

Each hook has typed input/output, version, order, timeout, failure semantics and permissions. Before/after domain events, strategy interfaces, scoped command/query buses. Deterministic ordering (priority + stable ID), prohibit recursive cycles, trace execution. Mandatory auth/policy failures reject; optional enrichment failure follows declared safe fallback; critical financial handlers transactional; asynchronous listeners use outbox + idempotency. Optional UI failure cannot break base dashboard. No module can bypass authentication, accounting, RBAC or ledger invariants through a public hook.

## Package format
PHP Composer package with explicit Laravel ServiceProvider registration; Python package with declared entry points and approved adapter ABI; module UI assets built at deploy time, not arbitrary remote scripts. Cross-language module may ship both packages and shared manifest. Host SDK exposes semantic versioned contracts, schemas, extension registry, test kit, sample packages, CLI and author documentation.

Illustrative manifest (schema to implement and validate, not executable yet):
```json
{
  "schemaVersion": 1,
  "id": "example.nas-monitor",
  "name": "NAS Monitor",
  "version": "1.0.0",
  "sdk": "^1.0",
  "requires": {"core.nas": "^1.0"},
  "conflicts": {},
  "entrypoints": {"php": "Example\\\\NasMonitor\\\\ServiceProvider"},
  "capabilities": ["nas.read", "events.subscribe", "ui.widget"],
  "permissions": ["nas-monitor.view", "nas-monitor.manage"],
  "configSchema": "config.schema.json",
  "migrations": "database/migrations",
  "events": ["nas.status.changed.v1"],
  "license": "MIT"
}
```
Manifest also supports supported host/runtime/DB versions, Python/UI entrypoints, required vs optional dependencies, checksums/signature metadata, publisher, health checks, upgrade hooks, retention/export hooks, routes and capabilities. Namespaces for permissions, routes, tables, job names, events, keys and assets; validate collision and dependency DAG. Secrets are references to host-managed secret storage.

## Lifecycle
discover -> validate schema/signature/provenance/license -> resolve versions/dependencies/conflicts -> review capabilities -> explicit admin approval -> staged install/build -> migrations with backup + preflight -> activate -> health check -> enabled. Failures rollback activation/configuration and use tested recovery for non-transactional migrations. Support list/info/install/enable/disable/upgrade/export/uninstall through authorized CLI and admin manager. Dry-run plans, dependency graph, version constraints, audit and maintenance mode. Disable blocks new jobs and drains/cancels safely; prevent disable/uninstall with active dependents, critical role or in-flight financial work. Preserve module data by default; purge requires separate explicit confirmation and tested backup/restore. Upgrades support compatibility windows, additive schema, resumable migrations, versioned data export.

## Security model
In-process PHP/Python packages are trusted executable code; permission declarations are NOT a sandbox. No automatic execution from arbitrary uploads or remote URLs; allowlisted verified releases, review dependencies and lockfiles, explicit install privileges, separate administrative permissions and audit. Untrusted extension support only via separate isolated process with scoped authenticated API, resource limits, denied-by-default network/filesystem; not promise arbitrary code sandboxing. Module web routes enforce host RBAC/CSRF/rate-limit; secrets encrypted/redacted; module jobs tenant/scope aware. No runtime self-update without explicit admin action.

## SDK acceptance
Ship schema and validator, dependency resolver, CLI generator (proposed: ibs module:new), test harness for hooks and permissions, compatible sample notification + NAS adapter + UI widget modules, lifecycle tests (install/disable/upgrade/rollback/export/remove), dependency conflicts/cycles, negative capability tests, API compatibility checks. Demonstrate adding new module without core file edits, optional module failure isolation, mandatory module disable rejection, preservation of data across upgrade. Support third-party module development independently using public contracts and documentation.
