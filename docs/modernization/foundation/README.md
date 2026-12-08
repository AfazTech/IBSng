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
