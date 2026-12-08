# P01 dependency and license evidence

Exact application/source 51bd69f9c13617bdef4e7896edac59a98edfa882; isolated Linux amd64 lab, Go 1.27.4. This is a technical inventory and risk review, not legal clearance or a release SBOM.

- Root Go module has no third-party Go module dependencies. Actual CGO-free tagged binary `go version -m` has only the main module and Go build metadata. Go standard-library notices must be retained for distribution. Embedded UI is separate third-party content.
- Qualification module's actual compiled dependency/test package graph (`go list -deps -test -json ./...`) contains 17 external modules, all with actual root notice files hashed in [inventory](dependency-license-inventory.json). Candidate modules are not linked to the current runtime binary. Graph-only modules not compiled by this test are not certified by this inventory.
- Actual locked npm package inventory: 108 entries, 71 installed Linux packages, 24 non-dev lock entries. All 108 have license metadata; all 71 installed manifests have license metadata; all 24 non-dev packages have actual notice files. Non-dev does not prove a module appears in the bundled JS/CSS. Package manifest labels alone do not prove source/notice correctness. Optional platform packages are not installed on Linux.
- Candidate MySQL driver is MPL-2.0; modernc SQLite/libc/memory include additional third-party notices. Their full conditions, GPLv2 compatibility, exceptions and exact distribution scope require review before linking. Frontend includes Apache-2.0 TypeScript and MPL-2.0 build-related packages; actual shipped asset composition/notice preservation needs confirmation, not automatic license acceptance. No original GPLv2 notice or license changed.
- CI 48061302214 on 7e27c3d completed SUCCESS Linux/Windows/macOS; Linux combined coverage and reproducible-build/dependency scan (govulncheck root and npm audit high threshold) steps succeeded. This is not a full candidate dependency vulnerability scan or security certification. Final app 51bd69f CI 48062075007 not yet confirmed at query.
- Final exact local source 51bd69f: gofmt, tagged vet/test all 14 packages, 7 actual qualification tests, four coverage harness tests, combined 1888/2018 statements = 93.5580%, >=90% PASS, CGO-free tagged build and standalone expanded smoke PASS. No production deployment. Existing embedded UI assets used locally; CI performs clean locked frontend build.

Remaining: independent phase-level semantic review, full shared legacy obligation disposition, exact final CI, candidate license compatibility and vulnerability evidence, full operational/security gate acceptance. No phase/ledger promotion.

## Foundation security evidence in CI

The Linux Foundation workflow checks Go runtime source and the separate qualification module's test source with `govulncheck`. It audits the whole frontend lock with `npm audit --audit-level=high`. Gitleaks scans a tracked snapshot of the modern source, workflow files, tests, and documentation with redacted output. The scan does not cover pre-modernization history or historical runtime trees outside the selected paths. Review any finding before allowing it, and treat any exposed real credential as requiring rotation.

In the scoped `0e6942c` snapshot, Gitleaks v8.30.0 reported 42 matches from its generic API key rule. We compared 41 matches in the provenance catalogs to the exact path and Git object ID from `git ls-tree -r` at the pinned legacy baseline. The remaining match is a synthetic shared value in the in-memory RADIUS packet reference test, whose calls operate on packet objects without a network client. The allowlist records each reviewed fingerprint independently, and inline suppression comments have no effect on the CI scan.

The `foundation-sbom-linux-amd64` artifact records three distinct inventories:

| File | Inventory scope |
|---|---|
| `netrix-linux-amd64.cdx.json` | Go components and the standard library from the actual CGO-free Linux binary. The companion SHA-256 binds this inventory to the binary tested by CI. |
| `go-qualification-test.cdx.json` | Candidate module, its test dependencies, and the Go standard library. The candidate module is outside the runtime binary. |
| `frontend-lock.cdx.json` | Locked frontend dependency graph, with npm's development and optional component annotations. This is a pre-build inventory and includes components absent from the bundled JavaScript and CSS. |

Artifact generation, scans, and exit codes must be confirmed on the tested CI commit. The shipped frontend composition and corresponding full notices still need verification against the actual embedded assets. Distribution needs to preserve the original GPLv2 terms and the applicable Go and frontend notices. Candidate driver conditions still need review before any later phase links them into Netrix. See the [Foundation threat model and ASVS mapping](P01-THREAT-MODEL.md) for control evidence and remaining verification.
