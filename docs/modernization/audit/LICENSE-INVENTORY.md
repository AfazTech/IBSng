# P00 dependency/license inventory supplement

Reviewed source notices at pinned 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf. SourceForge A1.24 COPYING identifies GPLv2; downstream modifications and bundled dependencies are separate provenance questions. No new license is inferred from filenames or silence.

| Component | Source evidence | Inventory disposition |
|---|---|---|
| Original IBSng | docs/COPYING recovered from original distribution; PROVENANCE.md | GPLv2 evidence; preserve corresponding source and notices |
| Smarty 2.6.13 | interface/smarty/libs/Smarty.class.php header | LGPL-2.1-or-later notice; replace old library, preserve template behavior |
| JpGraph 1.19 / 2.0beta | both README and QPL.txt | QPL 1.0 / commercial dual terms; use compatible replacement; no commercial license assumed |
| PHP XML-RPC | interface/xmlrpc/xmlrpc.inc header | BSD-style redistribution conditions; retain attribution if reused, verify exact SPDX |
| Pexpect 0.99999b | addons/pexpect/PKG-INFO and pexpect.py | Python Software Foundation License notice; maintained replacement |
| MS-CHAP DES support | core/lib/mschap/des.py and des_c.py headers | GPL-2.0-or-later notice inherited from NTLM APS; other MS-CHAP/MPPE components require separate provenance review; protocol tests required |
| PySNMP | core/lib/pysnmp/__init__.py | copyright references LICENSE not present; exact version/terms unresolved; no vendored reuse pending verification |
| IPy | core/lib/IPy.py | no definitive license header established; confirm original version/provenance; use maintained replacement |
| DHTML Calendar 0.9.6 | interface/IBSng/js/calendar/calendar.js | LGPL notice; exact version terms to verify; replace |
| Jalali JS conversion | interface/IBSng/js/calendar/jalali.js | LGPL-2.1-or-later notice |
| JDate | interface/IBSng/js/calendar/jdate.js | ParsPooyesh copyright notice; no explicit license in inspected header; do not reuse without verification |
| Vendored PyRad | Historical upstream 0.6 README.txt and setup.py, comparison in pyrad-history.json; 2.6.0 target candidate | 0.6 BSD three-condition notice identified; downstream modifications still unresolved. Retain appropriate notices and implement reviewed compatibility adapters rather than unreviewed copying |
| Other bundled files, fonts/images/docs | 80 candidate source anchors in semantic/license-anchors-00.jsonl and full baseline manifest | component-specific rights review remains, no blanket authorization |

Inventory is not legal clearance or SBOM of the future build. Preserve functionality regardless of dependency replacement; unresolved provenance blocks reuse/distribution of that component. No vendored code was newly imported into the modern application. 

## Per-path disposition (P00-012)
See [provenance register](provenance/README.md): all 2147 tracked files assigned conservative reuse policies. No unresolved license is treated as permission; retained functionality is mandatory. Exact rights and modern dependency SBOM remain qualification gates.
