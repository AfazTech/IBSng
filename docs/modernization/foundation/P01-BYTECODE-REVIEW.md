# P01 historical bytecode review

Reviewed all six bytecode drift records in the [frozen P01 register](p01-review/summary.json) against pinned source `3a3d56c8f2b619b12901ca5d71a93899a14a0ccf` and the [P00 instruction diffs](../audit/bytecode/instruction-drift.jsonl). Each compiled file remains historical reference evidence. The source branch supplies the authoritative contract. Material behavior differences stay linked to modern acceptance work. This review closes the historical disposition for these six path IDs. Calendar implementation, device adapter acceptance and full legacy parity have their own gates.

| Frozen ID | Instruction and behavior difference | Disposition and remaining acceptance |
| --- | --- | --- |
| `PATH:core/lib/IPy.pyc` | `parseAddress` compares the `long` result of decimal parsing with `4294967295L` in the archive and `4294967295` in source. Python 2 compares equal numeric magnitudes across `int` and `long`. The comparison chooses IPv4 through the exact maximum and IPv6 immediately above it. | Equivalent branch. Go `TestLegacyAddressFixtures` passes both boundary inputs. P04/P05/P07 callers still need validation of their address contracts. |
| `PATH:core/lib/IPy.pyo` | The same decimal boundary delta remains in the closest optimized instruction comparison (`-OO`). The frozen report's wider `-O` fingerprint delta includes compilation mode differences. | Equivalent branch under the same regression fixture. Retain optimized artifact provenance without importing it. |
| `PATH:core/lib/date.pyc` | `AbsDate.getEpochDate` encodes `tm_isdst=1` in the archive and `tm_isdst=-1` in source. The latter asks local time conversion to infer DST. The tested winter instant differed by 3600 seconds. The summer instant matched. | Material historic variant under `LEG-0606`. Foundation must use an explicit configured timezone and cover standard time, DST, repeated times and nonexistent wall times. Later report, activation and billing callers must reconcile persisted epochs against representative source and historic data before any correction. |
| `PATH:core/lib/rsh.pyc` | The archive joins a command list and passes `[host, joined]`. Source leaves a list as separate tokens with `[host]+args`, and wraps a single string as one argument. This matters when an argument contains spaces or its boundaries carry meaning. | Material historic variant under `LEG-0607`. Keep argument boundaries in the Foundation contract. The later device integration must independently verify equivalent approved operations, limit concurrency and response size, enforce timeouts and require explicit authorization. The historical shell construction and raw command logging in `ScriptLauncher` cannot establish a safe transport. |
| `PATH:core/lib/time_lib.pyc` | The archive adds 1 to an already one-based Gregorian month before Jalali conversion. Source passes the month through and advances the Jalali result once. Unknown duration units resolve lowercase `generalException` in the archive and raise `GeneralException` in source. | Two material historic variants under `LEG-0606`. Foundation needs golden fixtures for first day of next Jalali month, year rollover and typed duration errors. The affected periodic-accounting caller needs differential runs over month end and rollover before billing parity. |
| `PATH:core/lib/time_lib.pyo` | The closest optimized instruction comparison (`-OO`) shows the same extra Gregorian month increment. The duration error is already aligned with source in this artifact. | Same calendar acceptance as `time_lib.pyc`. Duration typo is scoped to the normal compiled artifact. |

## Executed evidence

Linux amd64, source checkout `2f175b93a92220603054544626f0cf007a897dd2`. `python3 docs/modernization/tools/legacy-reference/p01-bytecode-drift.py` exited 0 with nine synthetic comparisons. The harness executes inspected source slices and modeled instruction changes. It substitutes Python 2 floor division for integer-only calendar code and records launcher arguments in memory. It does not import historical bytecode or open a remote connection.

| Comparison | Pinned source | Modeled historical instructions |
| --- | --- | --- |
| New York, 2025-01-15 12:00 | `1736960400` | `1736956800` |
| New York, 2025-07-15 12:00 | `1752595200` | `1752595200` |
| Next Jalali month from Gregorian 2025-01-15 | 2025-01-20 | 2025-02-19 |
| Next Jalali month from Gregorian 2025-03-10 | 2025-03-21 | 2025-04-21 |
| Next Jalali month from Gregorian 2025-11-15 | 2025-11-22 | 2025-12-22 |
| Duration `2 minutes` | 120 seconds | 120 seconds |
| Duration `2 fortnights` | `GeneralException` | `NameError` |
| RSH string `show users` | `['nas.invalid', 'show users']` | same |
| RSH list `['show', 'users']` | `['nas.invalid', 'show', 'users']` | `['nas.invalid', 'show users']` |

`go test ./internal/legacyutil -run '^TestLegacyAddressFixtures$' -count=1 -v` exited 0. No production device, billing data or untrusted code was used. Frozen record hashes and ledger verification states are preserved.
