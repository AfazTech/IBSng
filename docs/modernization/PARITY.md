# Zero-loss feature parity protocol

The owner requires NO feature loss, even a tiny option. Additions allowed. This is a release blocker, not a best-effort goal.

Baseline: main@3a3d56c8f2b619b12901ca5d71a93899a14a0ccf. Phase 00 must recursively inventory source, templates, menus, help, config, SQL, installers, scripts, addons, dictionaries, XML-RPC methods, errors, translations, permissions, implicit defaults and runtime behavior; inspect training.pdf and legacy docs; compare actual source rather than assume this list is exhaustive. Track unreachable/obsolete/unsupported features as features until owner resolves evidence; no blanket exclusion. Inventory license/provenance too.

## Audit handoff and timing
P00 baseline audit is closed with a frozen, reproducible [handoff](audit/HANDOFF.md). The exhaustive semantic completeness criterion is not declared proven at P00; it is enforced before replacement of each affected source/feature in its responsible phase, and independently across the complete inventory in P11. Every source path, subordinate anchor and historical obligation remains tracked, including candidates without a named feature link. No unknown or unresolved feature is excused by the phase closure. The release invariant below is unchanged.

## Ledger schema
Maintain machine-readable docs/modernization/feature-ledger.jsonl (one atomic feature per row) and generate human summary. Required fields: id, parent/category, title, source_paths, baseline_sha, user_visible_behavior, inputs/defaults, outputs/errors, permission, dependencies, data_semantics, edge_cases, legacy_evidence, target_module, target_contract, tests, status, evidence, blocker. Stable IDs never recycled. Statuses DISCOVERED -> CHARACTERIZED -> IMPLEMENTED -> VERIFIED; BLOCKED when missing evidence/environment. A feature may span multiple tests; parent VERIFIED only if all children verified. Require review of inventory completeness; no feature counted by filename alone.

Seed audit areas (NOT a complete inventory):
- core/admin, user, group, charge, bandwidth_limit, ippool, ias, login, ras, report, stats, snapshot, event, script_launcher, plugins, web_analyzer, log_console, message, DB, utility/defs/error behaviors.
- interface/IBSng/admin, user, help, util, JS/CSS/templates; every form field, filter, table column, export, bulk action, help workflow, language, validation and role.
- radius_server incl vendored pyrad, dictionary variants, all RAS adapters, protocol modes, VSA, auth/accounting/VoIP, timeout/retry behavior.
- addons: IBSngDialer, apache, asterisk, bw_manager, cisco, client, gnugk, logrotate, mail, mikrotik, online_mrtg, pexpect, plan, poptop, portslave, pppd, script_wrapper, squid_analyzer. Audit each recursively; do not mark unsupported by assumption.
- db schema, functions, all historical upgrades and initial/defs, backup/restore, scripts/init, init.d, install, operational interfaces.
- legacy integrations and external clients: compatibility adapters, config mappings, error codes, response semantics.

## Verification method
Build isolated legacy reference environment where legally and technically possible, no public exposure, synthetic data only. Freeze fixture inputs/time/config, record actual baseline outputs and state transitions; run new system with same semantic inputs. Compare decisions, attributes (normalize nondeterministic IDs/authenticators correctly, separately verify wire integrity), balances, sessions, counters, reports, permissions, errors, schema/data and external effects. For non-runnable baseline, document source-derived expected behavior and independent review; do not mislabel as differential runtime verification. Critical financial and AAA scenarios require executable tests and real-device or verified protocol fixtures; missing critical hardware evidence remains BLOCKED. Reconcile all features, including negative paths. Intentional security mitigation must preserve user capability via safe equivalent and documented migration; if not possible, owner decision blocks stable release. No hidden exceptions.

## Release invariant
Unknown count is not zero. Require signed-off complete inventory, zero missing/blocked/unverified legacy IDs, zero unmapped config/data fields, all compatibility tests passing, and no open parity regressions. Track new features separately (NEW-* IDs); they cannot offset missing legacy features. Maintain parity regression suite forever.
