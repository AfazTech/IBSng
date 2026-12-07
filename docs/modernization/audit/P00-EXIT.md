# P00 — final baseline audit handoff (DONE)

Baseline: 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf. Tested checkout 53b4682a75a02e6faedab24af33cfd6934abb552. Evidence commit b3d0716d91a1db0347910025c5c17b9d4840f19e. This is the end of the P00 baseline audit, not completion of modern code, complete semantic parity or release approval. [ADR-0002](../adr/ADR-0002-p00-audit-handoff.md) explicitly changes sequencing so phase-specific review is mandatory before replacement, rather than blocking independent Foundation. The earlier strict exhaustive semantic criterion is not certified; P00-014 is retained as historical evidence.

| Audit task | Outcome |
|---|---|
| 00.1 Recursive baseline inventory | DONE — all 2147 pinned paths verified against Git, 607 named feature records and all identified anchors tracked; unknown total feature count not asserted zero |
| 00.2 Schema/config/API/UI/addon mapping | DONE — 12092 stable handoff records, 51 tables, 236 columns, 98 constraints, 76 indexes, 17 functions, 166 RPCs, 577 UI sources, 1089 UI control anchors; semantic detail assigned to responsible phases |
| 00.3 Vendored PyRad / license | DONE — original archive provenance, upstream compatibility review, packet tests, conservative 2147-path reuse disposition and unresolved rights restrictions |
| 00.4 Isolated reference fixtures | DONE — actual legacy Python2/PostgreSQL core, synthetic RADIUS auth/accounting and reconciliation, packet and policy observations; no production data/device qualification |
| 00.5 Threat model / performance / ADR | DONE — recorded risks, preliminary SLO, measured baseline and explicit handoff/compatibility decisions |

## Audit-scoped quality gates

1. Inventory/handoff PASS: original named ledger retained, all extracted identities validated and owners assigned; exhaustive semantic review transferred with binding pre-replacement and release gates.
2. Automated PASS: current exit_inventory.py and independent structural second_pass.py executed on Netherlands lab, and new phase_handoff.py executed twice with identical output hashes. 12092 unique IDs, all 607 named features and 2147 paths, source identities and pending-state invariants checked.
3. Reference integration PASS (scoped): 19/19 integrated baseline assertions, 19/19 legacy PyRad packet checks, 19/19 additional policy/pool/snapshot assertions; see runtime/. No modern differential tests executed.
4. Security audit PASS (scope: threat inventory and review handoff): threat model, 166 RPC guard-marker matrix, reuse restrictions and explicit security release blockers; no security certification or high-risk waiver.
5. Baseline performance PASS (scoped): 200/200 synthetic PAP Reject packets at offered 100/s, p95 3.742 ms, p99 4.361 ms, 0 errors; measured only short loopback load. Modern SLO/soak untested.
6. Data inventory PASS (scoped): all runtime schema entities retained in handoff, proposed portable type semantics, no certified modern database or migration.
7. Documentation PASS: reproducible tooling, evidence, handoff, risks and roadmap/ADR update.
8. Audit reproducibility PASS (scoped): separate structural second-pass script plus repeat generation and 3 SHA-256 artifact checks; not an independent human sign-off or complete semantic review.

Ledger states: 578 DISCOVERED, 29 CHARACTERIZED (scoped legacy tests); 0 IMPLEMENTED, 0 VERIFIED. This checkpoint does not promote any legacy feature state.

## Evidence and next phase

[Phase handoff](HANDOFF.md) | [Final source summary](exit-inventory-summary.json) | [Handoff counts and hashes](handoff-summary.json) | [Repeat validation](handoff-validation.json) | [Second pass](second-pass-final.json) | [Legacy benchmark](runtime/concurrent-benchmark.json) | [Policy observations](runtime/policy-observations.json) | [Previous gate review](P00-014.md)

P00 DONE (baseline audit scope); P01 READY, NOT_STARTED until actual implementation. Every semantic, data, device, rights and security gap remains enforceable; zero feature loss is the unchanged P11/P12 release requirement. No changes to main, no merge, no deployment.
