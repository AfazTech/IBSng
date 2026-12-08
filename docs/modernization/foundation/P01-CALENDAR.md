# P01 calendar contract review

Legacy baseline `3a3d56c8f2b619b12901ca5d71a93899a14a0ccf`. The table records the Foundation subset of LEG-0606. All referenced obligations retain their original phase assignments in the frozen register.

| Frozen symbol ID | Observed legacy behavior and dependency | Netrix Foundation behavior and executed test | Remaining acceptance |
|---|---|---|---|
| `python-symbol:core/lib/date.py:216:AbsDate.getEpochDate` | `time.mktime` consumes Gregorian date components in the process timezone and infers DST. Historic .pyc forced DST. | `GregorianWallTime` requires a location and validates civil input. `TestGregorianWallTime` matches two reference epochs and detects a DST gap, fold and invalid date. Ambiguous or nonexistent times return typed errors for reconciliation. | Full absolute parser, formatting and conversion scope remain open. Callers must reconcile legacy epoch and offset choices with real supported data fixtures. |
| `python-symbol:core/lib/time_lib.py:99:getGregorianNextMonthEpoch` | Uses current local year and month, increments month and delegates December normalization and local midnight to `mktime`. | `NextGregorianMonth` takes the clock and zone explicitly and validates the resulting local midnight. `TestGregorianBoundaryAndFormattedDuration` passes December rollover and invalid argument cases. | Verify each applicable domain caller and persisted cutoff epoch. |
| `python-symbol:core/lib/time_lib.py:107:getJalaliNextMonthEpoch` | `GregorianToJalali` / `JalaliToGregorian` use the historical 33-year cycle. Source advances one Jalali month. Historical .pyc and .pyo advance the Gregorian month before converting. | `NextJalaliMonth` derives year starts and month lengths for the same legacy cycle, using a local civil date at an explicit instant. `TestNextJalaliMonth` passes sampled reference dates, year rollover, location offset and skipped day handling. | Bidirectional full-day presentation and caller-specific periodic billing parity remain open. |
| `python-symbol:core/lib/time_lib.py:124:formatDuration` | Repeated Python 2 integer division and modulo, formatting seconds and minutes as two digits and allowing durations over 24 hours. | `FormatDuration` preserves signed floor semantics, including negative values. `TestGregorianBoundaryAndFormattedDuration` passes zero, multi-day and negative boundary cases. | Confirm display and serialization in affected consumers. |
| `python-symbol:core/lib/time_lib.py:183:getDurationInSec` | `general.integer` coerces input, scales four case-sensitive units and raises `GeneralException` for invalid units. | `DurationSeconds` covers the typed scaling stage, rejects unsupported units and catches signed overflow. `TestDurationSeconds` passes unit scales, negative cases and overflow. `LegacyInteger` remains a separate inspection conversion. | Consumers must establish a coercion policy before treating the typed result as equal to legacy user input. |

Five repetitions of `go test -race -count=5 -cover ./internal/legacyutil` and `go vet ./internal/legacyutil` passed on Linux amd64 with Go 1.27.4. The package measured 96.9% statement coverage. The commit containing this evidence includes exactly the calendar implementation and tests exercised by those commands. The [historical differential](P01-BYTECODE-REVIEW.md) documents the source fixtures. The five rows have tested Foundation behavior at the stated boundaries. The full LEG-0606 workflow remains unverified.

## Gregorian absolute date parsing

The Gregorian part of `AbsDate.__splitDate` now has a typed Foundation entry point, `ParseGregorianDate`. Four fixtures executed against the baseline method extracted from `core/lib/date.py` at `3a3d56c`. They confirm mixed slash/dash separators, surrounding whitespace, optional minute and second fields and fractional-second removal. The fixture runs the source method alone with Python 3 and a synthetic object. Go repeats those cases and checks explicit invalid civil dates, DST gaps and folds. The 256-byte cap bounds parsing before allocation. Legacy normalization of impossible Gregorian dates requires explicit reconciliation.

Five race-test runs and vet passed for `internal/legacyutil` (97.1% statement coverage). This closes the tested Gregorian parsing slice. Jalali parsing, formatting, conversion and real call-site differential evidence remain open.

## Jalali absolute date parsing

The Jalali branch now uses the same civil parser as Gregorian input and the legacy 33-year cycle for month offsets and leap-year validation. Four baseline `JalaliToGregorian` fixtures, executed under Python 3 with division restored to Python 2 integer semantics, match Netrix. They cover Nowruz, leap Esfand and the upper input-year boundary. Netrix rejects impossible dates before conversion and resolves local wall time via the same gap/fold policy as Gregorian input. Five targeted race runs passed at 96.8% statement coverage. Tagged repository vet passed. Gregorian-to-Jalali presentation and affected call-site acceptance remain open.

## Jalali display

`FormatJalaliDate` presents the Gregorian instant in its supplied location using the legacy minute-resolution form. Four direct Gregorian-to-Jalali fixtures were checked against the pinned source with Python 2 integer semantics. Go exercises every civil day across Jalali input years 1200 through 2500 for round-trip consistency. The race-tested legacy utility package had 96.9% statement coverage. The tagged repository race suite and the qualification module passed for the implementation. Consumer acceptance remains open.

## Relative date scaling and presentation

`RelativeDateSeconds` implements the typed input portion of legacy `RelativeDate`, preserving fixed 30-day months, 365-day years and the 20-year upper limit before storage. Arithmetic outside the signed 64-bit range is rejected. `FormatRelativeDate` preserves automatic unit selection, including floor division for negative minutes and the historical year-display threshold. Seven presentation fixtures passed against the isolated pinned class with Python 2 integer division and typed integer inputs. Go tests cover all six scale factors, invalid units and overflow. Targeted Go race tests passed at 97.1% statement coverage and tagged repository vet passed. Coercion from heterogeneous caller values and domain storage acceptance remain open.

## Source ID reconciliation

The suffixes in the table expand to the immutable IDs `python-symbol:core/lib/<file>:<line>:<method>` in the frozen register. The state applies to the Foundation slice exercised here. It does not promote downstream application parity.

| Source ID suffix | Foundation evidence | Remaining behavior |
|---|---|---|
| `date.py:11:RelativeDate.__init__`, `date.py:21:RelativeDate.__getUnitFactor`, `date.py:67:RelativeDate.check` | `RelativeDateSeconds` tests all six units, overflow handling and the 20-year upper bound. | Input coercion and actual activation/report call sites. |
| `date.py:50:RelativeDate.__findUnit`, `date.py:84:RelativeDate.getFormattedDate` | `FormatRelativeDate` and seven direct source fixtures, including negative floor division and the years threshold. | Consumer display and snapshots. |
| `date.py:74:RelativeDate.getDateSeconds`, `date.py:77:RelativeDate.getDBDate` | Exact typed seconds returned by `RelativeDateSeconds`. | Actual legacy storage and migrated record reconciliation. |
| `date.py:96:AbsDate.__init__`, `date.py:112:AbsDate.__splitDate`, `date.py:150:AbsDate.__load`, `date.py:167:AbsDate.__checkDateValues` | Gregorian and Jalali parse functions, supported year bounds, rejection of impossible dates and four source spelling fixtures. | Legacy callers that supplied values that normalized across calendar boundaries. |
| `date.py:175:AbsDate.getGregorianDateList`, `date.py:186:AbsDate.__getGregorianFromJalali`, `jalali.py:71:JalaliToGregorian.__init__`, `jalali.py:80:JalaliToGregorian.getGregorianList`, `jalali.py:84:JalaliToGregorian.__jalaliToGregorian` | `ParseJalaliDate` resolves four direct source calendar results. | Callers needing raw civil components or historical zone behavior. |
| `date.py:180:AbsDate.getJalaliDateList`, `date.py:190:AbsDate.__getJalaliFromGregorian`, `jalali.py:8:GregorianToJalali.__init__`, `jalali.py:18:GregorianToJalali.getJalaliList`, `jalali.py:21:GregorianToJalali.__gregorianToJalali` | `FormatJalaliDate` checks four baseline conversions and round-trips the supported input years. | Callers needing raw civil components and conversion outside the supported input years. |
| `date.py:201:AbsDate.getJalaliDate`, `date.py:204:AbsDate.__getFormattedDate`, `date.py:211:AbsDate.__zeroLeftPadTo` | Local Jalali presentation with zero padding and minute resolution. | Gregorian display endpoints and caller-specific localization. |
| `date.py:216:AbsDate.getEpochDate` | Existing zone resolver and new parse entry points exercise normal, missing and repeated instants. | Reconcile original persisted offsets and epochs. |
| `date.py:220:AbsDate.getRelativeDate` | `FormatRelativeAbsoluteDate` passes six baseline comparisons, including the last-unit-only display and sub-day cutoff. | Call-site formatting acceptance. |
| `date.py:266:AbsDateWithUnit.__init__`, `date.py:286:AbsDateWithUnit.__getDateInSeconds` | `ParseAbsoluteDateWithUnit` supports explicit calendars and fixed elapsed units. Five stubbed-call baseline differential fixtures cover offsets and second-level quantization. | Reconcile real calendar/timezone data and legacy caller error handling. |
| `date.py:194:AbsDate.getGregorianDate`, `date.py:299:AbsDateFromEpoch` | Three pinned source fixtures confirm Gregorian minute-level display for stored epochs. Netrix carries the original epoch through a repeated civil hour. | Reconcile consumers that reconstruct an epoch from the display. |
| `date.py:252:AbsDate.getDate`, `date.py:302:test` | Open. | Reconcile the legacy multi-type dispatch at its call sites and disposition the legacy self-test. |

Reproduce the 48 baseline characterizations from the repository root with `python3 docs/modernization/tools/legacy-reference/p01-calendar.py`. The harness loads the frozen source classes and isolated methods without loading compiled legacy bytecode.

## Stored database wall time

`python-symbol:core/lib/time_lib.py:140:dbTimeToList` first truncates at `.` anywhere in the input, falling back to `+` only when there is no decimal point. It parses the remaining civil fields and sets `tm_isdst=-1`. `python-symbol:core/lib/time_lib.py:137:dbTimeToEpoch` passes that sequence to `mktime`. A bare negative timezone suffix fails, while a suffix after a fraction is discarded. `ParseLegacyDBTime` preserves that ordering and returns a typed local time with its civil fields and Unix epoch in a caller-supplied zone. The 256-byte cap applies before normalization. Untrusted values are excluded from error messages.

Eleven new pinned source fixtures confirm accepted spellings, rejected suffix order and leap-second parsing. The Python 3 reference harness resolves unambiguous civil components using explicit zone rules and preserves the legacy `tm_isdst=-1` check. Its full run passed all 44 fixtures. Five repetitions of `go test -race -count=5 -cover ./internal/legacyutil` passed with 96.9% statement coverage. `go vet ./internal/legacyutil` also passed on Linux amd64 with Go 1.27.4.

Netrix returns typed reconciliation errors for gaps and folds and rejects leap seconds and years before 1900. Historical CPython 2.4.6 `mktime` applies a two-digit year policy for values below 1900 and reports overflow for epoch `-1`. Netrix preserves that valid negative epoch. Persisted end-to-end migration and original timezone reconciliation remain in the assigned phases. [CPython 2.4.6 time conversion](https://github.com/python/cpython/blob/v2.4.6/Modules/timemodule.c)

## Seconds from local midnight

`python-symbol:core/lib/time_lib.py:15:secondsFromMorning` measures wall-clock seconds and treats epoch zero as a request for the current time. `LegacySecondsFromMorning` takes the reference clock and timezone explicitly and preserves this sentinel. Four pinned source fixtures cover zero, a negative epoch and both sides of a spring clock change. Twenty-five Go race repetitions and package vet passed. The interval engine continues to evaluate the supplied instant directly. Accounting and charge-rule call-site acceptance remain open.
