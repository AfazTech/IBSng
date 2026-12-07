# P00 preservation contract register

Input ff12fb59e7ca6066968b618089602b91cabd9a32; pinned legacy 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf. Each line is a compact array: [stable identity, baseline source path, proposed owner, target phase, evidence pointer, acceptance rule, related LEG IDs]. Catalog pointers are [relative catalog path, one-based row, optional source line]. These are individually tracked preservation obligations, not an inflated feature count. Empty LEG IDs indicate separate subordinate obligations, not a feature waived. Do not equate name/field extraction with semantic review or a PASS. All rows start DISCOVERED, including potential lexical false positives. A later reviewer must classify false positives with evidence, link them to exact feature contracts, and verify or explicitly block each. Existing feature IDs remain authoritative.

## Acceptance rule codes
- DOMAIN: trace operation, input, auth, output/error, data effects, branches; compare positive and negative legacy/new fixtures.
- DATA: exact type/default/nullability, constraints, index semantics and function behavior; test import and reconciliation on each certified driver.
- CONFIG: preserve purpose, type/default/override, all consumers; validate paths and secrets; test absent, false, zero, invalid.
- NAS_OPTION: trace driver-specific declaration, units, override and consumer; qualify both options, safe credentials, unavailable device explicitly blocked.
- UI_SOURCE: trace every reachable route, actions, menu/help, role, dynamic rendering and error state; use source and manual plus E2E.
- UI_CONTROL: independently classify literal/computed/non-control; preserve label, options/default, visibility, validation and resulting authorized action or prove non-control with source.
- ADDON: trace protocol/command and config, response, side effects, errors, lifecycle; prove replacement via simulator/device; no OS-specific dependency in core.
- SQL: preserve migration history and transformations; reconcile upgrade/import, backup and rollback, all schema variants.

## Scope
2736 records across 7 kinds. Unique IDs checked, all linked IDs exist. 574 named feature ledger records remain separate. This register covers these input catalogs, not every independent source behavior; baseline path manifest, dictionary definitions, translations and error identifiers remain separate audit sources. This does not close P00: full semantic review, dynamic cases, exact rights and unknown feature count are not asserted complete. See summary.json and P00-010.md.
