# ADR-0002 — close baseline audit with mandatory phase-level semantic review

Date: 2026-12-08. Status: accepted as an execution-scope decision in response to the owner's repeated direction to finish P00 and proceed with modernization. This is not owner approval to remove functionality, waive tests, accept a security conflict or release software.

## Context and decision

P00-014 was REVIEW under an interpretation requiring exhaustive semantic proof of every source detail before Foundation. The baseline is now pinned and inventoried, legacy integration and policy fixtures have run, all observed source anchors have stable identities, and a reproducible handoff assigns each to a responsible implementation phase. Waiting for all future domain-specific characterization before starting unrelated Foundation work is not useful. Separate baseline audit completion from feature-specific replacement approval. The previous P00-014 conclusions about incomplete exhaustive semantics remain true.

P00 is DONE **for the baseline audit and handoff scope**. This changes the timing of the earlier exhaustive semantic review criterion; it does not certify the old strict completeness gate, nor waive any feature-level acceptance. P01 may begin. Each owning phase must read the source, characterize the relevant feature and subordinate obligations (including all linked and unlinked anchors), identify additional atomic IDs, resolve permissions and data semantics, and review the scope before replacing legacy behavior. A shared obligation must be reconciled in each named responsible phase. No obligation may disappear due to scheduling. Foundation infrastructure may proceed without proving unrelated UI semantics.

P11 must independently reconcile the entire baseline and every new discovery, demonstrate completeness of the inventory, resolve all unknowns and verify every legitimate feature; P12 retains explicit owner approval. Unknown feature count is not zero. No legacy feature is approved for omission. The original source, original license obligations, and historical evidence are retained. The 12,092 handoff records are tracking units, not a feature count.

## Alternatives and risks

Keeping P00 open until exhaustive domain review finishes would block independent Foundation and repeat phase-specific work. Declaring semantic equivalence now would misrepresent the evidence and is rejected. Phased characterization risks missed connections; mitigate with exact pinned path/blob identities, phase-specific pre-replacement gates, explicit unresolved security/data/device/rights obligations, and a final independent reconciliation. No unsafe legacy behavior may be accepted merely because its implementation is deferred.

## Evidence and rollback

See [P00 exit](../audit/P00-EXIT.md), [handoff summary](../audit/handoff-summary.json) and [validation](../audit/handoff-validation.json). All 607 named IDs remain intact with their existing state; no modern implementation verified. If a gap affects an earlier phase, reopen that scope and block the affected change until resolved. If baseline inputs are missing, regenerate the manifest at the pinned audit checkout; do not overwrite or drop IDs. The main branch remains unchanged. Release acceptance is unchanged.
