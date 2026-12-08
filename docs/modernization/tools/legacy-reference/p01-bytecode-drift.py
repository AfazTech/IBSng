#!/usr/bin/env python3
"""Run pinned source slices and modeled historical instructions on synthetic input.

Run from the repository root on a system with POSIX tzset and zoneinfo.
No legacy bytecode, legacy installer, network operations or wrapper processes.
"""

import ast
import io
import os
import subprocess
import textwrap
import time

baseline = '3a3d56c8f2b619b12901ca5d71a93899a14a0ccf'

def source(path):
    return subprocess.check_output(['git', 'show', f'{baseline}:{path}'], text=True)

def load_slice(path, start, end, env):
    text = source(path)
    code = textwrap.dedent(text[text.index(start):text.index(end)])
    exec(compile(code, path, 'exec'), env)

os.environ['TZ'] = 'America/New_York'
time.tzset()
env = {'time': time, 'long': int}
load_slice('core/lib/date.py', '    def getEpochDate(', '    def getRelativeDate(', env)
for date, expected_offset in [((2025, 1, 15, 12, 0, 0), 3600), ((2025, 7, 15, 12, 0, 0), 0)]:
    dummy = type('Date', (), {'getGregorianDateList': lambda self: date})()
    current = env['getEpochDate'](dummy)
    stale = int(time.mktime(date+(0,0,1)))
    assert current-stale == expected_offset
    print('DST', date[:3], current, stale)

class Python2IntegerDivision(ast.NodeTransformer):
    def visit_BinOp(self, node):
        self.generic_visit(node)
        if isinstance(node.op, ast.Div):
            node.op = ast.FloorDiv()
        return node

env = {'time': time}
cal = Python2IntegerDivision().visit(ast.parse(source('core/lib/jalali.py')))
exec(compile(cal, 'core/lib/jalali.py', 'exec'), env)
load_slice('core/lib/time_lib.py', 'def getJalaliNextMonthEpoch(', 'def formatDuration(', env)
for date, expected_source, expected_stale in (
    ((2025, 1, 15), (2025, 1, 20), (2025, 2, 19)),
    ((2025, 3, 10), (2025, 3, 21), (2025, 4, 21)),
    ((2025, 11, 15), (2025, 11, 22), (2025, 12, 22)),
):
    class Clock:
        mktime = staticmethod(time.mktime)
        localtime = staticmethod(lambda: date)
    env['time'] = Clock
    actual = time.localtime(env['getJalaliNextMonthEpoch']())[:3]
    year, month, _ = env['GregorianToJalali'](date[0], date[1]+1, date[2]).getJalaliList()
    if month == 12:
        year, month = year+1, 0
    stale = env['JalaliToGregorian'](year, month+1, 1).getGregorianList()
    assert actual == expected_source
    assert stale == expected_stale
    print('JALALI', date, actual, stale)

class GeneralException(Exception):
    pass

env = {'integer': int, 'GeneralException': GeneralException}
code = source('core/lib/time_lib.py').split('def getDurationInSec(', 1)[1]
exec('def getDurationInSec('+code, env)
for unit in ('minutes', 'fortnights'):
    results = []
    for variant in (code, code.replace('raise GeneralException', 'raise generalException')):
        exec('def getDurationInSec('+variant, env)
        try:
            results.append(env['getDurationInSec']('2', unit))
        except Exception as error:
            results.append(type(error).__name__)
    assert results == ([120,120] if unit=='minutes' else ['GeneralException','NameError'])
    print('DURATION', unit, results)

class Types:
    ListType = list

class Sink:
    def popen3(self, script, args):
        self.args = args
        return io.StringIO(), io.StringIO('result'), io.StringIO()

sink = Sink()
env = {'types': Types, 'launcher_main': type('Stub', (), {'getLauncher': lambda: sink})}
rsh = source('core/lib/rsh.py').split('class RSHClient:', 1)[1]
exec('class RSHClient:'+rsh, env)
# Capture arguments in memory without invoking any wrapper.
client = object.__new__(env['RSHClient'])
for command, expected in [('show users', ['nas.invalid','show users']), (['show','users'], ['nas.invalid','show','users'])]:
    client.rsh_wrapper = 'unused'
    assert client._RSHClient__rcmd('nas.invalid', command) == 'result'
    assert sink.args == expected
    stale = ['nas.invalid', ' '.join(command) if isinstance(command, list) else command]
    assert stale == ['nas.invalid', 'show users']
    print('RSH', repr(command), sink.args, stale)
