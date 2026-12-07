# Supplemental traceability checkpoint

Baseline 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf. This supplements [P00-008.md](P00-008.md) without replacing the existing runtime evidence or crosswalk.

An additional generator ran in the Netherlands lab and assigned proposed owners to all 2147 pinned paths and 2378 known contracts/controls (including UI sources and controls). A separately written structural check compared all paths and blob hashes to git ls-tree, checked 372 ledger anchors/IDs, 2378 contract keys and 217 RPC/permission links. It also checked the final 18-pass observation file and 1.50 credit reconciliation. Structural check PASS, not semantic review or modern parity. Counts: [summary](traceability-summary.json). The additional generator and full JSONL output are lab-only: SFTP was unavailable at publication. Existing committed runtime crosswalk remains available.

No exit criteria waived. Reference runtime evidence is available; complete semantics of UI, addons, schema/migrations, credentials and billing, third-party/downstream licensing, broader benchmark and independent semantic review remain outstanding. P00 stays IN_PROGRESS. No main modifications.
