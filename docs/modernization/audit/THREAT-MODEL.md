# P00 threat model — initial review, not security certification

Scope: baseline main@3a3d56c8f2b619b12901ca5d71a93899a14a0ccf, future Laravel/PyRad design. Trust zones: external subscriber/browser and NAS; admin and service identities; private transport/API; DB and durable queues; trusted module runtime; isolated untrusted integrations; backup and migration inputs. Assets: subscriber credentials and RADIUS secrets, admin identity, accounting balances and records, NAS access, service availability, backups, audit records. All tests use synthetic data.

| Threat / evidence | Impact | Required target controls / evidence |
|---|---|---|
| RADIUS request cache key omits authenticator; duplicate request tuple reuse | Wrong response/session decision | Authenticator-aware retransmission identity, durable accounting idempotency, packet fixtures |
| Legacy accounting response after handler exception | Lost acknowledged usage | Durable inbox before ACK; crash/outage tests |
| RADIUS and XML-RPC diagnostic logs may include credentials | Disclosure | Redacted logs, negative log assertions, restricted retention |
| Trusted forwarding, MAIL/ANONYMOUS and Asterisk authentication | Impersonation / unauthorized operation | Authenticated service identity, explicit allowlists and authorization, test source and call identity |
| Admin/charge permission checks and inherited attrs | IDOR or sensitive data disclosure | Per-resource policies, deny by default, negative tests |
| Legacy defs use pickle.loads; serialized settings import | Untrusted deserialization | Parse allowed primitive format without execution; reject arbitrary objects; adversarial import tests |
| VoIP exact-multiple rounding and negative raw counters | Financial mischarge | Exact ledger, preserve measured legacy semantics, reviewed migration, counter reset handling |
| Old installer modifies system services and permissions; default login documented | Host compromise | Non-root installation, explicit privileges, no default credentials, isolated reference lab |
| Trusted executable plugins and vendored third-party code | Supply-chain compromise | Provenance, dependency review, lockfiles, signed/approved activation; separate untrusted execution |
| Database backup/restore drops and recreates database | Data loss | Preflight, encrypted backup, tested restore, explicit approval and rollback |
| Missing packet authenticity or malformed frames | Forged responses / DoS | Message-Authenticator policy, bounded parser/concurrency, compatible device fixtures |
| Legacy VoIP credential methods (CHAP/MS-CHAP/MPPE) | Loss of auth capability or secret exposure | Method inventory, reviewed crypto adapter, protected recoverable material only where protocol requires |

Review status: proposed controls, not implemented. Map to ASVS and protocol requirements during phase-specific design. No claim of exhaustive threat analysis. High-risk compatibility conflicts are release blockers.
