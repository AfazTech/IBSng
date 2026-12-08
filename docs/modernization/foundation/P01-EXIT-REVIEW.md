# P01 exit assessment — 2026-12-08

**P01 IN_PROGRESS. Foundation implementation expanded; strict phase exit not met.** No new legacy feature is promoted to VERIFIED, no P02 advancement and no release waiver. Frozen 890 records and 607 named ledger unchanged. The source review remains fully statically screened, not 890 individual semantic proofs.

## Code and actual target tests

Target runtime Linux amd64, Netherlands isolated non-root lab, Go 1.27.4, Node 24.23.0, AMD EPYC 5 vCPU. Tested exact code commit 2d5edadbae6d4d5eb75655c56e783f4d7c6d949b. Workflow-only fix 733c1f9fe0cd10fac7d41e1f84af79542688dd5f does not change application sources. No production deployment.

- Lifecycle, typed worker limits, bounded class-aware queue, cancellation and drain, non-durable periodic scheduler with 3 startup modes, civil-time daily planning and embedded tzdata, actual maintenance runner, local background/health endpoints. Auth/accounting metrics contract only, not active RADIUS traffic. No daily durable dispatch or DB-backed jobs yet.
- Logging: independent stream level/rotation size/time/retention/compression, fixed bounded asynchronous queues, error mirrors with correlation, free-space check on Linux/macOS/Windows, explicit retention reduction, safe operational diagnostics. No authoritative audit. Free space is best effort, not an OS reservation; write errors and pressure counted; shutdown can block if disk I/O blocks; dynamic diagnostic expiry and full domain field safety not complete.
- Executed exact revision: gofmt check, npm ci, Vue typecheck/Vite build, go vet -tags netrix_ui ./..., go test -tags netrix_ui -count=1 -coverprofile, standalone static build and smoke, deterministic repeat build, load harness. All exited 0.
- Package statement coverage CLI 88.2%, background 86.5%, config 92.7%, HTTP 96.0%, lifecycle 98.7%, logging 91.2%, metrics 100%, scheduler 93.1%, embedded UI 94.4%, workers 95.4%; overall 93.0%. Not a changed-code coverage measurement; no coverage gate promoted on that basis.
- On 6e62201 formatted target lab source, bounded Go fuzz tests PASS: config 40,542 executions; loopback listen 8,323; 3s requested per target with 2 workers. No exhaustive fuzz claim.
- Linux amd64 ELF statically linked, SHA256 cc4813bd2705bc0ab9afc1a764e821e0144d65a0ead2c98a534e07602016e46d, two consecutive builds byte-identical. Not a release artifact.
- Earlier matrix CI e7f77d3fbbd2af1c3619e35c486de719b1c7bbbc [48028445198](https://github.com/AfazTech/IBSng/actions/runs/48028445198) green. Latest application revision CI [48029394355](https://github.com/AfazTech/IBSng/actions/runs/48029394355) failed before jobs because JS replacement interpreted dollar-quote in fuzz regex and duplicated YAML suffix. Corrected workflow-only commit 733c1f9; [48029744070](https://github.com/AfazTech/IBSng/actions/runs/48029744070) was queued at evidence collection. No claim of green final CI until observed.

## Bounded actual HTTP load

Command: python3 tests/foundation/load.py on the exact built binary. Isolated loopback, 16 persistent HTTP clients, 250 requests each, 32 warmup requests, JSON logging queue 64 per stream, max_bytes 1 MiB, 2 gzip archives, reserve 64 MiB. No external traffic or credentials. All 4000/4000 HTTP liveness requests successful, zero HTTP errors, 1.171 s, 3417.3 req/s; p50 3.398 ms, p95 11.535 ms, p99 17.426 ms; startup 22.946 ms, shutdown 6.263 ms, peak RSS 14072 KiB; exit 0. **313 operational records dropped** under pressure; /health/logging correctly returned 503 degraded. This is a bounded pressure observation, not a no-drop guarantee, full soak, accepted throughput SLO or RADIUS benchmark. Actual log drop recovery/throughput and full load review remain required.

## Review and outstanding phase gates

The [48-row named implementation crosswalk](p01-review/named-implementation.jsonl) is separate from the frozen source index. It records actual partial modern paths and tests, or absent implementation, for each named P01 row. All 48 remain unverified; 75 prior config records, 602 symbols and 165 paths retain their original source-screened states (including six bytecode drifts). All IDs remain tracked; no blanket reference-only disposition or movement to later phases. Independent second-pass semantic review of these and new discoveries must reconcile each relevant P01 obligation, including safe internal/reference replacements. Shared domain runtime gates remain in original phases.

| Gate | State |
|---|---|
| Implementation | Partial: remaining named/config/library contracts, secure log facade/reload, daily persistence and full relevant acceptance. |
| Automated | Target lab tests, smoke and fuzz pass; changed-code coverage and exact final CI still open. |
| Integration/parity | Local foundation and earlier candidate DB/RADIUS tests pass; no complete per-obligation parity or domain traffic. |
| Security | Safe config, paths, logging canaries/pressure and packet metric tests; complete threat/review/dependency/license evidence open. |
| Performance/reliability | Actual bounded load, drops correctly visible; operational throughput/soak, shutdown blocked I/O and phase SLO not closed. |
| Portability/data | Previous matrix green; final workflow rerun open; actual DB and migration gates not certified. |
| Documentation | Checkpoints, typed config and build instructions; remaining contract/runbook evidence open. |
| Independent review/reproducibility | Deterministic binary and frozen review hashes verified; independent phase-level semantic review unresolved. |

Next unblocked work: final CI result; improve bounded logging throughput and close timeout, exact typed legacy config and shared utility contracts, reconcile each source obligation with verified implementation or reviewed reference-only disposition. No gate waiver.
