# Baseline reuse disposition

Every one of 2147 pinned paths has an explicit provenance class and conservative reuse disposition. Each record is [path, Git blob SHA, original archive relation, component group, reuse disposition]. Original archive relation uses the independently recorded comparison in ../PROVENANCE.md: 2135 byte-identical, five modified, seven downstream-only. No additional legal inference is made from byte identity. The component groups are path-based audit ownership, not new copyright claims. 

- REFERENCE_ONLY: retain as evidence; do not package old bytecode, SVN metadata, historical archives or third-party manuals in the modern runtime.
- REPLACE_NO_COPY: use maintained, independently licensed implementations or original new code after review; preserve all observable functionality and fixture contracts, not old implementation bytes.
- REVIEW_BEFORE_REUSE: inspect the component-specific source notice, exact provenance and license compatibility before copying. Original GPLv2 evidence does not automatically clear bundled components or downstream modifications. No silent loss of behavior.

This is a proposed conservative engineering disposition consistent with existing zero-loss and dependency rules, not owner approval to change project license or redistribute code. Review/attribution and modern SBOM gates remain mandatory. Unknown origin of assets and downstream patches is explicitly blocked for reuse. 16 ownership groups; details in summary.json. No changes to legacy source or licenses.
