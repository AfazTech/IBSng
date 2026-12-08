# Architecture decision records

Use numbered files ADR-0001-short-title.md. Include date UTC, status (proposed/accepted/superseded), context, constraints, options, evidence, decision, consequences, compatibility/security/data impact, rollback, tests and owner approval when required. Never rewrite historical accepted decision silently; supersede it. The approved architecture is [ADR-0003](ADR-0003-go-single-binary.md) and ARCHITECTURE.md. ADR-0001's PHP/Python target is superseded; its legacy compatibility evidence remains applicable. P01/P03/P04 must record concrete dependency, database ownership, RADIUS library, module trust, credential storage, in-process contracts, portable build and billing decisions. No ADR may waive the owner's zero-feature-loss rule without explicit owner resolution.


[ADR-0004](ADR-0004-netrix-operations-compatibility.md) selects the Netrix product/CLI name, professional operations and mandatory migration/dual API requirements; it supersedes ADR-0003 only where naming is concerned and adds requirements without weakening architecture or parity.
