#!/usr/bin/env python3
"""Check Foundation calendar expectations against isolated frozen source."""

import ast
from datetime import datetime, timezone
import operator
import re
import subprocess
import textwrap
import time
from types import SimpleNamespace
from zoneinfo import ZoneInfo

BASELINE = "3a3d56c8f2b619b12901ca5d71a93899a14a0ccf"


def source(path):
    return subprocess.check_output(["git", "show", f"{BASELINE}:{path}"], text=True)


class Python2IntegerDivision(ast.NodeTransformer):
    def visit_Div(self, _):
        return ast.FloorDiv()


def load(source_text, path, scope):
    tree = Python2IntegerDivision().visit(ast.parse(source_text))
    exec(compile(tree, path, "exec"), scope)


def main():
    date_path = "core/lib/date.py"
    date = source(date_path)
    scope = {"to_int": lambda value, _: int(value)}
    relative = date[date.index("class RelativeDate:"):date.index("class AbsDate:")]
    split = date[date.index("    def __splitDate"):date.index("    def __load")]
    load(relative, date_path, scope)
    load(textwrap.dedent(split), date_path, scope)
    jalali_path = "core/lib/jalali.py"
    load(source(jalali_path), jalali_path, scope)

    fixture = type("DateFixture", (), {"split_pattern": re.compile(r"[-/]")})()
    for value, expected in {
        "2024/2-29": (2024, 2, 29, 0, 0, 0),
        " 2024-2-29  7 ": (2024, 2, 29, 7, 0, 0),
        "2024-2-29 7:3": (2024, 2, 29, 7, 3, 0),
        "2024-2-29 7:3:9.55": (2024, 2, 29, 7, 3, 9),
    }.items():
        fixture.date = value
        assert scope["__splitDate"](fixture) == expected, value

    for key, method, cases in (
        ("JalaliToGregorian", "getGregorianList", {
            (1402, 1, 1): (2023, 3, 21), (1403, 12, 30): (2025, 3, 20),
            (1404, 1, 1): (2025, 3, 21), (2500, 1, 1): (3121, 3, 21),
        }),
        ("GregorianToJalali", "getJalaliList", {
            (2025, 3, 20): (1403, 12, 30), (2025, 3, 21): (1404, 1, 1),
            (2023, 3, 20): (1401, 12, 29), (2024, 9, 22): (1403, 7, 1),
        }),
    ):
        for value, expected in cases.items():
            assert getattr(scope[key](*value), method)() == expected, value

    for seconds, expected in {
        -1: (-1, "Minutes"), 59: (0, "Minutes"), 5400: (90, "Minutes"),
        7200: (2, "Hours"), 172800: (2, "Days"), 5184000: (2, "Months"),
        946080000: (30, "Years"),
    }.items():
        assert scope["RelativeDate"](seconds, "Seconds").getFormattedDate() == expected, seconds

    clock = SimpleNamespace(value=0)
    scope["time"] = SimpleNamespace(time=lambda: clock.value)
    relative_display = date[date.index("    def getRelativeDate"):date.index("    def getDate(self,_type")]
    exec(compile(textwrap.dedent(relative_display), date_path, "exec"), scope)
    fixture = SimpleNamespace(getEpochDate=lambda: 0, hour=7, minute=3)
    for seconds, expected in {
        0: "Today@7:3", 86399.5: "Today@7:3", 86400: "1 Days Ago@7:3",
        -86400: "1 Days Later@7:3", 428*86400: "3 Days Ago@7:3",
        365*86400: "1 Years Ago@7:3",
    }.items():
        clock.value = seconds
        assert scope["getRelativeDate"](fixture) == expected, seconds

    class AbsDate:
        def __init__(self, value, calendar):
            self.result = (value, calendar)

    clock.value = datetime(2024, 3, 10, 7, tzinfo=timezone.utc).timestamp() + 0.5
    scope.update(AbsDate=AbsDate, operator=operator, time_lib=SimpleNamespace(
        dbTimeFromEpoch=lambda seconds: datetime.fromtimestamp(seconds, timezone.utc).strftime("%Y-%m-%d %H:%M:%S")
    ))
    load(date[date.index("class AbsDateWithUnit("):date.index("def AbsDateFromEpoch")], date_path, scope)
    for value, unit, go_past, expected in (
        ("1.5", "Hours", True, "2024-03-10 05:30:00"),
        ("0.025", "minutes", False, "2024-03-10 07:00:02"),
        ("-1", "days", True, "2024-03-11 07:00:00"),
        ("1", "months", False, "2024-04-09 07:00:00"),
        ("1", "years", True, "2023-03-11 07:00:00"),
    ):
        assert scope["AbsDateWithUnit"](value, unit, go_past).result == (expected, "gregorian"), (value, unit)

    zone = ZoneInfo("America/New_York")
    scope.update(
        re=re,
        apply=lambda fn, args: fn(*args),
        time=SimpleNamespace(
            strftime=time.strftime,
            localtime=lambda epoch: datetime.fromtimestamp(epoch, zone).timetuple(),
        ),
    )
    time_path = "core/lib/time_lib.py"
    time_source = source(time_path)
    local_time = time_source[time_source.index("def dbTimeFromEpoch"):time_source.index("def cur_day_of_week")]
    load(local_time, time_path, scope)
    scope["time_lib"] = SimpleNamespace(dbTimeFromEpoch=scope["dbTimeFromEpoch"])
    absolute = date[date.index("class AbsDate:"):date.index("class AbsDateWithUnit")]
    load(absolute.replace('re.compile("[\\-/]")', 're.compile(r"[\\-/]")'), date_path, scope)
    from_epoch = date[date.index("def AbsDateFromEpoch"):date.index("def test():")]
    load(from_epoch, date_path, scope)
    for stamp, expected in {
        "2024-03-10T07:03:09+00:00": "2024-03-10 03:03",
        "2024-11-03T05:30:00+00:00": "2024-11-03 01:30",
        "2024-11-03T06:30:00+00:00": "2024-11-03 01:30",
    }.items():
        epoch = int(datetime.fromisoformat(stamp).timestamp())
        assert scope["AbsDateFromEpoch"](epoch).getGregorianDate() == expected, stamp

    # The reference time tuple carries tm_isdst=-1. Map unambiguous civil
    # times to an explicit zone while retaining Python 2's sequence interface.
    class DBTimeError(Exception):
        pass

    def local_epoch(parts):
        assert parts[8] == -1
        return datetime(*parts[:6], tzinfo=zone).timestamp()

    db_time = time_source[time_source.index("def dbTimeToEpoch"):time_source.index("def getEpochTimeFromHourOfDay")]
    scope.update(time=SimpleNamespace(strptime=time.strptime, mktime=local_epoch), GeneralException=DBTimeError)
    load(db_time, time_path, scope)
    for value in (
        "2025-01-02 03:04:05", "2025-01-02 03:04:05.001-0500",
        "2025-01-02 03:04:05+03:30", "2025-01-02 03:04:05.",
        "2025-1- 2\t3:4:5",
    ):
        assert scope["dbTimeToList"](value)[:6] == [2025, 1, 2, 3, 4, 5], value
        assert scope["dbTimeToEpoch"](value) == 1735805045, value
    for value in (
        "2025-01-02 03:04:05+03:30.001", "2025-01-02 03:04:05-0500",
        "2025-01-02 03:04:05Z", "2025-01-02 03:04:05 ", "2025-02-29 03:04:05",
    ):
        try:
            scope["dbTimeToList"](value)
        except DBTimeError:
            pass
        else:
            raise AssertionError(value)
    assert scope["dbTimeToList"]("2025-01-02 03:04:60")[5] == 60

    now = datetime.fromisoformat("2024-03-10T07:03:09+00:00").timestamp()
    scope["time"] = SimpleNamespace(
        localtime=lambda epoch=now: datetime.fromtimestamp(epoch, zone).timetuple(),
    )
    since_morning = time_source[time_source.index("def secondsFromMorning"):time_source.index("class Time:")]
    load(since_morning, time_path, scope)
    for epoch, expected in {
        0: 10989, int(now): 10989, int(now) - 15*60: 6489, -1: 68399,
    }.items():
        assert scope["secondsFromMorning"](epoch) == expected, epoch

    print("48 pinned calendar reference fixtures passed")


if __name__ == "__main__":
    main()
