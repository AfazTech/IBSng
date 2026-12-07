# Modernization progress — durable checkpoint

Baseline: main@3a3d56c8f2b619b12901ca5d71a93899a14a0ccf.
Status: planning documents authored; no modern runtime, SDK, CI, migration or test suite implemented or executed. No parity claims. Audit is preliminary (root, core/plugins, core/db, core/ras, addons, interface/IBSng, radius_server/pyrad inspected); full recursive inventory pending.

| Phase | State |
|---|---|
| P00 Audit | NOT_STARTED |
| P01 Foundation | NOT_STARTED |
| P02 Module kernel | NOT_STARTED |
| P03 Persistence | NOT_STARTED |
| P04 RADIUS | NOT_STARTED |
| P05 AAA | NOT_STARTED |
| P06 Accounting/billing | NOT_STARTED |
| P07 Legacy domains | NOT_STARTED |
| P08 UI | NOT_STARTED |
| P09 SDK/additions | NOT_STARTED |
| P10 Deployment | NOT_STARTED |
| P11 Hardening | NOT_STARTED |
| P12 Release | NOT_STARTED |

Feature counts: UNKNOWN (not inventoried). Verified count: 0. No test execution evidence. Next task: P00.1 recursively enumerate baseline, create feature-ledger.jsonl per PARITY.md, identify every small feature, record source anchors and inventory review. Follow with characterization fixtures. Do not create a replacement application until baseline audit exit is satisfied. Known open decisions: exact dependency lock, legacy licensing/provenance, hardware availability, benchmark target, credential method inventory. No claim these are resolved.

## Checkpoint template (append per task)
- Task / state / date UTC:
- Source and target paths, feature IDs:
- Scope / criteria / risk / ADR:
- Implementation SHA:
- Gates (1–8), commands and actual evidence:
- Tests pass/fail/skip, environment, artifact links:
- Blockers / remaining gaps:
- Next unblocked task:
