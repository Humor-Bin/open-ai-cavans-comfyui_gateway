#!/usr/bin/env bash
set -euo pipefail

orchestration_dir="${ORCHESTRATION_DIR:-/shortdrama/deploy}"
backup_dir="${BACKUP_DIR:-/shortdrama/backups}"
keep_days="${KEEP_DAYS:-14}"
stamp="$(date +%Y%m%d-%H%M%S)"
target="$backup_dir/orchestration-db-$stamp.sql.gz"
temporary="$target.tmp"
lock_file="${BACKUP_LOCK_FILE:-/tmp/shortdrama-orchestration-backup.lock}"

install -d -m 700 "$backup_dir"
umask 077
exec 9>"$lock_file"
flock -n 9
trap 'rm -f "$temporary"' EXIT

cd "$orchestration_dir"
docker compose exec -T postgres sh -lc \
  'pg_dump -U "$POSTGRES_USER" -d "$POSTGRES_DB" --no-owner --no-privileges' |
  gzip -c >"$temporary"
gzip -t "$temporary"
mv "$temporary" "$target"
chmod 600 "$target"
sha256sum "$target" >"$target.sha256"
chmod 600 "$target.sha256"

find "$backup_dir" -maxdepth 1 -type f -name 'orchestration-db-*.sql.gz' -mtime +"$keep_days" -delete
find "$backup_dir" -maxdepth 1 -type f -name 'orchestration-db-*.sql.gz.sha256' -mtime +"$keep_days" -delete

echo "$target"
