# P00 handoff — mandatory input to P01–P12

Baseline 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf. Tested input 53b4682a75a02e6faedab24af33cfd6934abb552; evidence/tool commit b3d0716d91a1db0347910025c5c17b9d4840f19e. The handoff generator is committed, with exact artifact hashes; generated large JSONL is intentionally not duplicated in Git. For reproducibility run from the evidence commit in a dedicated clean checkout containing the baseline Git object (not a shallow clone without baseline):

```sh
git cat-file -e 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf^{commit}
mkdir -p ../p00-review
python3 docs/modernization/tools/exit_inventory.py
python3 docs/modernization/tools/second_pass.py
python3 docs/modernization/tools/phase_handoff.py --index ../p00-review/p00-exit --out ../p00-review/new-handoff
```

Use a fresh output directory for each run, no python -O. Compare artifact SHA-256 values with [handoff-summary.json](handoff-summary.json); input_commit in the summary will differ from the original run on a later evidence commit. For exact original counts use the frozen 607-row ledger; the generator's fixed counts are snapshot integrity checks, not a cap on future discoveries. On later commits keep all original identities, and extend the generators/expected counts when adding evidence. Do not write generated output into the legacy tree.

The artifacts are handoff.jsonl (12,092 distinct records), schema-handoff.json (51 tables and 17 SQL functions) and rpc-security-handoff.jsonl (166 RPCs). Every record includes immutable source blob(s), owner, phase(s), acceptance, source state and pending modern state. The overlap in counts is intentional: 607 named features + 2,736 earlier subordinate records + 6,596 additional anchors + 6 historical records + 2,147 path review obligations. A single feature may span multiple records. The phase assignments are overlapping, not progress percentages. Phase P11 reconciles all of them.

| Risk / remaining mandatory work | Phase owner and gate |
|---|---|
| Full semantic inventory and unknown feature count | Owning phases P01–P10 before replacement; P11 independent complete reconciliation, no untracked/blocked feature at release |
| 166 RPC direct/indirect permissions (118 direct markers, 48 requiring delegation tracing; neither establishes authorization correctness) | P05/P07; per-resource policy and negative tests; P08 UI permission flows |
| 51 tables, 236 columns, 98 constraints, 76 indexes, 17 functions; wall-clock, decimal, inet/cidr and MAC data | P03 mappings, migration and real DB matrix; P06 exact financial reconciliation |
| 15 NAS adapters and all protocol modes including live-device gaps | P04/P07/P11; verified fixtures and real-device qualification, no device waiver |
| 1,089 UI control source anchors, dynamic rendering and error branch | P08; exact semantics, defaults, validation, menus/help, permission and E2E |
| Legacy bytecode/source drift, old docs and integration variants | P04–P08 and P10; source-authoritative behavior and documented compatibility, no omission |
| Unsafe legacy code paths, default credentials, RSH/command execution, pickle import, stale permissions and packet handling | P01–P10 relevant owners; safe equivalent, explicit owner resolution if impossible; P11 security gate |
| Downstream/component rights, vendor code, media, GPL/BSD attribution | Before reuse/package in any phase; no-copy/replacement or reviewed rights; P11 SBOM/license gate |
| Short legacy benchmark only; no full load/soak or production certification | P03/P04/P06/P11; same-condition tests and SLO ADR |
| Modern tests, built-in module SDK, Go runtime/persistence/RADIUS and embedded Vue UI not implemented (target updated by [ADR-0003](../adr/ADR-0003-go-single-binary.md); frozen evidence unchanged) | P01 onward, all original QUALITY and release gates required |

At phase entry filter handoff.jsonl by phase. Before replacing a source path or behavior, resolve every affected handoff ID, including empty feature links, into an atomic LEG record or independently reviewed internal/reference-only disposition. Record actual behavior, negative cases, data effects, evidence and tests; no generic PASS by path matching. Track decisions in a versioned per-phase review log and link new ledger IDs. At phase exit, demonstrate that each responsible item is covered by verified implementation or reviewed reference-only/non-feature disposition without loss; explicitly block unresolved items. A shared item must meet each phase's relevant criteria. New feature IDs are additive. P11 requires complete independent reconciliation of the frozen and extended register; P12 retains owner sign-off.
