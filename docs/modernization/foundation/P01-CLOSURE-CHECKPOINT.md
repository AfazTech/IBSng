# P01 Foundation checkpoint

P01 remains **IN_PROGRESS**. P02 remains **NOT_STARTED**. Baseline `3a3d56c8f2b619b12901ca5d71a93899a14a0ccf`. Work, commits and CI are confined to the `modernization` branch. No merge, release or production deployment was performed.

## Implemented and reviewed

- The HTTP listener enforces local request authority, closes on canceled startup, bounds accepted TCP connections to 128 and interrupts pre-header sockets during drain. Requests already executing follow bounded server shutdown. The lifecycle regression intermittently failed before the socket fix. After that fix, 35 repeated tagged HTTP race runs passed, including a real stalled-header connection.
- Worker dispatch compacts canceled queue entries in one pass. Daily maintenance accounts for claim latency in the lease and fences expired callbacks. Periodic scheduler snapshots reap completed work after stop. See the scheduler and worker tests at `e7bceae6ce72764a43306b3f6e39d35d2700abb5`.
- Reviewed and individually dispositioned all six historical binary divergences. The [bytecode review](P01-BYTECODE-REVIEW.md) contains nine synthetic reference comparisons and an additional Go address-boundary fixture. The [calendar review](P01-CALENDAR.md) describes five scoped per-symbol tests and remaining Legacy behavior, including the typed ambiguity and nonexistent-wall-time policy.
- [Threat model](P01-THREAT-MODEL.md), [dependency review](P01-DEPENDENCY-REVIEW.md) and [embedded notices](P01-EMBEDDED-FRONTEND-NOTICES.md) cover the scopes evaluated. Both Go vulnerability scans and npm audit found zero vulnerabilities in their tested scopes. Gitleaks found zero unignored findings in the tracked modernization scope after exact triage of 42 false-positive fingerprints. A synthetic canary was detected before removal. Three CycloneDX reports were generated locally for the Linux Go binary, Go qualification dependencies and frontend lockfile. CI records the binary checksum and source commit, and packages Go distribution notices with these reports.
- Logging preserves records that reached disk after an incomplete write and removes only the incomplete tail when it can be safely truncated under the stream lock. If recovery truncation fails, the affected stream stops writing. Linux kernel `/dev/full` and an isolated `RLIMIT_FSIZE` child exercise ENOSPC and partial file writes, respectively. Regular file writes resume after removal of the test limit.

## Frozen review register

Recomputed all 14 shard hashes and record counts, and checked unique IDs. The frozen manifest has 890 rows and zero full Legacy Parity verifications. It contains 101 P01-only obligations and 789 shared obligations. Shared assignments are 591 with P04/P05/P07, 139 with P03, and 59 with P07. The named implementation crosswalk still has 48 partial rows. This count exercise and targeted disposition of the six bytecode paths do not count as a finished per-record Foundation acceptance review. Every frozen ID and downstream assignment remains in the original register.

## Executed performance and test evidence

Linux amd64, kernel 6.18.64, AMD EPYC 9V74, Go 1.27.4 and Node 24.23.0. All datasets and traffic were local and synthetic. Exact runtime checkout `84997fcd15d9cb1d2fc71fb301c8c14df2e34343` passed gofmt, pinned Vite/Vue build, vet, Staticcheck v0.8.2, 161 root test and subtest pass events across 14 packages, 7 actual qualification tests and the full race suite. Combined coverage was 2,031/2,163 statements (93.8974%). The intersection of new/modified Go lines since `2f175b9` with Go cover blocks was 186/189 statements (98.4127%). This counts whole instrumentation blocks intersecting changed lines. The coverage-harness suite had four passes. The previous qualification run at `0e6942c` also passed 697 upstream RADIUS test and subtest events.

Four fuzz targets at `84997fc` passed with two workers and a three-second budget per target. Config 67,209 executions; HTTP listen 31,129; stored primitive 113,550; legacy IP 149,625. Two identical CGO-free builds produced SHA-256 `0837c67ecfcbccde41498907dc3f21e43b638dc9113d0f577785cc8fc655ef8b`. The standalone test started with an empty PATH and checked the embedded UI, health and log streams.

| Run | Result |
|---|---|
| Worker canceled-queue dispatch, 65,536 tasks, 3 timed iterations, setup excluded | 7,032 ms/op at `2f175b9`, 2.83 ms/op after compaction |
| HTTP soak on `84997fc`, one process, 16 clients, 100 rounds, 64-record log queue | 400,000/400,000 responses, zero HTTP errors in 64.920 s, 6,161.4 requests/s |
| Same HTTP soak | p50 1.722 ms, p95 6.837 ms, p99 12.205 ms, peak RSS 16,008 KiB, process exit 0 |
| Same HTTP soak | 945 operational log drops, health returned HTTP 503; no durable audit or AAA throughput inference |

The updated [53-row worker review](P01-WORKER-REVIEW.md) validates all worker source IDs against baseline blobs and the exact modern test events, with two independently exercised wrapper reference cases. It is a scoped review of 53 exclusive rows. The six historical divergence rows are a separate set of shared records.

The logging follow-up execution at `7df020c54a4324a9846163348a21180265a45355` passed vet, Staticcheck, race, repeat static build and standalone smoke. The repeat binary digest was `6e354a7dc2f5fddbaad3fdaab5f13b32aaa1825f484d411d49d3053cba0f7f69`. The updated 100-round soak passed 400,000/400,000 requests in 57.951 seconds (6,902.4 req/s), p50 1.640 ms, p95 5.825 ms, p99 9.332 ms, peak RSS 16,424 KiB. It recorded 466 operational drops and returned logging health HTTP 503. These numbers describe bounded local HTTP only.

At `c5a63700c4ab954aebe4bf3d0c5055549b88f83a` an added failure-path test verified that a stream seals and preserves its incomplete tail when truncation is unavailable. The root suite reported 163 passing test/subtest events across 14 packages. The seven qualification tests from `84997fc` cover identical DB and scheduler sources. Combined coverage reached 2,040/2,174 statements (93.8362%) and 199/205 statements (97.0732%) across blocks intersecting changed Go lines relative to `2f175b9`.

The earlier soak and unit results apply to the stated runtime SHA. The latest partial-write recovery tests passed five race repetitions. See the native [CI workflow runs](https://github.com/AfazTech/IBSng/actions/workflows/netrix-foundation.yml?query=branch%3Amodernization) for exact OS-by-OS results. [Run 48097584362](https://github.com/AfazTech/IBSng/actions/runs/48097584362) passed on Linux, Windows and macOS for `84997fc`. [Run 48098290609](https://github.com/AfazTech/IBSng/actions/runs/48098290609) repeated all three successfully for `7df020c`. Earlier CI runs had a failing Go test stage; missing detailed unauthenticated logs were worked around by local reproduction and more granular CI annotations.

## Startup edge-case follow-up

Application commit `cf9d124577a7dfdeafa7da3e63d6c86170533c64` fixes a canceled start with no scheduler jobs and a lifecycle hook exiting its goroutine without returning. Both regression paths passed 25 tagged or targeted race repetitions. On the exact published source, gofmt, vet, Staticcheck, 164 root test/subtest results, seven real qualification tests, full root race, repeat CGO-free build and standalone embedded UI smoke passed. Combined statement coverage was 2,052/2,186 (93.8701%). Changed-block coverage relative to `2f175b9` was 218/224 (97.3214%). Repeat binary SHA-256 `dd8d844de413fe5dfb6243087d8375c2d007946da35b25025c9c8c4fe618fbf1`. Native results for this application are tracked in [run 48099653059](https://github.com/AfazTech/IBSng/actions/runs/48099653059).

## Open phase acceptance

| Gate | State and remaining evidence |
|---|---|
| Implementation | Open. Finish atomic source obligations, including full legacy calendar/reference contracts, and complete Foundation log and config safety boundaries. |
| Automated testing | Substantial local evidence. Repeat final matrix and coverage after the remaining implementation. |
| Integration and parity | Open. Complete the identifier-by-identifier Foundation crosswalk and remaining behavior-based legacy differentials. Preserve downstream domain and adapter acceptance. |
| Security | Scoped threat analysis, dependency and secret scans complete for cited SHA. Complete remaining raw-log value controls and platform-specific operational assumptions in the threat model. |
| Performance and reliability | Bounded local HTTP and queue tests completed. Log drops observed; complete load acceptance, recovery and agreed phase-level criteria before signing off. |
| Portability and data | Single static binary and embedded UI tested. Native CI still needs verification for the final phase SHA. Candidate DB evidence does not certify production migration. |
| Documentation | Checkpoints and source crosswalk slices updated. Most individual semantic acceptance records remain open. |
| Review and reproducibility | Independent code, security and bytecode slices reviewed. Full independent phase closeout and exact-head CI evidence remain open. |

Remaining later-phase responsibilities retain their original acceptance criteria, including persistence and schema reconciliation, authenticated transport/domain adapters and end-to-end XML-RPC method evidence. Full license disposition for remaining candidate packages and broader distribution packaging is still open. Keep P01 open until the remaining Foundation obligations are individually reconciled and all gates have final evidence.

## Normalized configuration test evidence

At the commit containing this checkpoint, the 75 configuration references in the [per-ID table](p01-review/config-implementation.jsonl) match their pinned source blob hashes and cover 52 distinct catalog keys. Every non-secret key passed default lookup, explicit normalized JSON round-trip and null rejection. The secret key passed exclusion and rejection without value disclosure. Five race-test runs and vet passed for the package, at 93.3% statement coverage. These assertions verify the normalized import contract. Legacy call-site behavior and activation remain open.

## Stored-settings expansion guard

The settings importer now validates decoded IP lists before JSON serialization. This prevents a short pickle containing repeated memo references from expanding an invalid long value into a much larger JSON document. The regression fixture repeats a single 12 KiB string 256 times and confirms atomic rejection for both an IP-list key and a scalar key. Existing fixture coverage exercises valid memoized IPs. Five package race runs passed at 93.0% statement coverage, and tagged repository vet passed.

## Database lease cancellation

Pool startup, lease acquisition and health checks now preserve caller cancellation rather than reporting it as a database outage. Prewarm closes the owned database on cancellation and failed acquisitions release their reservation. Targeted tests passed ten race repetitions, tagged vet and the full tagged race suite passed, and the SQLite qualification suite passed against the final implementation. The prior import fix also passed the [native CI matrix](https://github.com/AfazTech/IBSng/actions/runs/48102745726).

## Gregorian absolute-date parsing

Implemented the Gregorian portion of legacy `AbsDate.__splitDate` with explicit civil-time validation and typed DST errors. Four differential fixtures pass against the pinned source method. The tagged runtime remains independent of Python. The targeted package passed five race repetitions and vet. See the [calendar review](P01-CALENDAR.md) for boundaries and remaining call-site scope.

Jalali parsing now also exercises four pinned conversion fixtures through the Gregorian wall-time resolver, including leap Esfand and the upper supported input year. The package passed five targeted race runs and tagged repository vet. See the [calendar review](P01-CALENDAR.md) for the open presentation and consumer acceptance work.

Jalali date presentation now matches four direct baseline fixtures and round-trips every civil day in supported Jalali years 1200 through 2500. The tagged repository race suite, vet and qualification module passed. The [calendar review](P01-CALENDAR.md) records the display boundary and remaining consumer acceptance.

The RelativeDate slice now includes typed unit scaling, the legacy upper bound, safe signed arithmetic and legacy automatic unit presentation. Seven matching baseline presentation fixtures, Go race tests and tagged vet passed. The [calendar review](P01-CALENDAR.md) records input and downstream acceptance boundaries.

## Structured log field constraints

Operational log fields representing status, duration, protocol numbers and job or query identifiers accept non-negative integers. Caller attributes cannot replace the generated record envelope, stream category or identity. Regression tests exercise direct and pre-attached raw values and mirrored error records. Five logging race runs and tagged repository vet passed. Free-form message and remaining text field controls still require review.

Request correlation IDs now require exactly 16 hexadecimal bytes and listener addresses require a numeric IP and port without an interface zone. The grammar rejects arbitrary text in those fields. Tests cover IPv4, IPv6, malformed IDs and invalid address forms. Five logging race runs and tagged repository vet passed.

## Local evidence for 0091936

Tagged vet, the tagged race suite and the independent SQLite qualification module passed for `0091936dd569889d345c19a1195b56eff9350d26`. Combined statement coverage was 2,177/2,313 (94.1202%). Two pinned Vite/Go builds produced the same CGO-free binary, SHA-256 `ce74997cb8b612ff28fbf4bb2c96bdd72995ecafebcc15385e15a2f7f162264c`. The standalone UI and HTTP smoke test passed.

The 16-client loopback soak passed 400,000/400,000 requests in 59.72 s with zero HTTP failures. p95 was 6.046 ms and peak RSS was 15,708 KiB. The bounded operational queue recorded 356 drops and the logging health endpoint reported HTTP 503. Durable audit acceptance remains a separate requirement. The [calendar review](P01-CALENDAR.md) now connects the current evidence and remaining work to the exact frozen date and calendar symbol IDs.

## Async logging batch reuse

The async drain worker reuses one bounded record-index buffer and clears all used entries after writing. The batch dispatch interface is resolved once per stream. Five logging race repetitions and tagged vet passed. The local 100-round candidate soak completed 400,000/400,000 requests with zero HTTP failures, p95 5.654 ms and 260 accounted operational drops with health HTTP 503. These are single-run results. Run-to-run variation and overlap make the prior soak unsuitable for a causal comparison of drop rates.

Relative absolute-date display now preserves the pinned source's output for sub-day changes, dates before and after the reference clock, and the final remainder unit in compound intervals. Six additional frozen-source comparisons bring the reusable calendar harness to 25 passing fixtures. Targeted Go race tests and tagged repository vet passed.

Relative absolute-date input now accepts the legacy fixed elapsed units and explicit calendars, with five source fixtures for signed offsets and fractional-second quantization. Invalid, non-finite and out-of-range values are rejected. The pinned calendar harness now reports 30 passing fixtures. Targeted Go race tests and tagged repository vet passed. The previous P01 runtime `0091936` passed [native CI](https://github.com/AfazTech/IBSng/actions/runs/48108602754). P01 remains open for all acceptance items without evidence, including remaining per-ID consumer behavior.

## Gregorian display from stored epochs

Stored Gregorian epochs now have an explicit-location conversion and minute-resolution display. The input instant remains available even when both offsets of a repeated hour produce the same display. Three pinned source fixtures matched and the complete calendar harness passed 33 cases. Targeted Go race tests passed at 96.8% coverage and tagged repository vet passed. The [calendar review](P01-CALENDAR.md) records the remaining dispatch and consumer work.

## Operational name and protocol label controls

Event and module identifiers now use a bounded ASCII token grammar. Packet labels are confined to the names returned by the existing legacy packet-label conversion, including the unknown-code label. Regression fixtures preserve real application tokens and reject whitespace, line breaks, arbitrary protocol labels and oversized identifiers. Five logging race runs and tagged repository vet passed. The logging facade continues to require vetted messages and does not infer whether arbitrary caller-supplied text contains a secret.

## Deterministic log saturation recovery

The batched writer regression fills the configured queue while the sink is paused, accounts for one rejected record, then confirms normal admission resumes and accepted records reach the sink in order. Twenty-five targeted race repetitions and the tagged root race suite passed. For `2688240`, [native CI](https://github.com/AfazTech/IBSng/actions/runs/48113323614) passed on Ubuntu and Windows. The macOS job was cancelled without a failing step and remains unverified for that SHA.

## Scheduler stop wakeup

An independent code review found that an explicit stop could leave the periodic loop waiting for its next tick and synchronous startup waiting on an unrelated worker. Stop now wakes both paths and preserves caller cancellation errors during startup. The worker pool retains responsibility for joining worker execution. Twenty repeated targeted race runs, scheduler/lifecycle/background race suites and vet passed.

## Caller ID range slicing

The pinned `core/lib/multi_strs.py` symbol `MultiStr.__getslice__` (line 37) is used by the last-recipient branch in `core/user/plugins/caller_id.py`. Netrix now exposes a lazy half-open slice through `MultiString.Slice`. It preserves range order and end clamping without eagerly allocating every value. Five baseline comparisons executed the frozen `__getslice__`, `__getitem__` and `__len__` methods with synthetic component ranges. Twenty-five repeated Go race tests passed for matching bounds, early iterator termination and negative-bound rejection. Caller-ID writes and authorization remain assigned to the later domain implementation.

## Terminal lifecycle result

An independent review identified that a failed shutdown could reopen lifecycle drain and overwrite its terminal result. The controller now distinguishes failed startup, which still permits cleanup, from a completed shutdown, which cannot restart drain. Twenty-five repeated lifecycle race runs and package vet passed.

## Legacy database wall time

Added a bounded, typed database timestamp parser for the frozen `dbTimeToList` and `dbTimeToEpoch` contracts. It preserves the legacy suffix ordering and requires an explicit timezone. Eleven additional reference fixtures passed, bringing the calendar harness to 44. Five package race runs passed at 96.9% statement coverage, and package vet passed. See the [calendar review](P01-CALENDAR.md) for historical differences requiring reconciliation and the retained downstream migration scope.

## Torn log tail recovery

Independent security review found that an interrupted record could be joined to the first record after restart. Stream open now searches backward with a bounded buffer, preserves records committed by newline, truncates the unfinished suffix and accounts for one dropped record. Explicit seek after repair preserves subsequent write positions and avoids the Windows append-only handle restriction on truncation. Twenty package runs, four full logging race runs, the Linux kernel partial-write regression and package vet passed. The log directory assumes one Netrix writer. Archive publication and transient reopen remain separate recovery cases.

## Interrupted archive publication

Rotation now recovers an archive left in both raw and gzip form when the gzip stream decodes to the exact raw bytes and its trailer validates. The raw copy is deleted only after a bounded content comparison. Mismatched and truncated gzip slots preserve the raw file and return a conflict. Five full logging race runs passed before the additional trailer fixture. The final targeted recovery test passed 25 race runs, including the trailer case.

## Ordered weekday display

The frozen `DayOfWeekIntContainer.getDayNames` method in `core/lib/day_of_week.py` preserves insertion order and duplicates, which the charge rule info serializer exposes. Netrix's `OrderedDays` preserves that list and reuses the existing membership mask. Two pinned source fixtures pass for order, duplication and an empty collection. Twenty-five targeted Go race runs and vet passed. The charge rule transport and caller authorization remain in their assigned phases.

Tail repair now retains append semantics for stream writes. Truncation uses a separate writable file handle after checking file identity and the observed size, including a recheck on the opened handle. A replaced file, changed length or closed handle fails the repair. Four logging race repetitions, vet and Windows/macOS test cross-builds passed. Native execution is tracked through CI. Rotation still requires an exclusively owned log directory.

## Transient stream reopen

A rotation that closes the current file and cannot reopen it now leaves a retryable state. The next log write can recover once the obstruction clears. Explicit close and failed tail verification still seal the stream. An isolated filesystem fixture covers an obstructed path, recovery through batch writing and final shutdown. Five full logging race runs and vet passed.

The calendar slice now preserves the legacy epoch-zero sentinel and wall-clock calculation for seconds from midnight. Four additional baseline fixtures passed and twenty-five targeted Go race runs passed. The [calendar review](P01-CALENDAR.md) records the distinct interval and billing caller responsibilities.

## Recovery coverage and daily DST evidence

Additional archive and batch tests cover missing raw/gzip counterparts and an obstructed batch reopen. Twenty-five targeted race repetitions and tagged vet passed. The pinned `getEpochTimeFromHourOfDay` source produced one-hour skew in two next-day fixtures because it retained the prior day's DST flag. The modern low-load planner re-evaluates the scheduled day's zone and preserves 04:01:05 local time across both transitions. Twenty-five targeted Go race tests passed.

On `b94269b936e040e717c8ce91ec0e89f9dcd48273`, formatting, vet, Staticcheck, 247 root passing test/subtest results, seven real qualifications, full race, four bounded fuzz targets, deterministic CGO-free build and standalone UI smoke passed. Combined statements were 2,373/2,525 (93.9802%). Changed-block statements measured against `2688240` were 157/177 (88.7006%) before the added recovery fixtures. The isolated 400,000-request soak on `b94269b` completed all responses in 58.438 s, p95 5.886 ms and peak RSS 16,256 KiB. It recorded 718 operational log drops and logging health HTTP 503. On `14812aa`, both Go vulnerability scans and npm audit reported no findings in their scopes. Rechecking the frozen register confirmed its 14 shard hashes, 890 unique IDs and zero VERIFIED promotions.

## Current local acceptance evidence

At `648346583443dfda2e5cc1e4e772d13a16a09e48`, 250 root test/subtest results and seven qualification results passed, including tagged full race, vet and Staticcheck. The calendar harness passed 48 pinned comparisons. Combined statement coverage was 2,383/2,532 (94.1153%). Blocks intersecting changed production Go lines covered 171/188 (90.9574%) relative to `2688240` and 602/632 (95.2532%) relative to `2f175b9`. Two CGO-free builds matched byte for byte and standalone UI smoke passed. Local CycloneDX reports and Go distribution notices were regenerated. This source passed the scoped secret scan with zero findings.

Native [CI on b94269b](https://github.com/AfazTech/IBSng/actions/runs/48169762954) passed on Ubuntu and macOS. Windows failed `TestTailRepairRejectsChangedFileOrSize`. The pinned Windows Go implementation uses the native invalid-handle error for Stat after Close. The test now checks the portable contract directly: repair returns an error and does not change the file. Twenty-five targeted Linux race runs and a Windows test cross-build passed. Native Windows verification of the updated test remains pending.

## Daily retry delay and native verification

A failed daily job now measures the retry delay from recorded completion. A real SQLite fixture covers a job that runs longer than its retry delay and confirms the first eligible retry at the exact completion-relative boundary. The qualification suite passed ten repetitions, and tagged Go vet passed.

The preceding runtime commit `afe8023` passed native Linux, Windows and macOS verification in [run 48170823295](https://github.com/AfazTech/IBSng/actions/runs/48170823295), including the portable closed-handle test. This does not resolve the remaining P01 scope and independent final acceptance.
