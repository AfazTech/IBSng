# Modernization progress — durable checkpoint

Baseline: main@3a3d56c8f2b619b12901ca5d71a93899a14a0ccf.
Status: P00 DONE (baseline audit and handoff scope, ADR-0002); P01 IN_PROGRESS. Target boot slice, embedded Vue, candidate dependencies and Linux/Windows/macOS CI qualified; phase exit remains open for assigned legacy obligations and remaining quality gates. Exhaustive semantic review remains a mandatory pre-replacement and P11 gate.

| Phase | State |
|---|---|
| P00 Audit | DONE |
| P01 Foundation | IN_PROGRESS |
| P02 Module kernel | NOT_STARTED |
| P03 Persistence | NOT_STARTED |
| P04 RADIUS | NOT_STARTED |
| P05 AAA | NOT_STARTED |
| P06 Accounting/billing | NOT_STARTED |
| P07 Legacy domains | NOT_STARTED |
| P08 UI | NOT_STARTED |
| P09 SDK/additions | NOT_STARTED |
| P10 Deployment | NOT_STARTED |
| P11 Hardening | NOT_STARTED |
| P12 Release | NOT_STARTED |

## Architecture checkpoint — 2026-12-08 (planning only)
- Owner-approved stack: Go backend/RADIUS/HTTP/REST/CLI, embedded Vue 3 + TypeScript + Vite + Tailwind, modular monolith, built-in modules only, single executable per target. See [ADR-0003](adr/ADR-0003-go-single-binary.md).
- Prior Laravel/Python target is superseded; historical P00 evidence and reference tools remain unchanged. No modern runtime code added and no implementation or parity status promoted. Frozen ledger and all P00 handoff obligations remain binding.
- Next: P01.1 qualify and pin supported Go toolchain, maintained RADIUS library, pure-Go DB drivers and frontend dependencies; establish standalone binary build/smoke and evidence. Exact versions/library choices not yet certified.
- Evidence: documentation/architecture update only; runtime, security, portability and performance gates NOT_RUN for modern implementation.

## Product checkpoint — 2026-12-08 (planning only)
- Product name selected: Netrix; CLI/binary `netrix`. Repository remains AfazTech/IBSng; modernization branch only. [ADR-0004](adr/ADR-0004-netrix-operations-compatibility.md) and [OPERATIONS](OPERATIONS.md) record separate professional log streams/durable audit, migration engine, dual REST/XML-RPC API, operations and recovery capabilities.
- No implementation or parity status promoted. Frozen legacy ledger and evidence unchanged. New capabilities require NEW IDs before implementation; mandatory compatibility/migration obligations map to existing and newly discovered LEG IDs.
- Next remains P01.1 Go dependency qualification and standalone foundation; integrate logging early. Runtime tests NOT_RUN for this docs checkpoint. Name availability/trademark not verified; no repository rename.

## P01.1-001 — initial Go foundation (2026-12-08)
- Scope: independent foundation work only, no replacement of legacy paths or behaviors; reviewed P00 handoff. [ADR-0005](adr/ADR-0005-foundation-toolchain.md), [foundation instructions](foundation/README.md).
- Implemented development CLI help/version, local loopback-only HTTP liveness, graceful shutdown, structured JSON lifecycle diagnostics and tests; no new legacy feature claimed. Exact Go 1.27.4 selected from official download list; other dependency selection remains pending. Added no-slogan rule.
- State: IN_PROGRESS; all implementation tests NOT_RUN at this commit. No CI/production qualification. Local Git/network DNS unavailable, Netherlands SSH returned CONNECTION_BUSY, local Go 1.23.2 not target. No P00 ledger changes.
- Next: verify exact committed source locally where possible and target Go 1.27.4 when available; record actual evidence. Then complete dependency qualification and embedded UI/logging foundation. No phase closure.

## P01.1-001 verification — preliminary (2026-12-08)
- [Evidence](foundation/P01.1-001.md), tested implementation a522c2e64411141dc94ac4b20eaefcca5ef2af3d. Exact Go source blobs verified; temporary Go 1.23.2 module directive override only for offline preliminary checks, not committed.
- gofmt/vet, 4 named tests, race tests, statically linked Linux build and real HTTP/SIGTERM/JSON log smoke passed. CLI coverage 57.8%, HTTP 90.0%; target Go 1.27.4, CI and remaining quality gates not yet qualified. P01 remains IN_PROGRESS.
- Next: target toolchain and dependency qualification, CLI coverage, embedded Vue build and separated logging foundation. No legacy feature status changes.

## P01.2-001 — config and operational log streams (2026-12-08)
- Independent foundation slice while exact target toolchain/dependency qualification remains open; no legacy behavior replaced. Implement strict bounded JSON configuration, optional CLI config file and explicit listen override; split app/API access JSON streams, UTC timestamps, size rotation, fixed archive count, private directory/file checks, drop counter/fallback, HTTP log data minimization. Tests added. All required additional log categories and durable audit remain pending.
- No legacy ledger promotion. New foundation behaviors tracked as NEW-FND-001 and NEW-FND-002 in [new-features](foundation/new-features.jsonl). This implementation commit does not claim tests executed yet. P01 remains IN_PROGRESS.
- Next: verify this exact source and record evidence; qualify target toolchain, add missing logging controls and embedded Vue. No phase gate waiver.

## P01.2-001 verification — preliminary (2026-12-08)
- [Evidence](foundation/P01.2-001.md); tested c47decd579f8d375e6e4c18ab71923a2cc1917af, exact source blobs, temporary Go 1.23.2 module directive override only. Initial fixture/format failures corrected; final gofmt/vet, 13 tests plus 13 subtests, race detection and static Linux build PASS. Coverage CLI 90.0%, config 94.9%, HTTP 90.7%, logging 91.0% (package statements, not diff coverage).
- Operational log/config implementation is partial and target-toolchain/CI/security/OS/full logging gates remain pending. No P01 closure or legacy feature promotion. Next: qualify dependencies and target Go, extend log/config controls, embedded Vue and CI.

## P01.2-002 — operations controls and embedded UI source (2026-12-08)
- Strict config rejects duplicate keys, case variants and nulls; registered 12 operational streams, error mirroring, allowlisted attributes, random request correlation and logging degradation endpoint. No authoritative audit or domain functionality claimed.
- Added real Vue/TypeScript/Tailwind status view, Vite config and tagged embedded Go asset handler; backend-only builds explicitly omit UI. Exact frontend direct dependencies selected and database candidates documented; npm transitive lock, real UI build, Go target and RADIUS qualification remain open. See [dependency decisions](foundation/DEPENDENCIES.md).
- Tests added; execution evidence pending. P01 remains IN_PROGRESS. No legacy behavior replaced or parity status promoted.

## P01.3-001 — reproducible frontend and CI foundation (2026-12-08)
- Real Go 1.27.4 and Node 24.23.0 Linux lab obtained and verified against official SHA256. Initial source 1feb6b0: npm generated actual lockfile, npm ci and Vue TypeScript/Vite build succeeded; Go vet and all five tagged packages passed. Race target attempt failed because the lab has no C compiler; runtime CGO-free requirement is unchanged. Lock committed in 451db4c. Added native smoke harness, pinned CI workflow, event IDs and Linux ENOSPC test; final exact SHA tests remain pending.
- No P01 closure or legacy promotion. Remaining gates: verify final source with exact target, CI matrix and scans, lock/qualify Go dependency candidates and review logs/security/portability. Preserve main.

## P01.3/P01.4 verification — 2026-12-08
- [Target qualification and exit review](foundation/P01.3-001.md): real Go 1.27.4, locked Vue build, static executable and native smoke, 19 tests + 19 subtests, reproducible build; candidate SQLite/RADIUS and driver checks PASS. Final code e27d5aae3fc61f209c69bdb1f1d37e90ced32aed CI [48006145583](https://github.com/AfazTech/IBSng/actions/runs/48006145583) green on Linux, Windows and macOS.
- Frozen P01 handoff: 890 assigned records (48 named, 75 prior, 165 paths, 602 symbols). [Deterministic pending-review queue](tools/p01_review_register.py) verified twice against frozen hash; no dispositions claimed. Remaining semantic, logging, performance, security and independent review gates prevent P01 DONE. P02 NOT_STARTED. No legacy promotion.

## P01 source review — 2026-12-08
- [Review checkpoint](foundation/p01-review/README.md), [manifest](foundation/p01-review/summary.json), [notes](foundation/p01-review/notes.json): all 890 assigned IDs screened against 172 pinned baseline sources, 1,170 text files indexed. 48 named source observations, 75 config records (52 keys), 602 tokenized symbol spans, 165 file records; 100 matching bytecode fingerprints, six drift records, seven empty package markers, one archive and 51 source/config/provenance records.
- Generator `171238902c268ca5f773defd887502252fec11da` ran twice with identical output; GitHub evidence commit `f54acf6790a452b7ea9938e906eb959bcf52e0cb` fetched and all 14 shard hashes/notes hash/exact 890 ID set validated PASS. No new runtime tests or legacy promotion. Detailed semantic, call-site/permission/data and independent review remain open; P01 IN_PROGRESS. Next: implement and test lifecycle, scheduler, workers, config, metrics/logging and reconcile shared library/reference obligations before closure.

## P01.4-002 — local lifecycle and panic isolation (2026-12-08)
- Scope: LEG-0001–0006 source-characterized lifecycle foundation, not full AAA admission or module/session shutdown. Added ordered typed startup hooks, mandatory failure stops startup, optional failure degrades, safe failure identifiers, timestamps, cancellation during startup and explicit drain/finish transitions. HTTP foundation-only health and panic payload redaction; /health/ready remains unimplemented. No legacy behavior replaced.
- [Design and acceptance](foundation/P01.4-002.md). Tests added; execution and target CI evidence pending. No legacy promotion; P01 IN_PROGRESS. Shared domain startup, durable drain and remaining 890-record obligations remain open.

## P01.4-003 — bounded worker execution (2026-12-08)
- Lifecycle preliminary target lab tests passed after gofmt and two listener/cancellation tests: CLI 90%, HTTP 95.5%, lifecycle 98.7%, config 92.5%, logging 90.2%, embedded UI 94.4%. Formatted source committed as 23c5812d3345cda5cab839667037c78be191c7bd; exact commit CI pending.
- Added in-process worker pool with hard global/class limits, bounded FIFO per class, explicit overload rejection, safe panic/error isolation, cancellation, drain and immutable counters. Legacy LEG-0071–0077, 0598–0599 foundation subset; legacy 7 initial OS workers replaced by on-demand goroutines, release-time behavior remains unresolved. Queue is non-durable, no accounting or AAA use. New tests pending execution. See [worker slice](foundation/P01.4-003.md). No phase closure or legacy promotion.

## P01.4-004 — periodic and daily scheduler foundation (2026-12-08)
- LEG-0050–0059: bounded registered periodic jobs, delayed/asynchronous/synchronous startup, required synchronous failure blocks startup, fixed delay after completion, cancellation, per-job status, explicit retry on worker saturation, deterministic priority and ID order. Daily wall-clock calculation and catch-up support exact 04:01:05/00:01:05 defaults with explicit timezone and DST gap policy. Durable attempt/success storage, daily dispatch integration, full legacy differential fixtures and independent review remain open.
- In-process maintenance only; not a durable financial/AAA scheduler. Tests added, target execution pending. No legacy promotion or phase closure. See [scheduler contract](foundation/P01.4-004.md).

## P01.4-005 — stream policy and bounded log delivery (2026-12-08)
- Worker and scheduler preliminary target lab: Go 1.27.4 vet and 20 repeated runs PASS; coverage workers 98.1%, scheduler 93.1% after cancellation/priority tests and embedded tzdata. Formatted tested source committed b2d46ed9d05c4946c19a5746209270e47ff02007.
- Operational logging extends startup configuration with independent stream level/size/age/retention/compression, bounded async queues, explicit dropped-event health, gzip archives and rotation across compression mode changes. Legacy config validation remains strict, including nested duplicates/nulls. Tests added; target execution pending. No authoritative audit, full free-space reserve, runtime reload or complete domain log acceptance claimed. P01 remains IN_PROGRESS.

## P01.4-006 — runtime maintenance wiring (2026-12-08)
- Target Go tests for independent log stream policy, gzip rotation and bounded delivery passed; logging coverage 91.6% after archive conflict tests; formatted code f573194f8511ef215d0f8dcacaa6444422bc3a02.
- Worker limits are now strict typed runtime config; actual CLI starts bounded worker/scheduler service and built-in backlog check (startup and every 300s, 60s warning threshold), exposes local /health/background and stops/join/drains on service shutdown. No durable jobs, full RADIUS metrics or subscriber admission claims. Tests pending; P01 IN_PROGRESS.
 
## P01.4-007 — operational log disk reserve (2026-12-08)
- Runtime wiring tested on Go 1.27.4 with actual Vue and clean-path smoke; backlog checker corrected to main worker priority 10 and ERROR severity with sanitized age only. Follow-up endpoint test coverage HTTP 96.0%; background and CLI package coverage still below 90 (84.6%, 88.2%), exact commit e7f77d3fbbd2af1c3619e35c486de719b1c7bbbc CI pending.
- Added portable best-effort free-space guard (Linux/macOS statfs, Windows GetDiskFreeSpaceEx), default reserve 64MiB, compression temporary-space guard and retention reduction on rotation. No global disk reservation or OS mutation. Tests added; target execution pending. P01 remains IN_PROGRESS.

## P01.4-008 — metrics contracts and fuzz gates (2026-12-08)
- Go 1.27.4 lab disk reserve and archive retention tests, full embedded UI build and standalone smoke passed; logging statement coverage 91.2%. Exact formatted source 78a04937c6ee7563217d8f0b63fdacd6630e144b.
- Added immutable typed RADIUS handled/duplicate/mean/max metric contract (LEG-0018–0025, 0036) with no fabricated packet events; real transport wiring and differential timing remain P04. Local process snapshot gains monotonic uptime. Config and loopback parsing bounded fuzz targets and CI execution added. Tests pending execution.
- P01 remains IN_PROGRESS; semantic dispositions, full logging controls, performance and independent phase review remain required. No ledger promotion.

## P01 exit assessment — 2026-12-08
- [Exit assessment](foundation/P01-EXIT-REVIEW.md) and [named implementation crosswalk](foundation/p01-review/named-implementation.jsonl). Target Go 1.27.4 exact code 2d5edadbae6d4d5eb75655c56e783f4d7c6d949b: full UI build, vet, tests 93.0% overall statement coverage, smoke and deterministic static build PASS; fuzz runs 40,542 + 8,323. 4000/4000 real local HTTP requests, 3417.3/s p95 11.535ms; 313 operational log drops and explicit degraded health under pressure.
- Workflow-only fix 733c1f9 corrects malformed fuzz insertion; final [CI 48029744070](https://github.com/AfazTech/IBSng/actions/runs/48029744070) queued when checked. No green claim for final revision.
- P01 remains IN_PROGRESS: 48 named partial/absent crosswalk, remaining 842 subordinate/path records not individually resolved, all 890 still unverified. No frozen ledger mutation, P02 not started. Quality and zero-loss gates unchanged.

## P01.4-009 — normalized legacy settings and packet labels
- Previous corrected workflow CI 48029744070 completed SUCCESS. Source review: core/defs.py, core/defs_lib/defs_defaults.py, core/db/dbpool.py, core/db/db_check.py, radius_server/rad_server.py, core/user/plugins/fast_dial.py. Added typed normalized JSON import catalog for all 52 settings / 75 prior IDs; historical defaults are not live config. WEB_ANALYZER_PASSWORD deliberately excluded from non-secret values and requires secure import. Added exact diagnostic packet labels; actual transport and DB/VoIP behavior remain open. No legacy Python evaluation, no automatic public bind or shell execution. Target tests pending; no verified promotion.
- [Config crosswalk](foundation/p01-review/config-implementation.jsonl); original 890 records unchanged. P01 IN_PROGRESS.

## P01.4-010 — batched log delivery and bounded shutdown
- Normalized legacy settings and RADIUS label tests passed on Go 1.27.4 (catalog 95.5%, metrics 100% statement coverage), formatted tested source 048ba26d2c9498456472b955bfe7847908e7ae14. Prior corrected CI green.
- Added bounded record batches, size/rotation boundaries and per-record drop accounting, single close coordinator, deadline-aware CLI log drain and nonzero exit on failure. Same queue bound, no durability claim. Target tests/load comparison pending. P01 remains IN_PROGRESS.

## P01.4-011 — DB lease and FastDial contracts
- Batch logging on Go 1.27.4: three repeated 4000-request runs (same 64 queue, 16 clients), all 12000 HTTP requests successful; 20/3/0 operational drops versus 313 in prior single run, p95 11.098/9.794/10.678 ms. Target tests repeated 10 times PASS, smoke PASS, logging coverage 90.5%. Formatted source 46c861d6d55910078fba6b37ad991b5afe25683c. Not a no-drop guarantee.
- Source-characterized DB pool defaults 3/20/3600s/60s and non-forced stale lease behavior. New database/sql bounded lease adapter prewarms/pings real handles, hard cap, stale diagnostics, deadline-aware drain; actual SQLite integration added in candidate qualification module. No runtime database initialized by Netrix yet; P03 actual DB matrix/repository and periodic pool integration open. FastDial prefix/index resolver preserves ten-entry lookup, sign/whitespace and negative indexing, separate from subscriber/RAS authorization. Original 600s thread-release import key remains retained, no runtime reader proven.
- Tests pending execution; no legacy promotion or phase closure.

## P01.4-012 — typed expiring diagnostic controls
- Real SQLite lease adapter integration repeated five times: 93.9% statement coverage (separate qualification module), startup failure, prewarm, cap, stale active leases, saturation and non-forced drain PASS. Root policy tests and FastDial 100% PASS; formatted code eb0457cf97d006b9d2e91f2c3c3cf8b1dd29af6b. Batch logging CI 48042946134 SUCCESS.
- Added safe typed diagnostic facade with independent RADIUS in/out, server, registered DB template ID, event ID and worker metadata; bounded 0–900s TTL, atomic in-process policy replacement, debug level 4 worker mode. No raw packet/query/argument inputs. Historical verbosity threshold behavior and real domain callers remain adapter-level acceptance. Runtime startup config supported; authenticated administrative update and durable audit later required. Tests pending. P01 IN_PROGRESS, no ledger promotion.

## P01.4-013 — bounded range and civil-time utilities
- Typed expiring diagnostic tests passed five times on Go 1.27.4, logging 90.6%/config 92.9% statement coverage; formatted source 00b791ac20d04c95fbe15324631f99a11cc387eb.
- Source-characterized core/lib/ranges.py, multi_strs.py, time_lib.py, interval.py, day_of_week.py. Added bounded lazy Cartesian range strings and MultiString clamped indexing, legacy time parser preserving 24 prefix and minute/second=60 quirks, explicit canonical validation before activation, weekday and same-day half-open interval helpers. Resource limit corrects legacy reversed size guard; invalid tariff intervals remain import-review conflicts. No full date/Jalali/Range class parity claimed. Tests pending. P01 IN_PROGRESS.

## P01 follow-up evidence — 2026-12-08
- [Follow-up checkpoint](foundation/P01-FOLLOWUP.md) records f6c9d0436ba22db62b9e97eab050e0722cd09974, 52 typed settings / 75 prior mappings, tested DB lease adapter and FastDial, expiring diagnostic controls, batch logging performance, selected actual Python 2 range/time fixtures. All 48 named rows now have partial foundation evidence, zero VERIFIED; full frozen 890 remain tracked. Exact code vet/tests/build/smoke and five candidate integration tests PASS. Root coverage 88.3%, DB lease separate qualification 93.9%. Final matrix status not confirmed (connection busy); earlier corrected and batch logging CI green.
- P01 IN_PROGRESS. Original phase exit and zero-loss requirements unchanged; P02 NOT_STARTED. Remaining independent semantic/adapter review, gates and domain runtime obligations listed in follow-up.

## P01.4-014 to P01.4-016 — stored values, reusable workers, daily maintenance
- [Exit work checkpoint](foundation/P01-EXIT-WORK.md): exact tested source b7a855c987ec569ed12d883b7737e9cb53c7fbf9, 46 pinned SQL rows (22 fresh/24 later defaults), safe primitive pickle parser, reusable bounded workers, real SQLite daily claim/retry/restart and fencing, seven candidate integration tests PASS. Combined root/integration set-mode statement coverage 92.73% (1608/1734). Prior worker/parser CI green; final matrix pending, local race blocked by missing compiler.
- 101 P01-exclusive / 789 shared obligations. All original 890 retained; no waiver, no VERIFIED promotions. P01 IN_PROGRESS, P02 NOT_STARTED.

## P01.4 — transport reservations, process metrics and admission drain
- [Checkpoint](foundation/P01-TRANSPORT-HEALTH.md): tested application a4c5b9ec6ac55b8c9de71011e62f19e1c6aab683; independent transport running-slot reserve, process metrics and local admission/drain; 20 repeated targeted tests, full tagged root tests, vet, static build and existing standalone smoke PASS. Root coverage 85.1%. Exact application CI 48049686307 green; expanded smoke on 2ded980 passed on Linux. Expanded cross-platform CI 48049932569 not yet confirmed.
- P01 IN_PROGRESS. All 890 frozen obligations retained; no VERIFIED promotion or P02 advancement.

## P01.4 — network and validation compatibility utilities
- Source-characterized pinned IPy/iplib, maclib, general and report_lib using isolated Python 2 reference. Go helpers preserve observed address formats, strict prefix alignment, historical range rounding with explicit activation blocker, bounded enumeration, MAC inspection vs strict activation, ASCII names/email/integer conversion, report bounds and old XML-RPC 0–10 list conversion quirk.
- Go 1.27.4 lab tests: address initial revision 8b0c970 PASS; formatted 77dec24 code vetted and repeated 20 times PASS (legacyutil 95.9% statement coverage). FuzzLegacyAddress 97,478 executions/3s/2 workers PASS after initial SSH timeout. New CI fuzz step added; exact matrix pending. Last pre-change full expanded smoke CI 48049932569 green; subsequent doc-head runs 48050108597 and 48050205851 Linux/Windows passed, macOS cancelled, not a green matrix.
- [17-row network/validation crosswalk](foundation/p01-review/network-validation-review.jsonl): partial contracts only, no full vendored IPy or XML-RPC/domain adapter parity. Original 890 records unchanged. P01 IN_PROGRESS.

## P01 combined coverage gate
- [Coverage evidence](foundation/P01-COVERAGE.md): exact runtime source 4544169, root vet/test PASS (14 packages), seven actual qualification tests PASS, combined statement coverage 1835/1965 = 93.3842% >=90%; root alone 85.8%. Baseline has no Go files; modern runtime Go coverage treated as new statement scope. CI coverage union validates source block identity and count; four harness tests pass. Fixed legitimate zero-statement block handling. Exact application CI 48060723888 SUCCESS; new coverage-gate CI 48061302214 pending at query. Remaining phase criteria unchanged.

## P01.4 — typed legacy statistics
- Source-characterized actual stat_keeper.py, stat_handler.py, stat_main.py and registration/usage call sites in core/server, core/user/user_pool.py and radius_server. 16 names projected in sorted order from real typed input; independent RPC cumulative mean/max/count, cache hit/miss counters, existing RADIUS and process snapshots. Absent services/OS measurements omitted, no fabricated values. No unauthenticated statistics endpoint. Legacy ADMIN/GOD authorization, exact XML-RPC tuple/int representation and domain event wiring remain mandatory in assigned phases.
- Go 1.27.4 lab gofmt, go vet ./internal/metrics and go test -count=20 -cover ./internal/metrics PASS (100% statements), formatted code from fb979b0. [Statistics crosswalk](foundation/p01-review/statistics-review.jsonl) (8 source/call-site notes supporting LEG-0603, separate from frozen P01 symbol IDs; partial only). No phase closure or VERIFIED promotion.
- Dependency inventory observation: main Go module has no external Go dependency; candidate qualification module includes GPL-compatible-review-required third-party notices, including MPL-2.0 MySQL candidate and SQLite/libc multi-license notices. Frontend lock contains 108 entries, 71 installed Linux packages, all declared license metadata present; license labels are not distribution approval. Full candidate/transitive and embedded frontend notice/security review still open.

## P01 dependency inventory and final local verification
- [Dependency review](foundation/P01-DEPENDENCY-REVIEW.md) and [actual notice hash inventory](foundation/dependency-license-inventory.json): 17 used qualification Go modules, 108 npm lock entries (71 installed Linux), 24 non-dev entries with actual notice files; root binary has no third-party Go modules. No final license clearance.
- Exact app 51bd69f: tagged vet/tests 14 packages, 7 qualification tests, four coverage harness tests, combined 1888/2018 = 93.558%, static build and expanded standalone smoke PASS. Coverage-gate CI 48061302214 green all three OS; final source CI not confirmed at capture. P01 IN_PROGRESS; no frozen scope or gate waiver.

## P01 Foundation closure checkpoint

- [Current evidence](foundation/P01-CLOSURE-CHECKPOINT.md) records bounded HTTP admission and shutdown, worker queue compaction, daily lease corrections, clock and calendar behavior, partial log recovery, and reproducible binary and dependency evidence. Local tests at `cf9d124` reported 164 passing root test/subtest events across 14 packages and seven qualification passes. Combined coverage 93.8701%, changed-block coverage 97.3214%. Exact runtime CI [48098290609](https://github.com/AfazTech/IBSng/actions/runs/48098290609) passed on Linux, Windows and macOS for `7df020c`.
- Reviewed 53 worker-specific P01 records and dispositioned six bytecode differences. The frozen register still contains 890 entries (101 exclusive, 789 shared); its remaining entries need individual Foundation acceptance. No Legacy Parity VERIFIED promotion. P01 remains IN_PROGRESS and P02 NOT_STARTED.
- Remaining Foundation work includes reconciling individual config, scheduler, diagnostic and library records against actual behavior; securing logging field/value boundaries; agreeing reliability acceptance from observed pressure and recovery; and completing independent whole-phase review and final licensing disposition.

## P01 Foundation recovery and utility follow-up

- [Current checkpoint](foundation/P01-CLOSURE-CHECKPOINT.md) records independent reviews and verified fixes for scheduler stop wakeup, lifecycle terminal state, torn log tails, interrupted archive publication and transient reopen. It also tracks frozen-source comparisons for MultiStr slicing, ordered weekdays, database wall time, elapsed clock seconds and DST scheduling.
- P01 remains IN_PROGRESS and P02 NOT_STARTED. All 890 frozen IDs and original assignments are retained. Continue source-by-source reconciliation with scheduler time contracts, shared protocol validation and operational acceptance. Record each scoped Foundation test without promoting downstream parity.

## Feature counts
Total baseline features UNKNOWN. Ledger rows total: 607; DISCOVERED 578; CHARACTERIZED 29 (scoped legacy reference only); IMPLEMENTED 0; VERIFIED 0. No complete inventory or parity percentage claimed.

## Checkpoint P00.1-001
- Scope: selected source paths at pinned baseline, ledger initialization, source-derived hazards and planned scenarios.
- Evidence: [checkpoint report](audit/P00.1-001.md), [feature ledger](feature-ledger.jsonl). JSONL parse, required fields, unique IDs, baseline/state checks passed in JS. No functional tests run. Commit contains only audit documentation.
- Gates: 1 partial; 2 document structure checked, runtime NOT_RUN; 3–6 NOT_RUN; 7 partial; 8 review pending.
- Blocker/limitation: local Git checkout unavailable due to DNS resolution; connector reads available. Full recursive inventory and reference runtime pending. Exact dependency lock, licensing/provenance, hardware availability, benchmark target and credential method inventory unresolved.
- Next: P00.1 continue with full recursive baseline path manifest, then core/server XML-RPC and core/admin/user/group/charge inventory; all other source areas, UI, addons, docs and configs remain pending. Follow with characterization fixtures. No replacement application before P00 exit.

## Checkpoint P00.1-002
- Scope: RPC transport/request/response, login, admin and permission APIs, group/charge/user handlers and selected domain authorization.
- Added 94 rows, total 173; previous rows unchanged. [Evidence and hazards](audit/P00.1-002.md). JSONL parse, required keys, unique IDs, baseline/state and previous-prefix checks passed in JS. No functional tests.
- Gates: 1 partial; 2 structure checked, runtime NOT_RUN; 3–6 NOT_RUN; 7 partial; 8 review pending.
- Next: full recursive path manifest; permission definitions, user plugins, action managers, financial rules, VoIP tariffs; remaining UI/config/addons and runtime characterization. No replacement application before P00 exit.

## Checkpoint P00.1-003 — remote lab and automated inventory
- Remote checkout and pinned baseline fetch succeeded on Netherlands Ubuntu lab. Previous DNS blocker does not apply there.
- Full recursive inventory: 2147 tracked paths. Lexical candidate index generated (8676 candidates, NOT feature count). [Inventory script](tools/inventory.py), [summary](audit/baseline-summary.json), [lab evidence](audit/P00.1-003.md).
- Structural inventory checks PASS; no legacy application tests. Ledger unchanged at 173 DISCOVERED. Full semantic inventory and runtime characterization remain pending.
- Constraints: ~4.1 GB free, PHP/Python older than proposed baseline, no Docker/Node/psql; root SSH account, use non-root isolated runtime before executing legacy code.
- Next: bulk review candidate index; no need for per-file GitHub reads.

## Checkpoint P00.1-004 — bulk contract inventory
- 423 static contract candidates across RPC, permissions, user extensions and SQL. Added 163 DISCOVERED ledger entries (112 RPC, 51 permission registry definitions); 336 total; previous entries preserved. Six unresolved RPC registrations remain in catalog.
- [Evidence and caveats](audit/P00.1-004.md), [extractor](tools/contract_inventory.py), [unit tests](tools/test_contract_inventory.py), [catalogs](audit/contracts/). Executed five extractor unit tests on Netherlands lab: PASS. JSONL counts, unique IDs and prefix checked. No application tests or verified parity.
- Next: semantic review of plugin/permission/RPC bodies, resolve six ambiguous RPC entries, SQL field and migration mapping, UI inventory and legacy fixture environment. No phase completion claimed.

## Checkpoint P00.1-005 — billing source characterization
- 22 extracted-source synthetic billing tests executed on Netherlands lab: PASS. [Test harness](tools/characterize_billing.py), [observations](audit/billing-observations.json), [report](audit/P00.1-005.md).
- Exact VoIP rounding and negative raw traffic delta documented as financial compatibility hazards; no behavior change yet. Six ambiguous RPC registrations located at handler-class level; full mapping pending.
- Ledger unchanged: 336 DISCOVERED. Full runtime/differential and modern application tests NOT_RUN. Next: map observations to atomic ledger IDs, audit remaining accounting and DB/UI contracts, resolve RPC methods, build isolated legacy fixtures.

## Checkpoint P00-006 — broad audit / closure review
- Full pinned path manifest and schema/UI/config/addon/NAS/third-party catalogs committed. 2,147 paths indexed; semantic audit still pending.
- Added 15 ledger rows (6 RPC, 9 narrow billing characterization); 351 total. 166 literal RPC registrations mapped at handler level. No verified parity.
- Netherlands: 4 deep inventory tests, 248 upstream PyRad packet/dictionary/security tests and 5 roundtrip rerun tests passed; initial combined run had one CoA Timeout; 537 legacy dictionary attributes loaded. [Closure review](audit/P00-006.md), [threat model](audit/THREAT-MODEL.md), [dependency/provenance](audit/DEPENDENCIES.md), [ADR](adr/ADR-0001-legacy-compatibility.md).
- P00 is IN_PROGRESS; semantic inventory, license, isolated legacy runtime, performance and independent review remain open. No modern application tests executed.

## Checkpoint P00-007 — original provenance and isolated legacy runtime
- Original A1.24 GPLv2 source provenance recovered; COPYING restored and unsupported MIT claim corrected. [Provenance](audit/PROVENANCE.md).
- Built actual isolated Debian 11/Python 2.7.18/PostgreSQL 13.16/PyGreSQL 5.1.2 runtime. Four SQL files imported, 51 tables, 17 public functions; Core init succeeded after explicit lab-only driver shim and two canonical missing seed values. Four live XML-RPC checks passed; charge Boolean encoding failure observed, further test retry blocked by SSH CONNECTION_BUSY.
- Added 21 source-backed ledger rows; total 372. [Runtime evidence and remaining gates](audit/P00-007.md).
- P00 stays IN_PROGRESS; complete semantic mapping, RADIUS/accounting/benchmark smoke, third-party provenance and independent review outstanding.

## Checkpoint P00-008 — actual AAA, accounting and runtime crosswalk
- Real legacy Python 2/PostgreSQL core, synthetic admin/group/charge/user/NAS, PAP Accept/Reject, Start/Alive/Stop and DB reconciliation. 17/17 passed with explicit lab-only compatibility shims; repeated catalog run 18/18 passed. Earlier successful AccountingResponse without durable billing reproduced.
- Credit 1000.00 -> 998.50, charge 1.50 for 3072 bytes. 50 sequential Reject requests p95 3.949 ms (repeat p95 5.078 ms); not concurrent throughput.
- All 793 initialized runtime registry/schema entries mapped to proposed owner module, all 166 RPC and 51 permission entries linked to existing ledger IDs. 13 existing ledger rows now carry partial runtime evidence; count 372 unchanged. [Evidence](audit/P00-008.md), [runtime catalogs](audit/runtime/), [crosswalk](audit/runtime/coverage-crosswalk.jsonl).
- Phase still IN_PROGRESS: remaining semantic audit, third-party provenance, broader benchmark and independent review. No modern parity or release claim.

## Checkpoint P00-009 — concurrent baseline and source contracts
- 19/19 live checks including 200/200 bounded concurrent PAP Reject at 100/s, p95 3.742 ms, zero errors, exact credit reconciliation.
- 454 Python files parsed, 4,464 symbols, 166 RPC bodies linked to ledger, 78 NAS options, 577 UI source contracts, 148 wrappers, 130 addon files, 19 SQL files, 80 license anchors. Added 139 named obligations; ledger 511. [Checkpoint](audit/P00-009.md), [training review](audit/TRAINING-REVIEW.md), [license inventory](audit/LICENSE-INVENTORY.md).
- P00 still IN_PROGRESS: visual document review, semantic completeness/independent review, unresolved component provenance and historical PyRad patch semantics. No feature or gate waived.

## Checkpoint P00-010 — independent structural review and historical protocol audit
- Independent structural validator PASS on 86e20f9, all 2147 baseline anchors, 511 prior ledger IDs, 166 runtime RPC, 454 Python files and 4464 declaration lines.
- Historical upstream PyRad 0.6 is closest sampled tag (normalized similarity 89.2491%); BSD notice identified; detailed nine-module source comparison recorded. 19/19 isolated legacy credential/packet checks passed including RFC 2759, Digest and MPPE field shape.
- Repaired lab copy of manual rendered all 80 pages and contact sheets visually reviewed; targeted pages 32/68, actual Internet/VoIP import source and report option/column anchors traced. Added 63 named obligations; ledger 574. [Checkpoint](audit/P00-010.md), [fixtures](audit/runtime/pyrad-reference-observations.json), [history](audit/pyrad-history.json).
- P00 still IN_PROGRESS: remaining comprehensive semantic completeness review and component/downstream rights disposition. No criterion waived or modern parity promotion.

## Checkpoint P00-011 — subordinate contract register
- 2736 stable source-linked obligations across runtime, UI, addon, migration and configuration catalogs are now independently addressable, with owners, phase, acceptance rule and related LEG IDs where available. [Register](audit/obligations/README.md), [summary](audit/obligations/summary.json).
- 2232 subordinate obligations have no direct named feature link; these are explicitly tracked, not verified or excluded. Catalog extraction is not full semantic review. Dictionary/error/translation and complete path mapping remain separate sources. Feature ledger remains 574 (18 CHARACTERIZED, 556 DISCOVERED).
- P00 remains IN_PROGRESS; no modern implementation or gate waiver.

## Checkpoint P00-012 — bytecode, UI graph, reuse disposition
- 705/705 Python 2.4 bytecode parsed without execution; 10 symbol-drift files, 682 exact declaration anchors, 30/30 comparable archived members identical. Exact recompile blocked by missing C++ compiler. [Evidence](audit/bytecode/summary.json).
- UI graph: 509 include and 498 template links, 140 distinct RPCs, 258 candidate control/parameter matches. Dynamic locales and missing RAS delete error template traced; full graph transfer blocked by CONNECTION_BUSY. [Observed summary](audit/ui-graph/summary.json).
- All 2147 baseline paths classified for conservative reuse disposition; no unresolved component approved for copying. [Provenance disposition](audit/provenance/README.md).
- Ledger 577 (559 DISCOVERED, 18 CHARACTERIZED). [Checkpoint](audit/P00-012.md). P00 still IN_PROGRESS, no phase/gate waiver.

## Checkpoint P00-013 — toolchain installed; exact comparison executed
- Installed g++ 10.2.1 in isolated chroot only; built Python 2.4.6 with non-root/network namespace. 353 normal + 352 -O + 352 -OO compilations succeeded. Final 678/705 normalized code fingerprints match; 27 mismatches in 18 source files remain for semantic review. [Results](audit/bytecode/recompile-summary.json).
- Prior UI transfer blocker resolved: all 577 source and 1089 parameter records committed, 20 unresolved static refs retained. [Graph](audit/ui-graph/).
- [Checkpoint](audit/P00-013.md). P00 IN_PROGRESS; remaining mismatch semantics, full feature mapping and rights review. No modern parity or phase gate waiver.

## Checkpoint P00-014 — consolidated audit and exit review
- Instruction-level review of all 27 bytecode mismatches; 19/19 additional executable policy/pool/snapshot fixtures passed. Ledger 607, 29 CHARACTERIZED.
- Validated all 2147 pinned paths, existing 2736 subordinate contracts, and 6596 additional source anchors. Historical workflow obligations and 20 static UI reference dispositions recorded. [Exit review](audit/P00-014.md).
- P00 REVIEW, not DONE under strict semantic completeness and review criteria. No gate waived. P01 NOT_STARTED.

## P00 final exit — DONE (audit scope)
- Final run on 53b4682: all 2147 paths, 607 named IDs, 2736 prior obligations and 6596 source anchors validated again; reproducible 12092-record phase handoff, 51-table schema map and 166-RPC security map generated. Second-pass PASS and repeat output hash checks PASS.
- [P00 exit](audit/P00-EXIT.md), [handoff](audit/HANDOFF.md), [ADR-0002](adr/ADR-0002-p00-audit-handoff.md). Strict prior exhaustive semantic completeness not certified; explicitly assigned review before each affected replacement and final independent P11 reconciliation. No status promotion, scope deletion, or release waiver.
- Next: P01.1 lock supported dependency versions and establish reproducible build foundation. P01 is unblocked but NOT_STARTED until code/test evidence exists.

## Checkpoint template (append per task)
- Task / state / date UTC:
- Source and target paths, feature IDs:
- Scope / criteria / risk / ADR:
- Implementation SHA:
- Gates (1–8), commands and actual evidence:
- Tests pass/fail/skip, environment, artifact links:
- Blockers / remaining gaps:
- Next unblocked task:
