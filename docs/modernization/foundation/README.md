# Netrix foundation

P01.1-001: initial implementation slice, not production release. The repository module path uses the current repository identity; the executable is named netrix. Go 1.27.4 is the selected toolchain (official stable download: https://go.dev/dl/); it is not qualified until actual target tests pass. No nonstandard Go dependencies in this slice. No slogan.

```sh
go version
go vet ./...
go test -count=1 ./...
go test -race -count=1 ./...
CGO_ENABLED=0 go build -trimpath -o dist/netrix ./cmd/netrix
./dist/netrix version
./dist/netrix serve --listen 127.0.0.1:8080
```

From another terminal: GET http://127.0.0.1:8080/health/live returns liveness JSON. Ctrl-C stops the process. Foundation listener is loopback-only by design. There is no readiness claim, admin UI, public API, RADIUS, credential handling, migration, database, or production-ready service yet. JSON startup/shutdown/error logs are emitted to stderr; file sinks, rotation, durable audit and other streams remain required. No runtime tests are claimed in this initial code commit. Build/test evidence is a separate checkpoint. Do not execute legacy installer.

Next: qualify exact Go target, pure-Go DB and RADIUS library candidates, pin frontend toolchain and lockfiles, implement embedded Vue boot slice and structured log routing, then configure CI and full gates.

## Config and operational log streams (P01.2-001)

```json
{
  "version": 1,
  "listen": "127.0.0.1:8080",
  "logging": {"directory": "/absolute/private/netrix-logs", "max_bytes": 10485760, "backups": 5}
}
```

Save as a local config file, then `netrix serve --config /path/to/config.json`. Explicit `--listen` overrides the file. Default: stderr JSON, no disk writes. File mode writes independent app.log and api-access.log with UTC timestamps and bounded size rotation (.1 newest archive). Use a dedicated private directory owned exclusively by the service account; Windows ACL qualification remains pending. Synchronous writes avoid unbounded queues, but can block on storage; write failures count dropped events and emit a fixed stderr warning. No raw HTTP request details are logged. This slice is operational logging only, not a durable audit store. Other streams, error aggregation, correlation IDs, time rotation/compression, health metrics, full redaction facade and Log Center remain required. HTTP access wrapper is only qualified for current simple non-streaming endpoints; future SSE/streaming needs separate testing.

## Full foundation build
Use Go 1.27.4 and Node 24.23.0. Frontend dependencies are fixed by the generated `web/package-lock.json`. Build from the repository root:

```sh
cd web
npm ci
npm run build
cd ..
go test -tags netrix_ui ./...
CGO_ENABLED=0 go build -buildvcs=false -trimpath -tags netrix_ui -o dist/netrix ./cmd/netrix
python3 tests/foundation/smoke.py dist/netrix
```

The Vite build produces the real UI in internal/webui/dist; the Go build embeds it. Only tagged builds contain the frontend. The untagged backend-only development executable serves no placeholder. Runtime needs no Node, npm, Go or Python. Python is solely a smoke harness. The listener remains local-only; `/health/live` and `/health/logging` expose only liveness and logging failure count, not production readiness. All 12 operational streams have bounded size rotation; error mirroring shares instance/event IDs. Audit.log is an operational mirror, not a financial or security audit authority. Callers must use fixed safe messages and approved scalar fields; future domain fields must be privacy-reviewed. No arbitrary request details are logged. CI matrix and security checks are mandatory and must be green before P01 closure.

## Logging policy
The JSON logging object accepts level (DEBUG/INFO/WARN/ERROR), queue (0 synchronous; 1–256 buffered records per file stream, default 64), max_age_seconds (0 disabled; up to 30 days), compress (gzip archives), and streams (object keyed by one of the twelve registered categories). A stream may override level, max_bytes, backups, max_age_seconds and compress. Defaults inherited when omitted. Each async record is limited to min(max_bytes, 64 KiB); saturation drops the record and increments health counter rather than blocking on queue space. Normal close drains accepted records; blocked disk I/O can delay process shutdown. File age uses modification time on reopen and rotates on next event, not an idle background timer. Archive slots may be raw or gzip; duplicates fail closed. Retention reductions prune matching private higher archive slots on the next rotation (see disk reserve policy below). Compression is local only. Free-space reserve, dynamic levels/diagnostic expiry, fully typed domain events and durable audit remain open.

Workers: optional startup JSON object workers with global/main/server/event/radius/queue integer limits. Defaults 30/6/4/4/5/128. Each class must be <= global; queue bounded. Local /health/background reports real queue counters and maintenance status. A built-in backlog check executes at startup and every 300 seconds, warns after 60 seconds of queue age. Background scheduler is non-durable and is not the accounting job queue.

Logging min_free_bytes is a best-effort per-write minimum free-space guard (default 67108864; 0 disables). Linux/macOS/Windows query available space; failure prevents the operational write, increments dropped counter, preserves raw archive on compression failure. This does not reserve storage against other processes. Explicit retention reductions prune matching private higher archive slots on the next rotation; no arbitrary directory deletion.

Async file writers coalesce at most 32 queued records and write contiguous groups of up to 64 KiB (or one larger permitted record); no record is intentionally split by rotation. Failures count uncompleted records, not batches. Partial OS writes may leave an incomplete final record; no unsafe retry. CLI seals all streams and waits up to 5 seconds for log drain, returning nonzero if it times out. A blocked kernel write is not forcibly terminated and operational logging is not a durable audit store.

Logging diagnostics object: ttl_seconds (0 disabled; 1–900), debug_level (0–4), radius_incoming, radius_outgoing, server, database, events. Flags require positive TTL. Atomic in-process configuration replaces the entire diagnostic policy and expires automatically. The typed facade accepts numeric packet code/ID, generated correlation bytes, registered query/job/worker IDs and duration; no raw packet, SQL, query parameters, job arguments or credentials. Default disabled; normal per-stream minimum levels still apply. Domain adapters and authenticated audited admin changes are not implemented yet.

## Current worker and local health contracts
Additional workers fields: initial (default 7), max_release_seconds (default 600; warning only), server_reserve and radius_reserve (default 1 each). Reservations protect unused running slots from other classes, not queued positions; each is nonnegative, <= respective class limit, and sum < global. Zero disables that reservation. Changes require restart. /health/background reports bounded per-class running/queued counts, age, allocated/idle and stale workers.
/health/process reports uptime_ms, heap_bytes, runtime_bytes, goroutines, rss_bytes and load_1m. Heap/runtime bytes are not RSS. Linux RSS and load are sampled from proc; unavailable values are null, including these two OS-specific measurements on Windows/macOS. /health/foundation includes state and in_flight; ordinary local requests fail closed outside Ready, while known health routes are still reachable. These are local foundation diagnostics, not authenticated production monitoring or AAA readiness.
