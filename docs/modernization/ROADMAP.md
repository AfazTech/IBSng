# Execution roadmap — strict dependency and acceptance plan

P00 is DONE within its frozen audit scope; P01 onward remain NOT_STARTED. [ADR-0003](adr/ADR-0003-go-single-binary.md) governs the target stack. Planning commit is not implementation. Each phase has tasks below, the eight QUALITY gates, and explicit exit conditions. Parallelize only independent work; never advance a dependent phase around a blocked prerequisite. Add tasks for newly discovered features; never reduce scope to meet schedule.

| Phase | Depends | Tasks (ordered within phase) | Exit criteria |
|---|---|---|---|
| P00 Audit & baseline | — | 00.1 recursive feature inventory; 00.2 legacy schema/config/API/UI/addon mapping; 00.3 vendored PyRad diff/license; 00.4 isolated reference fixtures; 00.5 threat model, performance baseline and ADRs | Pinned and reviewed baseline inventory; legacy fixtures, dependency/license inventory, measured baseline or explicit blockers; all identified obligations assigned; complete semantic review before each replacement and independent P11 completeness proof |
| P01 Foundation | P00 | 01.1 lock supported Go, RADIUS candidate, pure-Go driver candidates and Vue/TypeScript/Vite/Tailwind build dependencies; 01.2 Go layout, contracts, config, embedded assets; 01.3 CI/lint/race/fuzz/test harness; 01.4 portable CLI/HTTP/health/logging and standalone binary smoke | Reproducible builds and smoke tests, no distro assumption, first green CI on real code; embedded UI served by executable with no runtime toolchains |
| P02 Module kernel & SDK | P01 | 02.1 static descriptor/registry/DAG; 02.2 typed Go contracts/permissions/hooks; 02.3 enable/disable lifecycle and embedded migrations; 02.4 CLI SDK/test kit; 02.5 compiled reference modules | New built-in module registers at build time without core implementation edits; dependency and negative lifecycle/security tests, versioned contracts, no runtime code loading |
| P03 Persistence & migration | P01,P02 | 03.1 Go repositories/typed database abstraction, embedded schema/migrations/constraints; 03.2 portable transaction semantics; 03.3 legacy mapping/import/export; 03.4 backup/restore; 03.5 DB matrix | Actual supported drivers pass migration and concurrency tests; exact reconciliation, no unknown fields |
| P04 RADIUS transport & adapters | P01,P02 | 04.1 Go RADIUS runtime/library qualification; 04.2 differential tests against frozen PyRad/legacy fixtures; 04.3 embedded dictionaries/vendor/transport adapters; 04.4 typed in-process policy/accounting interfaces; 04.5 packet/security/performance/fuzz tests | Wire compatibility and secure parser/authenticator tests; legacy modifications preserved via adapters/patches; verified packet fixtures |
| P05 Identity, users, policy & AAA | P03,P04 | 05.1 admin/RBAC; 05.2 subscriber/group/policy; 05.3 credential methods; 05.4 auth decision/authorization/reservations; 05.5 NAS/client management | Real Access-Request -> verified decision and attributes; concurrency/permission/fail-closed tests; all mapped AAA features |
| P06 Accounting, billing & sessions | P05 | 06.1 durable inbox/outbox; 06.2 session state and reconciliation; 06.3 tariff/credit/ledger; 06.4 duplicate/retry/out-of-order/failure tests; 06.5 CoA/disconnect | Golden balances and sessions exact; no lost acknowledged data/double charging; crash recovery tested |
| P07 Legacy domain & integrations | P05,P06 | 07.1 IP pools/bandwidth; 07.2 reports/stats/snapshot; 07.3 messages/events/scripts/VoIP; 07.4 all RAS/addons; 07.5 XML-RPC & other interfaces; 07.6 every remaining ledger ID | All legacy backend/integration IDs VERIFIED with fixtures; no abandoned adapter |
| P08 UI & user experience | P02,P05,P06,P07 | 08.1 Vue 3/TypeScript/Vite/Tailwind design system/i18n and embedded build; 08.2 admin panel; 08.3 subscriber panel; 08.4 complete reports/settings/help; 08.5 built-in module settings/widgets; 08.6 accessibility and E2E | Every legacy UI workflow/field/permission mapped and verified; no visual simplification removes behavior |
| P09 Extensibility & additions | P02,P07,P08 | 09.1 build-time Go SDK docs/compiled reference modules; 09.2 REST/OpenAPI/webhooks; 09.3 notifications/monitoring; 09.4 optional new features with NEW IDs | Public SDK versioned; cross-module contracts proven; additions not credited as parity |
| P10 Deployment & upgrade | P03,P07,P08,P09 | 10.1 single executable release matrix, optional OCI/native runbooks; 10.2 setup wizard/config validation; 10.3 CLI install/serve/status/config/backup/restore/migrate/module list/doctor/version and rollback; 10.4 upgrade rehearsals and OS matrix | Fresh install + upgrade/restore on certified environments; no global OS changes; portable foreground executable; prove clean target runtime without language toolchains, web server, broker or external DB when SQLite selected |
| P11 Release hardening | P10 | 11.1 full parity audit; 11.2 fuzz/security/ASVS; 11.3 load/soak/chaos; 11.4 real NAS/device qualification; 11.5 data and UI reconciliation; 11.6 reproducible builds/SBOM | Zero unverified/blocked/missing legacy IDs; zero critical/high unresolved findings; accepted SLOs; full gates and evidence |
| P12 Release candidate & stable | P11 | 12.1 release candidate in isolated staging; 12.2 upgrade/rollback rehearsal; 12.3 owner sign-off; 12.4 versioned release/changelog | Owner approves merge/release; no automatic production deploy; final tested SHA and artifacts documented |

## Netrix operations and compatibility phase obligations
[OPERATIONS](OPERATIONS.md) is normative; the following additions are part of existing phase exits, not a parallel roadmap.
| Phase | Additional acceptance |
|---|---|
| P01 | Netrix CLI/binary, structured logging facade, separate sinks, rotation, redaction, bounded buffers, disk-full health and clean-host smoke |
| P02 | Built-in audit/log/migration/compatibility contracts, permissions and module registry; no dynamic code |
| P03 | IBSng schema detection, read-only consistent snapshot/dump intake, dry-run, mapping, checkpoints/resume, import verification, backup/restore |
| P04 | RADIUS auth/accounting/CoA stream correlation, secret redaction, real protocol fixtures |
| P05 | Common REST/XML-RPC identity and policy services, durable audit and permission mapping |
| P06 | Exact migrated billing/session reconciliation, durable audit, no dual charge, failure/replay cases |
| P07 | All legacy XML-RPC methods and newly found methods with legacy wire semantics, RBAC and differential fixtures; remaining migration/integration mappings |
| P08 | Embedded Log Center, migration wizard, operations/session/NAS dashboards with RBAC and bounded live updates |
| P09 | Versioned REST/OpenAPI, signed webhooks, compatibility mapping/docs; additive NEW capabilities only with ledger and acceptance |
| P10 | Netrix distribution, migration/cutover/rollback rehearsal, diagnostic/backup/upgrade tooling |
| P11 | Independent zero-loss reconciliation, dual API security and method completeness, migration verification, audit durability and log pressure/load tests |
| P12 | Owner approval and documented release/cutover readiness |

## Baseline handoff
P00 audit scope closed per [ADR-0002](adr/ADR-0002-p00-audit-handoff.md). [Handoff](audit/HANDOFF.md) is a mandatory input to phases P01–P10, with per-obligation characterization before replacement, relevant phase exit gates and final P11 reconciliation of all obligations including unknown/new discoveries. This sequencing change does not reduce release scope. P00-014's prior exhaustive review finding is not converted into a semantic PASS.

## Vertical checkpoints
After P01, produce one minimal working boot slice; after P04, one real wire-level RADIUS fixture; after P05, one full user -> NAS -> Accept/Reject slice; after P06, one full session -> usage -> balance -> disconnect slice; after P08, end-to-end admin and subscriber workflows. Tests stay in CI thereafter. UI shell may be developed earlier independently, but final UI parity gate depends on mapped backend. Optional improvements (RadSec/RADIUS 1.1, HA, new reporting) get ADR and separate acceptance; do not delay parity for speculative additions.

## Task states and change control
NOT_STARTED, IN_PROGRESS, BLOCKED, REVIEW, DONE. Checkpoint each task, update progress and feature ledger. Any change in phase dependency, public contract, security or parity scope requires ADR and relevant approval; no unilateral removal. Phase may not be marked DONE based on percentage, commit count or passing unrelated tests. Owner approval for stable release and production changes.
