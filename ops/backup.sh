#!/bin/sh
# The operator must stop all database/content writers for the duration.
set -eu
umask 077
: "${PGDATABASE:?set PGDATABASE (and normal libpq connection variables)}"
: "${MEDIA_DIR:?set MEDIA_DIR to the backend public directory}"
: "${BACKUP_DIR:?set BACKUP_DIR outside the repository and media tree}"
[ "${WRITERS_STOPPED:-}" = yes ] || { echo 'Stop all writers and set WRITERS_STOPPED=yes.' >&2; exit 1; }
media=$(cd "$MEDIA_DIR" && pwd -P)
mkdir -p "$BACKUP_DIR"
base=$(cd "$BACKUP_DIR" && pwd -P)
case "$base/" in "$media/"*) echo 'Backup must be outside media tree' >&2; exit 1;; esac
stage=$(mktemp -d "$base/.partial.XXXXXX")
trap 'rm -rf "$stage"' EXIT
pg_dump --format=custom --no-owner --no-acl --file="$stage/database.dump"
pg_restore --list "$stage/database.dump" >/dev/null
tar -czf "$stage/media.tar.gz" -C "$media" .
(cd "$stage"; shasum -a 256 database.dump media.tar.gz > SHA256SUMS)
dest="$base/visint-$(date -u +%Y%m%dT%H%M%SZ)-${stage##*.}"
mv "$stage" "$dest"
printf '%s\n' "$dest"
