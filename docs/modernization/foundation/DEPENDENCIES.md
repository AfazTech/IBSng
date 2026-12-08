# P01 dependency decisions — locked and candidate-tested

Go 1.27.4 and Node 24.23.0 LTS distributions verified against official SHA256; exact versions used in target lab and CI. Vue 3.5.47, Vite 8.4.1, plugin-vue 6.1.1, Tailwind and Vite plugin 4.3.5, TypeScript 5.9.3, vue-tsc 3.4.0. Actual npm-generated package-lock committed; npm ci/typecheck/build passed. Node/npm are build-only.

Database candidates: pgx v5.13.0, go-sql-driver/mysql v1.11.0, modernc.org/sqlite v1.64.0. RADIUS candidate: github.com/sergle/radius/v2 v2.3.0 (MIT). Exact versions and transitives locked in tests/foundation/qualification/go.mod and go.sum, separate from runtime. SQLite real commit/rollback, PostgreSQL/MySQL driver registration, RADIUS PAP packet and real UDP Accept/Reject and negative checks passed; upstream sergle tests passed. No runtime library certification. P03 live database/transaction/migration and P04 full RADIUS legacy/security tests remain mandatory. Review full dependency/license/SBOM and compatibility before production linking.

RADIUS alternatives considered: layeh.com/radius (older 2023 pseudo-version, MPL-2.0) and wxccs/radius/v2 v2.4.0 (MIT; source review raised packet length and Message-Authenticator validation concerns). Neither selected as preferred candidate. Candidate selection is not evidence that all RADIUS protocols or Blast-RADIUS mitigations are verified.

See [actual target evidence](P01.3-001.md). UI build uses npm ci, npm run build and CGO_ENABLED=0 go build -tags netrix_ui; backend-only build is development-only. No production PHP/Python/Node/Go toolchain dependency.
