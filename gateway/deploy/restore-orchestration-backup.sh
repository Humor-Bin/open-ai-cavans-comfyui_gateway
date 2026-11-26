#!/usr/bin/env bash
set -euo pipefail

backup="${1:?usage: restore-orchestration-backup.sh /path/to/orchestration-db-YYYYmmdd-HHMMSS.sql.gz}"
orchestration_dir="${ORCHESTRATION_DIR:-/shortdrama/deploy}"
stamp="$(date +%Y%m%d%H%M%S)"
test_db="open_ai_canvas_restore_check_$stamp"

if [[ ! -f "$backup" ]]; then
  echo "backup not found: $backup" >&2
  exit 1
fi
gzip -t "$backup"

cd "$orchestration_dir"
cleanup() {
  docker compose exec -T postgres sh -lc \
    "dropdb --if-exists -U \"\$POSTGRES_USER\" '$test_db'" >/dev/null 2>&1 || true
}
trap cleanup EXIT

docker compose exec -T postgres sh -lc \
  "createdb -U \"\$POSTGRES_USER\" '$test_db'"
gzip -dc "$backup" | docker compose exec -T postgres sh -lc \
  "psql -v ON_ERROR_STOP=1 -U \"\$POSTGRES_USER\" -d '$test_db' >/dev/null"
counts="$(docker compose exec -T postgres sh -lc \
  "psql -At -U \"\$POSTGRES_USER\" -d '$test_db' -c \"select 'migrations='||count(*) from schema_migrations union all select 'users='||count(*) from users union all select 'channels='||count(*) from model_channels union all select 'models='||count(*) from channel_models order by 1;\"")"
printf '%s\n' "$counts"

echo "restore drill passed; temporary database will be removed"
