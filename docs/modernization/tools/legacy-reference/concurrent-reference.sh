#!/bin/sh
set -eu
export LC_ALL=C
PG=/usr/lib/postgresql/13/bin
DATA=/var/lib/ibs-audit-db
SOCK=/run/ibs-audit-db
cd /usr/local/IBSng
runuser -u postgres -- "$PG/pg_ctl" -D "$DATA" -l "$DATA/server.log" -o "-h '' -p 55432 -k $SOCK" -w start
trap 'runuser -u postgres -- "$PG/pg_ctl" -D "$DATA" -m fast -w stop' EXIT
export PGHOST="$SOCK" PGPORT=55432
runuser -u ibsaudit -- "$PG/psql" -U ibs -d IBSng -v ON_ERROR_STOP=1 -q -f /audit/missing-defs.sql
for sql in "select count(*) from information_schema.tables where table_schema='public' and table_type='BASE TABLE'" "select count(*) from defs" "select count(*) from pg_proc where pronamespace='public'::regnamespace"; do
 runuser -u ibsaudit -- "$PG/psql" -U ibs -d IBSng -At -c "$sql"
done
export PYTHONPATH=/audit/build/PyGreSQL-5.1.2/build/lib.linux-x86_64-2.7
runuser -u ibsaudit -- env PYTHONDONTWRITEBYTECODE=1 PYTHONPATH="$PYTHONPATH" timeout 17 python2 -u /audit/concurrent-smoke.py > /audit/concurrent.log 2>&1 || { cat /audit/concurrent.log; grep -E "Traceback|Exception|Error|File |AttributeError|TypeError|KeyError|ValueError" /var/log/IBSng/ibs_error.log | tail -n 20 || true; exit 1; }
cat /audit/concurrent.log
