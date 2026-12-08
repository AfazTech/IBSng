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
