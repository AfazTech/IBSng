# Instruction-level review of the 27 nonmatching bytecode files

Source is authoritative at 3a3d56c8f2b619b12901ca5d71a93899a14a0ccf. Actual disassembly against normal/-O/-OO Python 2.4.6 output in instruction-drift.jsonl. All 27 variants examined; 60 changed code-object occurrences, some repeated between variants. This is historical compatibility evidence, not execution of old bytecode.

| Source | Actual observed delta | Disposition |
|---|---|---|
| core/admin/admin.py | Owner-group check added; deposit conversion to float | LEG-0137/0113/0140; preserve scope and financial reconciliation, modern exact arithmetic |
| core/admin/perm_handler.py | Added explicit CHANGE ADMIN PERMISSIONS check | LEG-0122; preserve corrected authorization |
| core/bandwidth_limit/bw_main.py | Numeric constant 4294967295 type long vs int | Preserve unsigned range and numeric meaning |
| core/charge/voip_tariff/tariff_actions.py | Parenthesize deletion condition before tariff_id conjunction | LEG-0203; preserve tariff scoping |
| core/group/group.py | Extract getParsedAttrs; delegate getInfo | LEG-0143/0169; preserve parsed attributes |
| core/lib/IPy.py | Numeric constant 4294967295 type long vs int | Replace vendored IPy with tested equivalent; retain ranges |
| core/lib/date.py | mktime DST flag 1 to -1 | Date/calendar contract; test DST |
| core/lib/rsh.py | Preserve string command argument, build argv differently | Remote execution contract; approved transport only |
| core/lib/time_lib.py | GeneralException capitalization; remove extra day increment at Jalali next-month boundary | Calendar contract; test boundary |
| core/log_console/log_console.py | Move username representation and sanitization to Msg | LEG-0575 |
| core/ras/msgs.py | Add getUserRepr, sanitize username and VoIP username; caller ID fallback | LEG-0575 |
| core/ras/rases/mikrotik.py | Correct hotspot spelling and user selector | MikroTik hotspot disconnect contract |
| core/report/report_handler.py | Add deposit log RPC and permission | LEG-0268 |
| core/server/xmlrpcserver.py | Register Decimal serializer | LEG-0086 |
| core/user/online.py | Duplicate identity check uses RasMsg and runs earlier | Duplicate session identity contract |
| core/user/plugins/rel_exp.py | First login timestamp, no-commit, reload and private state changes | Relative expiration contract; scoped executable tests passed |
| core/user/user_handler.py | Use parsed group attrs with requested date type | LEG-0161/0169 |
| core/user/user_pool.py | Add errorText import, remove copy import | Preserve blacklist error and pool loading behavior |

No historical variant is silently discarded as a feature. Stale artifacts are reference-only. Exact difference in every opcode does not by itself identify all behavioral differences; future fixture qualification is required.
