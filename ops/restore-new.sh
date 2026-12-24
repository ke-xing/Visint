#!/bin/sh
# Always create a NEW database; never overwrite an existing database or media directory.
set -eu
umask 077
: "${1:?usage: restore-new.sh BACKUP_DIRECTORY}"
: "${NEW_DB:?set NEW_DB to a new database name}"
: "${NEW_MEDIA:?set NEW_MEDIA to a new directory}"
case "$NEW_DB" in -*|*[!a-zA-Z0-9_]*) echo 'invalid database name' >&2; exit 1;; esac
test ! -e "$NEW_MEDIA"
src=$(cd "$1" && pwd -P)
(cd "$src"; shasum -a 256 -c SHA256SUMS)
pg_restore --list "$src/database.dump" >/dev/null
mkdir -m 700 "$NEW_MEDIA"
tar -xzf "$src/media.tar.gz" -C "$NEW_MEDIA"
createdb "$NEW_DB"
pg_restore --no-owner --no-acl --exit-on-error --single-transaction --dbname="$NEW_DB" "$src/database.dump"
echo 'Restored to isolated targets. Validate them before switching traffic.'
