# ADR-0004 — Netrix product identity and first-class operations/compatibility

Status: accepted product direction for Netrix naming, separate professional logs, IBSng migration and dual API (owner requests); additional operations capabilities are planning decisions subject to normal acceptance. Date: 2026-12-08.

## Decision
Use Netrix as new product name and netrix as new CLI/binary. Keep AfazTech/IBSng repository and modernization branch until explicitly authorized to rename; retain historical naming, attribution and baseline. No trademark/domain availability verified. ADR-0003 remains binding for Go, embedded Vue, built-in-only modules and single executable; new name supersedes only its new executable naming.

Make structured separate log streams and durable protected audit, source-safe/reconciled/resumable IBSng migration, and complete legacy XML-RPC compatibility alongside versioned native REST mandatory release requirements. Both API adapters use the same domain services and authorization. Add built-in operational/session/NAS/log/recovery dashboards and automation as defined in [OPERATIONS](../OPERATIONS.md), with NEW IDs and separate acceptance. No runtime executable extensions or new mandatory services.

## Rationale and alternatives
A single generic log stream makes incident tracing harder; category streams plus correlation and durable audit preserve visibility and accountability with bounded cost. Manual SQL copying risks losing data/financial semantics; an explicit dry-run and repeatable migration pipeline makes mapping and reconciliation auditable. REST-only would break existing clients; maintaining a compatibility adapter is deliberate extra work and attack surface, controlled by explicit exposure, limits and negative tests. No unsafe compatibility shortcut. Operations features must not delay or substitute for required legacy parity.

## Verification and rollback
Phase-specific gates in ROADMAP/QUALITY and OPERATIONS; real protocol/migration/API tests and security/load qualification before claims. Preserve original source, data and evidence. No release with unverified required legacy methods/data, no unsafe source mutations or silent row loss, no main changes. This is planning only; rollback documentation via Git history, no production mutation or runtime test claim.
