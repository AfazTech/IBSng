#!/bin/sh
set -eu
export LC_ALL=C
PG=/usr/lib/postgresql/13/bin
DATA=/var/lib/ibs-audit-db
SOCK=/run/ibs-audit-db
cd /usr/local/IBSng
if [ ! -f "$DATA/PG_VERSION" ]; then
 runuser -u postgres -- "$PG/initdb" -D "$DATA" --auth-local=trust --auth-host=reject --encoding=UTF8 --locale=C
fi
runuser -u postgres -- "$PG/pg_ctl" -D "$DATA" -l "$DATA/server.log" -o "-h '' -p 55432 -k $SOCK" -w start
trap 'runuser -u postgres -- "$PG/pg_ctl" -D "$DATA" -m fast -w stop' EXIT
export PGHOST="$SOCK" PGPORT=55432
if ! runuser -u postgres -- "$PG/psql" -At -d postgres -c "select 1 from pg_database where datname='IBSng'" | grep -qx 1; then
 runuser -u postgres -- "$PG/psql" -v ON_ERROR_STOP=1 -d postgres -c "CREATE ROLE ibs LOGIN"
 runuser -u postgres -- "$PG/createdb" -O ibs IBSng
 runuser -u postgres -- "$PG/psql" -v ON_ERROR_STOP=1 -d postgres -c "ALTER DATABASE \"IBSng\" SET standard_conforming_strings TO off"
fi
for f in db/tables.sql db/functions.sql db/initial.sql db/defs.sql; do
 printf 'IMPORT %s\n' "$f"
 if ! runuser -u ibsaudit -- "$PG/psql" -U ibs -d IBSng -v ON_ERROR_STOP=1 -q -f "$f" > /audit/import.log 2>&1; then
  tail -n 25 /audit/import.log; exit 1
 fi
done
runuser -u ibsaudit -- "$PG/psql" -U ibs -d IBSng -At -c "select count(*) from information_schema.tables where table_schema='public' and table_type='BASE TABLE'; select count(*) from defs; select count(*) from pg_proc where pronamespace='public'::regnamespace"
