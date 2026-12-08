# P01 combined coverage evidence

The pinned baseline main 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf contains no Go source paths. Thus the current modern runtime Go statements are all new relative to the baseline. This is a conservative statement-coverage gate for P01, not a diff-line or later-phase behavior metric.

Exact application source 454416951a37ba3ff23a478c4516e218d3e5482c; coverage harness 7e27c3dc821bc8d127c218474c37e3436e35206e does not modify application Go source. Linux amd64 isolated lab, Go 1.27.4, CGO=0, embedded UI assets. Commands and results:
- gofmt -l cmd internal tests/foundation/qualification (empty), go vet -tags netrix_ui ./... PASS.
- go test -tags netrix_ui -count=1 -coverprofile=root.cover ./... PASS, 14 packages, 85.8% root statement coverage.
- qualification module go mod verify PASS. go test -mod=readonly -count=1 -coverpkg=github.com/AfazTech/IBSng/internal/dbpool,github.com/AfazTech/IBSng/internal/scheduler -coverprofile=integration.cover -v ./... PASS, seven tests, 42.7% in these two packages alone; combined with their unit profiles, dbpool 96.34%, scheduler 89.05%.
- python3 -B tests/foundation/test_coverage_gate.py PASS, four tests. Initial coverage reader wrongly rejected legitimate zero-statement Go empty blocks; corrected and retested with actual profiles, rejecting extent/count mismatches. Root profile 1312 blocks, integration 233 blocks. Merge only identical source-block locations and statement counts, union hit status, no duplicated statement credit. Actual result 1835/1965 = 93.3842%, >=90% PASS.
- Root source CI 48060723888 on 4544169 completed SUCCESS. Coverage-gate CI 48061302214 on 7e27c3d was in progress at query; no assertion of final green yet.

All previous tests preserved. No P01 closure or independent semantic parity promotion. Root coverage and combined coverage are distinct; per-package percentages do not imply all edge cases tested. Source compatibility and final security/license/independent gate remain open.
